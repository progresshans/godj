//go:build darwin || linux

package projectcheck

import (
	"bytes"
	"path"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type commandArguments struct {
	explicitDescriptor string
}

type projectDescriptor struct {
	formatVersion        uint16
	packagePath          string
	runserverPackagePath string
	commandsPackagePath  string
}

func parseArguments(argv []string) (commandArguments, *Failure) {
	if len(argv) == 2 && argv[0] == "migrations" && argv[1] == "check" {
		return commandArguments{}, nil
	}
	if len(argv) == 4 && argv[0] == "migrations" && argv[1] == "check" && argv[2] == "--project" && argv[3] != "" {
		return commandArguments{explicitDescriptor: argv[3]}, nil
	}
	primary := failure("migration_project_command_error", "invalid_arguments")
	return commandArguments{}, &primary
}

type descriptorDocument struct {
	FormatVersion *uint16 `toml:"format_version"`
	Project       struct {
		Package   string  `toml:"package"`
		Runserver *string `toml:"runserver_package"`
		Commands  *string `toml:"commands_package"`
	} `toml:"project"`
}

func parseProjectDescriptor(document []byte) (projectDescriptor, *Failure) {
	invalid := failure("migration_project_selection_error", "invalid_project_descriptor")
	if len(document) == 0 || len(document) > maxDescriptorBytes {
		return projectDescriptor{}, &invalid
	}
	var config descriptorDocument
	if err := toml.NewDecoder(bytes.NewReader(document)).DisallowUnknownFields().Decode(&config); err != nil {
		return projectDescriptor{}, &invalid
	}
	if config.FormatVersion == nil || !validProjectPackage(config.Project.Package) || !exactDescriptorKeys(document) {
		return projectDescriptor{}, &invalid
	}
	result := projectDescriptor{formatVersion: *config.FormatVersion, packagePath: config.Project.Package}
	if pkg := config.Project.Runserver; pkg != nil {
		if !validProjectPackage(*pkg) || *pkg == result.packagePath {
			return projectDescriptor{}, &invalid
		}
		result.runserverPackagePath = *pkg
	}
	if pkg := config.Project.Commands; pkg != nil {
		if !validProjectPackage(*pkg) || *pkg == result.packagePath || *pkg == result.runserverPackagePath {
			return projectDescriptor{}, &invalid
		}
		result.commandsPackagePath = *pkg
	}
	if result.formatVersion != 1 {
		primary := failure("migration_project_selection_error", "project_descriptor_incompatible")
		return projectDescriptor{}, &primary
	}
	return result, nil
}

// go-toml also matches tagged struct fields case-insensitively. Inspect
// decoded TOML keys to enforce the descriptor's case-sensitive schema.
func exactDescriptorKeys(document []byte) bool {
	var root map[string]any
	if err := toml.Unmarshal(document, &root); err != nil || len(root) != 2 || root["format_version"] == nil {
		return false
	}
	project, ok := root["project"].(map[string]any)
	if !ok {
		return false
	}
	for key := range project {
		switch key {
		case "package", "runserver_package", "commands_package":
		default:
			return false
		}
	}
	return true
}

func validProjectPackage(value string) bool {
	if !strings.HasPrefix(value, "./") || len(value) == 2 {
		return false
	}
	remainder := value[2:]
	if path.Clean(remainder) != remainder || strings.Contains(remainder, "...") || strings.HasSuffix(remainder, ".go") || strings.ContainsAny(remainder, "\\\x00*?[]{}") {
		return false
	}
	for i := 0; i < len(remainder); i++ {
		if remainder[i] < 0x21 || remainder[i] > 0x7e || remainder[i] == '"' {
			return false
		}
	}
	for _, segment := range strings.Split(remainder, "/") {
		if segment == "" || segment == "." || segment == ".." || segment == "..." {
			return false
		}
	}
	return true
}
