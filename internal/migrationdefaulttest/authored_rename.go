package migrationdefaulttest

import (
	"context"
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

//go:embed testdata/authored-rename-django61.json
var authoredRenameReference []byte

// PostgreSQL's normal renderer includes the generated sequence and constraint
// names. Use the exact SQL an application can obtain from its own backend.
func authoredRenameSQL(t *testing.T, f Fixture, loaded migrations.LoadedDefinitionSet, key migrations.MigrationKey, direction migrations.Direction, fixed bool) []migrations.SQLStatement {
	t.Helper()
	statements, err := migrations.RenderMigrationSQL(t.Context(), loaded, key, direction, f.Renderer)
	if err != nil || (len(statements) == 0) != fixed {
		t.Fatal("native rename SQL", direction, statements, err)
	}
	list := make([]migrations.SQLStatement, len(statements))
	for i, statement := range statements {
		list[i].SQL = strings.ReplaceAll(statement, fmt.Sprintf("%q.", f.Namespace), "{{schema}}.")
	}
	return list
}

func checkAuthoredRename(t *testing.T, open func() Fixture, mode string, classify func(error) string) {
	t.Helper()
	const app = "m1_authored"
	const peerApp = "m1_shelf"
	fixed := mode != "derived_table"
	table := ""
	if fixed {
		table = "m1_authored_book"
	}
	model := func(name, goName string) ir.Model {
		t.Helper()
		s, err := schema.Build(schema.Definition{AppLabel: app, Models: []schema.Model{{
			Name: name, GoName: goName, DBTable: table, Fields: []schema.Field{schema.CharField("title", "Title", 32, schema.Unique())},
		}}})
		if err != nil {
			t.Fatal(err)
		}
		return s.Models[0]
	}
	old, next := model("entry", "Entry"), model("record", "Record")
	base := migrations.Migration{App: app, Name: "0001_base", Operations: []migrations.Operation{migrations.CreateModel{AppLabel: app, Model: old}}}
	peerSchema, err := schema.Build(schema.Definition{AppLabel: peerApp, Models: []schema.Model{{
		Name: "box", GoName: "Box", Fields: []schema.Field{
			schema.ForeignKey("entry", "Entry", schema.Target(app, old.Name), schema.RelatedName("boxes"), schema.Protect),
		},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	box := peerSchema.Models[0]
	peer := migrations.Migration{App: peerApp, Name: "0001_boxes", Dependencies: []migrations.MigrationKey{base.Key()},
		Operations: []migrations.Operation{migrations.CreateModel{AppLabel: peerApp, Model: box}}}
	rename := migrations.RenameModel{AppLabel: app, Before: old, After: next}
	mixed := migrations.Migration{App: app, Name: "0002_rename", Dependencies: []migrations.MigrationKey{base.Key(), peer.Key()}, Operations: []migrations.Operation{rename}}
	ctx, f := t.Context(), open()
	typed := loadChanges(t, base, peer, mixed)
	update := func(title string) migrations.SQLStatement {
		return migrations.SQLStatement{SQL: fmt.Sprintf("UPDATE {{schema}}.%q SET title=%%s WHERE id=1", next.DBTable),
			Params: []*ir.Scalar{{Kind: ir.ScalarString, String: title}}}
	}
	raw := migrations.RunSQL{AppLabel: app,
		Forward: append(authoredRenameSQL(t, f, typed, mixed.Key(), migrations.DirectionForward, fixed), update("renamed")),
		Reverse: append([]migrations.SQLStatement{update("kept")}, authoredRenameSQL(t, f, typed, mixed.Key(), migrations.DirectionBackward, fixed)...)}
	split := migrations.SeparateDatabaseAndState{AppLabel: app, DatabaseOperations: []migrations.Operation{raw}, StateOperations: []migrations.Operation{rename}}
	renamedTitle := "renamed"
	if mode == "state_only" {
		split.DatabaseOperations = nil
		renamedTitle = "kept"
	}
	reads := make([][]string, 0, 2)
	peerReads := make([][]any, 0, 1)
	peerReadName := old.Name
	if mode == "fixed_table" {
		peerReadName = next.Name
	}
	var registrations []migrations.DataRegistration
	read := func(name string) migrations.RunData {
		key := migrations.DataKey{App: app, Name: "read_" + name, Version: 1}
		roots := []ir.ModelIdentity{{AppLabel: app, ModelName: name}}
		if name == peerReadName {
			roots = append(roots, ir.ModelIdentity{AppLabel: peerApp, ModelName: box.Name})
		}
		call := func(ctx context.Context, models migrations.HistoricalModels) error {
			rows, err := models.Model(ctx, app, name)
			if err != nil {
				return err
			}
			row, err := rows.Get(ctx, 1)
			if err != nil {
				return err
			}
			title, ok := row["title"].String()
			if !ok {
				return fmt.Errorf("historical %s.title is missing", name)
			}
			reads = append(reads, []string{name, title})
			if name == peerReadName {
				boxes, err := models.Model(ctx, peerApp, box.Name)
				if err != nil {
					return err
				}
				holder, err := boxes.Get(ctx, 1)
				if err != nil {
					return err
				}
				id, ok := holder["entry"].Integer()
				if !ok {
					return errors.New("historical box.entry is missing")
				}
				peerReads = append(peerReads, []any{name, id})
			}
			return nil
		}
		registrations = append(registrations, migrations.DataRegistration{Key: key, Forward: call, Reverse: call})
		return migrations.RunData{Key: key, Forward: migrations.DataCall, Reverse: migrations.DataCall,
			Models: roots}
	}
	faultSQL := func(name, phase string) []migrations.SQLStatement {
		return []migrations.SQLStatement{{SQL: fmt.Sprintf(`INSERT INTO {{schema}}.%q (id,title) SELECT 1,'duplicate' FROM {{schema}}."rename_phase_fault" WHERE phase=%%s`, name),
			Params: []*ir.Scalar{{Kind: ir.ScalarString, String: phase}}}}
	}
	firstRead, secondRead := read(old.Name), read(next.Name)
	mixed.Operations = []migrations.Operation{
		migrations.RunSQL{AppLabel: app, Forward: []migrations.SQLStatement{}, Reverse: faultSQL(old.DBTable, "reverse")},
		firstRead, split, secondRead,
		migrations.RunSQL{AppLabel: app, Forward: faultSQL(next.DBTable, "forward"), Reverse: []migrations.SQLStatement{}},
	}
	registry, err := migrations.NewDataRegistry(registrations...)
	if err != nil {
		t.Fatal(err)
	}
	loaded := loadChanges(t, base, peer, mixed)
	executor := func() migrations.Executor { return migrations.Executor{Backend: f.Backend, Data: registry} }
	run := func(target migrations.Migration) (migrations.ProjectState, error) {
		reads = reads[:0]
		peerReads = peerReads[:0]
		return executor().Migrate(ctx, loaded, dataRequest(target))
	}
	apply := func(target migrations.Migration) migrations.ProjectState {
		t.Helper()
		state, err := run(target)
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
	reopen := func() {
		t.Helper()
		if err := f.SQL.Close(); err != nil {
			t.Fatal(err)
		}
		f = open()
	}
	var oracles map[string]historicalOracle
	if err := json.Unmarshal(authoredRenameReference, &oracles); err != nil {
		t.Fatal(err)
	}
	observe := func(phase string, state migrations.ProjectState, expected, other ir.Model) {
		t.Helper()
		reopen()
		model, present := state.Model(app, expected.Name)
		_, stale := state.Model(app, other.Name)
		if !present || stale || !model.Equal(expected) {
			t.Fatal("incorrect historical identities", phase, present, stale)
		}
		holder, ok := state.Model(peerApp, box.Name)
		if !ok || holder.Fields[1].Relation == nil {
			t.Fatal("missing historical owner of the incoming foreign key", phase)
		}
		var catalog [][]any
		var primary int
		var fk bool
		if f.SQLite {
			catalog = f.readRows(t, `SELECT name FROM sqlite_schema WHERE type='table' AND name GLOB 'm1_authored_*' ORDER BY name`)
			err = f.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info(?) WHERE name='id' AND pk=1`, model.DBTable).Scan(&primary)
			if err == nil {
				err = f.SQL.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pragma_foreign_key_list(?) WHERE "table"=? AND "from"='entry_id' AND "to"='id')`, box.DBTable, model.DBTable).Scan(&fk)
			}
		} else {
			catalog = f.readRows(t, `SELECT table_name::text FROM information_schema.tables WHERE table_schema=$1 AND starts_with(table_name::text,'m1_authored_') ORDER BY table_name`, f.Namespace)
			err = f.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.table_constraints c
JOIN information_schema.key_column_usage k USING (constraint_catalog,constraint_schema,constraint_name,table_schema,table_name)
WHERE c.constraint_type='PRIMARY KEY' AND c.table_schema=$1 AND c.table_name=$2 AND k.column_name='id'`, f.Namespace, model.DBTable).Scan(&primary)
			if err == nil {
				err = f.SQL.QueryRowContext(ctx, `SELECT EXISTS(
SELECT 1 FROM pg_catalog.pg_constraint c
JOIN pg_catalog.pg_attribute a ON a.attrelid=c.conrelid AND c.conkey=ARRAY[a.attnum]
JOIN pg_catalog.pg_attribute b ON b.attrelid=c.confrelid AND c.confkey=ARRAY[b.attnum]
WHERE c.contype='f' AND c.conrelid=to_regclass($1) AND c.confrelid=to_regclass($2)
AND a.attname='entry_id' AND b.attname='id')`, f.table(box.DBTable), f.table(model.DBTable)).Scan(&fk)
			}
		}
		if err != nil {
			t.Fatal(err)
		}
		var tables []string
		for _, item := range catalog {
			tables = append(tables, item[0].(string))
		}
		qualified := f.table(model.DBTable)
		_, duplicate := f.SQL.ExecContext(ctx, "INSERT INTO "+qualified+" (id,title) SELECT 91,title FROM "+qualified+" WHERE id=1")
		oracles[mode].check(t, phase, map[string]any{"model": model.Name, "tables": tables,
			"rows": f.readRows(t, "SELECT id,title FROM "+qualified+" ORDER BY id"), "reads": reads, "primary": primary == 1, "unique": classify(duplicate) == "unique",
			"peer_target": holder.Fields[1].Relation.Target.ModelName, "peer_fk": fk, "peer_reads": peerReads,
			"peer_rows": f.readRows(t, "SELECT b.id,b.entry_id,r.title FROM "+f.table(box.DBTable)+" b JOIN "+qualified+" r ON r.id=b.entry_id ORDER BY b.id")})
	}
	history := func() [][]string {
		return [][]string{snapshot(t, f, "godj_migrations"), snapshot(t, f, "godj_migration_revision")}
	}
	initial := apply(peer)
	exec("INSERT INTO " + f.table(old.DBTable) + " (id,title) VALUES (1,'kept')")
	exec("INSERT INTO " + f.table(box.DBTable) + " (id,entry_id) VALUES (1,1)")
	fault := f.table("rename_phase_fault")
	exec("CREATE TABLE " + fault + " (phase VARCHAR(12))")
	observe("before", initial, old, next)
	before := history()
	// The peer is only in one callback's scope. A later unmodeled write must
	// still roll back if it removes the table holding the incoming FK.
	damaged := mixed
	damaged.Operations = []migrations.Operation{firstRead, split, secondRead, migrations.RunSQL{AppLabel: app,
		Forward: []migrations.SQLStatement{{SQL: `DROP TABLE {{schema}}."m1_shelf_box"`}}, Reverse: []migrations.SQLStatement{}}}
	_, err = executor().Migrate(ctx, loadChanges(t, base, peer, damaged), dataRequest(damaged))
	if err == nil || len(reads) != 2 || !reflect.DeepEqual(before, history()) {
		t.Fatal("removing the peer table after both reads escaped final verification", err, reads)
	}
	reads, peerReads = reads[:0], peerReads[:0]
	observe("before", initial, old, next)
	steps, err := executor().Plan(ctx, loaded, dataRequest(mixed))
	if err != nil || len(steps) != 1 || steps[0].Key != mixed.Key() {
		t.Fatal("plan from the old name to the new one", steps, err)
	}
	for _, dir := range []migrations.Direction{migrations.DirectionForward, migrations.DirectionBackward} {
		sql, err := migrations.RenderMigrationSQL(ctx, loaded, mixed.Key(), dir, f.Renderer)
		if err != nil || strings.Count(strings.Join(sql, "\n"), "-- RunData") != 2 {
			t.Fatal("both historical consumers must appear in the SQL preview", dir, sql, err)
		}
		if mode == "state_only" && len(sql) != 3 {
			t.Fatal("state-only rename emitted SQL beyond its two reads and one fault control", sql)
		}
	}
	if len(reads) != 0 || !reflect.DeepEqual(before, history()) {
		t.Fatal("planning changed rows or applied history")
	}
	exec("INSERT INTO " + fault + " (phase) VALUES ('forward')")
	_, err = run(mixed)
	var failure *migrations.Error
	if !errors.As(err, &failure) || failure.OperationIndex != 4 {
		t.Fatal("late forward failure", err)
	}
	observe("forward_rollback", initial, old, next)
	if !reflect.DeepEqual(before, history()) {
		t.Fatal("forward rollback changed history")
	}
	exec("DELETE FROM " + fault)
	applied := apply(mixed)
	observe("applied", applied, next, old)
	marker := history()
	apply(mixed)
	if len(reads) != 0 || !reflect.DeepEqual(marker, history()) {
		t.Fatal("repeated migrate executed the rename again")
	}
	exec("INSERT INTO " + fault + " (phase) VALUES ('reverse')")
	_, err = run(base)
	if !errors.As(err, &failure) || failure.OperationIndex != 0 {
		t.Fatal("late reverse failure", err)
	}
	observe("reverse_rollback", applied, next, old)
	if !reflect.DeepEqual(marker, history()) {
		t.Fatal("reverse rollback changed history")
	}
	exec("DELETE FROM " + fault)
	observe("reversed", apply(base), old, next)
	observe("reapplied", apply(mixed), next, old)
	apply(base)

	// A consumed intermediate name must survive planning even when the same
	// migration switches back to its original model before the final recorder.
	undo := migrations.SeparateDatabaseAndState{AppLabel: app,
		DatabaseOperations: []migrations.Operation{migrations.RunSQL{AppLabel: app, Forward: raw.Reverse, Reverse: raw.Forward}},
		StateOperations:    []migrations.Operation{migrations.RenameModel{AppLabel: app, Before: next, After: old}},
	}
	if mode == "state_only" {
		undo.DatabaseOperations = nil
	}
	chain := mixed
	chain.Operations = []migrations.Operation{firstRead, split, secondRead, undo, firstRead}
	loaded = loadChanges(t, base, peer, chain)
	for _, target := range []migrations.Migration{chain, base} {
		state := apply(target)
		reopen()
		actual, present := state.Model(app, old.Name)
		if !present || !actual.Equal(old) || !reflect.DeepEqual(reads, [][]string{{old.Name, "kept"}, {next.Name, renamedTitle}, {old.Name, "kept"}}) {
			t.Fatal("historical reads did not follow each SQL position", reads, present)
		}
		var title string
		if err := f.SQL.QueryRowContext(ctx, "SELECT title FROM "+f.table(old.DBTable)+" WHERE id=1").Scan(&title); err != nil || title != "kept" {
			t.Fatal("chained rename lost the original row", title, err)
		}
	}
	if mode == "state_only" {
		first := ir.Field{Name: "first", GoName: "First", Column: "first", Kind: ir.FieldText, Nullable: true}
		last := ir.Field{Name: "last", GoName: "Last", Column: "last", Kind: ir.FieldText, Nullable: true}
		expanded, renamed := old.Clone(), next.Clone()
		expanded.Fields = append(expanded.Fields, first)
		renamed.Fields = append(renamed.Fields, first)
		typedAlias := mixed
		typedAlias.Operations = []migrations.Operation{
			migrations.AddField{AppLabel: app, ModelName: old.Name, Field: first},
			migrations.SeparateDatabaseAndState{AppLabel: app, StateOperations: []migrations.Operation{
				migrations.RenameModel{AppLabel: app, Before: expanded, After: renamed},
			}},
			migrations.AddField{AppLabel: app, ModelName: next.Name, Field: last},
		}
		loaded = loadChanges(t, base, peer, typedAlias)
		state := apply(typedAlias)
		reopen()
		view := observeMigrationTable(t, f, table, state, app, next.Name)
		if !reflect.DeepEqual(view["columns"], []string{"id", "title", "first", "last"}) {
			t.Fatal("typed changes lost the fixed table", view)
		}
		state = apply(base)
		reopen()
		view = observeMigrationTable(t, f, table, state, app, old.Name)
		if !reflect.DeepEqual(view["columns"], []string{"id", "title"}) {
			t.Fatal("reversed typed changes left columns on the fixed table", view)
		}
	}
}
