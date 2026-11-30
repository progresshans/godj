package migrationsql

import (
	"strings"
	"testing"

	"github.com/progresshans/godj/schema/ir"
)

func TestStatementBindsOnlyCompleteTokens(t *testing.T) {
	s := Statement{SQL: "/* header */ UPDATE {{schema}}.note SET label=%s, hint='%s', n=5 %% 2 WHERE id=%s; -- done",
		Params: []*ir.Scalar{{Kind: ir.ScalarString, String: "O'Reilly; %s"}, {Kind: ir.ScalarInteger, Integer: 4}}}
	var values []*ir.Scalar
	got, err := Expand(s, "notes", func(n int, v *ir.Scalar) (string, error) {
		values = append(values, v)
		return "?", nil
	})
	want := `UPDATE "notes".note SET label=?, hint='%s', n=5 % 2 WHERE id=?`
	if err != nil || got != want || len(values) != 2 || values[0].String != "O'Reilly; %s" || values[1].Integer != 4 {
		t.Fatalf("SQL %q values %v: %v", got, values, err)
	}
	for _, s := range []Statement{
		{SQL: "COMMIT"}, {SQL: "  /* comment only */  "}, {SQL: "SELECT 1; SELECT 2"},
		{SQL: "SELECT %s"}, {SQL: "SELECT 1", Params: []*ir.Scalar{nil}}, {SQL: "SELECT %s2", Params: []*ir.Scalar{nil}},
		{SQL: "SELECT '%s"}, {SQL: "SELECT $1"}, {SQL: "SELECT 1 /* unterminated"},
		{SQL: "SELECT name FROM godj_migrations"}, {SQL: `UPDATE "godj_migration_revision" SET revision = 1`},
		{SQL: "SELECT %s", Params: []*ir.Scalar{{Kind: ir.ScalarInteger, String: "inactive"}}},
	} {
		if err := Validate([]Statement{s}); err == nil {
			t.Errorf("accepted invalid statement %q", s.SQL)
		}
	}
}

func TestStatementResourcesBeforeCopy(t *testing.T) {
	items := []Statement{{SQL: "SELECT 1", Params: []*ir.Scalar{{Kind: ir.ScalarInteger, JSON: strings.Repeat("x", MaxBytes)}}}}
	if _, _, err := Resources(items); err == nil {
		t.Fatal("oversize inactive parameter payload accepted")
	}
	if _, _, err := Resources(make([]Statement, MaxItems+1)); err == nil {
		t.Fatal("oversize statement list accepted")
	}
}
