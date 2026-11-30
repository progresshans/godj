package definition_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/migrations/definition"
	"github.com/progresshans/godj/schema/ir"
)

func TestSeparatedDefinitionOwnsBothOperationLists(t *testing.T) {
	t.Parallel()
	const app = "notes"
	action := func(value string) migrations.RunSQL {
		return migrations.RunSQL{AppLabel: app, Forward: []migrations.SQLStatement{{
			SQL: "SELECT %s", Params: []*ir.Scalar{{Kind: ir.ScalarString, String: value}},
		}}, Reverse: []migrations.SQLStatement{}}
	}
	physical, state := action("physical"), action("state")
	nested := migrations.SeparateDatabaseAndState{AppLabel: app, DatabaseOperations: []migrations.Operation{&physical}}
	group := migrations.SeparateDatabaseAndState{AppLabel: app, DatabaseOperations: []migrations.Operation{&nested}, StateOperations: []migrations.Operation{&state}}
	encode := func(op migrations.Operation) ([]byte, error) {
		return definition.Encode(definition.Producer{Name: "external", Version: "1"},
			migrations.Migration{App: app, Name: "split", Operations: []migrations.Operation{op}})
	}
	original, err := encode(&group)
	if err != nil {
		t.Fatal(err)
	}
	loaded, report, err := definition.Load(definition.Source{SourceID: "split", Document: original})
	if err != nil || report.OperationsDecoded != 4 {
		t.Fatal(report, err)
	}
	state.Forward[0].Params[0].String = "changed original"
	physical.Forward[0].Params[0].String = "changed original"
	first := loaded.Definitions()[0].Operations[0].(migrations.SeparateDatabaseAndState)
	first.StateOperations[0].(migrations.RunSQL).Forward[0].Params[0].String = "changed copy"
	first.DatabaseOperations[0].(migrations.SeparateDatabaseAndState).DatabaseOperations[0].(migrations.RunSQL).Forward[0].Params[0].String = "changed copy"
	second := loaded.Definitions()[0].Operations[0].(migrations.SeparateDatabaseAndState)
	stable, err := encode(second)
	if err != nil || !bytes.Equal(original, stable) {
		t.Fatal("loading or exposing the nested operations lost ownership", err)
	}
	second.DatabaseOperations, second.StateOperations = second.StateOperations, second.DatabaseOperations
	swapped, err := encode(second)
	if err != nil {
		t.Fatal(err)
	}
	reordered, _, err := definition.Load(definition.Source{SourceID: "split", Document: swapped})
	if err != nil || reordered.Digest() == loaded.Digest() {
		t.Fatal("the same operations assigned to different sides need different identities", err)
	}
	for _, doc := range [][]byte{
		bytes.Replace(original, []byte(`"state_operations":[`), []byte(`"extra":true,"state_operations":[`), 1),
		bytes.Replace(original, []byte(`"database_operations":[`), []byte(`"missing":[`), 1),
		bytes.Replace(original, []byte(`"kind":"run_sql"`), []byte(`"kind":"unknown"`), 1),
	} {
		if _, _, err := definition.Load(definition.Source{SourceID: "invalid", Document: doc}); err == nil {
			t.Fatal("malformed nested definition accepted")
		}
	}
	bad := migrations.SeparateDatabaseAndState{AppLabel: app, DatabaseOperations: []migrations.Operation{nil}}
	if _, err := encode(bad); err == nil {
		t.Fatal("untyped member accepted")
	}
	foreign := action("other")
	foreign.AppLabel = "another"
	bad.DatabaseOperations[0] = foreign
	if _, err := encode(bad); err == nil {
		t.Fatal("foreign operation accepted")
	}
	bad.DatabaseOperations[0] = &bad
	if _, err := encode(&bad); err == nil {
		t.Fatal("cyclic caller-owned group accepted")
	}
	if _, err := migrations.NewStateReconstructor(migrations.Migration{App: app, Name: "cycle", Operations: []migrations.Operation{&bad}}); err == nil {
		t.Fatal("cyclic group reached state reconstruction")
	}
	var deep migrations.Operation = action("nested")
	limitReached := false
	for depth := 1; depth <= 33; depth++ {
		deep = migrations.SeparateDatabaseAndState{AppLabel: app, DatabaseOperations: []migrations.Operation{deep}}
		doc, err := encode(deep)
		if err != nil {
			limitReached = true
			continue
		}
		if _, _, err := definition.Load(definition.Source{SourceID: "roundtrip", Document: doc}); err != nil || limitReached {
			t.Fatalf("writer and reader disagree at depth %d: %v", depth, err)
		}
	}
	if !limitReached {
		t.Fatal("a deeply nested operation exceeded the wire depth")
	}
	// Each list fits by itself. The wrapper and both lists share one allowance.
	noops := make([]migrations.Operation, definition.MaxOperationsPerMigration/2)
	for i := range noops {
		noops[i] = migrations.RunSQL{AppLabel: app, Forward: []migrations.SQLStatement{}, Reverse: []migrations.SQLStatement{}}
	}
	tooMany := migrations.SeparateDatabaseAndState{AppLabel: app, DatabaseOperations: noops, StateOperations: noops}
	if _, err := encode(tooMany); err == nil {
		t.Fatal("writer accepted oversized combined operation lists")
	}
	wire := make([]json.RawMessage, len(noops))
	for i := range wire {
		wire[i] = json.RawMessage(`{"kind":"run_sql","app_label":"notes","forward":[],"reverse":[]}`)
	}
	array, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	oversized, err := encode(migrations.SeparateDatabaseAndState{AppLabel: app})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"database_operations", "state_operations"} {
		prefix := []byte(`"` + key + `":`)
		oversized = bytes.Replace(oversized, append(bytes.Clone(prefix), '[', ']'), append(prefix, array...), 1)
	}
	_, report, err = definition.Load(definition.Source{SourceID: "oversized", Document: oversized})
	limit, reported := report.Failure()
	if err == nil || !reported || limit.Limit != "operations_per_migration" || limit.Actual != definition.MaxOperationsPerMigration+1 {
		t.Fatal("reader did not count both sides and the wrapper", limit, err)
	}
}
