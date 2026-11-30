//go:build darwin || linux

package migrationwriterproduct_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/progresshans/godj/conformance/internal/dbstate"
	"github.com/progresshans/godj/conformance/internal/testfixture"
	"github.com/progresshans/godj/internal/gobuild"
	"github.com/progresshans/godj/internal/testenv"
	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/migrations/definition"
	"github.com/progresshans/godj/schema"
	"github.com/progresshans/godj/schema/ir"
)

const (
	externalDatabaseEnvironment = "GODJ_EXTERNAL_SQLITE_DATABASE"
	externalBackendMarker       = "GODJ_EXTERNAL_BACKEND_MARKER"
	externalSecretEnvironment   = "GODJ_EXTERNAL_SECRET_CANARY"
	externalCommandTimeout      = 3 * time.Minute
	externalMaximumOutput       = 64 << 10
)

var externalAllowedGoDjImports = map[string]struct{}{
	"github.com/progresshans/godj/apps":                  {},
	"github.com/progresshans/godj/codegen":               {},
	"github.com/progresshans/godj/migrations":            {},
	"github.com/progresshans/godj/migrations/definition": {},
	"github.com/progresshans/godj/db/sqlite":             {},
	"github.com/progresshans/godj/project":               {},
	"github.com/progresshans/godj/project/compatibility": {},
	"github.com/progresshans/godj/query":                 {},
	"github.com/progresshans/godj/schema/ir":             {},
	"github.com/progresshans/godj/orm":                   {},
	"github.com/progresshans/godj/db":                    {},
}

type externalCommandResult struct {
	exitCode int
	stdout   string
	stderr   string
}

type externalMakemigrationsResult struct {
	Status         string `json:"status"`
	CandidateCount int    `json:"candidate_count"`
	Candidates     []struct {
		App      string `json:"app"`
		Name     string `json:"name"`
		Path     string `json:"path"`
		SourceID string `json:"source_id"`
		SHA256   string `json:"sha256"`
	} `json:"candidates"`
}

type externalMigrateResult struct {
	SourceCount         int    `json:"source_count"`
	DefinitionCount     int    `json:"definition_count"`
	DefinitionSetDigest string `json:"definition_set_digest"`
}

type externalRestartResult struct {
	PID      int      `json:"pid"`
	History  []string `json:"history"`
	Title    string   `json:"title"`
	Author   string   `json:"author"`
	Parent   int64    `json:"parent"`
	Featured int64    `json:"featured"`
}

