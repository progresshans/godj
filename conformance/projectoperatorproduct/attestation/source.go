package attestation

import (
	"path/filepath"
	"strings"

	"github.com/progresshans/godj/conformance/internal/attestationio"
)

const (
	maxSourceFiles = 8192
	maxSourceBytes = 256 << 20
)

var exactSourcePaths = map[string]struct{}{
	"api/openapi/browse/explorer.css":                                          {},
	"api/openapi/browse/explorer.js":                                           {},
	"examples/article/webapp/articles.templ":                                   {},
	"admin/pages.templ":                                                        {},
	"examples/article/internal/siteapp/heading.templ":                          {},
	"forms/locale/validation-django61.zip":                                     {},
	"identity/account/locale/ko/LC_MESSAGES/account.po":                        {},
	"identity/account/locale/ko/LC_MESSAGES/account.mo":                        {},
	"internal/projectcheck/messages_unix.go":                                   {},
	"identity/account/account.templ":                                           {},
	"api/openapi/browse/page.html":                                             {},
	"internal/zonerules/zoneinfo.zip":                                          {},
	"internal/zonerules/source.json":                                           {},
	"admin/site_assets/choices.js":                                             {},
	"admin/site_assets/inlines.js":                                             {},
	"auth/passwordpolicy/data/common-passwords.txt.gz":                         {},
	"scripts/conformance.py":                                                   {},
	"conformance/suites.json":                                                  {},
	"conformance/catalog.py":                                                   {},
	"scripts/ci/portable_tests.py":                                             {},
	"scripts/ci/portable-core-required.txt":                                    {},
	"scripts/ci/first-account-platform-required.txt":                           {},
	"scripts/ci/capture_artifact.py":                                           {},
	"scripts/ci/go_test_events.py":                                             {},
	"scripts/ci/packages.py":                                                   {},
	"scripts/ci/workflow.py":                                                   {},
	"scripts/ci/sqlite_race_groups.py":                                         {},
	"scripts/ci/relation_shards.py":                                            {},
	"scripts/ci/worker_parts.py":                                               {},
	"scripts/ci/platform_policy.py":                                            {},
	"scripts/ci/relation-product.sh":                                           {},
	"scripts/ci/postgres-product.sh":                                           {},
	"scripts/ci/postgres_shards.py":                                            {},
	"scripts/ci/postgres-core-required.txt":                                    {},
	"scripts/ci/account_database.py":                                           {},
	"scripts/ci/account-database-owners.txt":                                   {},
	"scripts/ci/runserver_tests.py":                                            {},
	"scripts/ci/runserver-required.txt":                                        {},
	"scripts/ci/native_suites.py":                                              {},
	"scripts/ci/native_evidence.py":                                            {},
	"scripts/ci/darwin-native-required.txt":                                    {},
	"scripts/ci/darwin-native.sh":                                              {},
	"scripts/ci/darwin_compile.py":                                             {},
	"scripts/ci/darwin_boundary.py":                                            {},
	"scripts/ci/project_artifacts.py":                                          {},
	"scripts/ci/github_records.py":                                             {},
	"scripts/ci/native_receipts.py":                                            {},
	"scripts/ci/project_reference.py":                                          {},
	"scripts/ci/python_tests.py":                                               {},
	"scripts/ci/python-portable-modules.txt":                                   {},
	"scripts/ci/relation-required.txt":                                         {},
	"scripts/ci/compile-required.txt":                                          {},
	"scripts/ci/python_semantics.py":                                           {},
	"scripts/ci/go_object_update.py":                                           {},
	".github/actions/go-object-update/action.yml":                              {},
	".github/workflows/ci.yml":                                                 {},
	"Makefile":                                                                 {},
	"conformance/contracts/system-state-manifest.json":                         {},
	"conformance/runners/godj/gdj0045_system_state_scenarios.go":               {},
	"conformance/runners/godj/gdj0046_system_state_multi_runtime_scenarios.go": {},
	"conformance/runners/godj/gdj0046_system_state_two_process_execution.go":   {},
	"conformance/runners/godj/inputs.go":                                       {},
	"conformance/runners/godj/runner.go":                                       {},
	"examples/article/godj.toml":                                               {},
	"go.mod":                                                                   {},
	"go.sum":                                                                   {},
}

