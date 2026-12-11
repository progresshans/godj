//go:build darwin || linux

package projectmigrateproduct_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/progresshans/godj/conformance/internal/dbstate"
	"github.com/progresshans/godj/conformance/internal/testprocess"
	"github.com/progresshans/godj/db/sqlite"
	articlemodeldef "github.com/progresshans/godj/examples/article/modeldef"
	"github.com/progresshans/godj/internal/testenv"
	"github.com/progresshans/godj/migrations"
	migrationdefinition "github.com/progresshans/godj/migrations/definition"
)

const (
	articleSQLiteDatabaseEnv = "GODJ_ARTICLE_SQLITE_DATABASE"
	articlePostgresURLEnv    = "GODJ_ARTICLE_POSTGRES_URL"
	articlePostgresSchemaEnv = "GODJ_ARTICLE_POSTGRES_SCHEMA"
	articleAdminUsernameEnv  = "GODJ_ARTICLE_ADMIN_USERNAME"
	articleAdminPasswordEnv  = "GODJ_ARTICLE_ADMIN_PASSWORD"
	articleReadinessPrefix   = "article site listening on http://"
	articleListPath          = "/articles/"
	maximumCommandOutput     = 64 << 10
	commandTimeout           = 3 * time.Minute
)

type migrateResult struct {
	SourceCount         int    `json:"source_count"`
	DefinitionCount     int    `json:"definition_count"`
	DefinitionSetDigest string `json:"definition_set_digest"`
}

type articleCatalogExpectation struct {
	Command            migrateResult
	History            []dbstate.HistoryRow
	Bindings           map[dbstate.HistoryRow]string
	HistoryFingerprint [sha256.Size]byte
	DefinitionDigest   [sha256.Size]byte
}

type commandResult struct {
	Stdout          string
	Stderr          string
	ExitCode        int
	StdoutTruncated bool
	StderrTruncated bool
}

