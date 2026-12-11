package attestation

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestComputeSourceBindingUsesExactSortedFrames(t *testing.T) {
	repositoryRoot := t.TempDir()
	runtimeContents := []byte("package systemstate\n")
	queryContents := []byte("package query\n")
	// Write reverse lexical order so the expected digest also locks sorting.
	writeTestFile(t, filepath.Join(repositoryRoot, "systemstate", "runtime.go"), runtimeContents, 0o644)
	writeTestFile(t, filepath.Join(repositoryRoot, "query", "plan.go"), queryContents, 0o644)

	binding, err := ComputeSourceBinding(repositoryRoot)
	if err != nil {
		t.Fatalf("compute source binding: %v", err)
	}
	queryDigest := sha256.Sum256(queryContents)
	runtimeDigest := sha256.Sum256(runtimeContents)
	frames := "query/plan.go\x00100644\x00" + strconv.Itoa(len(queryContents)) + "\x00" + hex.EncodeToString(queryDigest[:]) + "\n" +
		"systemstate/runtime.go\x00100644\x00" + strconv.Itoa(len(runtimeContents)) + "\x00" + hex.EncodeToString(runtimeDigest[:]) + "\n"
	inventoryDigest := sha256.Sum256([]byte(frames))
	payloadBytes := len(queryContents) + len(runtimeContents)
	if binding.FileCount() != 2 || binding.PayloadBytes() != int64(payloadBytes) || binding.SHA256() != hex.EncodeToString(inventoryDigest[:]) {
		t.Fatalf("source binding = %d/%d/%s, want 2/%d/%s", binding.FileCount(), binding.PayloadBytes(), binding.SHA256(), payloadBytes, hex.EncodeToString(inventoryDigest[:]))
	}
}

func TestComputeSourceBindingStalesOnOwnedAddRemoveMutationAndMode(t *testing.T) {
	repositoryRoot := seedSourceRepository(t)
	baseline, err := ComputeSourceBinding(repositoryRoot)
	if err != nil {
		t.Fatalf("compute baseline source binding: %v", err)
	}

	addedPath := filepath.Join(repositoryRoot, "systemstate", "added.go")
	writeTestFile(t, addedPath, []byte("package systemstate\n"), 0o644)
	assertDifferentSourceBinding(t, repositoryRoot, baseline, "owned add")
	if err := os.Remove(addedPath); err != nil {
		t.Fatalf("remove added source: %v", err)
	}
	restored, err := ComputeSourceBinding(repositoryRoot)
	if err != nil {
		t.Fatalf("compute restored source binding: %v", err)
	}
	if !baseline.Equal(restored) {
		t.Fatalf("binding after add/remove = %d/%d/%s, want baseline %d/%d/%s", restored.FileCount(), restored.PayloadBytes(), restored.SHA256(), baseline.FileCount(), baseline.PayloadBytes(), baseline.SHA256())
	}
	removedPath := filepath.Join(repositoryRoot, "query", "plan.go")
	if err := os.Remove(removedPath); err != nil {
		t.Fatalf("remove owned source: %v", err)
	}
	assertDifferentSourceBinding(t, repositoryRoot, baseline, "owned remove")
	writeTestFile(t, removedPath, []byte("package query\n"), 0o644)
	embeddedAsset := filepath.Join(repositoryRoot, "admin", "added_view.templ")
	writeTestFile(t, embeddedAsset, []byte("added template\n"), 0o644)
	assertDifferentSourceBinding(t, repositoryRoot, baseline, "embedded asset add")
	if err := os.Remove(embeddedAsset); err != nil {
		t.Fatalf("remove added embedded asset: %v", err)
	}

	runtimePath := filepath.Join(repositoryRoot, "systemstate", "runtime.go")
	writeTestFile(t, runtimePath, []byte("package systemstate\n\nconst changed = true\n"), 0o644)
	assertDifferentSourceBinding(t, repositoryRoot, baseline, "owned mutation")
	writeTestFile(t, runtimePath, []byte("package systemstate\n"), 0o755)
	assertDifferentSourceBinding(t, repositoryRoot, baseline, "owned mode change")
}

