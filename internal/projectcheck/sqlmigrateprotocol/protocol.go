// Package sqlmigrateprotocol defines the private, closed migration-SQL wire
// shared by the global GoDj command and one project-linked runner.
package sqlmigrateprotocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/progresshans/godj/internal/projectcheck/failurecode"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/progresshans/godj/internal/wirejson"
)

const (
	Version         uint64 = 2
	PrivateArgument        = "__godj_project_sqlmigrate_runner_v2"

	MaxRequestBytes       = 16 << 20
	MaxResponseBytes      = 101 << 20
	MaxStatements         = 2_048
	MaxIdentityBytes      = 1 << 20
	MaxIdentityTotalBytes = 2 << 20
	MaxStatementBodyBytes = 16 << 20
	MaxPublicOutputBytes  = MaxStatementBodyBytes + 2*MaxStatements

	maxJSONDepth       = 16
	maxWireObjectKeys  = 64
	maxWireArrayValues = MaxStatements + 1
	maxWireValues      = MaxStatements + 64
)

const (
	CategoryCommand     = "migration_project_command_error"
	CategorySelection   = "migration_project_selection_error"
	CategoryBuild       = "migration_project_build_error"
	CategoryProtocol    = "migration_project_protocol_error"
	CategoryProcess     = "migration_project_process_error"
	CategoryDiscovery   = "migration_definition_discovery_error"
	CategorySource      = "migration_definition_source_error"
	CategoryGraph       = "migration_graph_error"
	CategoryState       = "migration_state_error"
	CategoryCapability  = "migration_capability_error"
	CategoryExecution   = "migration_execution_error"
	CategoryPlan        = "migration_plan_error"
	CategorySQLRender   = "migration_sql_render_error"
	CategorySQLResource = "migration_sql_resource_error"
	CategoryInternal    = "migration_project_internal_error"
)

const (
	CodeInvalidArguments              = "invalid_arguments"
	CodeProjectNotFound               = "project_not_found"
	CodeProjectSearchLimitExceeded    = "project_search_limit_exceeded"
	CodeInvalidProjectDescriptor      = "invalid_project_descriptor"
	CodeProjectDescriptorIncompatible = "project_descriptor_incompatible"
	CodeProjectSelectionFailed        = "project_selection_failed"
	CodeProjectTemporaryStorageFailed = "project_temporary_storage_failed"
	CodeProjectBuildFailed            = "project_build_failed"
	CodeInvalidRequest                = "invalid_project_sqlmigrate_runner_request"
	CodeRunnerFailed                  = "project_sqlmigrate_runner_failed"
	CodeProtocolIncompatible          = "project_sqlmigrate_protocol_incompatible"
	CodeInvalidResponse               = "invalid_project_sqlmigrate_runner_response"
	CodeProjectCanceled               = "project_canceled"
	CodeProjectCleanupFailed          = "project_cleanup_failed"
	CodeProjectInterrupted            = "project_interrupted"
	CodeInvalidProjectSourceConfig    = "invalid_project_source_config"
	CodeInvalidSourceRoot             = "invalid_source_root"
	CodeInvalidSourceEntry            = "invalid_source_entry"
	CodeUnsafeSourceEntry             = "unsafe_source_entry"
	CodeSourceCatalogLimitExceeded    = "source_catalog_limit_exceeded"
	CodeSourceDiscoveryFailed         = "source_discovery_failed"
	CodeSourceReadFailed              = "source_read_failed"
	CodeRendererUnavailable           = "renderer_unavailable"
	CodeRenderFailed                  = "render_failed"
	CodeInvalidRenderedSQL            = "invalid_rendered_sql"
	CodeRenderedSQLResourceLimit      = "rendered_sql_resource_limit"
	CodeProjectInternalError          = "project_internal_error"
)

// Request identifies exactly one literal migration and its direction. Its zero value is
// invalid; zero is an ordinary valid Name and latest is deliberately rejected.
type Request struct {
	App       string
	Name      string
	Backwards bool
}

// Failure is the closed, detail-free failure carried over the private wire.
// CleanupFailed records only a secondary outer cleanup observation.
type Failure struct {
	Category      string
	Code          string
	CleanupFailed bool
}

// Result owns detached semicolon-free statement bodies in operation order.
// A successful empty migration uses a non-nil empty Statements slice.
type Result struct {
	Statements []string
}

// Response is one strict success/failure union.
type Response struct {
	OK      bool
	Result  Result
	Failure Failure
}