func TestGlobalMigrateArticleSQLiteProduct(t *testing.T) {
	repository := repositoryRoot(t)
	descriptor := filepath.Join(repository, "examples", "article", "godj.toml")
	globalBinary := buildGlobalGodj(t, repository)
	expected := expectedArticleCatalog(t, repository)

	t.Run("MIG-087_fresh_latest_and_MIG-089_fresh_process_noop", func(t *testing.T) {
		databasePath := filepath.Join(t.TempDir(), "fresh-latest.sqlite3")
		workspaceBase := newWorkspaceBase(t)
		environment := articleEnvironment(t, databasePath, workspaceBase)

		first := runMigrate(t, globalBinary, repository, descriptor, environment)
		assertMigrateSuccess(t, first, expected, databasePath)
		assertWorkspaceEmpty(t, workspaceBase)
		assertLatestDatabase(t, databasePath, expected, "")

		before := digestFile(t, databasePath)
		second := runMigrate(t, globalBinary, repository, descriptor, environment)
		assertMigrateSuccess(t, second, expected, databasePath)
		assertWorkspaceEmpty(t, workspaceBase)
		after := digestFile(t, databasePath)
		if before != after {
			t.Fatalf("second fresh-process migrate changed fully-applied SQLite bytes: before=%x after=%x", before, after)
		}
		assertLatestDatabase(t, databasePath, expected, "")
	})

	t.Run("MIG-088_applied_prefix_tail", func(t *testing.T) {
		databasePath := filepath.Join(t.TempDir(), "prefix-tail.sqlite3")
		prepareArticlePrefix(t, repository, databasePath)
		const sentinel = "durable prefix sentinel"
		insertArticle(t, databasePath, sentinel)
		assertPrefixDatabase(t, databasePath, sentinel)

		workspaceBase := newWorkspaceBase(t)
		result := runMigrate(t, globalBinary, repository, descriptor, articleEnvironment(t, databasePath, workspaceBase))
		assertMigrateSuccess(t, result, expected, databasePath)
		assertWorkspaceEmpty(t, workspaceBase)
		assertLatestDatabase(t, databasePath, expected, sentinel)
	})

	t.Run("MIG-096_partial_externally_held_lock_two_child_contention_and_fresh_reconciliation", func(t *testing.T) {
		// This is deliberately a partial black-box observation, not the full
		// MIG-096 two-child winner/fence proof. The external transaction makes
		// it deterministic that each real child reaches SQLite's fenced write
		// boundary and that both leave an unmodified database which a fresh
		// child can reconcile. It cannot prove that the two child transactions
		// overlap one another or select exactly one child winner, because the
		// product exposes no runner-entry handshake and this package must not
		// add a test hook to that product boundary. The published MIG-096
		// winner/fence proof is owned by the separate GoDj conformance runner's
		// actual-process fixture; this case remains a narrower product canary.
		databasePath := filepath.Join(t.TempDir(), "concurrent.sqlite3")
		databaseDSN := "file:" + filepath.ToSlash(databasePath) + "?mode=rwc&_busy_timeout=5000"
		workspaceBase := newWorkspaceBase(t)
		environment := articleEnvironment(t, databaseDSN, workspaceBase)
		releaseLock := holdSQLiteWriteLock(t, databaseDSN)
		lockReleased := false
		defer func() {
			if !lockReleased {
				releaseLock()
			}
		}()
		start := make(chan struct{})
		results := make(chan commandResult, 2)
		errorsFound := make(chan error, 2)
		for index := 0; index < 2; index++ {
			go func() {
				<-start
				result, err := executeBounded(globalBinary, repository, environment, "migrate", "--project", descriptor)
				results <- result
				errorsFound <- err
			}()
		}
		close(start)
		observed := make([]commandResult, 2)
		for index := range observed {
			observed[index] = <-results
			if err := <-errorsFound; err != nil {
				t.Fatalf("concurrent migrate %d: %v", index, err)
			}
		}

		for index, result := range observed {
			assertOutputSanitized(t, result, databasePath, databaseDSN)
			assertMigrateFailure(t, result, 3, "migration_transaction_error/history_revision_contended\n")
			t.Logf("partial MIG-096 observation: child %d reached the externally held revision-fenced SQLite write-lock boundary", index+1)
		}
		assertWorkspaceEmpty(t, workspaceBase)
		releaseLock()
		lockReleased = true
		assertNoMigrationMutation(t, databasePath)

		reconciled := runMigrate(t, globalBinary, repository, descriptor, environment)
		assertMigrateSuccess(t, reconciled, expected, databasePath, databaseDSN)
		assertWorkspaceEmpty(t, workspaceBase)
		assertLatestDatabase(t, databasePath, expected, "")
	})

	t.Run("MIG-097_backend_configuration_secret_boundary", func(t *testing.T) {
		t.Run("missing", func(t *testing.T) {
			workspaceBase := newWorkspaceBase(t)
			environment := articleEnvironmentWithoutDatabase(t, workspaceBase)
			result := runMigrate(t, globalBinary, repository, descriptor, environment)
			assertMigrateFailure(t, result, 3, "migration_backend_error/backend_open_failed\n")
			assertWorkspaceEmpty(t, workspaceBase)
		})

		t.Run("mutually-exclusive-secret-values", func(t *testing.T) {
			workspaceBase := newWorkspaceBase(t)
			secretRoot := t.TempDir()
			sqliteSecret := filepath.Join(secretRoot, "sqlite-secret-canary-4f8056.sqlite3")
			postgresSecret := "postgres://secret-user:secret-password-91a3@127.0.0.1:1/secret-database"
			schemaSecret := "secret_schema_b904"
			values := testenv.Map(articleEnvironmentWithoutDatabase(t, workspaceBase))
			values[articleSQLiteDatabaseEnv] = sqliteSecret
			values[articlePostgresURLEnv] = postgresSecret
			values[articlePostgresSchemaEnv] = schemaSecret
			result := runMigrate(t, globalBinary, repository, descriptor, testenv.Sorted(values))
			assertMigrateFailure(t, result, 3, "migration_backend_error/backend_open_failed\n")
			assertOutputSanitized(t, result, sqliteSecret, postgresSecret, schemaSecret, "secret-user", "secret-password-91a3")
			if _, err := os.Lstat(sqliteSecret); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("invalid mixed configuration opened SQLite secret path: %v", err)
			}
			assertWorkspaceEmpty(t, workspaceBase)
		})
	})

	t.Run("explicit_migrate_then_runserver_restart_and_no_implicit_pre_migrate", func(t *testing.T) {
		databasePath := filepath.Join(t.TempDir(), "explicit-lifecycle.sqlite3")
		workspaceBase := newWorkspaceBase(t)
		environment := articleEnvironment(t, databasePath, workspaceBase)

		address := reserveLoopbackAddress(t, "")
		assertGlobalArticleServerRejectsUnmigratedState(
			t,
			globalBinary,
			repository,
			descriptor,
			address,
			environment,
			databasePath,
		)
		assertWorkspaceEmpty(t, workspaceBase)
		assertNoMigrationMutation(t, databasePath)

		migration := runMigrate(t, globalBinary, repository, descriptor, environment)
		assertMigrateSuccess(t, migration, expected, databasePath)
		const sentinel = "explicit migrate restart sentinel"
		insertArticle(t, databasePath, sentinel)
		assertLatestDatabase(t, databasePath, expected, sentinel)

		for attempt := 1; attempt <= 2; attempt++ {
			status, body := runGlobalArticleServerOnce(t, globalBinary, repository, descriptor, address, environment)
			if status != http.StatusOK || !strings.Contains(body, sentinel) {
				t.Fatalf("post-migrate runserver attempt %d response = %d/%q", attempt, status, body)
			}
			assertWorkspaceEmpty(t, workspaceBase)
			assertLatestDatabase(t, databasePath, expected, sentinel)
			address = reserveLoopbackAddress(t, address)
		}
	})
}

