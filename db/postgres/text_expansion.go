package postgres

import (
	"strconv"

	"github.com/progresshans/godj/db/internal/queryplan"
	"github.com/progresshans/godj/query"
)

// PostgreSQL uses numbered parameters. Additional uses of a checked operand
// refer to those same slots. Keep aggregates in their original SELECT: moving
// COUNT(*) into a scalar subquery would count a single row instead of the group.
func compilePostgresExpansion(expression query.ScalarExpression, name string, operands []string) (string, error) {
	text, width, fill := operands[0], operands[1], "' '::text"
	if len(operands) == 3 {
		fill = operands[2]
	}
	if expression.ContainsAggregate() {
		return postgresBoundedText(name, text, width, fill, query.MaximumTextExpansionBytes)
	}
	// Materialize each non-aggregate operand once. Keeping the child SQL out
	// of the guards also avoids exponential growth for nested transforms.
	const source = `"godj_text_args".`
	operation, err := postgresBoundedText(name, source+"body", source+"n", source+"fill", query.MaximumTextExpansionBytes)
	if err != nil {
		return "", err
	}
	return queryplan.ScalarSQL("(SELECT ", operation, " FROM (SELECT ", text, " AS body, ", width, " AS n, ", fill, ` AS fill OFFSET 0) AS "godj_text_args")`)
}

// Bound the native function's *argument*, not just the returned string or an
// outer CASE. The out-of-range bigint only gets cast to int4 after the CASE
// selects a value. This raises SQLSTATE 22003 before allocating a large result,
// without an independently foldable constant error in an unused branch.
func postgresBoundedText(name, text, width, fill string, budget int) (string, error) {
	const overflow = "2147483648"
	limit := strconv.Itoa(budget)
	if name == "REPEAT" {
		return queryplan.ScalarSQL("REPEAT(", text, ", CAST(CASE WHEN ", width, " IS NULL OR ", text, " IS NULL THEN NULL",
			" WHEN ", width, " <= 0 OR OCTET_LENGTH(", text, ") = 0 THEN 0",
			" WHEN OCTET_LENGTH(", text, ")::bigint * ", width, " > ", limit, " THEN ", overflow,
			" ELSE ", width, " END AS integer))")
	}
	// Character counts and byte counts differ for UTF-8. A shortened value
	// uses only its prefix. For a longer value count complete copies of fill
	// and the exact final prefix, never a repeated temporary string.
	// Clamp before subtraction so even the int4 minimum cannot overflow.
	prefix, err := queryplan.ScalarSQL("GREATEST(0, LEAST(", width, ", ", limit, "))")
	if err != nil {
		return "", err
	}
	extra, err := queryplan.ScalarSQL("GREATEST(0, ", prefix, " - CHAR_LENGTH(", text, "))")
	if err != nil {
		return "", err
	}
	cycle, err := queryplan.ScalarSQL("NULLIF(CHAR_LENGTH(", fill, "), 0)")
	if err != nil {
		return "", err
	}
	return queryplan.ScalarSQL(name, "(", text, ", CAST(CASE WHEN ", width, " IS NULL OR ", text, " IS NULL OR ", fill, " IS NULL THEN NULL",
		" WHEN ", width, " <= 0 THEN 0",
		" WHEN ", width, " <= CHAR_LENGTH(", text, ") OR OCTET_LENGTH(", fill, ") = 0 THEN CASE",
		" WHEN LEAST(", width, ", CHAR_LENGTH(", text, ")) > ", limit,
		" OR OCTET_LENGTH(LEFT(", text, ", ", prefix, ")) > ", limit, " THEN ", overflow,
		" ELSE LEAST(", width, ", CHAR_LENGTH(", text, ")) END",
		" WHEN ", width, " > ", limit, " THEN ", overflow,
		" WHEN OCTET_LENGTH(", text, ")::bigint + (", extra, " / ", cycle, ") * OCTET_LENGTH(", fill, ")::bigint",
		" + OCTET_LENGTH(LEFT(", fill, ", ", extra, " % ", cycle, ")) > ", limit, " THEN ", overflow,
		" ELSE ", width, " END AS integer), ", fill, ")")
}
