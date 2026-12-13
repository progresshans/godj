package query

import (
	"slices"

	"github.com/progresshans/godj/timezone"
)

// FunctionKind is a closed semantic operation, not a SQL function name. The
// common AST owns arity and input/output domains; each backend owns execution.
// Calendar functions on an instant use UTC unless a Zone is explicit.
type FunctionKind uint8

// MaximumTextExpansionBytes bounds the UTF-8 result of each Repeat, LPad
// and RPad application, independently of the SQL and expression budgets.
const MaximumTextExpansionBytes = 1 << 20

const (
	FunctionDate FunctionKind = iota + 1
	FunctionTime
	FunctionYear
	FunctionISOYear
	FunctionQuarter
	FunctionMonth
	FunctionWeek
	FunctionWeekDay
	FunctionISOWeekDay
	FunctionDay
	FunctionHour
	FunctionMinute
	FunctionSecond
	FunctionTruncYear
	FunctionTruncQuarter
	FunctionTruncMonth
	FunctionTruncWeek
	FunctionTruncDay
	FunctionTruncHour
	FunctionTruncMinute
	FunctionTruncSecond
	FunctionLength
	FunctionLower
	FunctionUpper
	FunctionTrim
	FunctionLTrim
	FunctionRTrim
	FunctionReverse
	FunctionConcat
	FunctionStrIndex
	FunctionReplace
	FunctionSubstr
	FunctionLeft
	FunctionRight
	FunctionRepeat
	FunctionLPad
	FunctionRPad
)

// FunctionExpression snapshots the ordered argument container. Expressions
// keep their own kinds and source authority, including typed NULLs, finite
// relations and selected-result scopes. No field metadata is synthesized.
func FunctionExpression(function FunctionKind, arguments ...ScalarExpression) (ScalarExpression, error) {
	return functionExpression(function, timezone.Zone{}, false, arguments)
}

// FunctionExpressionInZone applies a calendar operation to the local civil
// components of a DateTime operand. Zone is part of the immutable operation,
// not a process or connection setting. Date and Time have no instant to convert.
func FunctionExpressionInZone(function FunctionKind, zone timezone.Zone, arguments ...ScalarExpression) (ScalarExpression, error) {
	return functionExpression(function, zone, true, arguments)
}

// ValidateArity also bounds the argument container before a typed or dynamic
// builder snapshots it. The function node itself consumes one scalar node.
func (function FunctionKind) ValidateArity(count int) error {
	minimum, maximum := 1, 1
	switch function {
	case FunctionConcat:
		minimum, maximum = 2, MaximumScalarNodes-1
	case FunctionReplace, FunctionSubstr, FunctionLPad, FunctionRPad:
		minimum, maximum = 2, 3
	case FunctionStrIndex, FunctionLeft, FunctionRight, FunctionRepeat:
		minimum, maximum = 2, 2
	default:
		if function < FunctionDate || function > FunctionReverse {
			return invalidPlanError("unknown scalar function")
		}
	}
	if count < minimum || count > maximum {
		return invalidPlanError("invalid number of operands for scalar function")
	}
	return nil
}

// Unlike calendar extraction, each position in a composed text function has
// one input domain. It also determines the type of an untyped NULL.
func (function FunctionKind) textOperandKind(position int) FieldKind {
	switch function {
	case FunctionConcat, FunctionStrIndex, FunctionReplace:
		return FieldString
	case FunctionRepeat, FunctionLPad, FunctionRPad:
		if position == 1 {
			return FieldInteger
		}
		return FieldString
	case FunctionSubstr, FunctionLeft, FunctionRight:
		if position == 0 {
			return FieldString
		}
		return FieldInteger
	default:
		return ""
	}
}