// EncodeRequest returns a fresh canonical bounded request document.
func EncodeRequest(request Request) ([]byte, error) {
	if !validRequest(request) {
		return nil, errors.New("project sqlmigrate protocol: invalid request")
	}
	document, err := json.Marshal(struct {
		ProtocolVersion uint64 `json:"protocol_version"`
		Command         string `json:"command"`
		App             string `json:"app"`
		Name            string `json:"name"`
		Backwards       bool   `json:"backwards"`
	}{Version, "migrations.sql", request.App, request.Name, request.Backwards})
	if err != nil {
		return nil, fmt.Errorf("project sqlmigrate protocol: encode request: %w", err)
	}
	if len(document) > MaxRequestBytes {
		return nil, errors.New("project sqlmigrate protocol: request exceeds resource limit")
	}
	return document, nil
}

// ReadRequest reads one bounded request through EOF, or stops immediately once
// one byte beyond the hard limit is retained. Completed malformed input is a
// logical protocol failure; Reader failures remain Go transport errors.
func ReadRequest(reader io.Reader) (Request, Failure, bool, error) {
	if reader == nil {
		return Request{}, Failure{}, false, errors.New("project sqlmigrate protocol: nil request reader")
	}
	document, err := wirejson.Read(reader, MaxRequestBytes, wirejson.StopOnOverflow)
	if err != nil {
		return Request{}, Failure{}, false, fmt.Errorf("project sqlmigrate protocol: read request: %w", err)
	}
	request, failure, failed := parseRequest(document)
	return request, failure, failed, nil
}

// ParseResponse validates a completed private response. Transport failure has
// precedence. Resource overflow is distinguished from malformed framing so an
// over-limit child cannot be misreported as a renderer-shape failure.
func ParseResponse(document []byte, transportOK bool) (Response, Failure, bool) {
	if !transportOK {
		return Response{}, Failure{Category: CategoryProtocol, Code: CodeRunnerFailed}, true
	}
	if len(document) > MaxResponseBytes {
		return resourceResponseFailure()
	}
	object, err := decodeObject(document, MaxResponseBytes)
	if err != nil {
		if errors.Is(err, wirejson.ErrResource) {
			return resourceResponseFailure()
		}
		return invalidResponse()
	}
	versionValue, exists := object["protocol_version"]
	if !exists {
		return invalidResponse()
	}
	version, valid := wirejson.Uint(versionValue, 65_535)
	if !valid {
		return invalidResponse()
	}
	if version != Version {
		return Response{}, Failure{Category: CategoryProtocol, Code: CodeProtocolIncompatible}, true
	}
	status, ok := object["status"].(string)
	if !ok {
		return invalidResponse()
	}
	switch status {
	case "ok":
		if !wirejson.HasKeys(object, "protocol_version", "status", "result") {
			return invalidResponse()
		}
		resultObject, ok := object["result"].(map[string]any)
		if !ok || !wirejson.HasKeys(resultObject, "statements") {
			return invalidResponse()
		}
		wireStatements, ok := resultObject["statements"].([]any)
		if !ok {
			return invalidResponse()
		}
		if len(wireStatements) > MaxStatements {
			return resourceResponseFailure()
		}
		statements := make([]string, len(wireStatements))
		for index, value := range wireStatements {
			statement, ok := value.(string)
			if !ok {
				return invalidResponse()
			}
			statements[index] = statement
		}
		result := Result{Statements: statements}
		resource, semantic := validateResult(result)
		if resource {
			return resourceResponseFailure()
		}
		if !semantic {
			return invalidResponse()
		}
		return Response{OK: true, Result: result}, Failure{}, false
	case "error":
		if !wirejson.HasKeys(object, "protocol_version", "status", "error") {
			return invalidResponse()
		}
		errorObject, ok := object["error"].(map[string]any)
		if !ok || !wirejson.HasKeys(errorObject, "category", "code", "cleanup_failed") {
			return invalidResponse()
		}
		category, categoryOK := errorObject["category"].(string)
		code, codeOK := errorObject["code"].(string)
		cleanupFailed, cleanupOK := errorObject["cleanup_failed"].(bool)
		failure := Failure{Category: category, Code: code, CleanupFailed: cleanupFailed}
		if !categoryOK || !codeOK || !cleanupOK || !IsLinkedFailure(failure) {
			return invalidResponse()
		}
		return Response{Failure: failure}, Failure{}, false
	default:
		return invalidResponse()
	}
}