func assertGlobalArticleServerRejectsUnmigratedState(
	t *testing.T,
	globalBinary, repository, descriptor, address string,
	environment []string,
	databasePath string,
) {
	t.Helper()
	result, err := executeBounded(
		globalBinary,
		repository,
		environment,
		"runserver", "--project", descriptor, "--addr", address,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertOutputSanitized(t, result, databasePath)
	// The common server publishes a closed stage diagnostic. Typed migration
	// causes remain available to the in-process site application tests; the
	// process boundary retains refusal, no implicit migration and restart checks.
	const wantStderr = "article site failed: project server: start_failed\n" +
		"project_runserver_runtime_error/project_runtime_readiness_failed\n"
	if result.ExitCode != 3 || result.Stdout != "" || result.Stderr != wantStderr ||
		result.StdoutTruncated || result.StderrTruncated {
		t.Fatalf(
			"unmigrated runserver result = exit:%d stdout:%q stderr:%q truncated:%v/%v, want 3/empty/%q",
			result.ExitCode,
			result.Stdout,
			result.Stderr,
			result.StdoutTruncated,
			result.StderrTruncated,
			wantStderr,
		)
	}
}

func expectedArticleCatalog(t *testing.T, repository string) articleCatalogExpectation {
	t.Helper()
	document, err := os.ReadFile(filepath.Join(repository, "examples", "article", "migrations", "0001_initial.godj.json"))
	if err != nil {
		t.Fatal(err)
	}
	sources := append(articlemodeldef.MigrationSources(),
		migrationdefinition.Source{SourceID: "migrations/0001_initial.godj.json", Document: document})
	blankDocument, err := os.ReadFile(filepath.Join(repository, "examples", "article", "migrations", "godj_conformance_0002_alter_article_summary.godj.json"))
	if err != nil {
		t.Fatal(err)
	}
	sources = append(sources, migrationdefinition.Source{SourceID: "migrations/godj_conformance_0002_alter_article_summary.godj.json", Document: blankDocument})
	slugDocument, err := os.ReadFile(filepath.Join(repository, "examples", "article", "migrations", "godj_conformance_0003_article_slug.godj.json"))
	if err != nil {
		t.Fatal(err)
	}
	sources = append(sources, migrationdefinition.Source{SourceID: "migrations/godj_conformance_0003_article_slug.godj.json", Document: slugDocument})
	loaded, report, err := migrationdefinition.Load(sources...)
	if err != nil {
		t.Fatalf("load expected Article catalog: %v", err)
	}
	if report.DocumentsReceived != 12 || report.HeadersValidated != 12 || report.OperationsDecoded != 23 ||
		report.PlannerConstruction != 1 || report.DefinitionsPublished != 12 || report.DefinitionSetsPublished != 1 {
		t.Fatalf("expected Article catalog report = %+v", report)
	}
	definitions := loaded.Definitions()
	history := make([]dbstate.HistoryRow, len(definitions))
	for index := range definitions {
		key := definitions[index].Key()
		history[index] = dbstate.HistoryRow{App: key.App, Name: key.Name}
	}
	sort.Slice(history, func(left, right int) bool {
		if history[left].App != history[right].App {
			return history[left].App < history[right].App
		}
		return history[left].Name < history[right].Name
	})
	wantHistory := []dbstate.HistoryRow{
		{App: "godj_account_audit", Name: "0001_initial"},
		{App: "godj_account_domain", Name: "0001_initial"},
		{App: "godj_account_domain", Name: "0002_auto_fe206c392ab4"},
		{App: "godj_conformance", Name: "0001_initial"},
		{App: "godj_conformance", Name: "0002_alter_article_summary"},
		{App: "godj_conformance", Name: "0003_article_slug"},
		{App: "godj_identity", Name: "0001_initial"},
		{App: "godj_identity", Name: "0002_permission_revision"},
		{App: "godj_identity", Name: "0003_alter_user_email"},
		{App: "godj_identity", Name: "0004_auto_1da4dbd173ec"},
		{App: "godj_identity", Name: "0005_auto_98f4e66c8da6"},
		{App: "godj_sessions", Name: "0001_initial"},
	}
	if !reflect.DeepEqual(history, wantHistory) {
		t.Fatalf("current Article graph = %+v, want %+v", history, wantHistory)
	}
	digest := decodeSHA256Digest(t, loaded.Digest())
	bindings := make(map[dbstate.HistoryRow]string)
	for _, source := range loaded.Sources() {
		key := dbstate.HistoryRow{App: source.Migration.App, Name: source.Migration.Name}
		switch key {
		case dbstate.HistoryRow{App: "godj_identity", Name: "0002_permission_revision"},
			dbstate.HistoryRow{App: "godj_identity", Name: "0005_auto_98f4e66c8da6"},
			dbstate.HistoryRow{App: "godj_account_domain", Name: "0002_auto_fe206c392ab4"}:
			decodeSHA256Digest(t, source.HistoryDigest)
			bindings[key] = source.HistoryDigest
		}
	}
	if len(bindings) != 3 {
		t.Fatal("missing Article account-domain, permission or preference migration binding")
	}
	return articleCatalogExpectation{
		Command: migrateResult{
			SourceCount:         len(loaded.Sources()),
			DefinitionCount:     len(definitions),
			DefinitionSetDigest: loaded.Digest(),
		},
		History:            history,
		Bindings:           bindings,
		HistoryFingerprint: dbstate.FingerprintBoundHistory(history, bindings),
		DefinitionDigest:   digest,
	}
}

func prepareArticlePrefix(t *testing.T, repository, databasePath string) {
	t.Helper()
	document, err := os.ReadFile(filepath.Join(repository, "examples", "article", "migrations", "0001_initial.godj.json"))
	if err != nil {
		t.Fatal(err)
	}
	loaded, report, err := migrationdefinition.Load(migrationdefinition.Source{
		SourceID: "migrations/0001_initial.godj.json",
		Document: document,
	})
	if err != nil || report.DefinitionsPublished != 1 || report.DefinitionSetsPublished != 1 {
		t.Fatalf("load Article prefix = report:%+v error:%v", report, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	backend, err := sqlite.Open(ctx, databasePath)
	if err != nil {
		t.Fatalf("open prefix database: %v", err)
	}
	closed := false
	defer func() {
		if !closed {
			_ = backend.Close()
		}
	}()
	if _, err := (migrations.Executor{Backend: backend}).Migrate(ctx, loaded, migrations.LatestLifecycleRequest()); err != nil {
		t.Fatalf("apply Article durable prefix: %v", err)
	}
	if err := backend.Close(); err != nil {
		t.Fatalf("close Article prefix database: %v", err)
	}
	closed = true
}

func holdSQLiteWriteLock(t *testing.T, databaseDSN string) func() {
	t.Helper()
	database, err := sql.Open("sqlite", databaseDSN)
	if err != nil {
		t.Fatalf("open SQLite contention owner: %v", err)
	}
	database.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	connection, err := database.Conn(ctx)
	if err != nil {
		_ = database.Close()
		t.Fatalf("acquire SQLite contention owner connection: %v", err)
	}
	if _, err := connection.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		_ = connection.Close()
		_ = database.Close()
		t.Fatalf("acquire parent-held SQLite write lock: %v", err)
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			releaseCtx, releaseCancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer releaseCancel()
			rollbackErr := error(nil)
			if _, err := connection.ExecContext(releaseCtx, "ROLLBACK"); err != nil {
				rollbackErr = fmt.Errorf("rollback parent-held SQLite write lock: %w", err)
			}
			closeErr := errors.Join(connection.Close(), database.Close())
			if err := errors.Join(rollbackErr, closeErr); err != nil {
				t.Errorf("release parent-held SQLite write lock: %v", err)
			}
		})
	}
}