func functionExpression(function FunctionKind, zone timezone.Zone, explicitZone bool, arguments []ScalarExpression) (ScalarExpression, error) {
	if err := function.ValidateArity(len(arguments)); err != nil {
		return ScalarExpression{}, err
	}
	if explicitZone {
		if err := zone.Validate(); err != nil {
			return ScalarExpression{}, &Error{Category: CategoryQuery, Code: CodeInvalidValue, Detail: "calendar function requires a valid explicit time zone", Cause: err}
		}
		if function > FunctionTruncSecond || arguments[0].ResultKind() != FieldDateTime {
			return ScalarExpression{}, &Error{Category: CategoryQuery, Code: CodeUnsupported, Detail: "an explicit time zone requires a DateTime operand"}
		}
	}
	node := scalarNode{kind: ScalarFunction, function: function, zone: zone, arguments: slices.Clone(arguments), nodes: 1}
	for index, argument := range node.arguments {
		if err := argument.Validate(); err != nil {
			return ScalarExpression{}, err
		}
		if expected := function.textOperandKind(index); expected != "" {
			if argument.ResultKind() == "" {
				// This position has a single declared type, even for a bare NULL.
				var err error
				argument, err = NullExpression(expected)
				if err != nil {
					return ScalarExpression{}, err
				}
				node.arguments[index] = argument
			}
			if argument.ResultKind() != expected {
				return ScalarExpression{}, &Error{Category: CategoryQuery, Code: CodeUnsupported, Detail: "function operand has the wrong type for its position"}
			}
		}
		node.depth = max(node.depth, argument.Depth()+1)
		node.nodes += argument.NodeCount()
		if node.depth > MaximumScalarDepth || node.nodes > MaximumScalarNodes {
			return ScalarExpression{}, invalidPlanError("scalar function exceeds its depth or node budget")
		}
		node.resultDepth = max(node.resultDepth, argument.resultReferenceDepth())
		node.hasRelations = node.hasRelations || argument.HasRelations()
		node.hasAnnotations = node.hasAnnotations || argument.HasAnnotations()
		node.aggregate = node.aggregate || argument.ContainsAggregate()
		node.nullable = node.nullable || argument.Nullable()
	}
	if function == FunctionConcat {
		node.nullable = false
	}
	result, err := functionResultKind(function, node.arguments[0].ResultKind())
	if err != nil {
		return ScalarExpression{}, err
	}
	node.result = result
	return ScalarExpression{&node}, nil
}

func functionResultKind(function FunctionKind, input FieldKind) (FieldKind, error) {
	switch function {
	case FunctionLength, FunctionStrIndex:
		if input == FieldString {
			return FieldInteger, nil
		}
	case FunctionLower, FunctionUpper, FunctionTrim, FunctionLTrim, FunctionRTrim, FunctionReverse,
		FunctionConcat, FunctionReplace, FunctionSubstr, FunctionLeft, FunctionRight,
		FunctionRepeat, FunctionLPad, FunctionRPad:
		if input == FieldString {
			return FieldString, nil
		}
	case FunctionDate:
		if input == FieldDateTime {
			return FieldDate, nil
		}
	case FunctionTime:
		if input == FieldDateTime {
			return FieldTime, nil
		}
	case FunctionYear, FunctionISOYear, FunctionQuarter, FunctionMonth, FunctionWeek, FunctionWeekDay, FunctionISOWeekDay, FunctionDay:
		if input == FieldDate || input == FieldDateTime {
			return FieldInteger, nil
		}
	case FunctionHour, FunctionMinute, FunctionSecond:
		if input == FieldTime || input == FieldDateTime {
			return FieldInteger, nil
		}
	case FunctionTruncYear, FunctionTruncQuarter, FunctionTruncMonth, FunctionTruncWeek, FunctionTruncDay:
		if input == FieldDate || input == FieldDateTime {
			return input, nil
		}
	case FunctionTruncHour, FunctionTruncMinute, FunctionTruncSecond:
		if input == FieldTime || input == FieldDateTime {
			return input, nil
		}
	default:
		return "", invalidPlanError("unknown scalar function")
	}
	return "", &Error{Category: CategoryQuery, Code: CodeUnsupported, Detail: "function does not support an operand of this type"}
}

// Function returns an owned argument slice; replacing its entries cannot
// change this immutable expression or a query that has already captured it.
func (expression ScalarExpression) Function() (FunctionKind, []ScalarExpression, bool) {
	if expression.Kind() != ScalarFunction {
		return 0, nil, false
	}
	return expression.node.function, slices.Clone(expression.node.arguments), true
}

// FunctionZone returns the explicit zone, if any. An absent zone retains the
// operation's UTC default; it does not consult the host or session time zone.
func (expression ScalarExpression) FunctionZone() (timezone.Zone, bool) {
	if expression.Kind() != ScalarFunction || expression.node.zone.Name() == "" {
		return timezone.Zone{}, false
	}
	return expression.node.zone, true
}
