package migrationdefaulttest

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/schema"
	"github.com/progresshans/godj/schema/ir"
)

//go:embed testdata/run-sql-django61.json
var runSQLReference []byte

func checkRunSQL(t *testing.T, open func() Fixture) {
	t.Helper()
	const app = "m1_sql"
	const table = "m1_sql_notes"
	const title = "l'été; 50% 한국"
	text := func(s string) *ir.Scalar { return &ir.Scalar{Kind: ir.ScalarString, String: s} }
	id := func(n int64) *ir.Scalar { return &ir.Scalar{Kind: ir.ScalarInteger, Integer: n} }
	update := func(label string) migrations.SQLStatement {
		return migrations.SQLStatement{SQL: "UPDATE {{schema}}.m1_sql_notes SET note = %s WHERE id = %s", Params: []*ir.Scalar{text(label), id(1)}}
	}
	models, err := schema.Build(schema.Definition{AppLabel: app, Models: []schema.Model{{Name: "note", GoName: "Note", DBTable: table, Fields: []schema.Field{schema.CharField("note", "Note", 80)}}}})
	if err != nil {
		t.Fatal(err)
	}
	base := migrations.Migration{App: app, Name: "0001_base", Operations: []migrations.Operation{migrations.CreateModel{AppLabel: app, Model: models.Models[0]}}}
	sql := migrations.RunSQL{AppLabel: app, Forward: []migrations.SQLStatement{
		update(title), {SQL: "INSERT INTO {{schema}}.m1_sql_notes (id,note) VALUES (%s,%s)", Params: []*ir.Scalar{id(2), text("marker")}},
	}, Reverse: []migrations.SQLStatement{
		{SQL: "DELETE FROM {{schema}}.m1_sql_notes WHERE id = %s", Params: []*ir.Scalar{id(2)}}, update("before"),
	}}
	edit := migrations.Migration{App: app, Name: "0002_edit", Dependencies: []migrations.MigrationKey{base.Key()}, Operations: []migrations.Operation{sql}}
	empty := []migrations.SQLStatement{}
	noop := migrations.Migration{App: app, Name: "0003_noop", Dependencies: []migrations.MigrationKey{edit.Key()}, Operations: []migrations.Operation{migrations.RunSQL{AppLabel: app, Forward: empty, Reverse: empty}}}
	barrier := migrations.Migration{App: app, Name: "0004_freeze", Dependencies: []migrations.MigrationKey{base.Key()}, Operations: []migrations.Operation{
		migrations.RunSQL{AppLabel: app, Forward: empty},
		migrations.RunSQL{AppLabel: app, Forward: empty, Reverse: []migrations.SQLStatement{update("unexpected")}},
	}}
	loaded := loadChanges(t, base, edit, noop, barrier)
	f := open()
	ctx := t.Context()
	run := func(target migrations.Migration) error {
		_, err := (migrations.Executor{Backend: f.Backend}).Migrate(ctx, loaded, dataRequest(target))
		return err
	}
	apply := func(target migrations.Migration) {
		t.Helper()
		if err := run(target); err != nil {
			t.Fatal(err)
		}
	}
	reopen := func() {
		t.Helper()
		if err := f.SQL.Close(); err != nil {
			t.Fatal(err)
		}
		f = open()
	}
	exec := func(statement string) {
		t.Helper()
		if _, err := f.SQL.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	control := func() [][]string {
		return [][]string{snapshot(t, f, "godj_migrations"), snapshot(t, f, "godj_migration_revision")}
	}
	var oracle historicalOracle
	if err := json.Unmarshal(runSQLReference, &oracle); err != nil {
		t.Fatal(err)
	}
	check := func(phase string) {
		t.Helper()
		rows, err := f.SQL.QueryContext(ctx, "SELECT id,note FROM "+f.table(table)+" ORDER BY id")
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var entries [][]any
		for rows.Next() {
			var key int64
			var value string
			if err := rows.Scan(&key, &value); err != nil {
				t.Fatal(err)
			}
			entries = append(entries, []any{key, value})
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		oracle.check(t, phase, entries)
	}
	apply(base)
	exec("INSERT INTO " + f.table(table) + " (id,note) VALUES (1,'before'),(2,'occupied')")
	check("before")
	before := control()
	steps, err := (migrations.Executor{Backend: f.Backend}).Plan(ctx, loaded, dataRequest(edit))
	if err != nil || len(steps) != 1 || steps[0].Key != edit.Key() {
		t.Fatal("forward plan", steps, err)
	}
	forward, err := migrations.RenderMigrationSQL(ctx, loaded, edit.Key(), migrations.DirectionForward, f.Renderer)
	if err != nil || len(forward) != 2 || !strings.HasPrefix(forward[0], "UPDATE ") || !strings.Contains(forward[0], fmt.Sprintf("%q.%s", f.Namespace, table)) {
		t.Fatal("forward SQL", forward, err)
	}
	backwards, err := migrations.RenderMigrationSQL(ctx, loaded, edit.Key(), migrations.DirectionBackward, f.Renderer)
	if err != nil || len(backwards) != 2 || !strings.HasPrefix(backwards[0], "DELETE ") || !strings.Contains(backwards[1], "'before'") {
		t.Fatal("reverse SQL", backwards, err)
	}
	if !reflect.DeepEqual(before, control()) {
		t.Fatal("planning or SQL projection modified history")
	}
	var failure *migrations.Error
	if err := run(edit); !errors.As(err, &failure) || failure.Operation != "RunSQL" || failure.OperationIndex != 0 {
		t.Fatal("duplicate key did not fail the SQL step", err)
	}
	reopen()
	check("rolled_back")
	if !reflect.DeepEqual(before, control()) {
		t.Fatal("failed SQL modified the recorder or revision")
	}
	exec("DELETE FROM " + f.table(table) + " WHERE id=2")
	apply(edit)
	reopen()
	check("applied")
	var digest []byte
	if err := f.SQL.QueryRowContext(ctx, "SELECT definition_digest FROM "+f.table("godj_migrations")+" WHERE name='0002_edit'").Scan(&digest); err != nil || !bytes.Equal(digest, expectedHistoryDigest(t, loaded, edit.Key())) {
		t.Fatal("applied SQL history identity", digest, err)
	}

	drift := edit
	changed := sql.Clone()
	changed.Forward[0].Params[0] = text("different")
	drift.Operations = []migrations.Operation{changed}
	_, err = (migrations.Executor{Backend: f.Backend}).Plan(ctx, loadChanges(t, base, drift), dataRequest(base))
	if !errors.As(err, &failure) || failure.Code != migrations.CodeDefinitionHistoryMismatch {
		t.Fatal("changed SQL parameter accepted", err)
	}
	state := control()
	apply(edit)
	if !reflect.DeepEqual(state, control()) {
		t.Fatal("retry of committed SQL changed history")
	}
	apply(noop)
	apply(edit)
	check("noop")
	apply(base)
	reopen()
	check("reversed")
	apply(barrier)
	steps, err = (migrations.Executor{Backend: f.Backend}).Plan(ctx, loaded, dataRequest(base))
	if err != nil || len(steps) != 1 || !steps[0].Irreversible || steps[0].IrreversibleOperation != 0 {
		t.Fatal("irreversible plan", steps, err)
	}
	assertBarrier := func(err error) {
		t.Helper()
		if !errors.As(err, &failure) || failure.Code != migrations.CodeIrreversibleSQL || failure.OperationIndex != 0 {
			t.Fatal("irreversible RunSQL", err)
		}
	}
	state = control()
	preview, err := migrations.RenderMigrationSQL(ctx, loaded, barrier.Key(), migrations.DirectionBackward, f.Renderer)
	if len(preview) != 0 {
		t.Fatal("partial irreversible SQL", preview)
	}
	assertBarrier(err)
	assertBarrier(run(base))
	reopen()
	check("irreversible")
	if !reflect.DeepEqual(state, control()) {
		t.Fatal("irreversible step modified history")
	}
	// Execute the read-only previewed statements on a separate transaction
	// to prove literal quoting and bound execution agree on the stored bytes.
	tx, err := f.SQL.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, statement := range forward {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			t.Fatal("replay projected SQL", err)
		}
	}
	var value string
	if err := tx.QueryRowContext(ctx, "SELECT note FROM "+f.table(table)+" WHERE id=1").Scan(&value); err != nil || value != title {
		t.Fatal("rendered SQL changed the value", value, err)
	}
}
