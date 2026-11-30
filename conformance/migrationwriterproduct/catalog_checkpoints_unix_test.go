//go:build darwin || linux

package migrationwriterproduct_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/progresshans/godj/conformance/internal/dbstate"
	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/migrations/definition"
	"github.com/progresshans/godj/schema/ir"
)

func externalCheckMixedMigration(t *testing.T, root, database string, parent migrations.MigrationKey, model ir.Model, run func(*testing.T, ...string) string) {
	t.Helper()
	add := func(name, goName, column string) migrations.AddField {
		i := slices.IndexFunc(model.Fields, func(field ir.Field) bool { return field.Name == "note" })
		if i < 0 {
			t.Fatal("missing input note field")
		}
		field := model.Fields[i].Clone()
		field.Name, field.GoName, field.Column, field.Nullable = name, goName, column, true
		return migrations.AddField{AppLabel: parent.App, ModelName: model.Name, Field: field}
	}
	const table = `{{schema}}."separated_audit"`
	ddl := migrations.RunSQL{AppLabel: parent.App,
		Forward: []migrations.SQLStatement{{SQL: `ALTER TABLE ` + table + ` ADD COLUMN "external_code" VARCHAR(24) NULL`}},
		Reverse: []migrations.SQLStatement{{SQL: `ALTER TABLE ` + table + ` DROP COLUMN "external_code"`}}}
	write := migrations.RunSQL{AppLabel: parent.App,
		Forward: []migrations.SQLStatement{{SQL: `UPDATE ` + table + ` SET external_code='inside' WHERE id=1`}},
		Reverse: []migrations.SQLStatement{}}
	mixed := migrations.Migration{App: parent.App, Name: "0004_mixed_audit", Dependencies: []migrations.MigrationKey{parent}, Operations: []migrations.Operation{
		add("first", "First", "first"),
		migrations.SeparateDatabaseAndState{AppLabel: parent.App, DatabaseOperations: []migrations.Operation{ddl}, StateOperations: []migrations.Operation{add("code", "Code", "external_code")}},
		add("last", "Last", "last"), write,
	}}
	encoded, err := definition.Encode(definition.Producer{Name: "external-project", Version: "1"}, mixed)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "migrations", "blog_"+mixed.Name+".godj.json")
	externalWriteFile(t, path, encoded, 0o600)
	t.Cleanup(func() {
		if err := os.Remove(path); err != nil {
			t.Error(err)
		}
	})
	before := dbstate.CaptureSQLite(t, database)
	for _, backwards := range []bool{false, true} {
		args := []string{"sqlmigrate", mixed.App, mixed.Name}
		names := []string{`"first"`, `"external_code"`, `"last"`}
		if backwards {
			args = append(args, "--backwards")
			slices.Reverse(names)
		} else {
			names = append(names, "UPDATE")
		}
		lines := strings.Split(strings.TrimSpace(run(t, args...)), "\n")
		if len(lines) != len(names) {
			t.Fatal("unexpected SQL inventory", lines)
		}
		for i, name := range names {
			if !strings.Contains(lines[i], name) {
				t.Fatal("wrong SQL direction or order", lines)
			}
		}
	}
	if dbstate.CaptureSQLite(t, database).Digest != before.Digest {
		t.Fatal("SQL preview changed the SQLite file")
	}
	read := func(statement string) string {
		t.Helper()
		db, err := sql.Open("sqlite", "file:"+database+"?mode=ro")
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var value string
		if err := db.QueryRowContext(t.Context(), statement).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	run(t, "migrate", mixed.App, mixed.Name)
	if got := read(`SELECT external_code FROM separated_audit WHERE id=1 AND note='saved' AND first IS NULL AND last IS NULL`); got != "inside" {
		t.Fatal("reopened database lost the value written in the mixed migration", got)
	}
	run(t, "migrate", parent.App, parent.Name)
	if columns := read(`SELECT group_concat(name, ',') FROM (SELECT name FROM pragma_table_info('separated_audit') ORDER BY cid)`); columns != "id,note" {
		t.Fatal("reverse retained mixed columns", columns)
	}
	if got := read(`SELECT note FROM separated_audit WHERE id=1`); got != "saved" {
		t.Fatal("reverse changed the original row", got)
	}
}