// EncodeResponse returns canonical bounded private bytes.
func EncodeResponse(response Response) ([]byte, error) {
	var document []byte
	var err error
	if response.OK {
		resource, semantic := validateResult(response.Result)
		if response.Failure != (Failure{}) || resource || !semantic || response.Result.Statements == nil {
			return nil, errors.New("project sqlmigrate protocol: invalid success response")
		}
		document, err = json.Marshal(struct {
			ProtocolVersion uint64 `json:"protocol_version"`
			Status          string `json:"status"`
			Result          struct {
				Statements []string `json:"statements"`
			} `json:"result"`
		}{ProtocolVersion: Version, Status: "ok", Result: struct {
			Statements []string `json:"statements"`
		}{Statements: response.Result.Statements}})
	} else {
		if response.Result.Statements != nil || !IsLinkedFailure(response.Failure) {
			return nil, errors.New("project sqlmigrate protocol: invalid error response")
		}
		document, err = json.Marshal(struct {
			ProtocolVersion uint64 `json:"protocol_version"`
			Status          string `json:"status"`
			Error           struct {
				Category      string `json:"category"`
				Code          string `json:"code"`
				CleanupFailed bool   `json:"cleanup_failed"`
			} `json:"error"`
		}{ProtocolVersion: Version, Status: "error", Error: struct {
			Category      string `json:"category"`
			Code          string `json:"code"`
			CleanupFailed bool   `json:"cleanup_failed"`
		}{response.Failure.Category, response.Failure.Code, response.Failure.CleanupFailed}})
	}
	if err != nil {
		return nil, fmt.Errorf("project sqlmigrate protocol: encode response: %w", err)
	}
	if len(document) > MaxResponseBytes {
		return nil, errors.New("project sqlmigrate protocol: response exceeds resource limit")
	}
	return document, nil
}

// WriteResponse encodes and performs exactly one complete write attempt.
func WriteResponse(writer io.Writer, response Response) error {
	if writer == nil {
		return errors.New("project sqlmigrate protocol: nil response writer")
	}
	document, err := EncodeResponse(response)
	if err != nil {
		return err
	}
	written, err := writer.Write(document)
	if err != nil {
		return fmt.Errorf("project sqlmigrate protocol: write response: %w", err)
	}
	if written != len(document) {
		return fmt.Errorf("project sqlmigrate protocol: write response: %w", io.ErrShortWrite)
	}
	return nil
}

// ExitCode maps only closed public taxonomy values.
func ExitCode(failure Failure) (int, bool) {
	switch failure.Category {
	case failurecode.CategoryCompatibility:
		return failurecode.Compatibility(failure.Code)
	case CategoryCommand:
		return failurecode.Exact(failure.Code, 2, CodeInvalidArguments)
	case CategorySelection:
		return failurecode.Selection(failure.Code, 3)
	case CategoryBuild:
		return failurecode.Exact(failure.Code, 3, CodeProjectTemporaryStorageFailed, CodeProjectBuildFailed)
	case CategoryProtocol:
		return failurecode.Exact(failure.Code, 3, CodeInvalidRequest, CodeRunnerFailed, CodeProtocolIncompatible, CodeInvalidResponse)
	case CategoryProcess:
		return failurecode.Process(failure.Code)
	case CategoryDiscovery:
		return failurecode.Discovery(failure.Code)
	case CategorySource:
		return failurecode.Source(failure.Code)
	case CategoryGraph:
		return failurecode.Graph(failure.Code)
	case CategoryState:
		return failurecode.Exact(failure.Code, 1, "invalid_state")
	case CategoryCapability:
		return failurecode.Exact(failure.Code, 1, "unsupported_operation")
	case CategoryExecution:
		return failurecode.Exact(failure.Code, 3, "operation_failed")
	case CategoryPlan:
		return failurecode.Exact(failure.Code, 1, "invalid_target", "target_not_found", "invalid_execution_plan", "mixed_directions", "irreversible_data_operation", "irreversible_sql_operation")
	case CategorySQLRender:
		return failurecode.Exact(failure.Code, 3, CodeRendererUnavailable, CodeRenderFailed, CodeInvalidRenderedSQL)
	case CategorySQLResource:
		return failurecode.Exact(failure.Code, 1, CodeRenderedSQLResourceLimit)
	case CategoryInternal:
		return failurecode.Exact(failure.Code, 3, CodeProjectInternalError)
	}
	return 0, false
}

