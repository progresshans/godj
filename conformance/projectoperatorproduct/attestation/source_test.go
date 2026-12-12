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
	repository := t.TempDir()
	projectContents := []byte("package project\n")
	harnessContents := []byte("package projectoperatorproduct_test\n")
	// Write reverse lexical order so the expected digest locks sorting too.
	writeTestFile(t, filepath.Join(repository, "project", "project_unix.go"), projectContents, 0o644)
	writeTestFile(t, filepath.Join(repository, "conformance", "projectoperatorproduct", "product_unix_test.go"), harnessContents, 0o644)

	binding, err := ComputeSourceBinding(repository)
	if err != nil {
		t.Fatalf("compute source binding: %v", err)
	}
	harnessDigest := sha256.Sum256(harnessContents)
	projectDigest := sha256.Sum256(projectContents)
	frames := "conformance/projectoperatorproduct/product_unix_test.go\x00100644\x00" + strconv.Itoa(len(harnessContents)) + "\x00" + hex.EncodeToString(harnessDigest[:]) + "\n" +
		"project/project_unix.go\x00100644\x00" + strconv.Itoa(len(projectContents)) + "\x00" + hex.EncodeToString(projectDigest[:]) + "\n"
	inventoryDigest := sha256.Sum256([]byte(frames))
	wantBytes := int64(len(harnessContents) + len(projectContents))
	if binding.FileCount() != 2 || binding.PayloadBytes() != wantBytes || binding.SHA256() != hex.EncodeToString(inventoryDigest[:]) {
		t.Fatalf("source binding = %d/%d/%s, want 2/%d/%s", binding.FileCount(), binding.PayloadBytes(), binding.SHA256(), wantBytes, hex.EncodeToString(inventoryDigest[:]))
	}
}

func TestComputeSourceBindingStalesOnRequiredFamilyMutation(t *testing.T) {
	paths := []string{
		"scripts/ci/first-account-platform-required.txt",
		"project/firstaccount/files.go",
		"uploads/buffer.go",
		"internal/projectcheck/firstaccount_file_unix.go",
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
		"internal/diagnosticlog/log.go",
		"internal/firstaccountwire/request.go",
		"internal/firstaccountprotocol/protocol.go",
		"internal/firstaccountwire/response.go",
		"project/firstaccount/command.go",
		"project/firstaccount/runner/runner.go",
		"internal/runservercontrol/protocol.go",
		"events/event.go",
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
		"scripts/ci/relation-required.txt",
		"scripts/ci/compile-required.txt",
		"scripts/ci/python_semantics.py",
		"scripts/ci/go_object_update.py",
		".github/actions/go-object-update/action.yml",
		".github/workflows/ci.yml",
		"Makefile",
		"go.mod",
		"go.sum",
		"cmd/godj/main_unix.go",
		"internal/projectcheck/createsuperuser_run_unix.go",
		"internal/projectcheck/lifecycle_unix.go",
		"internal/wirejson/decode.go",
		"internal/projectwire/spec.go",
		"migrations/internal/loadeddefinition/set.go",
		"db/internal/queryplan/read.go",
		"db/internal/queryplan/joins.go",
		"internal/projectgenerate/candidate.go",
		"project/project_unix.go",
		"systemstate/runtime.go",
		"systemstate/identity_transition.go",
		"systemstate/testdata/0002_identity_transition.godj.json",
		"identity/directory.go",
		"identity/models/zz_godj_generated.go",
		"identity/migrations/0001_initial.godj.json",
		"systemstate/testdata/0001_initial.godj.json",
		"examples/article/modeldef/schema.go",
		"examples/article/migrations/0001_initial.godj.json",
		"examples/article/webapp/articles.templ",
		"conformance/projectoperatorproduct/product_unix_test.go",
		"conformance/projectoperatorproduct/schema_snapshot_unix_test.go",
		"conformance/projectoperatorproduct/secret_scan_unix_test.go",
		"conformance/projectoperatorproduct/attestation/codec.go",
		"conformance/runners/godj/gdj0055_operator_backend_scenario.go",
		"conformance/runners/godj/gdj0045_system_state_scenarios.go",
		"conformance/runners/godj/gdj0046_system_state_multi_runtime_scenarios.go",
		"conformance/runners/godj/gdj0046_system_state_two_process_execution.go",
		"conformance/runners/godj/inputs.go",
		"conformance/runners/godj/runner.go",
		"conformance/cmd/godjcheck/main.go",
		"conformance/internal/protocol/protocol.go",
		"conformance/internal/attestationio/io.go",
		"conformance/internal/attestationio/source.go",
		"conformance/internal/testprocess/buffer.go",
		"conformance/internal/testprocess/process_unix.go",
		"internal/identifiers/validate.go",
		"internal/accountstoretest/cases.go",
		"internal/testenv/environment.go",
		"internal/relationpolicy/validate.go",
		"internal/irresource/size.go",
		"internal/projectcheck/failurecode/code.go",
		"conformance/suites.json",
		"conformance/catalog.py",
		"scripts/conformance.py",
		"scripts/ci/portable_tests.py",
		"scripts/ci/portable-core-required.txt",

		"conformance/contracts/system-state-manifest.json",
	}
	for _, relative := range paths {
		t.Run(relative, func(t *testing.T) {
			repository := seedSourceRepository(t)
			baseline, err := ComputeSourceBinding(repository)
			if err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(repository, filepath.FromSlash(relative)), []byte("changed behavioral source\n"), 0o644)
			assertDifferentSourceBinding(t, repository, baseline, "mutation of "+relative)
		})
	}
}