func buildGlobalGodj(t *testing.T, repository string) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "godj")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, "go", "build", "-buildvcs=false", "-mod=readonly", "-o", binary, "./cmd/godj")
	command.Dir = repository
	command.Env = testenv.OfflineGo(os.Environ(), "")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("build global godj: %v\n%s", err, output)
	}
	return binary
}

func runMigrate(t *testing.T, globalBinary, repository, descriptor string, environment []string) commandResult {
	t.Helper()
	result, err := executeBounded(globalBinary, repository, environment, "migrate", "--project", descriptor)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func executeBounded(binary, directory string, environment []string, arguments ...string) (commandResult, error) {
	stdout := testprocess.NewBuffer(maximumCommandOutput)
	stderr := testprocess.NewBuffer(maximumCommandOutput)
	command := exec.Command(binary, arguments...)
	command.Dir = directory
	command.Env = append([]string(nil), environment...)
	command.Stdout = stdout
	command.Stderr = stderr
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.WaitDelay = 2 * time.Second
	if err := command.Start(); err != nil {
		return commandResult{}, fmt.Errorf("start %s: %w", filepath.Base(binary), err)
	}
	waited := make(chan error, 1)
	go func() { waited <- command.Wait() }()
	timer := time.NewTimer(commandTimeout)
	defer timer.Stop()
	var waitErr error
	select {
	case waitErr = <-waited:
	case <-timer.C:
		groups, discoveryErr := testprocess.OwnedGroups(command.Process.Pid)
		killErr := testprocess.KillGroups(groups, command.Process.Pid)
		waitErr = testprocess.Wait(waited, 5*time.Second)
		absenceErr := testprocess.WaitAbsent(groups, 2*time.Second)
		return commandResult{}, errors.Join(errors.New("command timed out"), discoveryErr, killErr, waitErr, absenceErr)
	}
	result := commandResult{
		Stdout: stdout.String(), Stderr: stderr.String(),
		StdoutTruncated: stdout.Truncated(), StderrTruncated: stderr.Truncated(),
	}
	if waitErr == nil {
		result.ExitCode = 0
	} else {
		var exitError *exec.ExitError
		if !errors.As(waitErr, &exitError) {
			return commandResult{}, fmt.Errorf("wait for %s: %w", filepath.Base(binary), waitErr)
		}
		result.ExitCode = exitError.ExitCode()
	}
	if absenceErr := testprocess.WaitAbsent([]int{command.Process.Pid}, 2*time.Second); absenceErr != nil {
		return commandResult{}, absenceErr
	}
	return result, nil
}

func assertMigrateSuccess(t *testing.T, result commandResult, expected articleCatalogExpectation, sensitive ...string) {
	t.Helper()
	assertOutputSanitized(t, result, sensitive...)
	if result.ExitCode != 0 || result.Stderr != "" || result.StdoutTruncated || result.StderrTruncated {
		t.Fatalf("migrate result = exit:%d stdout:%q stderr:%q truncated:%v/%v", result.ExitCode, result.Stdout, result.Stderr, result.StdoutTruncated, result.StderrTruncated)
	}
	want, err := json.Marshal(expected.Command)
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	if result.Stdout != string(want) {
		t.Fatalf("migrate stdout = %q, want %q", result.Stdout, want)
	}
	decoder := json.NewDecoder(strings.NewReader(strings.TrimSuffix(result.Stdout, "\n")))
	decoder.DisallowUnknownFields()
	var parsed migrateResult
	if err := decoder.Decode(&parsed); err != nil {
		t.Fatalf("decode migrate result: %v", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		t.Fatalf("migrate result has trailing JSON: %v", err)
	}
	if !reflect.DeepEqual(parsed, expected.Command) {
		t.Fatalf("migrate result = %+v, want %+v", parsed, expected.Command)
	}
	if digest := decodeSHA256Digest(t, parsed.DefinitionSetDigest); digest != expected.DefinitionDigest {
		t.Fatalf("migrate definition digest bytes = %x, want loaded Article/identity/system source bytes %x", digest, expected.DefinitionDigest)
	}
}

func assertMigrateFailure(t *testing.T, result commandResult, exit int, stderr string) {
	t.Helper()
	if result.ExitCode != exit || result.Stdout != "" || result.Stderr != stderr || result.StdoutTruncated || result.StderrTruncated {
		t.Fatalf("migrate failure = exit:%d stdout:%q stderr:%q truncated:%v/%v, want %d/empty/%q", result.ExitCode, result.Stdout, result.Stderr, result.StdoutTruncated, result.StderrTruncated, exit, stderr)
	}
}

func assertOutputSanitized(t *testing.T, result commandResult, sensitive ...string) {
	t.Helper()
	combined := result.Stdout + result.Stderr
	for _, value := range sensitive {
		if value != "" && strings.Contains(combined, value) {
			t.Fatal("command output exposed a sensitive value")
		}
	}
}

func newWorkspaceBase(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "private-workspaces")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	return root
}

func articleEnvironment(t *testing.T, databasePath, workspaceBase string) []string {
	t.Helper()
	values := testenv.Map(articleEnvironmentWithoutDatabase(t, workspaceBase))
	values[articleSQLiteDatabaseEnv] = databasePath
	return testenv.Sorted(values)
}

func articleEnvironmentWithoutDatabase(t *testing.T, workspaceBase string) []string {
	t.Helper()
	values := testenv.Map(os.Environ())
	delete(values, articleSQLiteDatabaseEnv)
	delete(values, articlePostgresURLEnv)
	delete(values, articlePostgresSchemaEnv)
	delete(values, articleAdminUsernameEnv)
	delete(values, articleAdminPasswordEnv)
	values["TMPDIR"] = workspaceBase
	if strings.TrimSpace(values["HOME"]) == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			t.Fatal(err)
		}
		values["HOME"] = home
	}
	return testenv.OfflineGo(testenv.Sorted(values), "")
}

