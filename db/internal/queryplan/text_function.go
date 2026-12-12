package queryplan

import "github.com/progresshans/godj/query"

// TextFunctionName maps the closed AST vocabulary to built-in SQL names.
// A backend that needs a different implementation can handle that operation first.
func TextFunctionName(function query.FunctionKind) string {
	switch function {
	case query.FunctionLength:
		return "LENGTH"
	case query.FunctionLower:
		return "LOWER"
	case query.FunctionUpper:
		return "UPPER"
	case query.FunctionTrim:
		return "TRIM"
	case query.FunctionLTrim:
		return "LTRIM"
	case query.FunctionRTrim:
		return "RTRIM"
	case query.FunctionReverse:
		return "REVERSE"
	default:
		return ""
	}
}