func TestComputeSourceBindingStalesOnOwnedAddRemoveAndMode(t *testing.T) {
	repository := seedSourceRepository(t)
	baseline, err := ComputeSourceBinding(repository)
	if err != nil {
		t.Fatal(err)
	}
	added := filepath.Join(repository, "conformance", "projectoperatorproduct", "added_unix_test.go")
	writeTestFile(t, added, []byte("package projectoperatorproduct_test\n"), 0o644)
	assertDifferentSourceBinding(t, repository, baseline, "owned add")
	if err := os.Remove(added); err != nil {
		t.Fatal(err)
	}
	restored, err := ComputeSourceBinding(repository)
	if err != nil || !restored.Equal(baseline) {
		t.Fatalf("source binding after add/remove = %v %d/%d/%s", err, restored.FileCount(), restored.PayloadBytes(), restored.SHA256())
	}

	removed := filepath.Join(repository, "internal", "projectcheck", "createsuperuser_run_unix.go")
	if err := os.Remove(removed); err != nil {
		t.Fatal(err)
	}
	assertDifferentSourceBinding(t, repository, baseline, "owned remove")
	writeTestFile(t, removed, []byte("package projectcheck\n"), 0o644)

	harness := filepath.Join(repository, "conformance", "projectoperatorproduct", "product_unix_test.go")
	writeTestFile(t, harness, []byte("package projectoperatorproduct_test\n"), 0o755)
	assertDifferentSourceBinding(t, repository, baseline, "owned mode change")
}

func TestComputeSourceBindingExcludesDocsCheckedEvidenceFixturesAndOrdinaryTests(t *testing.T) {
	repository := seedSourceRepository(t)
	baseline, err := ComputeSourceBinding(repository)
	if err != nil {
		t.Fatal(err)
	}
	mutations := map[string][]byte{
		"internal/zonerules/unrelated.zip": []byte("unrelated archive\n"),
		"docs/status/TEST_EVIDENCE.md":     []byte("changed evidence\n"),
		"work/0055.md":                     []byte("changed work\n"),
		"conformance/projectoperatorproduct/attestation/testdata/postgresql-17.10-sqlite-external-operator-v1.json": []byte("capture codec fixture\n"),
		"conformance/projectoperatorproduct/attestation/checked_size_test.go":                                       []byte("package attestation\n"),
		"conformance/oracles/profile/system-state.json":                                                             []byte("oracle\n"),
		"conformance/fixtures/godj-system-state-not-implemented.json":                                               []byte("fixture\n"),
		"systemstate/runtime_test.go":                                                                               []byte("package systemstate\n"),
		"cmd/godj/main_test.go":                                                                                     []byte("package main\n"),
		"examples/article/http_e2e_test.go":                                                                         []byte("package article_test\n"),
		"conformance/runners/godj/unrelated_test.go":                                                                []byte("package godj\n"),
	}
	for relative, contents := range mutations {
		writeTestFile(t, filepath.Join(repository, filepath.FromSlash(relative)), contents, 0o644)
		current, err := ComputeSourceBinding(repository)
		if err != nil {
			t.Fatalf("compute after excluded mutation %s: %v", relative, err)
		}
		if !baseline.Equal(current) {
			t.Fatalf("excluded mutation %s changed source binding", relative)
		}
	}
}