func assertWorkspaceEmpty(t *testing.T, root string) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		return
	}
	names := make([]string, len(entries))
	for index, entry := range entries {
		names[index] = entry.Name()
	}
	t.Fatalf("global command left private workspace residue: %v", names)
}

func digestFile(t *testing.T, path string) [sha256.Size]byte {
	t.Helper()
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(payload)
}

type revisionRow struct {
	FormatVersion      int
	EpochBytes         int
	Revision           int64
	FingerprintBytes   int
	HistoryFingerprint [sha256.Size]byte
	AdditionalRowCount int
}

type columnSnapshot struct {
	Name    string
	Type    string
	NotNull int
	Primary int
}

type databaseSnapshot struct {
	Tables   []string
	History  []dbstate.HistoryRow
	Bindings map[dbstate.HistoryRow]string
	Revision revisionRow
	Columns  map[string][]columnSnapshot
}

func inspectDatabase(t *testing.T, databasePath string) databaseSnapshot {
	t.Helper()
	database, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatal(err)
	}
	database.SetMaxOpenConns(1)
	defer func() {
		if err := database.Close(); err != nil {
			t.Errorf("close inspected SQLite database: %v", err)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := database.PingContext(ctx); err != nil {
		t.Fatalf("ping inspected SQLite database: %v", err)
	}

	snapshot := databaseSnapshot{Columns: make(map[string][]columnSnapshot)}
	rows, err := database.QueryContext(ctx, `SELECT "name" FROM "sqlite_schema" WHERE "type" = 'table' AND "name" NOT LIKE 'sqlite_%' ORDER BY "name"`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			t.Fatal(err)
		}
		snapshot.Tables = append(snapshot.Tables, name)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		t.Fatal(err)
	}
	for _, table := range snapshot.Tables {
		columnRows, err := database.QueryContext(ctx, `PRAGMA table_info("`+table+`")`)
		if err != nil {
			t.Fatal(err)
		}
		for columnRows.Next() {
			var cid int
			var column columnSnapshot
			var defaultValue sql.NullString
			if err := columnRows.Scan(&cid, &column.Name, &column.Type, &column.NotNull, &defaultValue, &column.Primary); err != nil {
				_ = columnRows.Close()
				t.Fatal(err)
			}
			snapshot.Columns[table] = append(snapshot.Columns[table], column)
		}
		if err := errors.Join(columnRows.Err(), columnRows.Close()); err != nil {
			t.Fatal(err)
		}
	}
	if containsString(snapshot.Tables, "godj_migrations") {
		digestColumn := "NULL"
		for _, column := range snapshot.Columns["godj_migrations"] {
			if column.Name == "definition_digest" {
				digestColumn = `"definition_digest"`
				snapshot.Bindings = make(map[dbstate.HistoryRow]string)
			}
		}
		historyRows, err := database.QueryContext(ctx, `SELECT "app", "name", `+digestColumn+` FROM "godj_migrations" ORDER BY "app", "name"`)
		if err != nil {
			t.Fatal(err)
		}
		for historyRows.Next() {
			var row dbstate.HistoryRow
			var digest []byte
			if err := historyRows.Scan(&row.App, &row.Name, &digest); err != nil {
				_ = historyRows.Close()
				t.Fatal(err)
			}
			snapshot.History = append(snapshot.History, row)
			if digest != nil {
				snapshot.Bindings[row] = "sha256:" + hex.EncodeToString(digest)
			}
		}
		if err := errors.Join(historyRows.Err(), historyRows.Close()); err != nil {
			t.Fatal(err)
		}
	}
	if containsString(snapshot.Tables, "godj_migration_revision") {
		var fingerprint []byte
		if err := database.QueryRowContext(ctx, `SELECT "format_version", length("epoch"), "revision", length("history_fingerprint") FROM "godj_migration_revision" WHERE "singleton" = 1`).Scan(
			&snapshot.Revision.FormatVersion,
			&snapshot.Revision.EpochBytes,
			&snapshot.Revision.Revision,
			&snapshot.Revision.FingerprintBytes,
		); err != nil {
			t.Fatal(err)
		}
		if err := database.QueryRowContext(ctx, `SELECT "history_fingerprint" FROM "godj_migration_revision" WHERE "singleton" = 1`).Scan(&fingerprint); err != nil {
			t.Fatal(err)
		}
		if len(fingerprint) != sha256.Size {
			t.Fatalf("migration history fingerprint bytes = %d, want %d", len(fingerprint), sha256.Size)
		}
		copy(snapshot.Revision.HistoryFingerprint[:], fingerprint)
		if err := database.QueryRowContext(ctx, `SELECT COUNT(*) - 1 FROM "godj_migration_revision"`).Scan(&snapshot.Revision.AdditionalRowCount); err != nil {
			t.Fatal(err)
		}
	}
	return snapshot
}

func assertPrefixDatabase(t *testing.T, databasePath, sentinel string) {
	t.Helper()
	snapshot := inspectDatabase(t, databasePath)
	wantTables := []string{"godj_conformance_article", "godj_migration_revision", "godj_migrations"}
	if !reflect.DeepEqual(snapshot.Tables, wantTables) {
		t.Fatalf("prefix tables = %v, want %v", snapshot.Tables, wantTables)
	}
	if !reflect.DeepEqual(snapshot.History, []dbstate.HistoryRow{{App: "godj_conformance", Name: "0001_initial"}}) {
		t.Fatalf("prefix history = %+v", snapshot.History)
	}
	assertRevision(t, snapshot.Revision, 1, snapshot.History, nil, dbstate.FingerprintHistory(snapshot.History))
	assertExpectedColumns(t, snapshot, wantTables, false)
	assertArticleSentinel(t, databasePath, sentinel)
}