func TestComputeSourceBindingStalesOnMigrationQueryAndSchemaMutation(t *testing.T) {
	paths := []string{
		"scripts/ci/first-account-platform-required.txt",
		"project/firstaccount/files.go",
		"uploads/buffer.go",
		"internal/firstaccountwire/request.go",
		"internal/firstaccountprotocol/protocol.go",
		"account/audit/migrations/godj_account_audit_0001_initial.godj.json",
		"sessions/database/migrations/godj_sessions_0001_initial.godj.json",
		"sessions/database/store.go",
		"internal/sessionwire/codec.go",
		"internal/rowset/scan.go",
		"internal/systemstatehandoff/marker.go",
		"account/audit/audit.go",
		"account/audit/migrations.go",
		"account/audit/models/zz_godj_generated.go",
		"account/audit/models/zz_godj_relation.go",
		"account/audit/models/zz_godj_relation_object.go",
		"account/audit/models/zz_godj_relation_projection.go",
		"account/domain/migrations/godj_account_domain_0001_initial.godj.json",
		"account/domain/migrations/godj_account_domain_0002_auto_fe206c392ab4.godj.json",
		"account/domain/domain.go",
		"account/domain/migrations.go",
		"account/domain/models/zz_godj_generated.go",
		"account/domain/models/zz_godj_relation.go",
		"account/domain/models/zz_godj_relation_object.go",
		"account/domain/models/zz_godj_relation_projection.go",
		"timezone/zone.go",
		"i18n/languages.go",
		"admin/locale/ko/LC_MESSAGES/admin.po",
		"admin/locale/pl/LC_MESSAGES/admin.mo",
		"forms/locale/validation-django61.zip",
		"identity/account/locale/ko/LC_MESSAGES/account.po",
		"identity/account/locale/ko/LC_MESSAGES/account.mo",
		"internal/projectcheck/messages_unix.go",
		"internal/gettextcatalog/mo.go",
		"internal/httplanguage/headers.go",
		"internal/messagecatalog/command_unix.go",
		"internal/zonerules/catalog.go",
		"internal/zonerules/zoneinfo.zip",
		"internal/zonerules/source.json",
		"internal/urlinput/url.go",
		"uploads/multipart.go",
		"storage/filesystem.go",
		"admin/site_assets/choices.js",
		"admin/site_assets/inlines.js",
		"api/openapi/browse/explorer.css",
		"api/openapi/browse/explorer.js",
		"api/openapi/browse/page.html",
		"identity/account/account.templ",
		"identity/account/account_templ.go",
		"auth/passwordpolicy/data/common-passwords.txt.gz",
		"identity/migrations/godj_identity_0002_permission_revision.godj.json",
		"identity/migrations/godj_identity_0003_alter_user_email.godj.json",
		"identity/migrations/godj_identity_0004_auto_1da4dbd173ec.godj.json",
		"identity/migrations/godj_identity_0005_auto_98f4e66c8da6.godj.json",
		"internal/emailinput/email.go",
		"internal/unicode16/tables_generated.go",
		"internal/migrationgraph/field_delta.go",
		"internal/migrationsql/statement.go",
		"query/schema_value.go",
		"crud/resource.go",
		"api/input/model.go",
		"orm/model_input.go",
		"internal/decimalstorage/key.go",
		"internal/decimalinput/input.go",
		"internal/jsoninput/equal.go",
		"internal/uuidinput/input.go",
		"decimal/decimal.go",
		"jsonvalue/value.go",
		"binaryvalue/value.go",
		"uuid/uuid.go",

		"clock/time.go",
		"duration/duration.go",
		"internal/durationinput/duration.go",
		"internal/durationcalc/value.go",
		"internal/durationcalc/key.go",
		"internal/durationcalc/aggregate.go",
		"internal/floatvalue/floatvalue.go",
		"internal/timeinput/time.go",
		"calendar/date.go",
		"internal/dateinput/date.go",
		"internal/temporal/datetime.go",
		"internal/booleaninput/select.go",
		"scripts/ci/python_semantics.py", "scripts/ci/python_tests.py",
		"scripts/ci/go_object_update.py", "scripts/ci/python_tests.py",
		".github/actions/go-object-update/action.yml", "scripts/ci/python_tests.py",
		"scripts/ci/python-portable-modules.txt", "scripts/ci/python_tests.py",
		"scripts/ci/sqlite_race_groups.py",
		"scripts/ci/relation_shards.py",
		"scripts/ci/worker_parts.py",
		"scripts/ci/platform_policy.py",
		"scripts/ci/relation-product.sh",
		"scripts/ci/postgres-product.sh",
		"scripts/ci/postgres_shards.py",
		"scripts/ci/postgres-core-required.txt",
		"scripts/ci/account_database.py",
		"scripts/ci/account-database-owners.txt",
		"scripts/ci/runserver_tests.py",
		"scripts/ci/runserver-required.txt",
		"scripts/ci/native_suites.py",
		"scripts/ci/native_evidence.py",
		"scripts/ci/darwin-native-required.txt",
		"scripts/ci/darwin-native.sh",
		"scripts/ci/darwin_compile.py",
		"scripts/ci/darwin_boundary.py",
		"scripts/ci/project_artifacts.py",
		"scripts/ci/github_records.py",
		"scripts/ci/native_receipts.py",
		"scripts/ci/project_reference.py",
		"scripts/ci/relation-required.txt",
		"scripts/ci/compile-required.txt",
		"migrations/executor.go",
		"migrations/internal/loadeddefinition/set.go",
		"db/internal/queryplan/read.go",
		"db/internal/queryplan/joins.go",
		"internal/wirejson/decode.go",
		"internal/projectwire/spec.go",
		"conformance/internal/attestationio/io.go",
		"conformance/internal/attestationio/source.go",
		"conformance/internal/testprocess/buffer.go",
		"conformance/internal/testprocess/process_unix.go",
		"internal/identifiers/validate.go",
		"internal/relationpolicy/validate.go",
		"internal/irresource/size.go",
		"internal/projectcheck/failurecode/code.go",
		"internal/projectcheck/createsuperuserprotocol/protocol.go",
		"internal/projectcheck/migrateprotocol/protocol.go",
		"internal/projectcheck/protocol/protocol.go",
		"internal/projectcheck/showmigrationsprotocol/protocol.go",
		"internal/projectcheck/sqlmigrateprotocol/protocol.go",
		"internal/projectgenerate/protocol/protocol.go",
		"internal/projectmigration/protocol/protocol.go",
		"internal/projectspec/resources.go",
		"internal/migrationautodetect/detect.go",
		"codegen/compatibility.go",
		"project/compatibility/compatibility.go",
		"project/firstaccount/command.go",
		"internal/diagnosticlog/log.go",
		"internal/runservercontrol/protocol.go",
		"events/event.go",
		"version/version.go",
		"conformance/suites.json",
		"conformance/catalog.py",
		"scripts/conformance.py",
		"scripts/ci/portable_tests.py",
		"scripts/ci/portable-core-required.txt",

		"conformance/internal/testfixture/external.go",
		"internal/accountstoretest/cases.go",
		"internal/testenv/environment.go",
		"conformance/internal/relationstate/observe.go",
		"query/plan.go",
		"schema/ir/types.go",
		"systemstate/testdata/0001_initial.godj.json",
		"systemstate/testdata/0002_identity_transition.godj.json",
		"identity/migrations/0001_initial.godj.json",
		"identity/directory.go",
		"identity/models/zz_godj_generated.go",
	}
	for _, relative := range paths {
		t.Run(relative, func(t *testing.T) {
			repositoryRoot := seedSourceRepository(t)
			baseline, err := ComputeSourceBinding(repositoryRoot)
			if err != nil {
				t.Fatalf("compute baseline source binding: %v", err)
			}
			writeTestFile(t, filepath.Join(repositoryRoot, filepath.FromSlash(relative)), []byte("package changed\n"), 0o644)
			assertDifferentSourceBinding(t, repositoryRoot, baseline, relative+" mutation")
		})
	}
}