var productSourcePrefixes = []string{
	"internal/sessionwire/",
	"internal/rowset/",
	"internal/systemstatehandoff/",
	"account/",
	"timezone/",
	"i18n/",
	"internal/gettextcatalog/",
	"internal/httplanguage/",
	"internal/messagecatalog/",
	"internal/zonerules/",
	"uploads/",
	"storage/",
	"decimal/",
	"jsonvalue/",
	"binaryvalue/",
	"uuid/",
	"internal/migrationgraph/",
	"internal/migrationsql/",
	"internal/decimalstorage/",
	"internal/decimalinput/",
	"internal/jsoninput/",
	"internal/uuidinput/",
	"internal/unicode16/",

	"clock/",
	"duration/",
	"internal/durationinput/",
	"internal/durationcalc/",
	"internal/floatvalue/",
	"internal/timeinput/",
	"calendar/",
	"internal/dateinput/",
	"internal/temporal/",
	"internal/booleaninput/",
	"internal/emailinput/",
	"internal/urlinput/",
	"internal/identifiers/",
	"internal/relationpolicy/",
	"internal/irresource/",
	"internal/projectcheck/failurecode/",
	"internal/gobuild/",
	"internal/callback/",
	"internal/diagnosticlog/",
	"internal/firstaccountwire/",
	"internal/firstaccountprotocol/",
	"internal/runservercontrol/",
	"events/",
	"admin/",
	"api/",
	"apps/",
	"auth/",
	"codegen/",
	"crud/",
	"db/",
	"forms/",
	"mail/",
	"migrations/",
	"orm/",
	"project/",
	"query/",
	"schema/",
	"serializers/",
	"sessions/",
	"settings/",
	"systemstate/",
	"identity/",
	"templates/",
	"validation/",
	"version/",
	"web/",
	"examples/article/",
}

var commandAndInternalSourcePrefixes = []string{
	"cmd/godj/",
	"internal/migrationautodetect/",
	"internal/projectcheck/",
	"internal/projectgenerate/",
	"internal/projectscaffold/",
	"internal/projectmigration/",
	"internal/projectspec/",
	"internal/projectwire/",
	"internal/wirejson/",
}

var conformanceConsumerSourcePrefixes = []string{
	"internal/accountstoretest/",
	"internal/testenv/",
	"conformance/cmd/godjcheck/",
	"conformance/internal/protocol/",
	"conformance/internal/attestationio/",
	"conformance/internal/testprocess/",
}

var componentSourcePrefixes = []string{"admin/", "identity/account/", "examples/article/", "examples/helpdesk/"}

var migrationDataPrefixes = []string{
	"sessions/database/migrations/",
	"account/audit/migrations/",
	"account/domain/migrations/",
	"examples/article/migrations/",
	"examples/article/testdata/postgres/",
	"systemstate/testdata/",
	"identity/migrations/",
}

const harnessSourcePrefix = "conformance/projectoperatorproduct/"
const captureFixturePrefix = "conformance/projectoperatorproduct/attestation/testdata/"

// ComputeSourceBinding hashes the fixed repository-relative source inventory
// that can affect the SYS-029 external product observation. This includes the
// actual product test harness (including its _test.go files), global godj and
// projectcheck behavior, project/systemstate and Article behavior, their public
// runtime dependencies, the GDJ-0055 consumer/loader/protocol/manifest path,
// dependency locks, Makefile, and hosted workflow. The capture codec fixture
// directory is excluded to avoid a digest self-reference.
func ComputeSourceBinding(repositoryRoot string) (SourceBinding, error) {
	inventory, err := attestationio.BindSource(repositoryRoot, attestationio.SourcePolicy{
		Name:                      "external operator behavioral source",
		MaxFiles:                  maxSourceFiles,
		MaxBytes:                  maxSourceBytes,
		DirectoryExcluded:         sourceDirectoryExcluded,
		PathOwned:                 sourcePathOwned,
		SymlinkMayHideOwnedSource: sourceSymlinkMayHideOwnedSource,
	})
	if err != nil {
		return SourceBinding{}, err
	}
	return newSourceBinding(inventory.FileCount, inventory.PayloadBytes, inventory.SHA256)
}