func TestSourceScopeOwnsSYS029ProducerConsumerAndPolicyPaths(t *testing.T) {
	tests := map[string]bool{
		"internal/firstaccountwire/request.go":                                     true,
		"internal/firstaccountwire/request_test.go":                                false,
		"project/firstaccount/runner/runner.go":                                    true,
		"project/firstaccount/runner/runner_test.go":                               false,
		"internal/diagnosticlog/log.go":                                            true,
		"internal/diagnosticlog/log_test.go":                                       false,
		"internal/runservercontrol/protocol.go":                                    true,
		"internal/runservercontrol/protocol_test.go":                               false,
		"events/event.go":                                                          true,
		"scripts/ci/runserver_tests.py":                                            true,
		"scripts/ci/runserver-required.txt":                                        true,
		"scripts/ci/project_reference.py":                                          true,
		"timezone/zone.go":                                                         true,
		"timezone/zone_test.go":                                                    false,
		"internal/zonerules/catalog.go":                                            true,
		"internal/zonerules/zoneinfo.zip":                                          true,
		"internal/zonerules/source.json":                                           true,
		"internal/zonerules/unrelated.zip":                                         false,
		"storage/filesystem.go":                                                    true,
		"storage/filesystem_test.go":                                               false,
		"uploads/multipart.go":                                                     true,
		"uploads/multipart_test.go":                                                false,
		"admin/site_assets/choices.js":                                             true,
		"admin/site_assets/inlines.js":                                             true,
		"admin/testdata/browser/main.go":                                           false,
		".github/workflows/ci.yml":                                                 true,
		"Makefile":                                                                 true,
		"go.mod":                                                                   true,
		"go.sum":                                                                   true,
		"cmd/godj/main_unix.go":                                                    true,
		"cmd/godj/main_test.go":                                                    false,
		"internal/projectcheck/createsuperuser_run_unix.go":                        true,
		"internal/projectcheck/createsuperuser_run_unix_test.go":                   false,
		"internal/projectgenerate/candidate.go":                                    true,
		"project/project_unix.go":                                                  true,
		"systemstate/runtime.go":                                                   true,
		"systemstate/runtime_test.go":                                              false,
		"systemstate/testdata/0001_initial.godj.json":                              true,
		"examples/article/modeldef/schema.go":                                      true,
		"examples/article/http_e2e_test.go":                                        false,
		"examples/article/migrations/0001_initial.godj.json":                       true,
		"examples/article/webapp/articles.templ":                                   true,
		"examples/article/internal/siteapp/heading.templ":                          true,
		"examples/article/internal/siteapp/admin_templates/notes.txt":              false,
		"conformance/projectoperatorproduct/product_unix_test.go":                  true,
		"conformance/projectoperatorproduct/schema_snapshot_unix_test.go":          true,
		"conformance/projectoperatorproduct/secret_scan_unix_test.go":              true,
		"conformance/projectoperatorproduct/attestation/source_test.go":            false,
		"conformance/projectoperatorproduct/attestation/testdata/evidence.go":      false,
		"conformance/runners/godj/gdj0055_operator_scenarios.go":                   true,
		"conformance/runners/godj/gdj0055_operator_scenarios_test.go":              true,
		"conformance/runners/godj/gdj0045_system_state_scenarios.go":               true,
		"conformance/runners/godj/gdj0046_system_state_multi_runtime_scenarios.go": true,
		"conformance/runners/godj/gdj0046_system_state_two_process_execution.go":   true,
		"conformance/runners/godj/system_state_unrelated.go":                       false,
		"conformance/cmd/godjcheck/main.go":                                        true,
		"conformance/cmd/godjcheck/main_test.go":                                   false,
		"conformance/internal/protocol/protocol.go":                                true,
		"conformance/internal/protocol/protocol_test.go":                           false,
		"conformance/runners/godj/inputs.go":                                       true,
		"conformance/runners/godj/runner.go":                                       true,
		"conformance/contracts/system-state-manifest.json":                         true,
		"conformance/oracles/profile/system-state.json":                            false,
		"docs/status/CURRENT.md":                                                   false,
	}
	for path, want := range tests {
		if got := sourcePathOwned(path); got != want {
			t.Errorf("sourcePathOwned(%q) = %t, want %t", path, got, want)
		}
	}
}