func TestMigrationWriterExternalProjectSQLitePublicSurface(t *testing.T) {
	repository := testfixture.RepositoryRoot(t)
	universe, err := os.MkdirTemp("", "godj-migrationwriter-external-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(universe); err != nil {
			t.Errorf("remove external test universe: %v", err)
		}
	})
	testfixture.AssertSeparateRoot(t, repository, universe)

	fixtureRoot := filepath.Join(universe, "baseline")
	projectRoot := filepath.Join(fixtureRoot, "consumer")
	for _, directory := range []string{
		projectRoot,
		filepath.Join(projectRoot, "cmd", "projectrunner"),
		filepath.Join(projectRoot, "migrations"),
		filepath.Join(projectRoot, "nested"),
		filepath.Join(universe, "home"),
		filepath.Join(universe, "scratch"),
		filepath.Join(universe, "cache"),
	} {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	externalWriteFile(t, filepath.Join(projectRoot, "go.mod"), []byte(fmt.Sprintf(`module example.com/godj-migrationwriter-external

go 1.26.0

require github.com/progresshans/godj v0.0.0

replace github.com/progresshans/godj => %s
`, filepath.ToSlash(repository))), 0o600)
	externalWriteFile(t, filepath.Join(projectRoot, "godj.toml"), []byte("format_version = 1\n[project]\npackage = \"./cmd/projectrunner\"\n"), 0o600)
	externalWriteFile(t, filepath.Join(projectRoot, "cmd", "projectrunner", "main.go"), []byte(externalProjectRunnerSource), 0o600)
	externalAuditApplicationSources(t, repository, projectRoot)
	moduleCacheCommand := exec.Command("go", "env", "GOMODCACHE")
	moduleCacheDocument, err := moduleCacheCommand.Output()
	if err != nil {
		t.Fatalf("locate ambient module cache: %v", err)
	}
	moduleCache := strings.TrimSpace(string(moduleCacheDocument))
	if moduleCache == "" || !filepath.IsAbs(moduleCache) {
		t.Fatalf("ambient module cache path %q is not absolute", moduleCache)
	}
	if info, statErr := os.Stat(moduleCache); statErr == nil {
		if !info.IsDir() {
			t.Fatalf("ambient module cache %q is not a directory", moduleCache)
		}
	} else if !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("inspect ambient module cache %q: %v", moduleCache, statErr)
	}

	setupEnvironment := testenv.With(os.Environ(), map[string]string{
		"HOME":            filepath.Join(universe, "home"),
		"XDG_CONFIG_HOME": filepath.Join(universe, "home"),
		"XDG_CACHE_HOME":  filepath.Join(universe, "cache"),
		"TMPDIR":          filepath.Join(universe, "scratch"),
		"GOCACHE":         filepath.Join(universe, "cache", "go-build"),
		"GOMODCACHE":      moduleCache,
		"GOWORK":          "off",
		"GOTOOLCHAIN":     "local",
		"GOFLAGS":         "",
	})
	// Module resolution is fixture setup, not part of the product assertion.
	// Use the ambient configured proxy so a cold runner does not need an
	// accidentally prewarmed dependency-test cache. Every built product command
	// below still executes with the network-disabled environment.
	setupEnvironment = gobuild.Environment(setupEnvironment, os.Environ(), universe)
	externalRunSuccess(t, projectRoot, setupEnvironment, "go", "mod", "tidy")
	if info, err := os.Stat(moduleCache); err != nil || !info.IsDir() {
		t.Fatalf("prepared ambient module cache %q is unavailable: %v", moduleCache, err)
	}
	baseEnvironment := testenv.With(setupEnvironment, map[string]string{
		"GOPROXY":                 "off",
		"GOSUMDB":                 "off",
		externalSecretEnvironment: "external-secret-canary-6e9b2ac73d18",
	})

	globalBinary := filepath.Join(universe, "godj")
	externalRunSuccess(t, repository, baseEnvironment, "go", "build", "-buildvcs=false", "-trimpath", "-mod=readonly", "-o", globalBinary, "./cmd/godj")
	runnerBinary := filepath.Join(universe, "projectrunner")
	externalRunSuccess(t, projectRoot, baseEnvironment, "go", "build", "-buildvcs=false", "-trimpath", "-mod=readonly", "-o", runnerBinary, "./cmd/projectrunner")

	databasePath := filepath.Join(fixtureRoot, "sqlite-secret-path-93b4f7.sqlite3")
	backendMarker := filepath.Join(fixtureRoot, "backend-opened.log")
	descriptor := filepath.Join(projectRoot, "godj.toml")
	commandEnvironment := testenv.With(baseEnvironment, map[string]string{
		externalDatabaseEnvironment: databasePath,
		externalBackendMarker:       backendMarker,
	})
	sensitive := []string{
		databasePath,
		filepath.ToSlash(databasePath),
		"sqlite-secret-path-93b4f7",
		"external-secret-canary-6e9b2ac73d18",
	}

	preview := externalRun(t, projectRoot, commandEnvironment, globalBinary, "makemigrations", "--dry-run", "--project", descriptor)
	externalAssertSuccessAndRedacted(t, preview, sensitive...)
	previewResult := externalDecodeOne[externalMakemigrationsResult](t, preview.stdout)
	if previewResult.Status != "pending" || previewResult.CandidateCount != 3 {
		t.Fatalf("cyclic preview=%+v", previewResult)
	}
	if entries, err := os.ReadDir(filepath.Join(projectRoot, "migrations")); err != nil || len(entries) != 0 {
		t.Fatalf("preview mutated source root: %v", err)
	}
	firstWriter := externalRun(t, filepath.Join(projectRoot, "nested"), commandEnvironment, globalBinary, "makemigrations", "--project", descriptor)
	externalAssertSuccessAndRedacted(t, firstWriter, sensitive...)
	firstWriterResult := externalDecodeOne[externalMakemigrationsResult](t, firstWriter.stdout)
	if firstWriterResult.Status != "generated" || firstWriterResult.CandidateCount != 3 || len(firstWriterResult.Candidates) != 3 {
		t.Fatalf("first external makemigrations result = %+v", firstWriterResult)
	}
	if _, err := os.Lstat(backendMarker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("external makemigrations opened the project database backend: %v", err)
	}
	if _, err := os.Lstat(databasePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("external makemigrations created the project database: %v", err)
	}

	wantCandidates := []struct {
		app  string
		name string
		path string
	}{
		{app: "authors", name: "0001_initial", path: "migrations/authors_0001_initial.godj.json"},
		{app: "blog", name: "0001_initial", path: "migrations/blog_0001_initial.godj.json"},
		{app: "authors", name: "0002_author_featured", path: "migrations/authors_0002_author_featured.godj.json"},
	}
	published := make(map[string][sha256.Size]byte, len(wantCandidates))
	for index, want := range wantCandidates {
		candidate := firstWriterResult.Candidates[index]
		if candidate.App != want.app || candidate.Name != want.name || candidate.Path != want.path || candidate.SourceID != want.path || candidate.SHA256 != previewResult.Candidates[index].SHA256 {
			t.Fatalf("external candidate[%d] = %+v", index, candidate)
		}
		path := filepath.Join(projectRoot, filepath.FromSlash(candidate.Path))
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		if !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
			t.Fatalf("external candidate %s mode = %v, want regular 0600", candidate.Path, info.Mode())
		}
		document, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(document)
		if candidate.SHA256 != hex.EncodeToString(digest[:]) {
			t.Fatalf("external candidate %s digest = %q, want %x", candidate.Path, candidate.SHA256, digest)
		}
		published[candidate.Path] = digest
	}

	repeatWriter := externalRun(t, filepath.Join(projectRoot, "nested"), commandEnvironment, globalBinary, "makemigrations", "--project", descriptor)
	externalAssertSuccessAndRedacted(t, repeatWriter, sensitive...)
	repeatWriterResult := externalDecodeOne[externalMakemigrationsResult](t, repeatWriter.stdout)
	if repeatWriterResult.Status != "clean" || repeatWriterResult.CandidateCount != 0 || len(repeatWriterResult.Candidates) != 0 {
		t.Fatalf("repeat external makemigrations result = %+v", repeatWriterResult)
	}
	if _, err := os.Lstat(backendMarker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("repeat external makemigrations opened the project database backend: %v", err)
	}
	if _, err := os.Lstat(databasePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("repeat external makemigrations created the project database: %v", err)
	}
	for relative, before := range published {
		document, err := os.ReadFile(filepath.Join(projectRoot, filepath.FromSlash(relative)))
		if err != nil {
			t.Fatal(err)
		}
		if after := sha256.Sum256(document); after != before {
			t.Fatalf("repeat external makemigrations changed %s bytes", relative)
		}
	}

	firstMigrate := externalRun(t, filepath.Join(projectRoot, "nested"), commandEnvironment, globalBinary, "migrate", "--project", descriptor)
	externalAssertSuccessAndRedacted(t, firstMigrate, sensitive...)
	firstMigrateResult := externalDecodeOne[externalMigrateResult](t, firstMigrate.stdout)
	if firstMigrateResult.SourceCount != 3 || firstMigrateResult.DefinitionCount != 3 ||
		len(firstMigrateResult.DefinitionSetDigest) != len("sha256:")+64 || !strings.HasPrefix(firstMigrateResult.DefinitionSetDigest, "sha256:") {
		t.Fatalf("first external migrate result = %+v", firstMigrateResult)
	}

	seed := externalRun(t, projectRoot, commandEnvironment, runnerBinary, "seed")
	externalAssertSuccessAndRedacted(t, seed, sensitive...)
	seedPID := externalDecodePID(t, seed.stdout, "seeded")
	databaseBeforeNoop := externalDigestFile(t, databasePath)

	secondMigrate := externalRun(t, filepath.Join(projectRoot, "nested"), commandEnvironment, globalBinary, "migrate", "--project", descriptor)
	externalAssertSuccessAndRedacted(t, secondMigrate, sensitive...)
	secondMigrateResult := externalDecodeOne[externalMigrateResult](t, secondMigrate.stdout)
	if secondMigrateResult != firstMigrateResult {
		t.Fatalf("second external migrate result = %+v, want %+v", secondMigrateResult, firstMigrateResult)
	}
	if databaseAfterNoop := externalDigestFile(t, databasePath); databaseAfterNoop != databaseBeforeNoop {
		t.Fatalf("external no-op migrate changed SQLite bytes: before=%x after=%x", databaseBeforeNoop, databaseAfterNoop)
	}

	restart := externalRun(t, projectRoot, commandEnvironment, runnerBinary, "verify")
	externalAssertSuccessAndRedacted(t, restart, sensitive...)
	restartResult := externalDecodeOne[externalRestartResult](t, restart.stdout)
	if restartResult.PID <= 0 || restartResult.PID == seedPID ||
		strings.Join(restartResult.History, ",") != "authors/0001_initial,authors/0002_author_featured,blog/0001_initial" ||
		restartResult.Title != "external restart survives" || restartResult.Author != "External Author" || restartResult.Parent != 1 || restartResult.Featured != 1 {
		t.Fatalf("fresh external restart result = %+v, seed pid %d", restartResult, seedPID)
	}

	marker, err := os.ReadFile(backendMarker)
	if err != nil {
		t.Fatal(err)
	}
	if string(marker) != "opened\nopened\n" {
		t.Fatalf("external backend marker = %q, want two migrate opens", marker)
	}
	generated := externalRun(t, projectRoot, commandEnvironment, globalBinary, "generate", "--project", descriptor)
	externalAssertSuccessAndRedacted(t, generated, sensitive...)
	externalWriteFile(t, filepath.Join(projectRoot, "cycle_test.go"), []byte(externalCycleConsumerSource), 0o600)
	externalRunSuccess(t, projectRoot, setupEnvironment, "go", "mod", "tidy")
	consumer := externalRun(t, projectRoot, commandEnvironment, "go", "test", "-json", "-count=1", "-mod=readonly", "-run", "^TestGeneratedCyclePersistence$", ".")
	externalAssertSuccessAndRedacted(t, consumer, sensitive...)
	externalAssertConsumerReceipt(t, consumer, "TestGeneratedCyclePersistence")
	reverse := externalRun(t, projectRoot, commandEnvironment, globalBinary, "migrate", "authors", "0001_initial", "--project", descriptor)
	externalAssertSuccessAndRedacted(t, reverse, sensitive...)
	base := externalRun(t, projectRoot, commandEnvironment, runnerBinary, "verify-base")
	externalAssertSuccessAndRedacted(t, base, sensitive...)
	externalDecodePID(t, base.stdout, "base-preserved")
	reapply := externalRun(t, projectRoot, commandEnvironment, globalBinary, "migrate", "--project", descriptor)
	externalAssertSuccessAndRedacted(t, reapply, sensitive...)
	reapplied := externalRun(t, projectRoot, commandEnvironment, "go", "test", "-json", "-count=1", "-mod=readonly", "-run", "^TestGeneratedCycleAfterReapply$", ".")
	externalAssertSuccessAndRedacted(t, reapplied, sensitive...)
	externalAssertConsumerReceipt(t, reapplied, "TestGeneratedCycleAfterReapply")
	t.Run("authored_sql_public_commands", func(t *testing.T) {
		const name = "0002_authored_sql"
		change := migrations.Migration{App: "blog", Name: name, Dependencies: []migrations.MigrationKey{{App: "blog", Name: "0001_initial"}}, Operations: []migrations.Operation{
			migrations.RunSQL{AppLabel: "blog", Forward: []migrations.SQLStatement{
				{SQL: "CREATE TABLE {{schema}}.run_sql_audit (note TEXT NOT NULL)"},
				{SQL: "INSERT INTO {{schema}}.run_sql_audit (note) VALUES (%s)", Params: []*ir.Scalar{{Kind: ir.ScalarString, String: "it's ready"}}},
			}, Reverse: []migrations.SQLStatement{{SQL: "DROP TABLE {{schema}}.run_sql_audit"}}},
		}}
		doc, err := definition.Encode(definition.Producer{Name: "external-project", Version: "1"}, change)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(projectRoot, "migrations", "blog_"+name+".godj.json")
		externalWriteFile(t, path, doc, 0o600)
		t.Cleanup(func() {
			if err := os.Remove(path); err != nil {
				t.Error(err)
			}
		})
		dbstate.AssertNoSQLiteSidecars(t, databasePath)
		dir := t.TempDir()
		copyDB := filepath.Join(dir, "project.sqlite3")
		contents, err := os.ReadFile(databasePath)
		if err != nil {
			t.Fatal(err)
		}
		externalWriteFile(t, copyDB, contents, 0o600)
		env := testenv.With(commandEnvironment, map[string]string{externalDatabaseEnvironment: copyDB, externalBackendMarker: filepath.Join(dir, "backend")})
		run := func(t *testing.T, args ...string) string {
			t.Helper()
			result := externalRun(t, projectRoot, env, globalBinary, append(args, "--project", descriptor)...)
			externalAssertSuccessAndRedacted(t, result, sensitive...)
			return result.stdout
		}
		prefix := dbstate.CaptureSQLite(t, copyDB)
		if got := run(t, "sqlmigrate", "blog", name); got != "CREATE TABLE \"main\".run_sql_audit (note TEXT NOT NULL);\nINSERT INTO \"main\".run_sql_audit (note) VALUES ('it''s ready');\n" {
			t.Fatalf("forward SQL = %q", got)
		}
		if got := run(t, "sqlmigrate", "blog", name, "--backwards"); got != "DROP TABLE \"main\".run_sql_audit;\n" {
			t.Fatalf("reverse SQL = %q", got)
		}
		if got := dbstate.CaptureSQLite(t, copyDB); got.Digest != prefix.Digest {
			t.Fatal("SQL preview changed the database")
		}
		run(t, "migrate", "blog", name)
		count := func(t *testing.T, table string) int64 {
			for _, row := range dbstate.CaptureSQLite(t, copyDB).Counts {
				if row.Table == table {
					return row.Count
				}
			}
			return -1
		}
		if count(t, "run_sql_audit") != 1 {
			t.Fatal("authored SQL did not persist its row")
		}
		run(t, "migrate", "blog", "0001_initial")
		if count(t, "run_sql_audit") != -1 {
			t.Fatal("reverse SQL retained its table")
		}
		t.Run("separate_database_and_state", func(t *testing.T) {
			const table, next = "separated_audit", "0003_separated_audit"
			declaration, err := schema.Build(schema.Definition{AppLabel: "blog", Models: []schema.Model{{
				Name: table, GoName: "SeparatedAudit", DBTable: table, Fields: []schema.Field{schema.CharField("note", "Note", 24)},
			}}})
			if err != nil {
				t.Fatal(err)
			}
			create := migrations.CreateModel{AppLabel: "blog", Model: declaration.Models[0]}
			seed := migrations.RunSQL{AppLabel: "blog",
				Forward: []migrations.SQLStatement{{SQL: "INSERT INTO {{schema}}.separated_audit (id,note) VALUES (1,'saved')"}},
				Reverse: []migrations.SQLStatement{{SQL: "DELETE FROM {{schema}}.separated_audit WHERE id=1"}},
			}
			nextChange := migrations.Migration{App: "blog", Name: next, Dependencies: []migrations.MigrationKey{change.Key()},
				Operations: []migrations.Operation{migrations.SeparateDatabaseAndState{AppLabel: "blog",
					DatabaseOperations: []migrations.Operation{create, seed}, StateOperations: []migrations.Operation{create},
				}},
			}
			encoded, err := definition.Encode(definition.Producer{Name: "external-project", Version: "1"}, nextChange)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(projectRoot, "migrations", "blog_"+next+".godj.json")
			externalWriteFile(t, path, encoded, 0o600)
			t.Cleanup(func() {
				if err := os.Remove(path); err != nil {
					t.Error(err)
				}
			})
			before := dbstate.CaptureSQLite(t, copyDB)
			for _, backwards := range []bool{false, true} {
				args := []string{"sqlmigrate", "blog", next}
				first, second := "CREATE TABLE", "INSERT INTO"
				if backwards {
					args = append(args, "--backwards")
					first, second = "DELETE FROM", "DROP TABLE"
				}
				body := run(t, args...)
				if strings.Count(body, first) != 1 || strings.Count(body, second) != 1 || strings.Index(body, first) > strings.Index(body, second) {
					t.Fatalf("physical operations out of order or duplicated: %s", body)
				}
			}
			if dbstate.CaptureSQLite(t, copyDB).Digest != before.Digest {
				t.Fatal("rendering a separated migration modified the database")
			}
			run(t, "migrate", "blog", next)
			if count(t, table) != 1 {
				t.Fatal("separated physical model and seed did not execute")
			}
			t.Run("atomic_catalog_checkpoints", func(t *testing.T) {
				externalCheckMixedMigration(t, projectRoot, copyDB, nextChange.Key(), declaration.Models[0], run)
			})
			t.Run("historical_model_names", func(t *testing.T) {
				t.Run("authored_sql", func(t *testing.T) {
					externalCheckAuthoredRename(t, projectRoot, copyDB, nextChange.Key(), declaration.Models[0], run, false)
				})
				t.Run("state_only", func(t *testing.T) {
					externalCheckAuthoredRename(t, projectRoot, copyDB, nextChange.Key(), declaration.Models[0], run, true)
				})
			})
			run(t, "migrate", "blog", "0001_initial")
			if count(t, table) != -1 {
				t.Fatal("physical reversal retained the separated model")
			}
		})
	})
	t.Run("authored_model_rename_and_generated_consumer", func(t *testing.T) {
		// Rename and deletion start from the same populated history. Give the
		// rename its own application and closed database so either can fail independently.
		dbstate.AssertNoSQLiteSidecars(t, databasePath)
		renameFixture := filepath.Join(universe, "model-rename")
		externalRunSuccess(t, universe, setupEnvironment, "cp", "-Rp", fixtureRoot, renameFixture)
		root := filepath.Join(renameFixture, "consumer")
		dbPath := filepath.Join(renameFixture, filepath.Base(databasePath))
		baselineEnv := testenv.With(commandEnvironment, map[string]string{
			externalDatabaseEnvironment: dbPath,
			externalBackendMarker:       filepath.Join(renameFixture, filepath.Base(backendMarker)),
		})
		renameEnv := testenv.With(baselineEnv, map[string]string{"GODJ_EXTERNAL_RENAME_BLOG": "1"})
		renameSensitive := append([]string{dbPath, filepath.ToSlash(dbPath)}, sensitive...)
		run := func(environment []string, args ...string) externalCommandResult {
			t.Helper()
			result := externalRun(t, root, environment, globalBinary, append(args, "--project", filepath.Join(root, "godj.toml"))...)
			externalAssertSuccessAndRedacted(t, result, renameSensitive...)
			return result
		}
		prefix := dbstate.CaptureSQLite(t, dbPath)
		if prefix.Digest != externalDigestFile(t, databasePath) {
			t.Fatal("rename did not start from the populated database")
		}
		clean := externalDecodeOne[externalMakemigrationsResult](t, run(renameEnv, "makemigrations").stdout)
		if clean.Status != "clean" || clean.CandidateCount != 0 {
			t.Fatal("authored rename produced writer drift", clean)
		}
		if got := dbstate.CaptureSQLite(t, dbPath); got.Digest != prefix.Digest {
			t.Fatal("writer touched populated database")
		}
		run(renameEnv, "migrate")
		consumerFile := filepath.Join(root, "cycle_test.go")
		externalWriteFile(t, consumerFile, []byte(externalRenamedModelConsumer), 0o600)
		run(renameEnv, "generate")
		result := externalRun(t, root, renameEnv, "go", "test", "-json", "-count=1", "-mod=readonly", "-run", "^TestGeneratedPublication$", ".")
		externalAssertSuccessAndRedacted(t, result, renameSensitive...)
		externalAssertConsumerReceipt(t, result, "TestGeneratedPublication")
		externalAuditApplicationSources(t, repository, root)
		run(renameEnv, "migrate", "blog", "0001_initial")
		externalWriteFile(t, consumerFile, []byte(externalCycleConsumerSource), 0o600)
		run(baselineEnv, "generate")
		verify := externalRun(t, root, baselineEnv, runnerBinary, "verify-restored-post")
		externalAssertSuccessAndRedacted(t, verify, renameSensitive...)
		externalDecodePID(t, verify.stdout, "renamed-write-restored")
		externalAuditApplicationSources(t, repository, root)
		testfixture.AssertArtifactsRedacted(t, root, renameSensitive...)
		if got := externalDigestFile(t, databasePath); got != prefix.Digest {
			t.Fatal("rename changed the deletion fixture database")
		}
	})
	t.Run("write_delete_and_restore_model", func(t *testing.T) {
		env := testenv.With(commandEnvironment, map[string]string{"GODJ_EXTERNAL_RETIRE_BLOG": "1"})
		run := func(args ...string) externalCommandResult {
			t.Helper()
			result := externalRun(t, projectRoot, env, globalBinary, append(args, "--project", descriptor)...)
			externalAssertSuccessAndRedacted(t, result, sensitive...)
			return result
		}
		prior := dbstate.CaptureSQLite(t, databasePath)
		write := externalDecodeOne[externalMakemigrationsResult](t, run("makemigrations").stdout)
		if write.CandidateCount != 2 || len(write.Candidates) != 2 || write.Candidates[0].App != "authors" || write.Candidates[1].App != "blog" || write.Candidates[1].Name != "0002_delete_blog_post" {
			t.Fatal("expected cross-app reference removal before model deletion", write)
		}
		name := write.Candidates[1].Name
		if retry := externalDecodeOne[externalMakemigrationsResult](t, run("makemigrations").stdout); retry.CandidateCount != 0 {
			t.Fatal("republished model deletion", retry)
		}
		if sql := run("sqlmigrate", "blog", name).stdout; sql != "DROP TABLE \"blog_blog_post\";\n" {
			t.Fatal("drop SQL", sql)
		}
		if sql := run("sqlmigrate", "blog", name, "--backwards").stdout; !strings.Contains(sql, `CREATE TABLE "blog_blog_post"`) {
			t.Fatal("restore SQL", sql)
		}
		if got := dbstate.CaptureSQLite(t, databasePath); got.Digest != prior.Digest {
			t.Fatal("writer or SQL preview changed the database")
		}
		run("migrate")
		removed := dbstate.CaptureSQLite(t, databasePath)
		run("migrate", "blog", "0001_initial")
		restored := dbstate.CaptureSQLite(t, databasePath)
		count := func(state dbstate.Snapshot, table string) int64 {
			for _, entry := range state.Counts {
				if entry.Table == table {
					return entry.Count
				}
			}
			return -1
		}
		if count(prior, "authors_author") < 1 || count(prior, "authors_author") != count(removed, "authors_author") || count(prior, "authors_author") != count(restored, "authors_author") ||
			count(removed, "blog_blog_post") != -1 || count(restored, "blog_blog_post") != 0 {
			t.Fatal("public migration lost retained authors or restored old posts", removed.Counts, restored.Counts)
		}
	})
	externalAuditApplicationSources(t, repository, projectRoot)
	testfixture.AssertArtifactsRedacted(t, projectRoot, sensitive...)
	entries, err := os.ReadDir(filepath.Join(universe, "scratch"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("external product left private workspace artifacts: %v", externalEntryNames(entries))
	}
}

