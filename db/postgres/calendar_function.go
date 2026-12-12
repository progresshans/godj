package postgres

import (
	"github.com/progresshans/godj/db/internal/queryplan"
	"github.com/progresshans/godj/query"
)

func compilePostgresFunction(expression query.ScalarExpression, arguments queryplan.FunctionOperands, bind queryplan.ScalarParameterBinder) (string, error) {
	function, inputs, ok := expression.Function()
	operands := arguments.SQL
	if !ok || len(inputs) != len(operands) {
		return "", invalidPlan("function compiler requires the validated operands")
	}
	if name := queryplan.TextFunctionName(function); name != "" {
		for index, input := range inputs {
			if input.ResultKind() == query.FieldInteger {
				// The ORM integer domain is int64; native text positions are int4.
				// PostgreSQL owns range errors for literals and stored values alike.
				position, err := queryplan.ScalarSQL("CAST(", operands[index], " AS integer)")
				if err != nil {
					return "", err
				}
				operands[index] = position
			}
		}
		switch function {
		case query.FunctionRepeat, query.FunctionLPad, query.FunctionRPad:
			return compilePostgresExpansion(expression, name, operands)
		}
		return queryplan.TextFunctionSQL(function, name, operands)
	}
	// An extract can hide a source outside the model domain (infinity, BC,
	// year 10000 or 24:00). Bind and check its entire value before extracting.
	operand, err := temporalScalarResultSQL(inputs[0].ResultKind(), operands[0])
	if err != nil {
		return "", err
	}
	var zone *postgresZoneTable
	if explicit, present := expression.FunctionZone(); present {
		zone, err = postgresZoneParameters(explicit, function >= query.FunctionTruncYear, bind)
		if err != nil {
			return "", err
		}
		operand, err = postgresZonedCivilSQL(operand, zone)
		if err != nil {
			return "", err
		}
	} else if inputs[0].ResultKind() == query.FieldDateTime {
		operand, err = queryplan.ScalarSQL("(", operand, " AT TIME ZONE 'UTC')")
		if err != nil {
			return "", err
		}
	}
	if function == query.FunctionDate {
		return queryplan.ScalarSQL("(", operand, ")::date")
	}
	if function == query.FunctionTime {
		return queryplan.ScalarSQL("(", operand, ")::time without time zone")
	}
	if function >= query.FunctionTruncYear && function <= query.FunctionTruncSecond {
		return compilePostgresCalendarTruncation(function, inputs[0].ResultKind(), operand, zone)
	}
	var part string
	switch function {
	case query.FunctionYear:
		part = "YEAR"
	case query.FunctionISOYear:
		part = "ISOYEAR"
	case query.FunctionQuarter:
		part = "QUARTER"
	case query.FunctionMonth:
		part = "MONTH"
	case query.FunctionWeek:
		part = "WEEK"
	case query.FunctionWeekDay:
		part = "DOW"
	case query.FunctionISOWeekDay:
		part = "ISODOW"
	case query.FunctionDay:
		part = "DAY"
	case query.FunctionHour:
		part = "HOUR"
	case query.FunctionMinute:
		part = "MINUTE"
	case query.FunctionSecond:
		part = "SECOND"
	default:
		return "", invalidPlan("unknown calendar function")
	}
	value, err := queryplan.ScalarSQL("EXTRACT(", part, " FROM ", operand, ")")
	if err != nil {
		return "", err
	}
	switch function {
	case query.FunctionWeekDay:
		value = "(" + value + " + 1)"
	case query.FunctionSecond:
		// PostgreSQL's numeric-to-integer cast rounds. ExtractSecond discards
		// the fractional part; it must never carry 59.999999 into the next minute.
		value = "TRUNC(" + value + ")"
	}
	return queryplan.ScalarSQL("(", value, ")::bigint")
}

func compilePostgresCalendarTruncation(function query.FunctionKind, kind query.FieldKind, checked string, zone *postgresZoneTable) (string, error) {
	var unit, inputSuffix, resultSuffix string
	switch function {
	case query.FunctionTruncYear:
		unit = "year"
	case query.FunctionTruncQuarter:
		unit = "quarter"
	case query.FunctionTruncMonth:
		unit = "month"
	case query.FunctionTruncWeek:
		unit = "week"
	case query.FunctionTruncDay:
		unit = "day"
	case query.FunctionTruncHour:
		unit = "hour"
	case query.FunctionTruncMinute:
		unit = "minute"
	case query.FunctionTruncSecond:
		unit = "second"
	default:
		return "", invalidPlan("unknown calendar truncation")
	}
	switch kind {
	case query.FieldDateTime:
		if zone != nil {
			truncated, err := queryplan.ScalarSQL("DATE_TRUNC('", unit, "', (", checked, "))")
			if err != nil {
				return "", err
			}
			instant, err := postgresZoneShiftSQL(truncated, zone, true)
			if err != nil {
				return "", err
			}
			result, err := queryplan.ScalarSQL("(", instant, " AT TIME ZONE 'UTC')")
			if err != nil {
				return "", err
			}
			// A valid civil truncation can convert back before year 1 in a
			// positive-offset zone. Enforce the instant domain in SQL before
			// projection, grouping or assignment can expose that result.
			return temporalScalarResultSQL(query.FieldDateTime, result)
		}
		// The caller has already converted the checked instant to a UTC
		// timestamp. Give the result its instant domain without consulting
		// the session's TimeZone setting.
		resultSuffix = " AT TIME ZONE 'UTC'"
	case query.FieldDate:
		// An implicit Date cast may select the timestamptz overload. Keep
		// this timezone-free calendar value explicit at both boundaries.
		inputSuffix, resultSuffix = "::timestamp without time zone", "::date"
	case query.FieldTime:
		inputSuffix, resultSuffix = "::interval", "::time without time zone"
	default:
		return "", invalidPlan("calendar truncation requires a temporal domain")
	}
	return queryplan.ScalarSQL("(DATE_TRUNC('", unit, "', (", checked, ")", inputSuffix, ")", resultSuffix, ")")
}
