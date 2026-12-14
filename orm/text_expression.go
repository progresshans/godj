package orm

import (
	"github.com/progresshans/godj/query"
	"github.com/progresshans/godj/timezone"
)

// TextExpression composes character operations over a model-bound field,
// literal, annotation or selected result. Concat treats NULL as empty.
type TextExpression[M any] struct{ ScalarExpression[M, string] }

func Text[M any](operand ScalarOperand[M, string]) TextExpression[M] {
	return TextExpression[M]{Scalar(operand)}
}

// Length counts characters according to the database text domain. SQLite
// stops at the first embedded NUL; PostgreSQL text cannot store NUL.
func (value TextExpression[M]) Length() NumericExpression[M, int64] {
	return NumericExpression[M, int64]{functionOperand[M, int64](query.FunctionLength, value)}
}

// Lower and Upper use the native database case mapping and collation.
func (value TextExpression[M]) Lower() TextExpression[M] { return value.transform(query.FunctionLower) }
func (value TextExpression[M]) Upper() TextExpression[M] { return value.transform(query.FunctionUpper) }

// Trim, LTrim and RTrim remove the ordinary space character from both ends,
// the left end or the right end, respectively.
func (value TextExpression[M]) Trim() TextExpression[M]  { return value.transform(query.FunctionTrim) }
func (value TextExpression[M]) LTrim() TextExpression[M] { return value.transform(query.FunctionLTrim) }
func (value TextExpression[M]) RTrim() TextExpression[M] { return value.transform(query.FunctionRTrim) }

// Reverse reverses Unicode code points, including individual combining marks.
func (value TextExpression[M]) Reverse() TextExpression[M] {
	return value.transform(query.FunctionReverse)
}

// Concat joins the receiver and every following text operand, in order.
func (value TextExpression[M]) Concat(next ScalarOperand[M, string], more ...ScalarOperand[M, string]) TextExpression[M] {
	return TextExpression[M]{textFunction[M, string](value, query.FunctionConcat, next, more)}
}

// StrIndex returns the one-based position of the first match, or zero for no match.
func (value TextExpression[M]) StrIndex(needle ScalarOperand[M, string]) NumericExpression[M, int64] {
	return NumericExpression[M, int64]{textFunction[M, int64](value, query.FunctionStrIndex, needle, nil)}
}

// Replace substitutes every match. Omitting the replacement removes matches.
func (value TextExpression[M]) Replace(old ScalarOperand[M, string], replacement ...ScalarOperand[M, string]) TextExpression[M] {
	return TextExpression[M]{textFunction[M, string](value, query.FunctionReplace, old, replacement)}
}

// Substr starts at a one-based character position. Omitting length selects
// the rest of the text. Zero and negative expressions follow the database.
func (value TextExpression[M]) Substr(start ScalarOperand[M, int64], length ...ScalarOperand[M, int64]) TextExpression[M] {
	return TextExpression[M]{textFunction[M, string](value, query.FunctionSubstr, start, length)}
}

func (value TextExpression[M]) Left(length ScalarOperand[M, int64]) TextExpression[M] {
	return TextExpression[M]{textFunction[M, string](value, query.FunctionLeft, length, nil)}
}

func (value TextExpression[M]) Right(length ScalarOperand[M, int64]) TextExpression[M] {
	return TextExpression[M]{textFunction[M, string](value, query.FunctionRight, length, nil)}
}

// Repeat repeats the text count times. A zero count produces the empty string.
// Repeat, LPad and RPad follow the backend's size limits. Validate counts
// and widths from untrusted input against the application's resource budget.
func (value TextExpression[M]) Repeat(count ScalarOperand[M, int64]) TextExpression[M] {
	return TextExpression[M]{textFunction[M, string](value, query.FunctionRepeat, count, nil)}
}

// LPad pads on the left to width code points. Omit fill to use a space.
// A shorter width keeps the leftmost characters of the original text.
func (value TextExpression[M]) LPad(width ScalarOperand[M, int64], fill ...ScalarOperand[M, string]) TextExpression[M] {
	return TextExpression[M]{composedText[M, string](value, query.FunctionLPad, width, fill)}
}

// RPad is the right-padding counterpart of LPad.
func (value TextExpression[M]) RPad(width ScalarOperand[M, int64], fill ...ScalarOperand[M, string]) TextExpression[M] {
	return TextExpression[M]{composedText[M, string](value, query.FunctionRPad, width, fill)}
}

func textFunction[M, R, A any](value TextExpression[M], kind query.FunctionKind, first ScalarOperand[M, A], rest []ScalarOperand[M, A]) ScalarExpression[M, R] {
	return composedText[M, R](value, kind, first, rest)
}