func externalAssertConsumerReceipt(t *testing.T, result externalCommandResult, name string) {
	t.Helper()
	started, passed, terminal := 0, 0, false
	for _, line := range strings.Split(strings.TrimSpace(result.stdout), "\n") {
		var event struct{ Action, Test string }
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatal(err)
		}
		if event.Test == name && event.Action == "run" {
			started++
		}
		if event.Test == name && event.Action == "pass" {
			passed++
		}
		if event.Action == "fail" || event.Action == "skip" {
			t.Fatalf("generated cycle did not complete: %s", line)
		}
		if event.Test == "" && event.Action == "pass" {
			terminal = true
		}
	}
	if started != 1 || passed != 1 || !terminal {
		t.Fatal("missing generated cycle consumer receipt")
	}
}

func externalAuditApplicationSources(t *testing.T, repository, root string) {
	t.Helper()
	resolvedRepository, err := filepath.EvalSymlinks(repository)
	if err != nil {
		t.Fatal(err)
	}
	fileSet := token.NewFileSet()
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			return nil
		}
		document, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if bytes.Contains(document, []byte(resolvedRepository)) || bytes.Contains(document, []byte(filepath.ToSlash(resolvedRepository))) {
			return fmt.Errorf("application source %s contains repository absolute path", path)
		}
		parsed, err := parser.ParseFile(fileSet, path, document, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, specification := range parsed.Imports {
			importPath, err := strconvUnquote(specification.Path.Value)
			if err != nil {
				return fmt.Errorf("decode import in %s: %w", path, err)
			}
			if !strings.HasPrefix(importPath, "github.com/progresshans/godj") {
				continue
			}
			if strings.Contains(importPath, "/internal/") || strings.Contains(importPath, "/conformance/") || strings.Contains(importPath, "/examples/") {
				return fmt.Errorf("application source %s imports forbidden GoDj package %s", path, importPath)
			}
			if _, ok := externalAllowedGoDjImports[importPath]; !ok {
				return fmt.Errorf("application source %s imports non-allowlisted GoDj package %s", path, importPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func externalWriteFile(t *testing.T, path string, document []byte, mode fs.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, document, mode); err != nil {
		t.Fatal(err)
	}
}

func externalRunSuccess(t *testing.T, directory string, environment []string, name string, arguments ...string) {
	t.Helper()
	result := externalRun(t, directory, environment, name, arguments...)
	if result.exitCode != 0 {
		t.Fatalf("%s %s failed: exit=%d stdout=%q stderr=%q", name, strings.Join(arguments, " "), result.exitCode, result.stdout, result.stderr)
	}
}

func externalRun(t *testing.T, directory string, environment []string, name string, arguments ...string) externalCommandResult {
	t.Helper()
	stdout := &externalBoundedBuffer{maximum: externalMaximumOutput}
	stderr := &externalBoundedBuffer{maximum: externalMaximumOutput}
	command := exec.Command(name, arguments...)
	command.Dir = directory
	command.Env = append([]string(nil), environment...)
	command.Stdout = stdout
	command.Stderr = stderr
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := command.Start(); err != nil {
		t.Fatalf("start %s %s: %v", name, strings.Join(arguments, " "), err)
	}
	waited := make(chan error, 1)
	go func() { waited <- command.Wait() }()
	timer := time.NewTimer(externalCommandTimeout)
	defer timer.Stop()
	var err error
	select {
	case err = <-waited:
	case <-timer.C:
		killErr := syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
		select {
		case err = <-waited:
		case <-time.After(5 * time.Second):
			t.Fatalf("%s %s timed out and process group did not exit; kill error: %v", name, strings.Join(arguments, " "), killErr)
		}
		externalWaitProcessGroupAbsent(t, command.Process.Pid)
		t.Fatalf("%s %s timed out; kill error: %v; wait error: %v", name, strings.Join(arguments, " "), killErr, err)
	}
	externalWaitProcessGroupAbsent(t, command.Process.Pid)
	if stdout.truncated || stderr.truncated {
		t.Fatalf("%s %s exceeded output limit", name, strings.Join(arguments, " "))
	}
	exitCode := 0
	if err != nil {
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) {
			t.Fatalf("run %s %s: %v", name, strings.Join(arguments, " "), err)
		}
		exitCode = exitError.ExitCode()
	}
	return externalCommandResult{exitCode: exitCode, stdout: stdout.String(), stderr: stderr.String()}
}

func externalWaitProcessGroupAbsent(t *testing.T, processGroup int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		err := syscall.Kill(-processGroup, 0)
		if errors.Is(err, syscall.ESRCH) {
			return
		}
		if err != nil {
			t.Fatalf("inspect external process group %d: %v", processGroup, err)
		}
		if time.Now().After(deadline) {
			_ = syscall.Kill(-processGroup, syscall.SIGKILL)
			t.Fatalf("external process group %d survived command completion", processGroup)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func externalAssertSuccessAndRedacted(t *testing.T, result externalCommandResult, sensitive ...string) {
	t.Helper()
	for _, value := range sensitive {
		if value != "" && (strings.Contains(result.stdout, value) || strings.Contains(result.stderr, value)) {
			t.Fatal("external command exposed a sensitive value")
		}
	}
	if result.exitCode != 0 || result.stderr != "" {
		t.Fatalf(
			"external command failed after redaction checks: exit=%d stdout=%s stderr=%s",
			result.exitCode,
			result.stdout,
			result.stderr,
		)
	}
}

func externalDecodeOne[T any](t *testing.T, document string) T {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(document))
	decoder.DisallowUnknownFields()
	var result T
	if err := decoder.Decode(&result); err != nil {
		t.Fatalf("decode external output %q: %v", document, err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		t.Fatalf("external output %q has trailing value: %v", document, err)
	}
	return result
}

func externalDecodePID(t *testing.T, document, status string) int {
	t.Helper()
	var result struct {
		Status string `json:"status"`
		PID    int    `json:"pid"`
	}
	result = externalDecodeOne[struct {
		Status string `json:"status"`
		PID    int    `json:"pid"`
	}](t, document)
	if result.Status != status || result.PID <= 0 {
		t.Fatalf("external helper output = %+v, want status %q and positive pid", result, status)
	}
	return result.PID
}

func externalDigestFile(t *testing.T, path string) [sha256.Size]byte {
	t.Helper()
	document, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(document)
}

func externalEntryNames(entries []os.DirEntry) []string {
	result := make([]string, len(entries))
	for index := range entries {
		result[index] = entries[index].Name()
	}
	sort.Strings(result)
	return result
}

type externalBoundedBuffer struct {
	buffer    bytes.Buffer
	maximum   int
	truncated bool
}

func (buffer *externalBoundedBuffer) Write(document []byte) (int, error) {
	original := len(document)
	remaining := buffer.maximum - buffer.buffer.Len()
	if remaining <= 0 {
		buffer.truncated = true
		return original, nil
	}
	if len(document) > remaining {
		buffer.truncated = true
		document = document[:remaining]
	}
	_, _ = buffer.buffer.Write(document)
	return original, nil
}

func (buffer *externalBoundedBuffer) String() string {
	return buffer.buffer.String()
}

func strconvUnquote(value string) (string, error) {
	var decoded string
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		return "", err
	}
	return decoded, nil
}

const externalRenamedModelConsumer = `package consumer_test

import (
    "os"
    "testing"
    "example.com/godj-migrationwriter-external/generated/authors"
    "example.com/godj-migrationwriter-external/generated/blog"
    "github.com/progresshans/godj/db/sqlite"
)

func TestGeneratedPublication(t *testing.T) {
    ctx := t.Context()
    db, err := sqlite.Open(ctx, os.Getenv("GODJ_EXTERNAL_SQLITE_DATABASE"))
    if err != nil { t.Fatal(err) }
    defer func() { if err := db.Close(); err != nil { t.Error(err) } }()
    post, ok, err := blog.PublicationObjects.Using(db).Filter(blog.PublicationFields.ID.Exact(1)).OrderBy(blog.PublicationFields.ID.Asc()).First(ctx)
    if err != nil || !ok || post.Title != "external restart survives" || post.AuthorID != 1 || post.ParentID == nil || *post.ParentID != post.ID { t.Fatal("historical row", post, err) }
    author, ok, err := authors.AuthorObjects.Using(db).Filter(authors.AuthorFields.ID.Exact(post.AuthorID)).OrderBy(authors.AuthorFields.ID.Asc()).First(ctx)
    if err != nil || !ok { t.Fatal("historical author",err) }
    author.FeaturedID = &post.ID
    if err := authors.AuthorObjects.Save(ctx,db,&author,authors.AuthorUpdateFieldNames("featured")); err != nil {t.Fatal(err)}
    post.Title = "written through Publication"
    if err := blog.PublicationObjects.Save(ctx,db,&post,blog.PublicationUpdateFieldNames("title")); err != nil {t.Fatal(err)}
}
`

const externalProjectRunnerSource = `package main

import (
	"database/sql"
 "github.com/progresshans/godj/project/compatibility"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/progresshans/godj/codegen"
	"github.com/progresshans/godj/db/sqlite"
	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/migrations/definition"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/project"
	"github.com/progresshans/godj/query"
	"github.com/progresshans/godj/schema/ir"
)

const databaseEnvironment = "GODJ_EXTERNAL_SQLITE_DATABASE"

func historicalNoteChange(name, model, before, after string) migrations.DataRegistration {
	change := func(from, to string) migrations.DataCallback {
		return func(ctx context.Context, history migrations.HistoricalModels) error {
			rows, err := history.Model(ctx, "blog", model)
			if err != nil { return err }
			row, err := rows.Get(ctx, 1)
			if err != nil { return err }
			if value, ok := row["note"].String(); !ok || value != from {
				return fmt.Errorf("historical note differs at %s", name)
			}
			n, err := rows.Update(ctx, 1, orm.Record{"note": query.String(to)})
			if err != nil { return err }
			if n != 1 { return fmt.Errorf("expected one historical row for %s", name) }
			return nil
		}
	}
	return migrations.DataRegistration{Key: migrations.DataKey{App:"blog", Name:name, Version:1},
		Forward: change(before, after), Reverse: change(after, before)}
}

func main() {
 if handled, err := compatibility.Serve(context.Background(), os.Args[1:], os.Stdout); handled {
  if err != nil { os.Exit(1) }; return
 }
	if len(os.Args) == 2 && os.Args[1] == "seed" {
		seed()
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "verify" {
		verify()
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "verify-base" { verifyBase(); return }
	if len(os.Args) == 2 && os.Args[1] == "verify-restored-post" { verifyRestoredPost(); return }
	registry, err := migrations.NewDataRegistry(
		historicalNoteChange("prepare_note", "separated_audit", "saved", "checked"),
		historicalNoteChange("publish_sql_note", "archived_audit", "archived", "published"),
		historicalNoteChange("publish_fixed_note", "archived_audit", "checked", "published"),
	)
	if err != nil { fatal() }
	config := project.Config{
		DataMigrations: registry,
		MigrationSQLRenderer: sqlite.NewMigrationSQLRenderer(),
		MigrationDefinitionRoots: []string{"migrations"},
		LoadProjectSpec: loadProjectSpec,
		OpenMigrationBackend: func(ctx context.Context) (project.MigrationBackend, error) {
			if marker := os.Getenv("GODJ_EXTERNAL_BACKEND_MARKER"); marker != "" {
				file, err := os.OpenFile(marker, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
				if err != nil {
					return nil, err
				}
				if _, err := file.WriteString("opened\n"); err != nil {
					_ = file.Close()
					return nil, err
				}
				if err := file.Close(); err != nil {
					return nil, err
				}
			}
			return sqlite.Open(ctx, os.Getenv(databaseEnvironment))
		},
	}
	if os.Getenv("GODJ_EXTERNAL_RENAME_BLOG") == "1" {
		old, err := ir.Normalize(externalSpec(false,false).Apps[0].Schema)
		if err != nil {fatal()}
		next, err := ir.Normalize(externalSpec(false,true).Apps[0].Schema)
		if err != nil {fatal()}
		change:=migrations.Migration{App:"blog",Name:"0002_rename_post",Dependencies:[]migrations.MigrationKey{
			{App:"blog",Name:"0001_initial"},{App:"authors",Name:"0002_author_featured"},
		},Operations:[]migrations.Operation{migrations.RenameModel{AppLabel:"blog",Before:old.Models[0],After:next.Models[0]}}}
		doc,err:=definition.Encode(definition.Producer{Name:"external-app",Version:"1"},change)
		if err!=nil {fatal()}
		config.MigrationDefinitionSources=[]definition.Source{{SourceID:"authored-blog-rename",Document:doc}}
	}
	if err := project.Run(context.Background(), config, os.Args[1:], os.Stdin, os.Stdout); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "project runner failed")
		os.Exit(1)
	}
}

func loadProjectSpec(context.Context) (codegen.ProjectSpec, error) {
	return externalSpec(os.Getenv("GODJ_EXTERNAL_RETIRE_BLOG")=="1",os.Getenv("GODJ_EXTERNAL_RENAME_BLOG")=="1"),nil
}

func externalSpec(retire, rename bool) codegen.ProjectSpec {
	authors := ir.Schema{
		FormatVersion: ir.CurrentFormatVersion,
		AppLabel: "authors",
		Models: []ir.Model{{Name: "author", GoName: "Author", Fields: []ir.Field{
			{Name: "featured", GoName: "FeaturedID", Kind: ir.FieldForeignKey, Nullable: true, Relation: &ir.ForeignKeyRelation{
				Target: ir.ModelIdentity{AppLabel: "blog", ModelName: "blog_post"}, Cardinality: ir.RelationManyToOne,
				Reverse: ir.ReverseRelation{Disabled: true}, OnDelete: ir.DeleteProtect,
			}},
			{Name: "name", GoName: "Name", Kind: ir.FieldChar, MaxLength: 100},
			{Name: "id", GoName: "ID", Kind: ir.FieldAuto, PrimaryKey: true},
		}}},
	}
	blog := ir.Schema{
		FormatVersion: ir.CurrentFormatVersion,
		AppLabel: "blog",
		Models: []ir.Model{{Name: "blog_post", GoName: "BlogPost", Fields: []ir.Field{
			{Name: "title", GoName: "Title", Kind: ir.FieldChar, MaxLength: 200},
			{Name: "parent", GoName: "ParentID", Kind: ir.FieldForeignKey, Nullable: true, Relation: &ir.ForeignKeyRelation{
				Target: ir.ModelIdentity{AppLabel: "blog", ModelName: "blog_post"}, Cardinality: ir.RelationManyToOne,
				Reverse: ir.ReverseRelation{Disabled: true}, OnDelete: ir.DeleteProtect,
			}},
			{Name: "author", GoName: "AuthorID", Kind: ir.FieldForeignKey, Relation: &ir.ForeignKeyRelation{
				Target: ir.ModelIdentity{AppLabel: "authors", ModelName: "author"},
				Cardinality: ir.RelationManyToOne,
				Reverse: ir.ReverseRelation{Name: "blog_posts"},
				OnDelete: ir.DeleteProtect,
			}},
		}}},
	}
	if retire {
		authors.Models[0].Fields = authors.Models[0].Fields[1:]
		blog.Models = nil
	} else if rename {
		authors.Models[0].Fields[0].Relation.Target.ModelName="publication"
		blog.Models[0].Name,blog.Models[0].GoName="publication","Publication"
		blog.Models[0].Fields[1].Relation.Target.ModelName="publication"
	}
	return codegen.ProjectSpec{
		Project: codegen.PackageSpec{PackageName: "project", ImportPath: "example.com/godj-migrationwriter-external/generated/project", Directory: "generated/project"},
		Apps: []codegen.AppSpec{
			{Alias: "blog", Package: codegen.PackageSpec{PackageName: "blog", ImportPath: "example.com/godj-migrationwriter-external/generated/blog", Directory: "generated/blog"}, Schema: blog},
			{Alias: "authors", Package: codegen.PackageSpec{PackageName: "authors", ImportPath: "example.com/godj-migrationwriter-external/generated/authors", Directory: "generated/authors"}, Schema: authors},
		},
	}
}

func verifyRestoredPost() {
	ctx:=context.Background()
	db,err:=sql.Open("sqlite","file:"+os.Getenv(databaseEnvironment)+"?mode=ro")
	if err!=nil {fatal()}
	defer db.Close()
	var title string
	var parent,author,featured int64
	row:=db.QueryRowContext(ctx, "SELECT p.title, p.parent_id, p.author_id, a.featured_id FROM blog_blog_post p JOIN authors_author a ON a.id=p.author_id WHERE p.id=1")
	if err:=row.Scan(&title,&parent,&author,&featured);err!=nil || title!="written through Publication" || parent!=1 || author!=1 || featured!=1 {fatal()}
	writeJSON(map[string]any{"status":"renamed-write-restored","pid":os.Getpid()})
}

func seed() {
	ctx := context.Background()
	backend, err := sqlite.Open(ctx, os.Getenv(databaseEnvironment))
	if err != nil {
		fatal()
	}
	if _, err := backend.ExecContext(ctx, "INSERT INTO authors_author (name) VALUES (?)", "External Author"); err != nil {
		_ = backend.Close()
		fatal()
	}
	if _, err := backend.ExecContext(ctx, "INSERT INTO blog_blog_post (title, author_id) VALUES (?, ?)", "external restart survives", int64(1)); err != nil {
		_ = backend.Close()
		fatal()
	}
	for _, statement := range []string{"UPDATE authors_author SET featured_id=1 WHERE id=1", "UPDATE blog_blog_post SET parent_id=1 WHERE id=1"} {
		if _, err := backend.ExecContext(ctx, statement); err != nil { _ = backend.Close(); fatal() }
	}
	if err := backend.Close(); err != nil {
		fatal()
	}
	writeJSON(struct {
		Status string ` + "`json:\"status\"`" + `
		PID int ` + "`json:\"pid\"`" + `
	}{Status: "seeded", PID: os.Getpid()})
}

func verify() {
	ctx := context.Background()
	backend, err := sqlite.Open(ctx, os.Getenv(databaseEnvironment))
	if err != nil {
		fatal()
	}
	defer func() {
		if err := backend.Close(); err != nil {
			fatal()
		}
	}()
	history, err := backend.ReadAppliedMigrations(ctx)
	if err != nil {
		fatal()
	}
	historyKeys := make([]string, len(history))
	for index := range history {
		historyKeys[index] = history[index].App + "/" + history[index].Name
	}
	sort.Strings(historyKeys)
	rows, err := backend.Query(ctx, query.NewPlan("blog_blog_post", []query.FieldRef{
		query.NewFieldRef("title", "title", query.FieldString, false),
		query.NewFieldRef("author", "author_id", query.FieldInteger, false),
		query.NewFieldRef("parent", "parent_id", query.FieldInteger, true),
	}))
	if err != nil || !rows.Next() {
		if rows != nil {
			_ = rows.Close()
		}
		fatal()
	}
	var title string
	var authorID int64
	var parentID int64
	if err := rows.Scan(&title, &authorID, &parentID); err != nil || authorID != 1 || rows.Next() || rows.Err() != nil {
		_ = rows.Close()
		fatal()
	}
	if err := rows.Close(); err != nil {
		fatal()
	}
	authorRows, err := backend.Query(ctx, query.NewPlan("authors_author", []query.FieldRef{
		query.NewFieldRef("name", "name", query.FieldString, false),
		query.NewFieldRef("featured", "featured_id", query.FieldInteger, true),
	}))
	if err != nil || !authorRows.Next() {
		if authorRows != nil {
			_ = authorRows.Close()
		}
		fatal()
	}
	var author string
	var featuredID int64
	if err := authorRows.Scan(&author, &featuredID); err != nil || authorRows.Next() || authorRows.Err() != nil {
		_ = authorRows.Close()
		fatal()
	}
	if err := authorRows.Close(); err != nil {
		fatal()
	}
	writeJSON(struct {
		PID int ` + "`json:\"pid\"`" + `
		History []string ` + "`json:\"history\"`" + `
		Title string ` + "`json:\"title\"`" + `
		Author string ` + "`json:\"author\"`" + `
		Parent int64 ` + "`json:\"parent\"`" + `
		Featured int64 ` + "`json:\"featured\"`" + `
	}{PID: os.Getpid(), History: historyKeys, Title: title, Author: author, Parent: parentID, Featured: featuredID})
}

func writeJSON(value any) {
	if err := json.NewEncoder(os.Stdout).Encode(value); err != nil {
		fatal()
	}
}

func verifyBase() {
	ctx := context.Background()
	backend, err := sqlite.Open(ctx, os.Getenv(databaseEnvironment)); if err != nil { fatal() }
	defer func() { if err := backend.Close(); err != nil { fatal() } }()
	history, err := backend.ReadAppliedMigrations(ctx); if err != nil || len(history)!=2 { fatal() }
	for _, table := range []string{"authors_author", "blog_blog_post"} {
		fields := []query.FieldRef{query.NewFieldRef("id", "id", query.FieldInteger, false)}
		if table == "authors_author" { fields = append(fields, query.NewFieldRef("name", "name", query.FieldString, false)) } else { fields = append(fields, query.NewFieldRef("author", "author_id", query.FieldInteger, false), query.NewFieldRef("parent", "parent_id", query.FieldInteger, true)) }
		rows, err := backend.Query(ctx, query.NewPlan(table, fields)); if err != nil { fatal() }
		seen := make(map[int64]bool)
		for rows.Next() {
			var id, author, parent int64; var name string
			if table == "authors_author" {
				if err := rows.Scan(&id, &name); err != nil { fatal() }
				if id==1 && name!="External Author" || id==2 && name!="Typed author" { fatal() }
			} else {
				if err := rows.Scan(&id, &author, &parent); err != nil || author!=id || parent!=id { fatal() }
			}
			if id<1 || id>2 || seen[id] { fatal() }; seen[id]=true
		}
		if rows.Err()!=nil || rows.Close()!=nil || len(seen)!=2 { fatal() }
	}
	// A qualified identifier cannot become SQLite's double-quoted string
	// fallback when the removed column is absent.
	if _, err := backend.ExecContext(ctx, "SELECT probe.featured_id FROM authors_author AS probe"); err==nil { fatal() }
	writeJSON(struct { Status string ` + "`json:\"status\"`" + `; PID int ` + "`json:\"pid\"`" + ` }{Status:"base-preserved",PID:os.Getpid()})
}

func fatal() {
	_, _ = fmt.Fprintln(os.Stderr, "external project helper failed")
	os.Exit(1)
}
`

const externalCycleConsumerSource = `package consumer_test

import (
 "os"
 "testing"
 "example.com/godj-migrationwriter-external/generated/authors"
 "example.com/godj-migrationwriter-external/generated/blog"
 "github.com/progresshans/godj/db/sqlite"
)

func TestGeneratedCyclePersistence(t *testing.T) {
 ctx := t.Context()
 backend, err := sqlite.Open(ctx, os.Getenv("GODJ_EXTERNAL_SQLITE_DATABASE"))
 if err != nil { t.Fatal(err) }; defer func() { if err := backend.Close(); err != nil { t.Error(err) } }()
 fields := (authors.AuthorDescriptor{}).Metadata().Fields
 if len(fields)!=3 || fields[0].Name!="featured" || fields[1].Name!="name" || fields[2].Name!="id" { t.Fatal("generated descriptor changed declaration order") }
 author, err := authors.AuthorObjects.Create(ctx, backend, authors.NewAuthorCreate("Typed author")); if err != nil { t.Fatal(err) }
 post, err := blog.BlogPostObjects.Create(ctx, backend, blog.NewBlogPostCreate("Typed post", author.ID)); if err != nil { t.Fatal(err) }
 author.FeaturedID = &post.ID
 if err := authors.AuthorObjects.Save(ctx, backend, &author, authors.AuthorUpdateFieldNames("featured")); err != nil { t.Fatal(err) }
 post.ParentID = &post.ID
 if err := blog.BlogPostObjects.Save(ctx, backend, &post, blog.BlogPostUpdateFieldNames("parent")); err != nil { t.Fatal(err) }
 if err := backend.Close(); err != nil { t.Fatal(err) }
 backend, err = sqlite.Open(ctx, os.Getenv("GODJ_EXTERNAL_SQLITE_DATABASE")); if err != nil { t.Fatal(err) }
 got, found, err := authors.AuthorObjects.Using(backend).Filter(authors.AuthorFields.ID.Exact(author.ID)).OrderBy(authors.AuthorFields.ID.Asc()).First(ctx)
 if err != nil || !found || got.Name!="Typed author" || got.ID!=author.ID || got.FeaturedID==nil || *got.FeaturedID!=post.ID { t.Fatalf("typed author after reopen: %+v %v", got, err) }
 linked, found, err := blog.BlogPostObjects.Using(backend).Filter(blog.BlogPostFields.ID.Exact(post.ID)).OrderBy(blog.BlogPostFields.ID.Asc()).First(ctx)
 if err != nil || !found || linked.AuthorID!=author.ID || linked.ParentID==nil || *linked.ParentID!=post.ID { t.Fatalf("typed cycle after reopen: %+v %v", linked, err) }
 invalid := int64(999999); got.FeaturedID = &invalid
 if err := authors.AuthorObjects.Save(ctx, backend, &got, authors.AuthorUpdateFieldNames("featured")); err == nil { t.Fatal("invalid cyclic FK was accepted") }
 got, found, err = authors.AuthorObjects.Using(backend).Filter(authors.AuthorFields.ID.Exact(author.ID)).OrderBy(authors.AuthorFields.ID.Asc()).First(ctx)
 if err != nil || !found || got.FeaturedID==nil || *got.FeaturedID!=post.ID { t.Fatal("failed FK save changed the stored row") }
}

func TestGeneratedCycleAfterReapply(t *testing.T) {
 ctx := t.Context()
 backend, err := sqlite.Open(ctx, os.Getenv("GODJ_EXTERNAL_SQLITE_DATABASE")); if err != nil { t.Fatal(err) }
 defer func() { if err := backend.Close(); err != nil { t.Error(err) } }()
 for id:=int64(1); id<=2; id++ {
  author, found, err := authors.AuthorObjects.Using(backend).Filter(authors.AuthorFields.ID.Exact(id)).OrderBy(authors.AuthorFields.ID.Asc()).First(ctx)
  if err!=nil || !found || author.FeaturedID!=nil || author.ID!=id { t.Fatalf("reapplied nullable relation: %+v %v",author,err) }
  post, found, err := blog.BlogPostObjects.Using(backend).Filter(blog.BlogPostFields.ID.Exact(id)).OrderBy(blog.BlogPostFields.ID.Asc()).First(ctx)
  if err!=nil || !found || post.AuthorID!=id || post.ParentID==nil || *post.ParentID!=id { t.Fatalf("inbound/self values lost: %+v %v",post,err) }
 }
 next, err := authors.AuthorObjects.Create(ctx, backend, authors.NewAuthorCreate("After remake"))
 if err!=nil || next.ID!=3 { t.Fatalf("sequence after remake: %+v %v",next,err) }
}
`