// IsLinkedFailure reports whether the project runner may emit failure.
func IsLinkedFailure(failure Failure) bool {
	if _, ok := ExitCode(failure); !ok {
		return false
	}
	switch failure.Category {
	case CategoryCommand, CategorySelection, CategoryBuild, CategoryProcess, failurecode.CategoryCompatibility:
		return false
	case CategoryProtocol:
		return !failure.CleanupFailed && (failure.Code == CodeInvalidRequest || failure.Code == CodeProtocolIncompatible)
	default:
		return !failure.CleanupFailed
	}
}

// ValidateResult repeats the private trust-boundary resource and semantic
// checks without serializing. It is used before terminal public formatting.
func ValidateResult(result Result) error {
	resource, semantic := validateResult(result)
	if resource {
		return errors.New("project sqlmigrate protocol: result exceeds resource limit")
	}
	if !semantic || result.Statements == nil {
		return errors.New("project sqlmigrate protocol: result is invalid")
	}
	return nil
}

func parseRequest(document []byte) (Request, Failure, bool) {
	object, err := decodeObject(document, MaxRequestBytes)
	if err != nil {
		return invalidRequest()
	}
	versionValue, exists := object["protocol_version"]
	if !exists {
		return invalidRequest()
	}
	version, valid := wirejson.Uint(versionValue, 65_535)
	if !valid {
		return invalidRequest()
	}
	if version != Version {
		return Request{}, Failure{Category: CategoryProtocol, Code: CodeProtocolIncompatible}, true
	}
	if !wirejson.HasKeys(object, "protocol_version", "command", "app", "name", "backwards") || object["command"] != "migrations.sql" {
		return invalidRequest()
	}
	app, appOK := object["app"].(string)
	name, nameOK := object["name"].(string)
	backwards, directionOK := object["backwards"].(bool)
	request := Request{App: app, Name: name, Backwards: backwards}
	if !appOK || !nameOK || !directionOK || !validRequest(request) {
		return invalidRequest()
	}
	return request, Failure{}, false
}

func validRequest(request Request) bool {
	return validApp(request.App) && validName(request.Name) && len(request.App)+len(request.Name) <= MaxIdentityTotalBytes
}

func validApp(value string) bool {
	if value == "" || len(value) > MaxIdentityBytes || !utf8.ValidString(value) {
		return false
	}
	for index := range value {
		character := value[index]
		if index == 0 {
			if (character < 'a' || character > 'z') && character != '_' {
				return false
			}
			continue
		}
		if (character < 'a' || character > 'z') && (character < '0' || character > '9') && character != '_' {
			return false
		}
	}
	return true
}

func validName(value string) bool {
	return value != "" && value != "latest" && len(value) <= MaxIdentityBytes && utf8.ValidString(value) && !strings.HasPrefix(value, "-")
}

func validateResult(result Result) (resource, semantic bool) {
	if len(result.Statements) > MaxStatements {
		return true, false
	}
	total := 0
	for _, body := range result.Statements {
		if len(body) > MaxStatementBodyBytes-total {
			return true, false
		}
		total += len(body)
	}
	for _, body := range result.Statements {
		if !validStatementBody(body) {
			return false, false
		}
	}
	return false, true
}

func validStatementBody(body string) bool {
	if body == "" || !utf8.ValidString(body) || strings.ContainsRune(body, ';') {
		return false
	}
	if asciiWhitespace(body[0]) || asciiWhitespace(body[len(body)-1]) {
		return false
	}
	for _, character := range body {
		if character != '\n' && unicode.IsControl(character) {
			return false
		}
	}
	return true
}

func asciiWhitespace(value byte) bool {
	switch value {
	case ' ', '\t', '\n', '\v', '\f', '\r':
		return true
	default:
		return false
	}
}

func invalidRequest() (Request, Failure, bool) {
	return Request{}, Failure{Category: CategoryProtocol, Code: CodeInvalidRequest}, true
}

func invalidResponse() (Response, Failure, bool) {
	return Response{}, Failure{Category: CategoryProtocol, Code: CodeInvalidResponse}, true
}

func resourceResponseFailure() (Response, Failure, bool) {
	return Response{}, Failure{Category: CategorySQLResource, Code: CodeRenderedSQLResourceLimit}, true
}

func decodeObject(document []byte, maximum int) (map[string]any, error) {
	return wirejson.DecodeObject(document, wirejson.Limits{Bytes: maximum, ValueDepth: maxJSONDepth, Values: maxWireValues, ObjectKeys: maxWireObjectKeys, ArrayValues: maxWireArrayValues})
}