func assertLatestDatabase(t *testing.T, databasePath string, expected articleCatalogExpectation, sentinel string) {
	t.Helper()
	snapshot := inspectDatabase(t, databasePath)
	wantTables := []string{
		"godj_account_audit_event",
		"godj_account_domain_mapping",
		"godj_account_domain_transition",
		"godj_conformance_article",
		"godj_identity_group",
		"godj_identity_group_permissions",
		"godj_identity_permission",
		"godj_identity_user",
		"godj_identity_user_groups",
		"godj_identity_user_permissions",
		"godj_migration_revision",
		"godj_migrations",
		"godj_sessions_session",
	}
	if !reflect.DeepEqual(snapshot.Tables, wantTables) {
		t.Fatalf("latest tables = %v, want %v", snapshot.Tables, wantTables)
	}
	wantHistory := expected.History
	if !reflect.DeepEqual(snapshot.History, wantHistory) {
		t.Fatalf("latest history = %+v, want %+v", snapshot.History, wantHistory)
	}
	if !reflect.DeepEqual(snapshot.Bindings, expected.Bindings) {
		t.Fatalf("SQLite stored migration digests = %v, want %v", snapshot.Bindings, expected.Bindings)
	}
	assertRevision(t, snapshot.Revision, int64(len(wantHistory)), wantHistory, expected.Bindings, expected.HistoryFingerprint)
	assertExpectedColumns(t, snapshot, wantTables, true)
	assertArticleSentinel(t, databasePath, sentinel)
}

func assertNoMigrationMutation(t *testing.T, databasePath string) {
	t.Helper()
	snapshot := inspectDatabase(t, databasePath)
	if len(snapshot.Tables) != 0 || len(snapshot.History) != 0 || len(snapshot.Columns) != 0 || snapshot.Revision != (revisionRow{}) {
		t.Fatalf("runserver-before-migrate mutated schema/history: %+v", snapshot)
	}
}

func assertRevision(
	t *testing.T,
	got revisionRow,
	wantRevision int64,
	wantHistory []dbstate.HistoryRow,
	bindings map[dbstate.HistoryRow]string,
	wantFingerprint [sha256.Size]byte,
) {
	t.Helper()
	calculated := dbstate.FingerprintBoundHistory(wantHistory, bindings)
	if calculated != wantFingerprint {
		t.Fatalf("expected migration history fingerprint = %x, loaded-catalog fingerprint = %x", calculated, wantFingerprint)
	}
	want := revisionRow{
		FormatVersion:      1,
		EpochBytes:         16,
		Revision:           wantRevision,
		FingerprintBytes:   sha256.Size,
		HistoryFingerprint: wantFingerprint,
	}
	if len(bindings) != 0 {
		want.FormatVersion = 2
	}
	if got != want {
		t.Fatalf("migration revision = %+v, want %+v", got, want)
	}
}

func decodeSHA256Digest(t *testing.T, digest string) [sha256.Size]byte {
	t.Helper()
	const prefix = "sha256:"
	if !strings.HasPrefix(digest, prefix) {
		t.Fatalf("definition digest = %q, want sha256 domain", digest)
	}
	payload, err := hex.DecodeString(strings.TrimPrefix(digest, prefix))
	if err != nil || len(payload) != sha256.Size {
		t.Fatalf("decode definition digest %q: bytes=%d error=%v", digest, len(payload), err)
	}
	var result [sha256.Size]byte
	copy(result[:], payload)
	return result
}

func assertExpectedColumns(t *testing.T, snapshot databaseSnapshot, tables []string, latest bool) {
	t.Helper()
	expected := expectedColumns()
	if latest {
		expected["godj_conformance_article"] = append(expected["godj_conformance_article"], columnSnapshot{Name: "slug", Type: "VARCHAR(50)"})
		expected["godj_migrations"] = append(expected["godj_migrations"], columnSnapshot{Name: "definition_digest", Type: "BLOB"})
	}
	for _, table := range tables {
		want, exists := expected[table]
		if !exists {
			t.Fatalf("test has no column contract for table %q", table)
		}
		if !reflect.DeepEqual(snapshot.Columns[table], want) {
			t.Fatalf("columns for %s = %+v, want %+v", table, snapshot.Columns[table], want)
		}
	}
}