func TestComputeSourceBindingExcludesDocsCheckedEvidenceOraclesAndFixtures(t *testing.T) {
	repositoryRoot := seedSourceRepository(t)
	baseline, err := ComputeSourceBinding(repositoryRoot)
	if err != nil {
		t.Fatalf("compute baseline source binding: %v", err)
	}
	mutations := map[string][]byte{
		"internal/zonerules/unrelated.zip": []byte("unrelated archive\n"),
		"docs/status/TEST_EVIDENCE.md":     []byte("changed evidence\n"),
		"work/0046.md":                     []byte("changed work\n"),
		"conformance/systemstate/attestation/testdata/postgresql-17.10-two-process-v1.json": []byte("changed capture codec fixture\n"),
		"conformance/oracles/profile/system-state.json":                                     []byte("changed oracle\n"),
		"conformance/fixtures/godj-system-state-not-implemented.json":                       []byte("changed fixture\n"),
		"systemstate/runtime_test.go":                                                       []byte("package systemstate\n"),
	}
	for relative, contents := range mutations {
		writeTestFile(t, filepath.Join(repositoryRoot, filepath.FromSlash(relative)), contents, 0o644)
		current, err := ComputeSourceBinding(repositoryRoot)
		if err != nil {
			t.Fatalf("compute source binding after excluded mutation %s: %v", relative, err)
		}
		if !baseline.Equal(current) {
			t.Fatalf("excluded mutation %s changed binding from %s to %s", relative, baseline.SHA256(), current.SHA256())
		}
	}
}

