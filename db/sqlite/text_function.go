package sqlite

import (
	"database/sql/driver"
	"errors"
	"slices"
	"unicode/utf8"

	"github.com/progresshans/godj/db/internal/queryplan"
	"github.com/progresshans/godj/query"
	modernsqlite "modernc.org/sqlite"
)

func compileSQLiteText(function query.FunctionKind, name string, inputs []query.ScalarExpression, arguments queryplan.FunctionOperands) (string, error) {
	operands := arguments.SQL
	switch function {
	case query.FunctionRepeat, query.FunctionLPad, query.FunctionRPad:
		// The length-aware callbacks validate both TEXT operands themselves.
		if function != query.FunctionRepeat && len(operands) == 2 {
			operands = append(operands, "' '")
		}
		return queryplan.TextFunctionSQL(function, "godj_"+name, operands)
	}
	for index, input := range inputs {
		if input.ResultKind() == query.FieldString {
			checked, err := queryplan.ScalarSQL("godj_text_operand(", operands[index], ")")
			if err != nil {
				return "", err
			}
			operands[index] = checked
		}
	}
	switch function {
	case query.FunctionStrIndex:
		name = "INSTR"
	case query.FunctionLeft:
		return queryplan.ScalarSQL("SUBSTR(", operands[0], ", 1, ", operands[1], ")")
	case query.FunctionRight:
		// Django's SQLite form is substr(text, -width, width), including
		// zero, negative widths and embedded NUL. The second width stays in
		// the original aggregate scope and gets its own bound placeholders.
		width, err := arguments.Repeat(1)
		if err != nil {
			return "", err
		}
		return queryplan.ScalarSQL("SUBSTR(", operands[0], ", -(", operands[1], "), ", width, ")")
	}
	return queryplan.TextFunctionSQL(function, name, operands)
}

var errTextOperand = errors.New("godj: text function requires valid UTF-8 TEXT")

// The length-aware SQLite callback preserves embedded NULs. Each transform
// returns an owned string before the driver's argument view expires.
func sqliteTextFunction(transform func(string) string) *modernsqlite.FunctionImpl {
	return &modernsqlite.FunctionImpl{
		NArgs: 1, Deterministic: true, VolatileArgs: true,
		Scalar: func(_ *modernsqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			if len(args) != 1 {
				return nil, errTextOperand
			}
			if args[0] == nil {
				return nil, nil
			}
			value, ok := args[0].(string)
			if !ok || !utf8.ValidString(value) {
				return nil, errTextOperand
			}
			return transform(value), nil
		},
	}
}

func reverseSQLiteText(text string) string {
	characters := []rune(text)
	slices.Reverse(characters)
	return string(characters)
}
