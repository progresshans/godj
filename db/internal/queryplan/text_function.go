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
	case query.FunctionConcat:
		return "CONCAT"
	case query.FunctionStrIndex:
		return "STRPOS"
	case query.FunctionReplace:
		return "REPLACE"
	case query.FunctionSubstr:
		return "SUBSTR"
	case query.FunctionLeft:
		return "LEFT"
	case query.FunctionRight:
		return "RIGHT"
	case query.FunctionRepeat:
		return "REPEAT"
	case query.FunctionLPad:
		return "LPAD"
	case query.FunctionRPad:
		return "RPAD"
	default:
		return ""
	}
}

// TextFunctionSQL receives validated operands, with any backend casts or
// physical domain checks applied. Each SQL operand occurs once.
func TextFunctionSQL(function query.FunctionKind, name string, operands []string) (string, error) {
	if err := function.ValidateArity(len(operands)); err != nil {
		return "", err
	}
	if function == query.FunctionConcat {
		return concatSQL(operands)
	}
	switch len(operands) {
	case 1:
		return ScalarSQL(name, "(", operands[0], ")")
	case 2:
		if function == query.FunctionReplace {
			return ScalarSQL(name, "(", operands[0], ", ", operands[1], ", '')")
		}
		return ScalarSQL(name, "(", operands[0], ", ", operands[1], ")")
	default:
		return ScalarSQL(name, "(", operands[0], ", ", operands[1], ", ", operands[2], ")")
	}
}

// Balance the immutable text concatenations so a wide Concat stays within
// backend parser depth and function-argument limits. NULL contributes no text.
func concatSQL(operands []string) (string, error) {
	if len(operands) == 1 {
		return ScalarSQL("COALESCE(", operands[0], ", '')")
	}
	middle := len(operands) / 2
	left, err := concatSQL(operands[:middle])
	if err != nil {
		return "", err
	}
	right, err := concatSQL(operands[middle:])
	if err != nil {
		return "", err
	}
	return ScalarSQL("(", left, " || ", right, ")")
}
