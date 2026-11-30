package definition_test

import (
	"bytes"
	"testing"

	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/migrations/definition"
	"github.com/progresshans/godj/schema/ir"
)

func TestRunSQLDefinitionOwnsParametersAndDirection(t *testing.T) {
	value := &ir.Scalar{Kind: ir.ScalarString, String: "a<&'b"}
	op := migrations.RunSQL{AppLabel: "notes", Forward: []migrations.SQLStatement{{SQL: "SELECT %s, %s", Params: []*ir.Scalar{value, nil}}}, Reverse: []migrations.SQLStatement{}}
	encode := func(op *migrations.RunSQL) []byte {
		t.Helper()
		b, err := definition.Encode(definition.Producer{Name: "test", Version: "1"}, migrations.Migration{App: "notes", Name: "edit", Operations: []migrations.Operation{op}})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	load := func(b []byte) migrations.LoadedDefinitionSet {
		t.Helper()
		s, _, err := definition.Load(definition.Source{SourceID: "edit", Document: b})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	original := encode(&op)
	set := load(original)
	value.String = "later"
	first := set.Definitions()[0].Operations[0].(migrations.RunSQL)
	if !bytes.Equal(original, encode(&first)) || first.Reverse == nil {
		t.Fatal("loaded definition did not round-trip its scalar and explicit reverse noop")
	}
	first.Forward[0].Params[0].String = "external edit"
	got := set.Definitions()[0].Operations[0].(migrations.RunSQL)
	if !bytes.Equal(original, encode(&got)) || load(encode(&op)).Digest() == set.Digest() {
		t.Fatal("SQL history lost parameter ownership or identity")
	}
	got.Reverse = nil
	if load(encode(&got)).Digest() == set.Digest() {
		t.Fatal("irreversible and reverse noop have the same identity")
	}
	for _, document := range [][]byte{
		bytes.Replace(original, []byte(`"params":[`), []byte(`"other":true,"params":[`), 1),
		bytes.Replace(original, []byte(`"string":`), []byte(`"ignored":1,"string":`), 1),
		bytes.Replace(original, []byte(`"forward":[`), []byte(`"extra":[],"forward":[`), 1),
	} {
		if _, _, err := definition.Load(definition.Source{SourceID: "bad", Document: document}); err == nil {
			t.Fatal("malformed SQL definition accepted")
		}
	}
}