// A padding width and its optional fill have different domains.
func composedText[M, R, A, B any](value TextExpression[M], kind query.FunctionKind, first ScalarOperand[M, A], rest []ScalarOperand[M, B]) ScalarExpression[M, R] {
	if err := kind.ValidateArity(2 + len(rest)); err != nil {
		return ScalarExpression[M, R]{err: err}
	}
	source, err := operandExpression[M, string](value)
	if err != nil {
		return ScalarExpression[M, R]{err: err}
	}
	second, err := operandExpression(first)
	if err != nil {
		return ScalarExpression[M, R]{err: err}
	}
	inputs := make([]query.ScalarExpression, 2, 2+len(rest))
	inputs[0], inputs[1] = source, second
	for _, operand := range rest {
		argument, err := operandExpression(operand)
		if err != nil {
			return ScalarExpression[M, R]{err: err}
		}
		inputs = append(inputs, argument)
	}
	return typedFunctionResult[M, R](query.FunctionExpression(kind, inputs...))
}

func (value TextExpression[M]) transform(kind query.FunctionKind) TextExpression[M] {
	return TextExpression[M]{functionOperand[M, string](kind, value)}
}

func (value TextExpression[M]) scalarOrderedField(_ M, _ string, kind query.ResultExpressionKind) (query.ResultExpression, func() scalarCell[Optional[string]], error) {
	return orderedScalarAggregate(value, kind)
}

// Dynamic text functions resolve the operand against the source or result
// scope at binding and use the same signatures as TextExpression.
func (value DynamicExpression) Length() DynamicExpression {
	return value.unaryFunction(query.FunctionLength)
}
func (value DynamicExpression) Lower() DynamicExpression {
	return value.unaryFunction(query.FunctionLower)
}
func (value DynamicExpression) Upper() DynamicExpression {
	return value.unaryFunction(query.FunctionUpper)
}
func (value DynamicExpression) Trim() DynamicExpression {
	return value.unaryFunction(query.FunctionTrim)
}
func (value DynamicExpression) LTrim() DynamicExpression {
	return value.unaryFunction(query.FunctionLTrim)
}
func (value DynamicExpression) RTrim() DynamicExpression {
	return value.unaryFunction(query.FunctionRTrim)
}
func (value DynamicExpression) Reverse() DynamicExpression {
	return value.unaryFunction(query.FunctionReverse)
}

func (value DynamicExpression) Concat(next any, more ...any) DynamicExpression {
	return value.textFunction(query.FunctionConcat, next, more)
}
func (value DynamicExpression) StrIndex(needle any) DynamicExpression {
	return value.textFunction(query.FunctionStrIndex, needle, nil)
}
func (value DynamicExpression) Replace(old any, replacement ...any) DynamicExpression {
	return value.textFunction(query.FunctionReplace, old, replacement)
}
func (value DynamicExpression) Substr(start any, length ...any) DynamicExpression {
	return value.textFunction(query.FunctionSubstr, textPosition(start), length)
}
func (value DynamicExpression) Left(length any) DynamicExpression {
	return value.textFunction(query.FunctionLeft, textPosition(length), nil)
}
func (value DynamicExpression) Right(length any) DynamicExpression {
	return value.textFunction(query.FunctionRight, textPosition(length), nil)
}

func (value DynamicExpression) Repeat(count any) DynamicExpression {
	return value.textFunction(query.FunctionRepeat, textSize(count), nil)
}
func (value DynamicExpression) LPad(width any, fill ...any) DynamicExpression {
	return value.textFunction(query.FunctionLPad, textSize(width), fill)
}
func (value DynamicExpression) RPad(width any, fill ...any) DynamicExpression {
	return value.textFunction(query.FunctionRPad, textSize(width), fill)
}

// Plain positions start at one. A plain repetition count or padding
// width may also be zero. A field or explicit value is evaluated in SQL.
func textPosition(value any) DynamicExpression {
	return textInteger(value, 1, "a literal text position or count must be positive")
}

func textSize(value any) DynamicExpression {
	return textInteger(value, 0, "a literal repetition count or padding width must be non-negative")
}

func textInteger(value any, minimum int64, detail string) DynamicExpression {
	if number, ok := value.(int); ok {
		value = int64(number)
	}
	if number, ok := value.(int64); ok && number < minimum {
		return DynamicExpression{err: &query.Error{Category: query.CategoryQuery, Code: query.CodeInvalidValue, Detail: detail}}
	}
	return DynamicValue(value)
}

func (value DynamicExpression) textFunction(kind query.FunctionKind, first any, rest []any) DynamicExpression {
	if err := kind.ValidateArity(2 + len(rest)); err != nil {
		return DynamicExpression{err: err}
	}
	inputs := make([]DynamicExpression, 2, 2+len(rest))
	inputs[0], inputs[1] = value, DynamicValue(first)
	for _, operand := range rest {
		inputs = append(inputs, DynamicValue(operand))
	}
	return dynamicFunction(kind, timezone.Zone{}, inputs)
}
