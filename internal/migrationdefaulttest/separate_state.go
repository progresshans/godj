package migrationdefaulttest

import (
	"context"
	"database/sql"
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

//go:embed testdata/separate-state-django61.json
var separateStateReference []byte

func checkSeparateState(t *testing.T, open func() Fixture) {
	t.Helper()
	const app, table = "m1_split", "m1_split_notes"
	models, err := schema.Build(schema.Definition{AppLabel: app, Models: []schema.Model{{
		Name: "note", GoName: "Note", DBTable: table, Fields: []schema.Field{
			schema.CharField("title", "Title", 32),
			schema.CharField("code", "Code", 24, schema.Column("external_code"), schema.Nullable()),
		},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	model := models.Models[0].Clone()
	i := slices.IndexFunc(model.Fields, func(f ir.Field) bool { return f.Name == "code" })
	code := model.Fields[i].Clone()
	model.Fields = slices.Delete(model.Fields, i, i+1)
	base := migrations.Migration{App: app, Name: "0001_base", Operations: []migrations.Operation{migrations.CreateModel{AppLabel: app, Model: model}}}
	add := migrations.RunSQL{AppLabel: app,
		Forward: []migrations.SQLStatement{{SQL: `ALTER TABLE {{schema}}."m1_split_notes" ADD COLUMN "external_code" VARCHAR(24) NULL`}},
		Reverse: []migrations.SQLStatement{{SQL: `ALTER TABLE {{schema}}."m1_split_notes" DROP COLUMN "external_code"`}},
	}
	split := migrations.SeparateDatabaseAndState{AppLabel: app,
		DatabaseOperations: []migrations.Operation{add},
		StateOperations:    []migrations.Operation{migrations.AddField{AppLabel: app, ModelName: "note", Field: code}},
	}
	change := func(group migrations.SeparateDatabaseAndState) migrations.Migration {
		return migrations.Migration{App: app, Name: "0002_split", Dependencies: []migrations.MigrationKey{base.Key()}, Operations: []migrations.Operation{group}}
	}
	good := change(split)
	data := migrations.RunData{Key: migrations.DataKey{App: app, Name: "following", Version: 1},
		Models: []ir.ModelIdentity{{AppLabel: app, ModelName: "note"}}, Forward: migrations.DataCall, Reverse: migrations.DataNoop}
	following := migrations.Migration{App: app, Name: "0003_following", Dependencies: []migrations.MigrationKey{good.Key()}, Operations: []migrations.Operation{data}}
	registry, err := migrations.NewDataRegistry(migrations.DataRegistration{Key: data.Key, Forward: func(ctx context.Context, models migrations.HistoricalModels) error {
		notes, err := models.Model(ctx, app, "note")
		if err != nil {
			return err
		}
		return updateHistorical(ctx, notes, 1, "code", query.String("followup"))
	}})
	if err != nil {
		t.Fatal(err)
	}
	var oracle historicalOracle
	if err := json.Unmarshal(separateStateReference, &oracle); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	loaded := loadChanges(t, base, good, following)
	f := open()
	reopen := func() {
		t.Helper()
		if err := f.SQL.Close(); err != nil {
			t.Fatal(err)
		}
		f = open()
	}
	executor := func() migrations.Executor { return migrations.Executor{Backend: f.Backend, Data: registry} }
	apply := func(target migrations.Migration) migrations.ProjectState {
		t.Helper()
		state, err := executor().Migrate(ctx, loaded, dataRequest(target))
		if err != nil {
			t.Fatal(err)
		}
		return state
	}
	history := func() [][]string {
		return [][]string{snapshot(t, f, "godj_migrations"), snapshot(t, f, "godj_migration_revision")}
	}
	observe := func(phase string, state migrations.ProjectState) {
		t.Helper()
		note, found := state.Model(app, "note")
		if !found {
			t.Fatal("missing historical note")
		}
		fields := make(map[string]string, len(note.Fields))
		for _, field := range note.Fields {
			fields[field.Name] = field.Column
		}
		rows, err := f.SQL.QueryContext(ctx, "SELECT * FROM "+f.table(table)+" ORDER BY id")
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		columns, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		if len(columns) != 2 && len(columns) != 3 {
			t.Fatal("unexpected physical columns", columns)
		}
		var values [][]any
		for rows.Next() {
			var id int64
			var title string
			var code sql.NullString
			targets := []any{&id, &title}
			if len(columns) == 3 {
				targets = append(targets, &code)
			}
			if err := rows.Scan(targets...); err != nil {
				t.Fatal(err)
			}
			row := []any{id, title}
			if len(columns) == 3 {
				value, err := code.Value()
				if err != nil {
					t.Fatal(err)
				}
				row = append(row, value)
			}
			values = append(values, row)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		oracle.check(t, phase, map[string]any{"state_fields": fields, "columns": columns, "rows": values})
	}
	initial := apply(base)
	if _, err := f.SQL.ExecContext(ctx, "INSERT INTO "+f.table(table)+" (id,title) VALUES (1,'keep')"); err != nil {
		t.Fatal(err)
	}
	observe("before", initial)
	before := history()
	// Raw schema SQL has no inferred model delta. When typed operations on
	// either side require incompatible snapshots, even planning must refuse.
	another := func(name, goName string) migrations.AddField {
		field := code.Clone()
		field.Name, field.GoName, field.Column = name, goName, name
		return migrations.AddField{AppLabel: app, ModelName: "note", Field: field}
	}
	mixed := good
	mixed.Operations = []migrations.Operation{another("first", "First"), split, another("last", "Last")}
	mixedSet := loadChanges(t, base, mixed)
	_, planErr := executor().Plan(ctx, mixedSet, dataRequest(mixed))
	body, previewErr := migrations.RenderMigrationSQL(ctx, mixedSet, mixed.Key(), migrations.DirectionForward, f.Renderer)
	_, executionErr := executor().Migrate(ctx, mixedSet, dataRequest(mixed))
	for _, err := range []error{planErr, previewErr, executionErr} {
		var failure *migrations.Error
		if !errors.As(err, &failure) || failure.Code != migrations.CodeUnsupported {
			t.Fatal("discontinuous physical schema did not report a capability error", err)
		}
	}
	if len(body) != 0 || !reflect.DeepEqual(before, history()) {
		t.Fatal("unsupported composition returned partial SQL or changed history")
	}
	observe("before", initial)
	failed := split
	failed.DatabaseOperations = append(slices.Clone(split.DatabaseOperations), migrations.RunSQL{AppLabel: app,
		Forward: []migrations.SQLStatement{{SQL: "INSERT INTO {{schema}}.m1_split_notes (id,title) VALUES (1,'duplicate')"}}, Reverse: []migrations.SQLStatement{}})
	previous, err := executor().Migrate(ctx, loadChanges(t, base, change(failed)), dataRequest(good))
	var failure *migrations.Error
	if !errors.As(err, &failure) || failure.OperationIndex != 0 || failure.Operation != split.Kind() {
		t.Fatal("the second physical operation should fail within the authored operation", err)
	}
	reopen()
	observe("rolled_back", previous)
	if !reflect.DeepEqual(before, history()) {
		t.Fatal("failed DDL changed applied history or revision")
	}
	for _, sample := range []struct {
		dir migrations.Direction
		sql string
	}{{migrations.DirectionForward, ` ADD COLUMN "external_code" `}, {migrations.DirectionBackward, ` DROP COLUMN "external_code"`}} {
		body, err := migrations.RenderMigrationSQL(ctx, loaded, good.Key(), sample.dir, f.Renderer)
		if err != nil || len(body) != 1 || !strings.Contains(body[0], sample.sql) {
			t.Fatal("only the physical column change should render", body, err)
		}
	}
	applied := apply(good)
	observe("applied", applied)
	marker := history()
	apply(good)
	if !reflect.DeepEqual(marker, history()) {
		t.Fatal("completed group ran again")
	}
	drift := split
	changed := code.Clone()
	changed.Name, changed.GoName = "alias", "Alias"
	drift.StateOperations = []migrations.Operation{migrations.AddField{AppLabel: app, ModelName: "note", Field: changed}}
	_, err = executor().Plan(ctx, loadChanges(t, base, change(drift)), dataRequest(base))
	if !errors.As(err, &failure) || failure.Code != migrations.CodeDefinitionHistoryMismatch {
		t.Fatal("changed state-only declaration was accepted", err)
	}
	updated := apply(following)
	reopen()
	observe("following", updated)
	apply(good)
	reverted := apply(base)
	reopen()
	observe("reversed", reverted)
	observe("reapplied", apply(good))
}

func checkSeparatePhysicalHistory(t *testing.T, open func() Fixture) {
	t.Helper()
	const app, table = "m1_separate", "m1_separate_entries"
	models, err := schema.Build(schema.Definition{AppLabel: app, Models: []schema.Model{{Name: "entry", GoName: "Entry", DBTable: table, Fields: []schema.Field{
		schema.CharField("title", "Title", 32), schema.CharField("extra", "Extra", 24, schema.Nullable()),
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	complete := models.Models[0]
	first := complete.Clone()
	i := slices.IndexFunc(first.Fields, func(f ir.Field) bool { return f.Name == "extra" })
	extra := first.Fields[i].Clone()
	first.Fields = slices.Delete(first.Fields, i, i+1)
	create := migrations.CreateModel{AppLabel: app, Model: first}
	add := migrations.AddField{AppLabel: app, ModelName: first.Name, Field: extra}
	base := migrations.Migration{App: app, Name: "0001_base"}
	next := func(parent migrations.Migration, name string, operation migrations.Operation) migrations.Migration {
		return migrations.Migration{App: app, Name: name, Dependencies: []migrations.MigrationKey{parent.Key()}, Operations: []migrations.Operation{operation}}
	}
	inner := migrations.SeparateDatabaseAndState{AppLabel: app, DatabaseOperations: []migrations.Operation{create}, StateOperations: []migrations.Operation{create}}
	physical := next(base, "0002_physical", migrations.SeparateDatabaseAndState{AppLabel: app, DatabaseOperations: []migrations.Operation{inner, add}})
	noReverse := migrations.RunSQL{AppLabel: app, Forward: []migrations.SQLStatement{}}
	adopt := next(physical, "0003_adopt", migrations.SeparateDatabaseAndState{AppLabel: app,
		StateOperations: []migrations.Operation{migrations.CreateModel{AppLabel: app, Model: complete}, noReverse}})
	barrier := next(adopt, "0004_barrier", migrations.SeparateDatabaseAndState{AppLabel: app, DatabaseOperations: []migrations.Operation{noReverse}})
	loaded := loadChanges(t, base, physical, adopt, barrier)
	f := open()
	ctx := t.Context()
	executor := func() migrations.Executor { return migrations.Executor{Backend: f.Backend} }
	apply := func(target migrations.Migration, visible bool) {
		t.Helper()
		state, err := executor().Migrate(ctx, loaded, dataRequest(target))
		if err != nil {
			t.Fatal(err)
		}
		observed, exists := state.Model(app, first.Name)
		if exists != visible || visible && !observed.Equal(complete) {
			t.Fatal("wrong published model after", target.Name, exists)
		}
	}
	apply(base, false)
	for _, direction := range []migrations.Direction{migrations.DirectionForward, migrations.DirectionBackward} {
		body, err := migrations.RenderMigrationSQL(ctx, loaded, adopt.Key(), direction, f.Renderer)
		if err != nil || len(body) != 0 {
			t.Fatal("state-only operations rendered SQL", body, err)
		}
		body, err = migrations.RenderMigrationSQL(ctx, loaded, physical.Key(), direction, f.Renderer)
		if err != nil || len(body) < 2 {
			t.Fatal("physical schema operations did not render in their own history", body, err)
		}
	}
	apply(physical, false)
	if _, err := f.SQL.ExecContext(ctx, "INSERT INTO "+f.table(table)+" (id,title,extra) VALUES (1,'retained','physical')"); err != nil {
		t.Fatal(err)
	}
	apply(adopt, true)
	if err := f.SQL.Close(); err != nil {
		t.Fatal(err)
	}
	f = open()
	apply(physical, false)
	var value string
	if err := f.SQL.QueryRowContext(ctx, "SELECT extra FROM "+f.table(table)+" WHERE id=1").Scan(&value); err != nil || value != "physical" {
		t.Fatal("forgetting the state changed the physical row", value, err)
	}
	apply(base, false)
	if _, err := f.SQL.ExecContext(ctx, "SELECT id FROM "+f.table(table)); err == nil {
		t.Fatal("physical reverse left a database-only model in storage")
	}
	apply(barrier, true)
	steps, err := executor().Plan(ctx, loaded, dataRequest(adopt))
	if err != nil || len(steps) != 1 || !steps[0].Irreversible || steps[0].IrreversibleOperation != 0 {
		t.Fatal("missing nested database reverse was not reported at its authored index", steps, err)
	}
	before := snapshot(t, f, "godj_migration_revision")
	_, err = executor().Migrate(ctx, loaded, dataRequest(adopt))
	var failure *migrations.Error
	if !errors.As(err, &failure) || failure.Code != migrations.CodeIrreversibleSQL || failure.OperationIndex != 0 ||
		!reflect.DeepEqual(before, snapshot(t, f, "godj_migration_revision")) {
		t.Fatal("irreversible physical group changed the revision", err)
	}
}

func checkSeparatePhysicalDependencies(t *testing.T, open func() Fixture) {
	t.Helper()
	const app, other = "m1_source", "m1_target"
	build := func(owner string, model schema.Model) ir.Model {
		t.Helper()
		registered, err := schema.Build(schema.Definition{AppLabel: owner, Models: []schema.Model{model}})
		if err != nil {
			t.Fatal(err)
		}
		return registered.Models[0]
	}
	target := build(other, schema.Model{Name: "tag", GoName: "Tag", DBTable: "m1_separate_tags", Fields: []schema.Field{schema.CharField("name", "Name", 32)}})
	note := build(app, schema.Model{Name: "note", GoName: "Note", DBTable: "m1_separate_source", Fields: []schema.Field{
		schema.CharField("title", "Title", 32),
		schema.ForeignKey("tag", "TagID", schema.Target(other, "tag"), schema.RelatedName("notes"), schema.Protect, schema.Nullable()),
	}})
	i := slices.IndexFunc(note.Fields, func(f ir.Field) bool { return f.Name == "tag" })
	field := note.Fields[i].Clone()
	note.Fields = slices.Delete(note.Fields, i, i+1)
	base := migrations.Migration{App: app, Name: "0001_base", Operations: []migrations.Operation{migrations.CreateModel{AppLabel: app, Model: note}}}
	foreign := migrations.Migration{App: other, Name: "0001_tag", Operations: []migrations.Operation{migrations.CreateModel{AppLabel: other, Model: target}}}
	change := migrations.Migration{App: app, Name: "0002_physical_fk", Dependencies: []migrations.MigrationKey{base.Key()}, Operations: []migrations.Operation{
		migrations.SeparateDatabaseAndState{AppLabel: app, DatabaseOperations: []migrations.Operation{migrations.AddField{AppLabel: app, ModelName: "note", Field: field}}},
	}}
	f := open()
	ctx := t.Context()
	executor := migrations.Executor{Backend: f.Backend}
	loaded := loadChanges(t, base, foreign, change)
	for _, initial := range []migrations.Migration{base, foreign} {
		if _, err := executor.Migrate(ctx, loaded, dataRequest(initial)); err != nil {
			t.Fatal(err)
		}
	}
	before := snapshot(t, f, "godj_migration_revision")
	_, err := executor.Migrate(ctx, loaded, dataRequest(change))
	var failure *migrations.Error
	if !errors.As(err, &failure) || failure.Code != migrations.CodeInvalidState || failure.OperationIndex != 0 ||
		!reflect.DeepEqual(before, snapshot(t, f, "godj_migration_revision")) {
		t.Fatal("database-only FK borrowed a target from an unrelated applied migration", err)
	}
	change.Dependencies = append(change.Dependencies, foreign.Key())
	loaded = loadChanges(t, base, foreign, change)
	state, err := executor.Migrate(ctx, loaded, dataRequest(change))
	if err != nil {
		t.Fatal("FK with declared dependency", err)
	}
	model, ok := state.Model(app, "note")
	if !ok || !model.Equal(note) {
		t.Fatal("database-only FK changed the published model")
	}
	if _, err := f.SQL.ExecContext(ctx, "SELECT tag_id FROM "+f.table(note.DBTable)); err != nil {
		t.Fatal("declared physical FK not created", err)
	}
	if _, err := executor.Migrate(ctx, loaded, dataRequest(base)); err != nil {
		t.Fatal("reverse physical FK", err)
	}
}