func expectedColumns() map[string][]columnSnapshot {
	return map[string][]columnSnapshot{
		"godj_account_audit_event": {
			{Name: "id", Type: "INTEGER", NotNull: 1, Primary: 1},
			{Name: "domain", Type: "VARCHAR(64)", NotNull: 1},
			{Name: "actor_id", Type: "VARCHAR(128)", NotNull: 1},
			{Name: "model", Type: "VARCHAR(128)", NotNull: 1},
			{Name: "object_id", Type: "BIGINT", NotNull: 1},
			{Name: "action", Type: "VARCHAR(16)", NotNull: 1},
			{Name: "changed_fields", Type: "VARCHAR(32768)", NotNull: 1},
			{Name: "recorded_at", Type: "DATETIME", NotNull: 1},
		},

		"godj_account_domain_mapping": {
			{Name: "id", Type: "INTEGER", NotNull: 1, Primary: 1},
			{Name: "transition_id", Type: "INTEGER", NotNull: 1},
			{Name: "payload", Type: "TEXT", NotNull: 1},
		},

		"godj_account_domain_transition": {
			{Name: "id", Type: "INTEGER", NotNull: 1, Primary: 1},
			{Name: "operation_id", Type: "VARCHAR(64)", NotNull: 1},
			{Name: "sequence", Type: "BIGINT", NotNull: 1},
			{Name: "previous_id", Type: "INTEGER"},
			{Name: "role_fingerprint", Type: "VARCHAR(64)", NotNull: 1},
			{Name: "generation", Type: "VARCHAR(64)", NotNull: 1},
			{Name: "evidence_sha256", Type: "VARCHAR(64)", NotNull: 1},
			{Name: "mapping_count", Type: "BIGINT", NotNull: 1},
			{Name: "mapping_sha256", Type: "VARCHAR(64)", NotNull: 1},
			{Name: "transitioned_at", Type: "DATETIME", NotNull: 1},
		},

		"godj_sessions_session": {
			{Name: "id", Type: "INTEGER", NotNull: 1, Primary: 1},
			{Name: "namespace", Type: "VARCHAR(128)", NotNull: 1},
			{Name: "digest", Type: "VARCHAR(64)", NotNull: 1},
			{Name: "payload", Type: "VARCHAR(32768)", NotNull: 1},
		},

		"godj_identity_group": {
			{Name: "id", Type: "INTEGER", NotNull: 1, Primary: 1},
			{Name: "name", Type: "VARCHAR(150)", NotNull: 1},
			{Name: "revision", Type: "BIGINT", NotNull: 1},
		},
		"godj_identity_group_permissions": {
			{Name: "id", Type: "INTEGER", NotNull: 1, Primary: 1},
			{Name: "source_id", Type: "INTEGER", NotNull: 1},
			{Name: "target_id", Type: "INTEGER", NotNull: 1},
		},
		"godj_identity_permission": {
			{Name: "id", Type: "INTEGER", NotNull: 1, Primary: 1},
			{Name: "code", Type: "VARCHAR(128)", NotNull: 1},
			{Name: "name", Type: "VARCHAR(255)", NotNull: 1},
			{Name: "revision", Type: "BIGINT", NotNull: 1},
		},
		"godj_identity_user": {
			{Name: "id", Type: "INTEGER", NotNull: 1, Primary: 1},
			{Name: "principal_id", Type: "VARCHAR(128)", NotNull: 1},
			{Name: "username", Type: "VARCHAR(256)", NotNull: 1},
			{Name: "encoded_password", Type: "VARCHAR(2048)", NotNull: 1},
			{Name: "first_name", Type: "VARCHAR(150)", NotNull: 1},
			{Name: "last_name", Type: "VARCHAR(150)", NotNull: 1},
			{Name: "email", Type: "VARCHAR(254)", NotNull: 1},
			{Name: "preferred_language", Type: "VARCHAR(500)", NotNull: 1},
			{Name: "preferred_timezone", Type: "VARCHAR(255)", NotNull: 1},
			{Name: "active", Type: "BOOLEAN", NotNull: 1},
			{Name: "staff", Type: "BOOLEAN", NotNull: 1},
			{Name: "superuser", Type: "BOOLEAN", NotNull: 1},
			{Name: "date_joined", Type: "DATETIME", NotNull: 1},
			{Name: "last_login", Type: "DATETIME"},
			{Name: "revision", Type: "BIGINT", NotNull: 1},
		},
		"godj_identity_user_groups": {
			{Name: "id", Type: "INTEGER", NotNull: 1, Primary: 1},
			{Name: "source_id", Type: "INTEGER", NotNull: 1},
			{Name: "target_id", Type: "INTEGER", NotNull: 1},
		},
		"godj_identity_user_permissions": {
			{Name: "id", Type: "INTEGER", NotNull: 1, Primary: 1},
			{Name: "source_id", Type: "INTEGER", NotNull: 1},
			{Name: "target_id", Type: "INTEGER", NotNull: 1},
		},
		"godj_conformance_article": {
			{Name: "id", Type: "INTEGER", NotNull: 1, Primary: 1},
			{Name: "title", Type: "VARCHAR(200)", NotNull: 1},
			{Name: "published", Type: "BOOLEAN", NotNull: 1},
			{Name: "summary", Type: "VARCHAR(200)"},
		},
		"godj_migration_revision": {
			{Name: "singleton", Type: "INTEGER", NotNull: 1, Primary: 1},
			{Name: "format_version", Type: "INTEGER", NotNull: 1},
			{Name: "epoch", Type: "BLOB", NotNull: 1},
			{Name: "revision", Type: "INTEGER", NotNull: 1},
			{Name: "history_fingerprint", Type: "BLOB", NotNull: 1},
		},
		"godj_migrations": {
			{Name: "app", Type: "VARCHAR(255)", NotNull: 1, Primary: 1},
			{Name: "name", Type: "VARCHAR(255)", NotNull: 1, Primary: 2},
		},
	}
}

func insertArticle(t *testing.T, databasePath, title string) {
	t.Helper()
	database, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			t.Errorf("close seeded SQLite database: %v", err)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := database.ExecContext(ctx, `INSERT INTO "godj_conformance_article" ("title", "published", "summary") VALUES (?, TRUE, NULL)`, title); err != nil {
		t.Fatalf("insert Article sentinel: %v", err)
	}
}