func TestComputeSourceBindingRejectsSelectedFileSymlink(t *testing.T) {
	repository := seedSourceRepository(t)
	target := filepath.Join(repository, "outside.go")
	writeTestFile(t, target, []byte("package outside\n"), 0o644)
	link := filepath.Join(repository, "systemstate", "linked.go")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symbolic links unavailable: %v", err)
	}
	if _, err := ComputeSourceBinding(repository); err == nil {
		t.Fatal("ComputeSourceBinding accepted selected file symlink")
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
		{name: "runtime logging", linkPath: "internal/diagnosticlog", filePath: "log.go"},
		{name: "first account wire", linkPath: "internal/firstaccountwire", filePath: "request.go"},
		{name: "development control", linkPath: "internal/runservercontrol", filePath: "protocol.go"},
		{name: "URL normalization", linkPath: "internal/urlinput", filePath: "url.go"},
		{name: "product", linkPath: "systemstate", filePath: "runtime.go"},
		{name: "producer harness", linkPath: "conformance/projectoperatorproduct", filePath: "product_unix_test.go"},
		{name: "consumer handler", linkPath: "conformance/runners/godj", filePath: "gdj0055_operator_scenarios.go"},
		{name: "loader", linkPath: "conformance/cmd/godjcheck", filePath: "main.go"},
		{name: "workflow", linkPath: ".github/workflows", filePath: "ci.yml"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := t.TempDir()
			target := t.TempDir()
			writeTestFile(t, filepath.Join(target, filepath.FromSlash(test.filePath)), []byte("owned source\n"), 0o644)
			link := filepath.Join(repository, filepath.FromSlash(test.linkPath))
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, link); err != nil {
				t.Skipf("symbolic links unavailable: %v", err)
			}
			if _, err := ComputeSourceBinding(repository); err == nil {
				t.Fatal("ComputeSourceBinding accepted directory symlink hiding owned source")
			}
		})
	}
}

func seedSourceRepository(t *testing.T) string {
	t.Helper()
	repository := t.TempDir()
	files := map[string][]byte{
		".github/workflows/ci.yml": []byte("name: CI\n"),
		"Makefile":                 []byte("test:\n\tgo test ./...\n"),
		"go.mod":                   []byte("module example.com/source\n"),
		"go.sum":                   []byte("dependency checksum\n"),
		"cmd/godj/main_unix.go":    []byte("package main\n"),
		"internal/projectcheck/createsuperuser_run_unix.go":                        []byte("package projectcheck\n"),
		"internal/projectgenerate/candidate.go":                                    []byte("package projectgenerate\n"),
		"project/project_unix.go":                                                  []byte("package project\n"),
		"systemstate/runtime.go":                                                   []byte("package systemstate\n"),
		"systemstate/testdata/0001_initial.godj.json":                              []byte("{}\n"),
		"examples/article/godj.toml":                                               []byte("format_version = 1\n"),
		"examples/article/modeldef/schema.go":                                      []byte("package modeldef\n"),
		"examples/article/migrations/0001_initial.godj.json":                       []byte("{}\n"),
		"examples/article/webapp/articles.templ":                                   []byte("article\n"),
		"admin/pages.templ":                                                        []byte("login\n"),
		"conformance/projectoperatorproduct/product_unix_test.go":                  []byte("package projectoperatorproduct_test\n"),
		"conformance/projectoperatorproduct/attestation/codec.go":                  []byte("package attestation\n"),
		"conformance/runners/godj/gdj0055_operator_backend_scenario.go":            []byte("package godj\n"),
		"conformance/runners/godj/gdj0045_system_state_scenarios.go":               []byte("package godj\n"),
		"conformance/runners/godj/gdj0046_system_state_multi_runtime_scenarios.go": []byte("package godj\n"),
		"conformance/runners/godj/gdj0046_system_state_two_process_execution.go":   []byte("package godj\n"),
		"conformance/runners/godj/inputs.go":                                       []byte("package godj\n"),
		"conformance/runners/godj/runner.go":                                       []byte("package godj\n"),
		"conformance/cmd/godjcheck/main.go":                                        []byte("package main\n"),
		"conformance/internal/protocol/protocol.go":                                []byte("package protocol\n"),
		"conformance/contracts/system-state-manifest.json":                         []byte("{}\n"),
	}
	for relative, contents := range files {
		writeTestFile(t, filepath.Join(repository, filepath.FromSlash(relative)), contents, 0o644)
	}
	return repository
}

func assertDifferentSourceBinding(t *testing.T, repository string, baseline SourceBinding, operation string) {
	t.Helper()
	current, err := ComputeSourceBinding(repository)
	if err != nil {
		t.Fatalf("compute source binding after %s: %v", operation, err)
	}
	if baseline.Equal(current) {
		t.Fatalf("%s did not stale source binding %s", operation, baseline.SHA256())
	}
}
