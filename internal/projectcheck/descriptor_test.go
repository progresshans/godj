//go:build darwin || linux

package projectcheck

import (
	"strings"
	"testing"

	"github.com/progresshans/godj/internal/projectcheck/protocol"
)

func TestArgumentsAndDescriptorAreClosed(t *testing.T) {
	t.Parallel()
	for _, valid := range [][]string{
		{"migrations", "check"},
		{"migrations", "check", "--project", "godj.toml"},
	} {
		if _, primary := parseArguments(valid); primary != nil {
			t.Fatalf("parseArguments(%q) = %+v", valid, primary)
		}
	}
	for _, invalid := range [][]string{
		nil,
		{"check", "migrations"},
		{"--project", "godj.toml", "migrations", "check"},
		{"migrations", "check", "--project=godj.toml"},
		{"migrations", "check", "--project"},
		{"migrations", "check", "--project", ""},
		{"migrations", "check", "--project", "godj.toml", "--project", "other.toml"},
		{"migrations", "check", "extra"},
	} {
		_, primary := parseArguments(invalid)
		if primary == nil || primary.Category != protocol.CategoryCommand || primary.Code != protocol.CodeInvalidArguments {
			t.Fatalf("parseArguments(%q) = %+v", invalid, primary)
		}
	}

	valid := []byte("format_version = 1\n\n[project]\npackage = \"./cmd/site\"\n")
	parsed, primary := parseProjectDescriptor(valid)
	if primary != nil || parsed.packagePath != "./cmd/site" || parsed.runserverPackagePath != "" || parsed.formatVersion != 1 {
		t.Fatalf("valid descriptor = %+v, %+v", parsed, primary)
	}
	withRunserver := []byte("format_version = 1\n[project]\npackage = \"./cmd/projectrunner\"\nrunserver_package = \"./cmd/site\"\n")
	parsed, primary = parseProjectDescriptor(withRunserver)
	if primary != nil || parsed.packagePath != "./cmd/projectrunner" || parsed.runserverPackagePath != "./cmd/site" || parsed.formatVersion != 1 {
		t.Fatalf("valid runserver descriptor = %+v, %+v", parsed, primary)
	}
	crlf := []byte("# comment\r\nformat_version\t=\t1\r\n[project]\r\npackage = \"./cmd/site\"\r\n")
	if _, primary := parseProjectDescriptor(crlf); primary != nil {
		t.Fatalf("valid CRLF descriptor = %+v", primary)
	}
	crlfWithRunserver := []byte("format_version = 1\r\n[project]\r\npackage = \"./cmd/projectrunner\"\r\n# optional capability\r\nrunserver_package = \"./cmd/site\"\r\n")
	if parsed, primary := parseProjectDescriptor(crlfWithRunserver); primary != nil || parsed.runserverPackagePath != "./cmd/site" {
		t.Fatalf("valid CRLF runserver descriptor = %+v, %+v", parsed, primary)
	}

	for _, document := range [][]byte{
		[]byte("format_version = 1\n[project]\npackage = \"./cmd/site\""),
		[]byte("format_version = 1\r\n[project]\npackage = \"./cmd/site\"\n"),
		[]byte("format_version = 1 # inline\n[project]\npackage = \"./cmd/site\"\n"),
		[]byte("format_version = 1\n[project]\nrunserver_package = \"./cmd/site\"\npackage = \"./cmd/projectrunner\"\n"),
		[]byte("# 한글\nformat_version = 1 # 도구\n[project]\ncommands_package = './cmd/commands'\npackage = './cmd/runner'\nrunserver_package = './cmd/site'"),
		[]byte("format_version=1\nproject.package='./cmd/site'"),
		[]byte("format_version=1\n[project]\npackage='./ok'\ncommands_package='./app'\nrunserver_package='./app'"),
	} {
		if _, primary := parseProjectDescriptor(document); primary != nil {
			t.Fatalf("valid TOML %q: %+v", document, primary)
		}
	}

	invalidDocuments := [][]byte{
		{},
		[]byte("format_version=1\n[project]"),
		[]byte("[project]\npackage='./ok'"),
		[]byte("format_version=1\n[Project]\npackage='./ok'"),
		[]byte("FORMAT_VERSION=1\n[project]\npackage='./ok'"),
		[]byte("format_version=1\n[project]\nPackage='./ok'"),
		[]byte("format_version=1\n[project]\npackage='./ok'\ncommands_package=''"),
		[]byte("format_version=1\n[project]\npackage='./ok'\ncommands_package='./../bad'"),
		[]byte("format_version=1\n[project]\npackage='./ok'\ncommands_package='./ok'\nrunserver_package='./app'"),
		[]byte("format_version=1\n[project]\npackage='./ok'\n[unknown]"),
		[]byte("format_version=1\n[project]\npackage='./ok'\n#" + strings.Repeat(" ", maxDescriptorBytes)),
		[]byte("format_version = 01\n[project]\npackage = \"./cmd/site\"\n"),
		[]byte("format_version = 1\n[project]\npackage = \"cmd/site\"\n"),
		[]byte("format_version = 1\n[project]\npackage = \"./a]b\"\n"),
		[]byte("format_version = 1\n[project]\npackage = \"./a{b\"\n"),
		[]byte("format_version = 1\n[project]\npackage = \"./a}b\"\n"),
		[]byte("format_version = 1\n[project]\npackage = \"./cmd/projectrunner\"\nunknown = \"./cmd/site\"\n"),
		[]byte("format_version = 1\n[project]\npackage = \"./cmd/projectrunner\"\npackage = \"./cmd/site\"\n"),
		[]byte("format_version = 1\n[project]\npackage = \"./cmd/projectrunner\"\nrunserver_package = \"./cmd/site\"\nrunserver_package = \"./cmd/other\"\n"),
		[]byte("format_version = 1\n[project]\npackage = \"./cmd/site\"\nrunserver_package = \"./cmd/site\"\n"),
		[]byte("format_version = 1\n[project]\npackage = \"./cmd/projectrunner\"\nrunserver_package = \"cmd/site\"\n"),
		[]byte("format_version = 1\n[project]\npackage = \"./cmd/projectrunner\"\nrunserver_package = \"\"\n"),
		[]byte("format_version = 1\n[project]\npackage = \"./cmd/site\"\nrunserver_package = \"./cmd/site...\"\n"),
		[]byte("format_version = 1\n[project]\npackage = \"./cmd/projectrunner/main.go\"\nrunserver_package = \"./cmd/site\"\n"),
		[]byte("format_version = 1\n[project]\npackage = \"./cmd/projectrunner\"\nrunserver_package = \"./cmd/site/main.go\"\n"),
	}
	for _, document := range invalidDocuments {
		_, primary := parseProjectDescriptor(document)
		if primary == nil || primary.Code != protocol.CodeInvalidProjectDescriptor {
			t.Fatalf("invalid descriptor %q = %+v", document, primary)
		}
	}
	incompatible := []byte("format_version = 2\n[project]\npackage = \"./cmd/site\"\n")
	if _, primary := parseProjectDescriptor(incompatible); primary == nil || primary.Code != protocol.CodeProjectDescriptorIncompatible {
		t.Fatalf("incompatible descriptor = %+v", primary)
	}
	incompatibleWithRunserver := []byte("format_version = 2\n[project]\npackage = \"./cmd/projectrunner\"\nrunserver_package = \"./cmd/site\"\n")
	if _, primary := parseProjectDescriptor(incompatibleWithRunserver); primary == nil || primary.Code != protocol.CodeProjectDescriptorIncompatible {
		t.Fatalf("incompatible runserver descriptor = %+v", primary)
	}
	incompatibleAndInvalid := []byte("format_version = 2\n[project]\npackage = \"cmd/site\"\n")
	if _, primary := parseProjectDescriptor(incompatibleAndInvalid); primary == nil || primary.Code != protocol.CodeInvalidProjectDescriptor {
		t.Fatalf("incompatible and invalid descriptor = %+v", primary)
	}
}