func assertArticleSentinel(t *testing.T, databasePath, title string) {
	t.Helper()
	database, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			t.Errorf("close Article sentinel inspection: %v", err)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var count int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM "godj_conformance_article"`).Scan(&count); err != nil {
		t.Fatalf("count Article sentinels: %v", err)
	}
	want := 0
	if title != "" {
		want = 1
		var stored string
		if err := database.QueryRowContext(ctx, `SELECT "title" FROM "godj_conformance_article"`).Scan(&stored); err != nil {
			t.Fatalf("read Article sentinel: %v", err)
		}
		if stored != title {
			t.Fatalf("Article sentinel = %q, want %q", stored, title)
		}
	}
	if count != want {
		t.Fatalf("Article row count = %d, want %d", count, want)
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func runGlobalArticleServerOnce(
	t *testing.T,
	globalBinary, repository, descriptor, expectedAddress string,
	environment []string,
) (int, string) {
	t.Helper()
	stdout := testprocess.NewReadinessBuffer(maximumCommandOutput, articleReadinessPrefix)
	stderr := testprocess.NewBuffer(maximumCommandOutput)
	command := exec.Command(globalBinary, "runserver", "--project", descriptor, "--addr", expectedAddress)
	command.Dir = repository
	command.Env = append([]string(nil), environment...)
	command.Stdout = stdout
	command.Stderr = stderr
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.WaitDelay = 2 * time.Second
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	waited := make(chan error, 1)
	go func() { waited <- command.Wait() }()
	finished := false
	var knownGroups []int
	defer func() {
		if !finished {
			_ = interruptAndWait(command, waited, 20*time.Second, knownGroups...)
		}
	}()

	var address string
	timer := time.NewTimer(commandTimeout)
	defer timer.Stop()
	select {
	case address = <-stdout.Ready():
		if address != expectedAddress {
			t.Fatalf("Article readiness address = %q, want %q", address, expectedAddress)
		}
		groups, err := testprocess.OwnedGroups(command.Process.Pid)
		if err != nil || len(groups) < 2 {
			t.Fatalf("capture global/runtime process groups = %v, error=%v", groups, err)
		}
		knownGroups = groups
	case waitErr := <-waited:
		finished = true
		t.Fatalf("global runserver exited before readiness: %v; stdout=%q stderr=%q", waitErr, stdout.String(), stderr.String())
	case <-timer.C:
		cleanup := interruptAndWait(command, waited, 20*time.Second, knownGroups...)
		finished = true
		t.Fatalf("global runserver readiness timed out: %+v", cleanup)
	}

	status, body, requestErr := requestArticlePage(address)
	cleanup := interruptAndWait(command, waited, 20*time.Second, knownGroups...)
	finished = true
	if requestErr != nil {
		t.Fatalf("request Article page: %v; cleanup=%+v", requestErr, cleanup)
	}
	if cleanup.failed() || len(cleanup.ProcessGroups) < 2 {
		t.Fatalf("clean runserver interrupt = %+v", cleanup)
	}
	if stderr.Truncated() || stderr.String() != "" {
		t.Fatalf("runserver stderr = %q truncated=%v", stderr.String(), stderr.Truncated())
	}
	wantReadiness := articleReadinessPrefix + expectedAddress + "\n"
	if stdout.Truncated() || stdout.String() != wantReadiness {
		t.Fatalf("runserver stdout = %q truncated=%v, want %q", stdout.String(), stdout.Truncated(), wantReadiness)
	}
	return status, body
}

func reserveLoopbackAddress(t *testing.T, previous string) string {
	t.Helper()
	candidate := previous
	if candidate == "" {
		candidate = "127.0.0.1:0"
	}
	listener, err := net.Listen("tcp4", candidate)
	if err != nil {
		t.Fatalf("reserve loopback address %q: %v", candidate, err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if previous != "" && address != previous {
		t.Fatalf("re-reserved address = %q, want %q", address, previous)
	}
	return address
}

func requestArticlePage(address string) (int, string, error) {
	client := &http.Client{Timeout: 3 * time.Second}
	defer client.CloseIdleConnections()
	deadline := time.Now().Add(5 * time.Second)
	for {
		response, err := client.Get("http://" + address + articleListPath)
		if err != nil {
			if time.Now().Before(deadline) {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			return 0, "", err
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		closeErr := response.Body.Close()
		if err := errors.Join(readErr, closeErr); err != nil {
			return 0, "", err
		}
		return response.StatusCode, string(body), nil
	}
}

type cleanupResult struct {
	WaitError      error
	SignalError    error
	DiscoveryError error
	AbsenceError   error
	Forced         bool
	ProcessGroups  []int
}

func (result cleanupResult) failed() bool {
	return result.WaitError != nil || result.SignalError != nil || result.DiscoveryError != nil || result.AbsenceError != nil || result.Forced
}

func interruptAndWait(command *exec.Cmd, waited <-chan error, timeout time.Duration, knownGroups ...int) cleanupResult {
	result := cleanupResult{}
	groups, discoveryErr := testprocess.OwnedGroups(command.Process.Pid)
	result.ProcessGroups = testprocess.MergeGroups(knownGroups, groups)
	result.DiscoveryError = discoveryErr
	result.SignalError = testprocess.SignalGroup(command.Process.Pid, syscall.SIGINT)
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case result.WaitError = <-waited:
	case <-timer.C:
		result.Forced = true
		refreshed, refreshErr := testprocess.OwnedGroups(command.Process.Pid)
		result.ProcessGroups = testprocess.MergeGroups(result.ProcessGroups, refreshed)
		result.DiscoveryError = errors.Join(result.DiscoveryError, refreshErr)
		result.WaitError = errors.Join(testprocess.KillGroups(result.ProcessGroups, command.Process.Pid), testprocess.Wait(waited, 5*time.Second))
	}
	result.AbsenceError = testprocess.WaitAbsent(result.ProcessGroups, 2*time.Second)
	if result.AbsenceError != nil && !result.Forced {
		result.Forced = true
		result.AbsenceError = errors.Join(result.AbsenceError, testprocess.KillGroups(result.ProcessGroups, command.Process.Pid), testprocess.WaitAbsent(result.ProcessGroups, 2*time.Second))
	}
	return result
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	working, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Clean(filepath.Join(working, "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("resolve repository root %s: %v", root, err)
	}
	return root
}
