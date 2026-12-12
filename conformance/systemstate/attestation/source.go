package attestation

import (
	"path/filepath"
	"strings"

	"github.com/progresshans/godj/conformance/internal/attestationio"
)

const (
	maxSourceFiles = 4096
	maxSourceBytes = 128 << 20
)

var exactSourcePaths = map[string]struct{}{
	"api/openapi/browse/explorer.css":                                                {},
	"api/openapi/browse/explorer.js":                                                 {},
	"examples/article/webapp/articles.templ":                                         {},
	"admin/pages.templ":                                                              {},
	"examples/article/internal/siteapp/heading.templ":                                {},
	"forms/locale/validation-django61.zip":                                           {},
	"identity/account/locale/ko/LC_MESSAGES/account.po":                              {},
	"identity/account/locale/ko/LC_MESSAGES/account.mo":                              {},
	"internal/projectcheck/messages_unix.go":                                         {},
	"identity/account/account.templ":                                                 {},
	"api/openapi/browse/page.html":                                                   {},
	"sessions/database/migrations/godj_sessions_0001_initial.godj.json":              {},
	"account/audit/migrations/godj_account_audit_0001_initial.godj.json":             {},
	"account/domain/migrations/godj_account_domain_0001_initial.godj.json":           {},
	"account/domain/migrations/godj_account_domain_0002_auto_fe206c392ab4.godj.json": {},
	"internal/zonerules/zoneinfo.zip":                                                {},
	"internal/zonerules/source.json":                                                 {},
	"admin/site_assets/choices.js":                                                   {},
	"admin/site_assets/inlines.js":                                                   {},
	"identity/migrations/godj_identity_0003_alter_user_email.godj.json":              {},
	"identity/migrations/godj_identity_0004_auto_1da4dbd173ec.godj.json":             {},
	"identity/migrations/godj_identity_0005_auto_98f4e66c8da6.godj.json":             {},
	"auth/passwordpolicy/data/common-passwords.txt.gz":                               {},
	"identity/migrations/godj_identity_0002_permission_revision.godj.json":           {},
	"scripts/conformance.py":                                                         {},
	"conformance/suites.json":                                                        {},
	"conformance/catalog.py":                                                         {},
	"scripts/ci/portable_tests.py":                                                   {},
	"scripts/ci/portable-core-required.txt":                                          {},
	"scripts/ci/first-account-platform-required.txt":                                 {},
	"scripts/ci/capture_artifact.py":                                                 {},
	"scripts/ci/go_test_events.py":                                                   {},
	"scripts/ci/packages.py":                                                         {},
	"scripts/ci/workflow.py":                                                         {},
	"scripts/ci/sqlite_race_groups.py":                                               {},
	"scripts/ci/relation_shards.py":                                                  {},
	"scripts/ci/worker_parts.py":                                                     {},
	"scripts/ci/platform_policy.py":                                                  {},
	"scripts/ci/relation-product.sh":                                                 {},
	"scripts/ci/postgres-product.sh":                                                 {},
	"scripts/ci/postgres_shards.py":                                                  {},
	"scripts/ci/postgres-core-required.txt":                                          {},
	"scripts/ci/account_database.py":                                                 {},
	"scripts/ci/account-database-owners.txt":                                         {},
	"scripts/ci/runserver_tests.py":                                                  {},
	"scripts/ci/runserver-required.txt":                                              {},
	"scripts/ci/native_suites.py":                                                    {},
	"scripts/ci/native_evidence.py":                                                  {},
	"scripts/ci/darwin-native-required.txt":                                          {},
	"scripts/ci/darwin-native.sh":                                                    {},
	"scripts/ci/darwin_compile.py":                                                   {},
	"scripts/ci/darwin_boundary.py":                                                  {},
	"scripts/ci/project_artifacts.py":                                                {},
	"scripts/ci/github_records.py":                                                   {},
	"scripts/ci/native_receipts.py":                                                  {},
	"scripts/ci/project_reference.py":                                                {},
	"scripts/ci/python_tests.py":                                                     {},
	"scripts/ci/python-portable-modules.txt":                                         {},
	"scripts/ci/relation-required.txt":                                               {},
	"scripts/ci/compile-required.txt":                                                {},
	"scripts/ci/python_semantics.py":                                                 {},
	"scripts/ci/go_object_update.py":                                                 {},
	".github/actions/go-object-update/action.yml":                                    {},
	".github/workflows/ci.yml":                                                       {},
	"Makefile":                                                                       {},

	"conformance/contracts/system-state-manifest.json":          {},
	"examples/article/testdata/postgres/0001_initial.godj.json": {},
	"go.mod": {},
	"go.sum": {},
	"systemstate/testdata/0001_initial.godj.json":             {},
	"systemstate/testdata/0002_identity_transition.godj.json": {},
	"identity/migrations/0001_initial.godj.json":              {},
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
	"internal/projectcheck/createsuperuserprotocol/",
	"internal/firstaccountwire/",
	"internal/firstaccountprotocol/",
	"internal/projectcheck/migrateprotocol/",
	"internal/projectcheck/protocol/",
	"internal/projectcheck/showmigrationsprotocol/",
	"internal/projectcheck/sqlmigrateprotocol/",
	"internal/projectgenerate/protocol/",
	"internal/projectmigration/protocol/",
	"internal/projectspec/",
	"internal/migrationautodetect/",
	"internal/gobuild/",
	"internal/callback/",
	"internal/diagnosticlog/",
	"internal/runservercontrol/",
	"internal/projectwire/",
	"internal/wirejson/",
	"admin/",
	"api/",
	"apps/",
	"auth/",
	"codegen/",
	"crud/",
	"db/",
	"examples/article/",
	"events/",
	"forms/",
	"mail/",
	"migrations/",
	"orm/",
	"project/compatibility/",
	"project/firstaccount/",
	"project/server/",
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
}