func TestGlobalFailureTaxonomyIsProtocolOwned(t *testing.T) {
	t.Parallel()
	pairs := []protocol.Failure{
		{Category: protocol.CategoryCommand, Code: protocol.CodeInvalidArguments},
		{Category: protocol.CategorySelection, Code: protocol.CodeProjectNotFound},
		{Category: protocol.CategoryBuild, Code: protocol.CodeProjectBuildFailed},
		{Category: protocol.CategoryProtocol, Code: protocol.CodeInvalidProjectRunnerResponse},
		{Category: protocol.CategoryProcess, Code: protocol.CodeProjectInterrupted},
		{Category: protocol.CategoryDiscovery, Code: protocol.CodeUnsafeSourceEntry},
		{Category: protocol.CategorySource, Code: "invalid_definition_document"},
		{Category: protocol.CategoryGraph, Code: "dependency_cycle"},
	}
	for _, pair := range pairs {
		actual := failure(pair.Category, pair.Code)
		if actual != pair {
			t.Fatalf("failure(%+v) = %+v", pair, actual)
		}
		if _, ok := protocol.ExitCode(actual); !ok {
			t.Fatalf("protocol rejected %+v", actual)
		}
	}
	if actual := failure("invented", "invented"); actual.Category != protocol.CategoryInternal || actual.Code != protocol.CodeProjectInternalError {
		t.Fatalf("unknown pair = %+v", actual)
	}
}

func TestDescriptorParserIsPanicFreeForArbitraryBytes(t *testing.T) {
	t.Parallel()
	for value := 0; value <= 255; value++ {
		document := []byte{byte(value), 0xff, '\r', '\n', byte(255 - value), '\n'}
		_, _ = parseProjectDescriptor(document)
	}
	oversized := make([]byte, maxDescriptorBytes+1)
	for index := range oversized {
		oversized[index] = byte(index)
	}
	_, _ = parseProjectDescriptor(oversized)
}
