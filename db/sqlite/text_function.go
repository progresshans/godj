package sqlite

import (
	"database/sql/driver"
	"errors"
	"slices"
	"unicode/utf8"

	modernsqlite "modernc.org/sqlite"
)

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
