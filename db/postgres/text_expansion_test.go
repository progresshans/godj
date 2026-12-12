package postgres

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/progresshans/godj/query"
)

func TestPostgresTextExpansionSQLBudget(t *testing.T) {
	source, err := query.LiteralExpression(query.String("a"))
	if err != nil {
		t.Fatal(err)
	}
	width, err := query.LiteralExpression(query.Integer(2))
	if err != nil {
		t.Fatal(err)
	}
	pad, err := query.FunctionExpression(query.FunctionLPad, source, width, source)
	if err != nil {
		t.Fatal(err)
	}
	sql, err := compilePostgresExpansion(pad, "LPAD", []string{"$1::text", "$2::integer", "$3::text"})
	if err != nil || strings.Count(sql, "$") != 3 || !strings.Contains(sql, "$1::text AS body, $2::integer AS n, $3::text AS fill") {
		t.Fatal("repeated or reordered a bound input", sql, err)
	}
	if _, err := postgresBoundedText("RPAD", strings.Repeat("x", 1<<20), "$2::integer", "$3::text", 12); err == nil {
		t.Fatal("a repeated operand bypassed the scalar SQL budget")
	}
}

// Exercise the same SQL guard with a small budget including the int4 extremes.
// The inputs remain tiny even if an individual comparison regresses.
func TestPostgresTextExpansionBudgets(t *testing.T) {
	ctx := t.Context()
	conn, err := pgx.Connect(ctx, postgresIntegrationURL(t))
	if err != nil {
		t.Fatal(redactConnectionError(err))
	}
	defer conn.Close(ctx)
	for _, name := range []string{"REPEAT", "LPAD", "RPAD"} {
		statement, err := postgresBoundedText(name, "$1::text", "$2::integer", "$3::text", 12)
		if err != nil {
			t.Fatal(err)
		}
		check := func(text string, width int32, fill string, wantBytes int) {
			t.Helper()
			args := []any{text, width}
			if name != "REPEAT" {
				args = append(args, fill)
			}
			var actual int
			err := conn.QueryRow(ctx, "SELECT OCTET_LENGTH("+statement+")", args...).Scan(&actual)
			if wantBytes < 0 {
				var native *pgconn.PgError
				if !errors.As(err, &native) || native.Code != "22003" {
					t.Fatalf("%s(%q,%d,%q) expected range error, got %v", name, text, width, fill, err)
				}
				return
			}
			if err != nil || actual != wantBytes {
				t.Fatalf("%s(%q,%d,%q) = %d bytes, %v, want %d", name, text, width, fill, actual, err, wantBytes)
			}
		}
		check("a", 11, "a", 11)
		check("a", 12, "a", 12)
		check("a", 13, "a", -1)
		check("한", 4, "가", 12)
		check("한", 5, "가", -1)
		check("한", math.MinInt32, "가", 0)
		if name == "REPEAT" {
			check("", math.MaxInt32, "", 0)
			continue
		}
		check("한", 5, "가a", 11)
		check("한", 6, "가a", -1)
		check("🍊🍊🍊🍊", 3, "", 12)
		check("🍊🍊🍊🍊", 4, "", -1)
		check("abc", math.MaxInt32, "", 3)
		check("a", 2, strings.Repeat("🍊", 100), 5)
	}
}