func sourcePathOwned(path string) bool {
	if _, exact := exactSourcePaths[path]; exact {
		return true
	}
	if strings.HasPrefix(path, captureFixturePrefix) {
		return false
	}
	if (strings.HasPrefix(path, "internal/projectscaffold/templates/") || strings.HasPrefix(path, "internal/projectscaffold/app_templates/")) && (strings.HasSuffix(path, ".tmpl") || strings.HasSuffix(path, ".templ") || strings.HasSuffix(path, "_templ.go")) {
		return true
	}
	// The Admin embeds every shipped language and the editable GNU source
	// identifies the catalog from which its runtime bytes were produced.
	if strings.HasPrefix(path, "admin/locale/") && (strings.HasSuffix(path, "/LC_MESSAGES/admin.mo") || strings.HasSuffix(path, "/LC_MESSAGES/admin.po")) {
		return true
	}
	for _, prefix := range componentSourcePrefixes {
		if strings.HasPrefix(path, prefix) && strings.HasSuffix(path, ".templ") && !strings.Contains(path, "/testdata/") {
			return true
		}
	}
	for _, prefix := range migrationDataPrefixes {
		if strings.HasPrefix(path, prefix) && strings.HasSuffix(path, ".godj.json") {
			return true
		}
	}
	if filepath.Ext(path) != ".go" {
		return false
	}
	if strings.HasPrefix(path, harnessSourcePrefix) {
		// Unlike ordinary product tests, this package is the executable
		// product sentinel itself. Its root tests and production attestation
		// codec are behavioral source. Codec unit tests and synthetic input
		// fixtures are not the live observation that this binding attests.
		if strings.HasPrefix(path, harnessSourcePrefix+"attestation/") && strings.HasSuffix(path, "_test.go") {
			return false
		}
		return !pathComponentExcluded(path)
	}
	for _, prefix := range conformanceConsumerSourcePrefixes {
		if strings.HasPrefix(path, prefix) {
			return !strings.HasSuffix(path, "_test.go") && !pathComponentExcluded(path)
		}
	}
	if strings.HasPrefix(path, "conformance/runners/godj/") {
		return strings.HasPrefix(filepath.Base(path), "gdj0055_") && !pathComponentExcluded(path)
	}
	for _, prefix := range productSourcePrefixes {
		if strings.HasPrefix(path, prefix) {
			return !strings.HasSuffix(path, "_test.go") && !pathComponentExcluded(path)
		}
	}
	for _, prefix := range commandAndInternalSourcePrefixes {
		if strings.HasPrefix(path, prefix) {
			return !strings.HasSuffix(path, "_test.go") && !pathComponentExcluded(path)
		}
	}
	return false
}

func sourceSymlinkMayHideOwnedSource(path string) bool {
	if sourceDirectoryExcluded(path) {
		return false
	}
	directory := strings.TrimSuffix(path, "/") + "/"
	for exact := range exactSourcePaths {
		if strings.HasPrefix(exact, directory) {
			return true
		}
	}
	for _, prefix := range componentSourcePrefixes {
		if sourceDirectoryRelated(directory, prefix) {
			return true
		}
	}
	for _, prefix := range migrationDataPrefixes {
		if sourceDirectoryRelated(directory, prefix) {
			return true
		}
	}
	for _, prefix := range productSourcePrefixes {
		if sourceDirectoryRelated(directory, prefix) && !pathComponentExcluded(directory+"hidden.go") {
			return true
		}
	}
	for _, prefix := range commandAndInternalSourcePrefixes {
		if sourceDirectoryRelated(directory, prefix) && !pathComponentExcluded(directory+"hidden.go") {
			return true
		}
	}
	for _, prefix := range conformanceConsumerSourcePrefixes {
		if sourceDirectoryRelated(directory, prefix) && !pathComponentExcluded(directory+"hidden.go") {
			return true
		}
	}
	if sourceDirectoryRelated(directory, "conformance/runners/godj/") && !pathComponentExcluded(directory+"gdj0055_hidden.go") {
		return true
	}
	return sourceDirectoryRelated(directory, harnessSourcePrefix) && !pathComponentExcluded(directory+"hidden.go")
}

func sourceDirectoryRelated(directory, prefix string) bool {
	return strings.HasPrefix(directory, prefix) || strings.HasPrefix(prefix, directory)
}

func sourceDirectoryExcluded(path string) bool {
	if path == ".git" || path == "docs" || path == "work" || path == "vendor" || strings.HasSuffix(path, "/__pycache__") {
		return true
	}
	return path == "conformance/oracles" ||
		path == "conformance/fixtures" ||
		path == strings.TrimSuffix(captureFixturePrefix, "/")
}

func pathComponentExcluded(path string) bool {
	return strings.Contains(path, "/testdata/") ||
		strings.HasPrefix(path, "conformance/oracles/") ||
		strings.HasPrefix(path, "conformance/fixtures/") ||
		strings.HasPrefix(path, captureFixturePrefix)
}
