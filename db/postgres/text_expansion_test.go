package postgres

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/progresshans/godj/db/internal/queryplan"
	"github.com/progresshans/godj/query"
)

func expansionSQL(t *testing.T, kind query.FunctionKind, first string) (string, error) {
	t.Helper()
	text, err := query.LiteralExpression(query.String("a"))
	if err != nil {
		t.Fatal(err)
	}
	width, err := query.LiteralExpression(query.Integer(2))
	if err != nil {
		t.Fatal(err)
	}
	inputs := []query.ScalarExpression{text, width}
	sql := []string{first, "$2::bigint"}
	if kind != query.FunctionRepeat {
		inputs = append(inputs, text)
		sql = append(sql, "$3::text")
	}
	expression, err := query.FunctionExpression(kind, inputs...)
	if err != nil {
		t.Fatal(err)
	}
	return compilePostgresFunction(expression, queryplan.FunctionOperands{SQL: sql}, nil)
}

func TestPostgresTextExpansionSQLBudget(t *testing.T) {
	input := strings.Repeat("x", 1<<20)
	sql, err := expansionSQL(t, query.FunctionLPad, input)
	if err != nil || strings.Count(sql, input) != 1 || strings.Count(sql, "$") != 2 || strings.Index(sql, "$2") >= strings.Index(sql, "$3") {
		t.Fatal("repeated or reordered a bound input", err)
	}
	if _, err := expansionSQL(t, query.FunctionRPad, strings.Repeat("x", 4<<20)); err == nil {
		t.Fatal("oversize SQL bypassed the scalar SQL budget")
	}
}

// PostgreSQL checks the int4 argument and the allocation size separately.
// Use an impossible allocation for the latter, never a large valid allocation.
func TestPostgresTextExpansionNativeRange(t *testing.T) {
	ctx := t.Context()
	conn, err := pgx.Connect(ctx, postgresIntegrationURL(t))
	if err != nil {
		t.Fatal(redactConnectionError(err))
	}
	defer conn.Close(ctx)
	for _, kind := range []query.FunctionKind{query.FunctionRepeat, query.FunctionLPad, query.FunctionRPad} {
		statement, err := expansionSQL(t, kind, "$1::text")
		if err != nil {
			t.Fatal(err)
		}
		check := func(text string, width int64, fill string, wantBytes int, sqlstate string) {
			t.Helper()
			args := []any{text, width}
			if kind != query.FunctionRepeat {
				args = append(args, fill)
			}
			var actual int
			err := conn.QueryRow(ctx, "SELECT OCTET_LENGTH("+statement+")", args...).Scan(&actual)
			if sqlstate != "" {
				var native *pgconn.PgError
				if !errors.As(err, &native) || native.Code != sqlstate {
					t.Fatalf("%s width %d: want %s, got %v", statement, width, sqlstate, err)
				}
				return
			}
			if err != nil || actual != wantBytes {
				t.Fatalf("%s width %d: %d bytes, %v, want %d", statement, width, actual, err, wantBytes)
			}
		}
		for _, n := range []int{11, 12, 13, 1<<20 - 1, 1 << 20, 1<<20 + 1} {
			check("a", int64(n), "a", n, "")
		}
		check("한", 4, "가", 12, "")
		check("한", 5, "가", 15, "")
		check("한", math.MinInt32, "가", 0, "")
		check("한", math.MaxInt32, "가", 0, "54000")
		check("한", math.MinInt32-1, "가", 0, "22003")
		check("한", math.MaxInt32+1, "가", 0, "22003")
		if kind == query.FunctionRepeat {
			check("", 1<<20+1, "", 0, "")
			continue
		}
		check("한", 5, "가a", 11, "")
		check("한", 6, "가a", 14, "")
		check("🍊🍊🍊🍊", 3, "", 12, "")
		check("🍊🍊🍊🍊", 4, "", 16, "")
		check("abc", math.MaxInt32, "", 3, "")
		check("a", 2, strings.Repeat("🍊", 100), 5, "")
	}
}