func TestSourceScopeIncludesLiveRestartTestsButExcludesOrdinaryTests(t *testing.T) {
	tests := map[string]bool{
		"timezone/zone.go":                                            true,
		"timezone/zone_test.go":                                       false,
		"internal/zonerules/catalog.go":                               true,
		"internal/zonerules/zoneinfo.zip":                             true,
		"internal/zonerules/source.json":                              true,
		"internal/zonerules/unrelated.zip":                            false,
		"storage/filesystem.go":                                       true,
		"storage/filesystem_test.go":                                  false,
		"uploads/multipart.go":                                        true,
		"uploads/multipart_test.go":                                   false,
		"admin/site_assets/choices.js":                                true,
		"admin/site_assets/inlines.js":                                true,
		"admin/testdata/browser/main.go":                              false,
		"conformance/systemstate/restart/restart_unix_test.go":        true,
		"conformance/systemstate/product/product_test.go":             false,
		"systemstate/runtime_test.go":                                 false,
		"conformance/systemstate/worker/worker.go":                    true,
		"conformance/systemstate/attestation/codec.go":                true,
		"migrations/executor.go":                                      true,
		"query/plan.go":                                               true,
		"schema/ir/types.go":                                          true,
		"project/compatibility/compatibility.go":                      true,
		"project/compatibility/compatibility_test.go":                 false,
		"project/firstaccount/command.go":                             true,
		"project/firstaccount/command_test.go":                        false,
		"internal/diagnosticlog/log.go":                               true,
		"internal/runservercontrol/protocol.go":                       true,
		"events/event.go":                                             true,
		"events/event_test.go":                                        false,
		"version/version.go":                                          true,
		"codegen/compatibility.go":                                    true,
		"codegen/consumertest/testdata/consumer.go":                   false,
		"systemstate/testdata/0001_initial.godj.json":                 true,
		"admin/extra_view.templ":                                      true,
		"examples/article/internal/siteapp/heading.templ":             true,
		"examples/article/internal/siteapp/admin_templates/notes.txt": false,
		"conformance/systemstate/attestation/testdata/evidence.go":    false,
		"conformance/oracles/profile/oracle.go":                       false,
		"conformance/fixtures/fixture.go":                             false,
	}
	for path, want := range tests {
		if got := sourcePathOwned(path); got != want {
			t.Errorf("sourcePathOwned(%q) = %t, want %t", path, got, want)
		}
	}
}

func TestComputeSourceBindingRejectsSelectedSymlink(t *testing.T) {
	repositoryRoot := seedSourceRepository(t)
	target := filepath.Join(repositoryRoot, "outside.go")
	writeTestFile(t, target, []byte("package outside\n"), 0o644)
	link := filepath.Join(repositoryRoot, "systemstate", "linked.go")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symbolic links are unavailable: %v", err)
	}
	if _, err := ComputeSourceBinding(repositoryRoot); err == nil {
		t.Fatal("ComputeSourceBinding accepted a selected symbolic link")
	}
}

