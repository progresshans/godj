package orm

import (
	"github.com/progresshans/godj/query"
	"github.com/progresshans/godj/timezone"
)

func (expression DynamicExpression) unaryFunction(function query.FunctionKind) DynamicExpression {
	return expression.functionInZone(function, timezone.Zone{}, false)
}

func (expression DynamicExpression) functionInZone(function query.FunctionKind, zone timezone.Zone, explicit bool) DynamicExpression {
	if err := expression.validate(); err != nil {
		return DynamicExpression{err: err}
	}
	if explicit {
		if err := zone.Validate(); err != nil {
			return DynamicExpression{err: &query.Error{Category: query.CategoryQuery, Code: query.CodeInvalidValue, Detail: "calendar function requires a valid explicit time zone", Cause: err}}
		}
	}
	if expression.node.depth >= query.MaximumScalarDepth || expression.node.nodes >= query.MaximumScalarNodes {
		return DynamicExpression{err: invalidWritePlan("dynamic function exceeds its resource budget")}
	}
	return DynamicExpression{node: &dynamicScalarNode{
		function: function, zone: zone, left: expression, depth: expression.node.depth + 1, nodes: expression.node.nodes + 1,
	}}
}

// Date and Time require a DateTime operand at binding and use UTC. Calendar
// parts require Date or DateTime; clock parts require Time or DateTime. The
// binding uses the same closed signatures and source checks as typed queries.
func (expression DynamicExpression) Date() DynamicExpression {
	return expression.unaryFunction(query.FunctionDate)
}
func (expression DynamicExpression) Time() DynamicExpression {
	return expression.unaryFunction(query.FunctionTime)
}
func (expression DynamicExpression) Year() DynamicExpression {
	return expression.unaryFunction(query.FunctionYear)
}
func (expression DynamicExpression) ISOYear() DynamicExpression {
	return expression.unaryFunction(query.FunctionISOYear)
}
func (expression DynamicExpression) Quarter() DynamicExpression {
	return expression.unaryFunction(query.FunctionQuarter)
}
func (expression DynamicExpression) Month() DynamicExpression {
	return expression.unaryFunction(query.FunctionMonth)
}
func (expression DynamicExpression) Week() DynamicExpression {
	return expression.unaryFunction(query.FunctionWeek)
}
func (expression DynamicExpression) WeekDay() DynamicExpression {
	return expression.unaryFunction(query.FunctionWeekDay)
}
func (expression DynamicExpression) ISOWeekDay() DynamicExpression {
	return expression.unaryFunction(query.FunctionISOWeekDay)
}
func (expression DynamicExpression) Day() DynamicExpression {
	return expression.unaryFunction(query.FunctionDay)
}
func (expression DynamicExpression) Hour() DynamicExpression {
	return expression.unaryFunction(query.FunctionHour)
}
func (expression DynamicExpression) Minute() DynamicExpression {
	return expression.unaryFunction(query.FunctionMinute)
}
func (expression DynamicExpression) Second() DynamicExpression {
	return expression.unaryFunction(query.FunctionSecond)
}

// Trunc methods preserve the bound input type. Calendar units require Date or
// DateTime; clock units require Time or DateTime. Instants always use UTC.
func (expression DynamicExpression) TruncYear() DynamicExpression {
	return expression.unaryFunction(query.FunctionTruncYear)
}
func (expression DynamicExpression) TruncQuarter() DynamicExpression {
	return expression.unaryFunction(query.FunctionTruncQuarter)
}
func (expression DynamicExpression) TruncMonth() DynamicExpression {
	return expression.unaryFunction(query.FunctionTruncMonth)
}
func (expression DynamicExpression) TruncWeek() DynamicExpression {
	return expression.unaryFunction(query.FunctionTruncWeek)
}
func (expression DynamicExpression) TruncDay() DynamicExpression {
	return expression.unaryFunction(query.FunctionTruncDay)
}
func (expression DynamicExpression) TruncHour() DynamicExpression {
	return expression.unaryFunction(query.FunctionTruncHour)
}
func (expression DynamicExpression) TruncMinute() DynamicExpression {
	return expression.unaryFunction(query.FunctionTruncMinute)
}
func (expression DynamicExpression) TruncSecond() DynamicExpression {
	return expression.unaryFunction(query.FunctionTruncSecond)
}
