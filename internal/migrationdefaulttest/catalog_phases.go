package migrationdefaulttest

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/query"
	"github.com/progresshans/godj/schema"
	"github.com/progresshans/godj/schema/ir"
)

//go:embed testdata/mixed-state-django61.json
var mixedStateReference []byte

func observeMigrationTable(t *testing.T, f Fixture, table string, state migrations.ProjectState, app, name string) map[string]any {
	t.Helper()
	model, ok := state.Model(app, name)
	if !ok {
		t.Fatalf("missing historical model %s.%s", app, name)
	}
	fields := make(map[string]string, len(model.Fields))
	for _, field := range model.Fields {
		fields[field.Name] = field.Column
	}
	rows := f.tableRows(t, table, "id")
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var values [][]any
	for rows.Next() {
		row, targets := make([]any, len(columns)), make([]any, len(columns))
		for i := range row {
			targets[i] = &row[i]
		}
		if err := rows.Scan(targets...); err != nil {
			t.Fatal(err)
		}
		values = append(values, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return map[string]any{"state_fields": fields, "columns": columns, "rows": values}
}

func checkMixedCatalog(t *testing.T, open func() Fixture) {
	t.Helper()
	const app, table = "m1_mixed", "m1_mixed_notes"
	models, err := schema.Build(schema.Definition{AppLabel: app, Models: []schema.Model{{
		Name: "note", GoName: "Note", DBTable: table, Fields: []schema.Field{
			schema.CharField("title", "Title", 32), schema.CharField("first", "First", 24, schema.Nullable()),
			schema.CharField("code", "Code", 24, schema.Column("external_code"), schema.Nullable()),
			schema.CharField("last", "Last", 24, schema.Nullable()),
		},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	model := models.Models[0].Clone()
	add := make(map[string]migrations.AddField)
	for _, field := range model.Fields {
		add[field.Name] = migrations.AddField{AppLabel: app, ModelName: model.Name, Field: field.Clone()}
	}
	model.Fields = slices.DeleteFunc(model.Fields, func(f ir.Field) bool { return f.Name != "id" && f.Name != "title" })
	base := migrations.Migration{App: app, Name: "0001_base", Operations: []migrations.Operation{migrations.CreateModel{AppLabel: app, Model: model}}}
	sql := func(forward, reverse string) migrations.RunSQL {
		statements := func(statement string) []migrations.SQLStatement {
			if statement == "" {
				return []migrations.SQLStatement{}
			}
			return []migrations.SQLStatement{{SQL: statement}}
		}
		return migrations.RunSQL{AppLabel: app, Forward: statements(forward), Reverse: statements(reverse)}
	}
	ddl := sql(`ALTER TABLE {{schema}}."m1_mixed_notes" ADD COLUMN "external_code" VARCHAR(24) NULL`,
		`ALTER TABLE {{schema}}."m1_mixed_notes" DROP COLUMN "external_code"`)
	split := migrations.SeparateDatabaseAndState{AppLabel: app, DatabaseOperations: []migrations.Operation{ddl}, StateOperations: []migrations.Operation{add["code"]}}
	data := migrations.RunData{Key: migrations.DataKey{App: app, Name: "backfill", Version: 1},
		Forward: migrations.DataCall, Reverse: migrations.DataNoop, Models: []ir.ModelIdentity{{AppLabel: app, ModelName: "note"}}}
	const duplicate = `INSERT INTO {{schema}}."m1_mixed_notes" (id,title) SELECT 1,'duplicate' FROM {{schema}}."m1_mixed_fault" WHERE phase=`
	mixed := migrations.Migration{App: app, Name: "0002_mixed", Dependencies: []migrations.MigrationKey{base.Key()}, Operations: []migrations.Operation{
		sql("", duplicate+"'reverse'"), add["first"], split, data, add["last"], sql(duplicate+"'forward'", ""),
	}}
	var cancel context.CancelFunc
	calls := 0
	registry, err := migrations.NewDataRegistry(migrations.DataRegistration{Key: data.Key, Forward: func(ctx context.Context, models migrations.HistoricalModels) error {
		calls++
		notes, err := models.Model(ctx, app, "note")
		if err != nil {
			return err
		}
		if err := updateHistorical(ctx, notes, 1, "code", query.String("same transaction")); err != nil {
			return err
		}
		if cancel != nil {
			cancel()
		}
		return ctx.Err()
	}})
	if err != nil {
		t.Fatal(err)
	}
	var oracle historicalOracle
	if err := json.Unmarshal(mixedStateReference, &oracle); err != nil {
		t.Fatal(err)
	}
	ctx, f := t.Context(), open()
	reopen := func() {
		t.Helper()
		if err := f.SQL.Close(); err != nil {
			t.Fatal(err)
		}
		f = open()
	}
	executor := func() migrations.Executor { return migrations.Executor{Backend: f.Backend, Data: registry} }
	loaded := loadChanges(t, base, mixed)
	apply := func(target migrations.Migration) migrations.ProjectState {
		t.Helper()
		state, err := executor().Migrate(ctx, loaded, dataRequest(target))
		if err != nil {
			t.Fatal(err)
		}
		return state
	}
	exec := func(statement string) {
		t.Helper()
		if _, err := f.SQL.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	observe := func(phase string, state migrations.ProjectState) {
		t.Helper()
		oracle.check(t, phase, observeMigrationTable(t, f, table, state, app, "note"))
	}
	history := func() [][]string {
		return [][]string{snapshot(t, f, "godj_migrations"), snapshot(t, f, "godj_migration_revision")}
	}
	initial := apply(base)
	exec("INSERT INTO " + f.table(table) + " (id,title) VALUES (1,'keep')")
	fault := f.table("m1_mixed_fault")
	exec("CREATE TABLE " + fault + " (phase VARCHAR(12))")
	observe("before", initial)
	before := history()
	steps, err := executor().Plan(ctx, loaded, dataRequest(mixed))
	if err != nil || len(steps) != 1 || steps[0].Key != mixed.Key() {
		t.Fatal("mixed history plan", steps, err)
	}
	for _, direction := range []migrations.Direction{migrations.DirectionForward, migrations.DirectionBackward} {
		body, err := migrations.RenderMigrationSQL(ctx, loaded, mixed.Key(), direction, f.Renderer)
		if err != nil {
			t.Fatal(direction, err)
		}
		want := []string{`"first"`, `"external_code"`, "-- RunData", `"last"`}
		if direction == migrations.DirectionBackward {
			slices.Reverse(want)
		}
		rest := strings.Join(body, "\n")
		for _, item := range want {
			_, tail, found := strings.Cut(rest, item)
			if !found {
				t.Fatal("missing or out-of-order SQL", item, body)
			}
			rest = tail
		}
	}
	assertUnchanged := func(want [][]string) {
		t.Helper()
		if !reflect.DeepEqual(want, history()) {
			t.Fatal("applied records or revision changed")
		}
	}
	assertUnchanged(before)
	if calls != 0 {
		t.Fatal("planning executed the data function")
	}
	// A declaration cannot grant access to a column the SQL did not create.
	wrong := mixed
	wrong.Operations = slices.Clone(mixed.Operations)
	wrongSplit := split
	wrongSplit.DatabaseOperations = []migrations.Operation{sql(`ALTER TABLE {{schema}}."m1_mixed_notes" ADD COLUMN "wrong" VARCHAR(24) NULL`, "")}
	wrong.Operations[2] = wrongSplit
	if _, err := executor().Migrate(ctx, loadChanges(t, base, wrong), dataRequest(wrong)); err == nil || calls != 0 {
		t.Fatal("catalog mismatch reached the callback", calls, err)
	}
	reopen()
	observe("before", initial)
	assertUnchanged(before)
	// Changing a table validated in a previous phase cannot escape the
	// transaction's final catalog check, even when later operations use only Note.
	other := model.Clone()
	other.Name, other.GoName, other.DBTable = "other", "Other", "m1_mixed_other"
	damaged := split
	damaged.DatabaseOperations = []migrations.Operation{ddl, sql(`DROP TABLE {{schema}}."m1_mixed_other"`, "")}
	wrong.Operations = []migrations.Operation{migrations.CreateModel{AppLabel: app, Model: other}, add["first"], damaged, data, add["last"]}
	if _, err := executor().Migrate(ctx, loadChanges(t, base, wrong), dataRequest(wrong)); err == nil || calls != 1 {
		t.Fatal("unrelated table was not checked after the last operation", calls, err)
	}
	reopen()
	observe("forward_rollback", initial)
	assertUnchanged(before)
	child, stop := context.WithCancel(ctx)
	cancel = stop
	_, err = executor().Migrate(child, loaded, dataRequest(mixed))
	stop()
	cancel = nil
	if !errors.Is(err, context.Canceled) || calls != 2 {
		t.Fatal("cancellation after the historical update", calls, err)
	}
	reopen()
	observe("forward_rollback", initial)
	assertUnchanged(before)
	exec("INSERT INTO " + fault + " (phase) VALUES ('forward')")
	_, err = executor().Migrate(ctx, loaded, dataRequest(mixed))
	var failure *migrations.Error
	if !errors.As(err, &failure) || failure.OperationIndex != len(mixed.Operations)-1 || calls != 3 {
		t.Fatal("final forward SQL should fail after the callback", calls, err)
	}
	reopen()
	observe("forward_rollback", initial)
	assertUnchanged(before)
	exec("DELETE FROM " + fault)
	applied := apply(mixed)
	reopen()
	observe("applied", applied)
	after := history()
	apply(mixed)
	assertUnchanged(after)
	if calls != 4 {
		t.Fatal("data function ran again on already applied history", calls)
	}
	exec("INSERT INTO " + fault + " (phase) VALUES ('reverse')")
	_, err = executor().Migrate(ctx, loaded, dataRequest(base))
	if !errors.As(err, &failure) || failure.OperationIndex != 0 {
		t.Fatal("last reverse SQL should fail", err)
	}
	reopen()
	observe("reverse_rollback", applied)
	assertUnchanged(after)
	exec("DELETE FROM " + fault)
	reversed := apply(base)
	reopen()
	observe("reversed", reversed)
	observe("reapplied", apply(mixed))
	apply(base)

	// A single consumer on one side of the SQL still needs the new field to
	// disappear on reverse, even with no final typed operation to observe it.
	pair := mixed
	pair.Operations = []migrations.Operation{split, data}
	loaded = loadChanges(t, base, pair)
	apply(pair)
	reopen()
	var code string
	if err := f.SQL.QueryRowContext(ctx, "SELECT external_code FROM "+f.table(table)+" WHERE id=1").Scan(&code); err != nil || code != "same transaction" {
		t.Fatal("single historical consumer did not observe its column", code, err)
	}
	reverted := apply(base)
	reopen()
	observe("reversed", reverted)

	wrapped := migrations.SeparateDatabaseAndState{AppLabel: app,
		DatabaseOperations: []migrations.Operation{split, data}, StateOperations: []migrations.Operation{add["code"]}}
	pair.Operations = []migrations.Operation{wrapped}
	loaded = loadChanges(t, base, pair)
	nested := apply(pair)
	reopen()
	observe("nested_applied", nested)
	reverted = apply(base)
	reopen()
	observe("nested_reversed", reverted)

	// A later state-only declaration is visible to the project but cannot
	// retroactively change the physical postcondition of the preceding SQL.
	noop := data
	noop.Forward = migrations.DataNoop
	stateOnly := migrations.SeparateDatabaseAndState{AppLabel: app, StateOperations: []migrations.Operation{add["last"]}}
	independent := mixed
	independent.Operations = []migrations.Operation{noop, split, stateOnly}
	loaded = loadChanges(t, base, independent)
	logical := apply(independent)
	reopen()
	view := observeMigrationTable(t, f, table, logical, app, "note")
	if !reflect.DeepEqual(view["columns"], []string{"id", "title", "external_code"}) || view["state_fields"].(map[string]string)["last"] != "last" {
		t.Fatal("a later state-only change altered physical ownership", view)
	}
	reverted = apply(base)
	reopen()
	observe("reversed", reverted)

	// Deferred foreign keys can be unsatisfied between two catalog checks.
	// They still have to hold when the single database transaction commits.
	parent, childTable := f.table("m1_mixed_parent"), f.table("m1_mixed_child")
	targetTable := parent
	if f.SQLite {
		targetTable = `"m1_mixed_parent"`
	}
	exec("CREATE TABLE " + parent + " (id INTEGER PRIMARY KEY)")
	exec("CREATE TABLE " + childTable + " (id INTEGER PRIMARY KEY, parent_id INTEGER REFERENCES " + targetTable + " (id) DEFERRABLE INITIALLY DEFERRED)")
	childSQL := sql(`INSERT INTO {{schema}}."m1_mixed_child" (id,parent_id) VALUES (1,42)`, `DELETE FROM {{schema}}."m1_mixed_child" WHERE id=1`)
	parentSQL := sql(`INSERT INTO {{schema}}."m1_mixed_parent" (id) VALUES (42)`, `DELETE FROM {{schema}}."m1_mixed_parent" WHERE id=42`)
	foreign := mixed
	foreign.Operations = []migrations.Operation{childSQL, add["first"], split, add["last"]}
	marker := history()
	_, err = executor().Migrate(ctx, loadChanges(t, base, foreign), dataRequest(foreign))
	if err == nil {
		t.Fatal("committed an unresolved deferred foreign key")
	}
	reopen()
	assertUnchanged(marker)
	observe("forward_rollback", reverted)
	foreign.Operations = append(foreign.Operations, parentSQL)
	loaded = loadChanges(t, base, foreign)
	apply(foreign)
	reopen()
	var joined int
	if err := f.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+childTable+" c JOIN "+parent+" p ON p.id=c.parent_id").Scan(&joined); err != nil || joined != 1 {
		t.Fatal("deferred relation after the final operation", joined, err)
	}
	apply(base)
	reopen()
	if err := f.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+childTable).Scan(&joined); err != nil || joined != 0 {
		t.Fatal("deferred relation after reverse", joined, err)
	}

	// Retain the actual physical postcondition when the last reverse SQL is
	// present but does not implement the declared column removal.
	badReverse := split
	badReverse.DatabaseOperations = []migrations.Operation{sql(ddl.Forward[0].SQL, `UPDATE {{schema}}."m1_mixed_notes" SET title=title`)}
	pair.Operations = []migrations.Operation{badReverse, data}
	loaded = loadChanges(t, base, pair)
	apply(pair)
	marker = history()
	if _, err := executor().Migrate(ctx, loaded, dataRequest(base)); err == nil {
		t.Fatal("accepted a final table that still has the removed column")
	}
	reopen()
	assertUnchanged(marker)
	if err := f.SQL.QueryRowContext(ctx, "SELECT external_code FROM "+f.table(table)+" WHERE id=1").Scan(&code); err != nil || code != "same transaction" {
		t.Fatal("failed reverse changed the last good row", code, err)
	}
}