func TestComputeSourceBindingRejectsDirectorySymlinkThatCanHideOwnedSource(t *testing.T) {
	tests := []struct {
		name     string
		linkPath string
		filePath string
	}{
		{name: "account namespace", linkPath: "account", filePath: "domain/domain.go"},
		{name: "account models", linkPath: "account/domain/models", filePath: "zz_godj_generated.go"},
		{name: "URL normalization", linkPath: "internal/urlinput", filePath: "url.go"},
		{name: "compatibility metadata", linkPath: "project/compatibility", filePath: "compatibility.go"},
		{name: "first account command", linkPath: "project/firstaccount", filePath: "command.go"},
		{name: "runtime diagnostic logging", linkPath: "internal/diagnosticlog", filePath: "log.go"},
		{name: "development control", linkPath: "internal/runservercontrol", filePath: "protocol.go"},
		{name: "process events", linkPath: "events", filePath: "event.go"},
		{name: "framework version", linkPath: "version", filePath: "version.go"},
		{name: "generator contract", linkPath: "codegen", filePath: "compatibility.go"},
		{name: "project declarations", linkPath: "internal/projectspec", filePath: "resources.go"},
		{name: "migration declarations", linkPath: "internal/migrationautodetect", filePath: "detect.go"},
		{name: "command protocol", linkPath: "internal/projectcheck/protocol", filePath: "protocol.go"},
		{name: "generation protocol", linkPath: "internal/projectgenerate/protocol", filePath: "protocol.go"},
		{name: "migration protocol", linkPath: "internal/projectmigration/protocol", filePath: "protocol.go"},
		{
			name:     "product prefix root",
			linkPath: "systemstate",
			filePath: "runtime.go",
		},
		{
			name:     "conformance prefix descendant",
			linkPath: "conformance/systemstate/multiruntimeworker",
			filePath: "worker.go",
		},
		{
			name:     "exact path ancestor",
			linkPath: ".github/workflows",
			filePath: "ci.yml",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repositoryRoot := t.TempDir()
			target := t.TempDir()
			writeTestFile(t, filepath.Join(target, filepath.FromSlash(test.filePath)), []byte("owned source\n"), 0o644)
			link := filepath.Join(repositoryRoot, filepath.FromSlash(test.linkPath))
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatalf("create selected directory symlink parent: %v", err)
			}
			if err := os.Symlink(target, link); err != nil {
				t.Skipf("symbolic links are unavailable: %v", err)
			}
			if _, err := ComputeSourceBinding(repositoryRoot); err == nil {
				t.Fatal("ComputeSourceBinding accepted a directory symlink that omitted owned source")
			}
		})
	}
}

func seedSourceRepository(t *testing.T) string {
	t.Helper()
	repositoryRoot := t.TempDir()
	writeTestFile(t, filepath.Join(repositoryRoot, "systemstate", "runtime.go"), []byte("package systemstate\n"), 0o644)
	writeTestFile(t, filepath.Join(repositoryRoot, "migrations", "executor.go"), []byte("package migrations\n"), 0o644)
	writeTestFile(t, filepath.Join(repositoryRoot, "query", "plan.go"), []byte("package query\n"), 0o644)
	writeTestFile(t, filepath.Join(repositoryRoot, "schema", "ir", "types.go"), []byte("package ir\n"), 0o644)
	writeTestFile(t, filepath.Join(repositoryRoot, "systemstate", "testdata", "0001_initial.godj.json"), []byte("{}\n"), 0o644)
	writeTestFile(t, filepath.Join(repositoryRoot, "conformance", "systemstate", "restart", "restart_unix_test.go"), []byte("package restart\n"), 0o644)
	writeTestFile(t, filepath.Join(repositoryRoot, "docs", "status", "TEST_EVIDENCE.md"), []byte("evidence\n"), 0o644)
	writeTestFile(t, filepath.Join(repositoryRoot, "conformance", "systemstate", "attestation", "testdata", FileName), []byte("capture codec fixture\n"), 0o644)
	writeTestFile(t, filepath.Join(repositoryRoot, "conformance", "oracles", "profile", "system-state.json"), []byte("oracle\n"), 0o644)
	writeTestFile(t, filepath.Join(repositoryRoot, "conformance", "fixtures", "fixture.json"), []byte("fixture\n"), 0o644)
	return repositoryRoot
}

func assertDifferentSourceBinding(t *testing.T, repositoryRoot string, baseline SourceBinding, operation string) {
	t.Helper()
	current, err := ComputeSourceBinding(repositoryRoot)
	if err != nil {
		t.Fatalf("compute source binding after %s: %v", operation, err)
	}
	if baseline.Equal(current) {
		t.Fatalf("%s did not stale source binding %s", operation, baseline.SHA256())
	}
}
