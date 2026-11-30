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
	externalWriteMigration(t, root, mixed)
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
	run(t, "migrate", mixed.App, mixed.Name)
	if got := externalSQLiteString(t, database, `SELECT external_code FROM separated_audit WHERE id=1 AND note='saved' AND first IS NULL AND last IS NULL`); got != "inside" {
		t.Fatal("reopened database lost the value written in the mixed migration", got)
	}
	run(t, "migrate", parent.App, parent.Name)
	if columns := externalSQLiteString(t, database, `SELECT group_concat(name, ',') FROM (SELECT name FROM pragma_table_info('separated_audit') ORDER BY cid)`); columns != "id,note" {
		t.Fatal("reverse retained mixed columns", columns)
	}
	if got := externalSQLiteString(t, database, `SELECT note FROM separated_audit WHERE id=1`); got != "saved" {
		t.Fatal("reverse changed the original row", got)
	}
}

func externalSQLiteString(t *testing.T, database, statement string) string {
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

func externalCheckAuthoredRename(t *testing.T, root, database string, parent migrations.MigrationKey, old ir.Model, run func(*testing.T, ...string) string, stateOnly bool) {
	t.Helper()
	next := old.Clone()
	next.Name, next.GoName = "archived_audit", "ArchivedAudit"
	read := func(model ir.Model) migrations.RunData {
		return migrations.RunData{Key: migrations.DataKey{App: parent.App, Name: "read_" + model.Name, Version: 1},
			Models: []ir.ModelIdentity{{AppLabel: parent.App, ModelName: model.Name}}, Forward: migrations.DataNoop, Reverse: migrations.DataNoop}
	}
	update := func(value string) []migrations.SQLStatement {
		return []migrations.SQLStatement{{SQL: `UPDATE {{schema}}."separated_audit" SET note=%s WHERE id=1`,
			Params: []*ir.Scalar{{Kind: ir.ScalarString, String: value}}}}
	}
	split := migrations.SeparateDatabaseAndState{AppLabel: parent.App,
		DatabaseOperations: []migrations.Operation{migrations.RunSQL{AppLabel: parent.App, Forward: update("archived"), Reverse: update("saved")}},
		StateOperations:    []migrations.Operation{migrations.RenameModel{AppLabel: parent.App, Before: old, After: next}}}
	expected := "archived"
	if stateOnly {
		split.DatabaseOperations = nil
		expected = "saved"
	}
	mixed := migrations.Migration{App: parent.App, Name: "0004_authored_rename", Dependencies: []migrations.MigrationKey{parent},
		Operations: []migrations.Operation{read(old), split, read(next)}}
	externalWriteMigration(t, root, mixed)
	before := dbstate.CaptureSQLite(t, database)
	for _, backwards := range []bool{false, true} {
		args := []string{"sqlmigrate", mixed.App, mixed.Name}
		value := "'archived'"
		if backwards {
			args, value = append(args, "--backwards"), "'saved'"
		}
		lines := strings.Split(strings.TrimSpace(run(t, args...)), "\n")
		if stateOnly {
			if len(lines) != 2 || !strings.HasPrefix(lines[0], "-- RunData") || !strings.HasPrefix(lines[1], "-- RunData") {
				t.Fatal("state-only rename emitted physical SQL", lines)
			}
			continue
		}
		if len(lines) != 3 || !strings.HasPrefix(lines[0], "-- RunData") || !strings.Contains(lines[1], value) || !strings.HasPrefix(lines[2], "-- RunData") {
			t.Fatalf("incorrect historical read and SQL order: %q", lines)
		}
	}
	if dbstate.CaptureSQLite(t, database).Digest != before.Digest {
		t.Fatal("preview executed the authored rename")
	}
	run(t, "migrate", mixed.App, mixed.Name)
	if got := externalSQLiteString(t, database, `SELECT note FROM separated_audit WHERE id=1`); got != expected {
		t.Fatal("new historical name lost the original row", got)
	}
	run(t, "migrate", parent.App, parent.Name)
	if got := externalSQLiteString(t, database, `SELECT note FROM separated_audit WHERE id=1`); got != "saved" {
		t.Fatal("previous historical name after backwards migration", got)
	}
}

func externalWriteMigration(t *testing.T, root string, change migrations.Migration) {
	t.Helper()
	encoded, err := definition.Encode(definition.Producer{Name: "external-project", Version: "1"}, change)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "migrations", change.App+"_"+change.Name+".godj.json")
	externalWriteFile(t, path, encoded, 0o600)
	t.Cleanup(func() {
		if err := os.Remove(path); err != nil {
			t.Error(err)
		}
	})
}
