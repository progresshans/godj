package sqlite

import (
	"database/sql/driver"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/progresshans/godj/query"
	modernsqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var errTextExpansion = errors.New("godj: repeated or padded text exceeds the UTF-8 byte limit")

// The callback consumes the driver's borrowed strings, including embedded NUL,
// in one invocation. Validate physical types even when another operand is NULL.
func sqliteTextExpansion(kind query.FunctionKind) *modernsqlite.FunctionImpl {
	arity := 3
	if kind == query.FunctionRepeat {
		arity = 2
	}
	return &modernsqlite.FunctionImpl{
		NArgs: int32(arity), Deterministic: true, VolatileArgs: true,
		Scalar: func(_ *modernsqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			if len(args) != arity {
				return nil, errTextOperand
			}
			null := false
			for i, v := range args {
				if v == nil {
					null = true
					continue
				}
				if i == 1 {
					if _, ok := v.(int64); !ok {
						return nil, errors.New(invalidIntegerExpression)
					}
				} else if text, ok := v.(string); !ok || !utf8.ValidString(text) {
					return nil, errTextOperand
				}
			}
			if null {
				return nil, nil
			}
			// Go constructs the result before SQLite sees it. Reject impossible
			// sizes before allocating, using the linked engine's hard limit.
			// SQLite enforces any lower connection limit on the returned value.
			text, n := args[0].(string), args[1].(int64)
			if kind == query.FunctionRepeat {
				return repeatText(text, n, sqlite3.SQLITE_MAX_LENGTH)
			}
			return padText(text, n, args[2].(string), kind == query.FunctionLPad, sqlite3.SQLITE_MAX_LENGTH)
		},
	}
}

func repeatText(text string, count int64, budget int) (string, error) {
	if count <= 0 || text == "" {
		return "", nil
	}
	if count > int64(budget/len(text)) {
		return "", errTextExpansion
	}
	// strings.Repeat can return its input for count == 1.
	if count == 1 {
		return strings.Clone(text), nil
	}
	return strings.Repeat(text, int(count)), nil
}

func textPrefix(value string, count int64) string {
	for index := range value {
		if count == 0 {
			return value[:index]
		}
		count--
	}
	return value
}

func padText(text string, width int64, fill string, left bool, budget int) (string, error) {
	size := int64(utf8.RuneCountInString(text))
	if width < 0 {
		// A negative SQL expression follows Django's SQLite prefix slice,
		// including MinInt64. Do not negate the width.
		width = max(0, size+width)
	}
	if width <= size || fill == "" {
		prefix := textPrefix(text, width)
		if len(prefix) > budget {
			return "", errTextExpansion
		}
		return strings.Clone(prefix), nil
	}
	if width > int64(budget) || len(text) > budget {
		return "", errTextExpansion
	}
	remaining := width - size
	length := int64(utf8.RuneCountInString(fill))
	copies := remaining / length
	partial := textPrefix(fill, remaining%length)
	room := budget - len(text)
	if len(partial) > room || copies > int64((room-len(partial))/len(fill)) {
		return "", errTextExpansion
	}
	// Size the final allocation exactly. No intermediate repeated fill is needed.
	var result strings.Builder
	result.Grow(len(text) + int(copies)*len(fill) + len(partial))
	if !left {
		result.WriteString(text)
	}
	for range copies {
		result.WriteString(fill)
	}
	result.WriteString(partial)
	if left {
		result.WriteString(text)
	}
	return result.String(), nil
}