var componentSourcePrefixes = []string{"admin/", "identity/account/", "examples/article/", "examples/helpdesk/"}

var conformanceSourcePrefixes = []string{
	"internal/accountstoretest/",
	"internal/testenv/",
	"conformance/cmd/godjcheck/",
	"conformance/internal/protocol/",
	"conformance/internal/attestationio/",
	"conformance/internal/testprocess/",
	"conformance/internal/testfixture/",
	"conformance/internal/relationstate/",
	"conformance/runners/godj/",
	"conformance/systemstate/",
}

// ComputeSourceBinding hashes a fixed repository-relative behavioral source
// inventory. The inventory excludes documentation, reference oracles, fixtures,
// and capture codec fixtures, so those files cannot create a self-reference.
func ComputeSourceBinding(repositoryRoot string) (SourceBinding, error) {
	inventory, err := attestationio.BindSource(repositoryRoot, attestationio.SourcePolicy{
		Name:                      "behavioral source",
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
	if filepath.Ext(path) != ".go" {
		return false
	}
	for _, prefix := range productSourcePrefixes {
		if strings.HasPrefix(path, prefix) {
			return !strings.HasSuffix(path, "_test.go") && !pathComponentExcluded(path)
		}
	}
	for _, prefix := range conformanceSourcePrefixes {
		if !strings.HasPrefix(path, prefix) {
			continue
		}
		if pathComponentExcluded(path) {
			return false
		}
		if !strings.HasSuffix(path, "_test.go") {
			return true
		}
		// The distinct-process restart sentinel is test-owned product code. Its
		// test files therefore belong to the live-attestation source binding.
		return strings.HasPrefix(path, "conformance/systemstate/restart/")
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
	for _, prefix := range productSourcePrefixes {
		if strings.HasPrefix(prefix, directory) {
			return true
		}
		if strings.HasPrefix(directory, prefix) && !pathComponentExcluded(directory+"hidden.go") {
			return true
		}
	}
	for _, prefix := range conformanceSourcePrefixes {
		if strings.HasPrefix(prefix, directory) {
			return true
		}
		if strings.HasPrefix(directory, prefix) && !pathComponentExcluded(directory+"hidden.go") {
			return true
		}
	}
	return false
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
		path == "conformance/systemstate/attestation/testdata"
}

func pathComponentExcluded(path string) bool {
	return strings.Contains(path, "/testdata/") ||
		strings.HasPrefix(path, "conformance/oracles/") ||
		strings.HasPrefix(path, "conformance/fixtures/") ||
		strings.HasPrefix(path, "conformance/systemstate/attestation/testdata/")
}
