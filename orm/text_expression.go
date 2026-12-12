package orm

import "github.com/progresshans/godj/query"

// TextExpression composes character operations over a model-bound field,
// literal, annotation or selected result. A NULL operand stays NULL.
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
