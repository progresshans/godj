package output_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/progresshans/godj/api/output"
	"github.com/progresshans/godj/serializers"
)

func TestOptionalOutputMembersPreserveWirePresenceAndSchema(t *testing.T) {
	type summary struct {
		show bool
		note *string
	}
	var reads []string
	shown := func(v summary) bool { return v.show }
	shape := output.Object(
		output.OptionalField("note", output.Nullable(output.String()), shown, func(v summary) *string {
			reads = append(reads, "note")
			return v.note
		}),
		output.Field("id", output.Int64(), func(summary) int64 {
			reads = append(reads, "id")
			return math.MaxInt64
		}),
		output.OptionalField("open", output.Boolean(), shown, func(summary) bool {
			reads = append(reads, "open")
			return false
		}),
	)
	o := prepare(t, shape, serializers.Limits{})
	raw, err := serializers.Encode(o.Schema().Value(), serializers.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	expected := `{"type":"object","properties":{"note":{"anyOf":[{"type":"string"},{"type":"null"}]},"id":{"type":"integer","format":"int64","minimum":-9223372036854775808,"maximum":9223372036854775807},"open":{"type":"boolean"}},"additionalProperties":false,"required":["id"]}`
	if len(reads) != 0 || !reflect.DeepEqual(schemaJSON(t, raw), schemaJSON(t, []byte(expected))) {
		t.Fatal("declaration invoked a getter or changed property presence", string(raw), reads)
	}
	capture, err := os.ReadFile("testdata/field-presence-drf318.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Wire map[string]string `json:"wire"`
	}
	if err := json.Unmarshal(capture, &reference); err != nil || len(reference.Wire) != 3 {
		t.Fatal("invalid DRF presence observations", err)
	}
	empty := ""
	for _, tc := range []struct {
		value summary
		name  string
		reads []string
	}{
		{summary{note: &empty}, "absent", []string{"id"}},
		{summary{show: true}, "null_and_false", []string{"note", "id", "open"}},
		{summary{true, &empty}, "empty_and_false", []string{"note", "id", "open"}},
	} {
		reads = nil
		body, err := o.Encode(t.Context(), tc.value)
		if err != nil || string(body) != reference.Wire[tc.name] || !slices.Equal(reads, tc.reads) {
			t.Fatalf("encoded %s, reads %v, error %v", body, reads, err)
		}
	}
}

func TestOptionalOutputChecksPresenceBeforeReadingValues(t *testing.T) {
	read := func(v string) string { return v }
	include := func(string) bool { return true }
	field := output.OptionalField("message", output.String(), include, read)
	for _, shape := range []output.Shape[string]{
		output.Object(output.OptionalField("message", output.String(), nil, read)),
		output.Object(output.OptionalField[string, string]("message", output.String(), include, nil)),
		output.Object(output.OptionalField("message", output.Shape[string]{}, include, read)),
		output.Object(field, output.Field("message", output.String(), read)),
	} {
		if _, err := output.New(shape, serializers.Limits{}); err == nil {
			t.Fatal("invalid optional output declaration accepted")
		}
	}
	var reads int
	get := func(bool) string {
		reads++
		return string([]byte{0xff})
	}
	shape := output.Object(output.OptionalField("message", output.String(), func(v bool) bool { return v }, get))
	tight := prepare(t, shape, serializers.Limits{MaxDepth: 1, MaxValues: 1, MaxDocumentBytes: 2})
	normal := prepare(t, shape, serializers.Limits{})
	if body, err := tight.Encode(t.Context(), false); err != nil || string(body) != "{}" || reads != 0 {
		t.Fatal("absent member consumed a value or depth budget", string(body), err, reads)
	}
	if body, err := tight.Encode(t.Context(), true); err == nil || body != nil || reads != 0 {
		t.Fatal("over-budget value getter ran", string(body), err, reads)
	}
	if body, err := normal.Encode(t.Context(), true); err == nil || body != nil || reads != 1 {
		t.Fatal("present invalid data escaped validation", string(body), err, reads)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	stop := output.Object(output.OptionalField("message", output.String(), func(bool) bool {
		cancel()
		return false
	}, get))
	if body, err := prepare(t, stop, serializers.Limits{}).Encode(ctx, true); !errors.Is(err, context.Canceled) || body != nil || reads != 1 {
		t.Fatal("cancelled presence check published bytes", string(body), err, reads)
	}
}

func TestOptionalOutputSelectionIsRequestLocal(t *testing.T) {
	o := prepare(t, output.Object(output.OptionalField("even", output.Int64(),
		func(number int64) bool { return number%2 == 0 }, func(number int64) int64 { return number })), serializers.Limits{})
	start := make(chan struct{})
	type result struct {
		number int64
		body   []byte
		err    error
	}
	const requests = 32
	done := make(chan result, requests)
	for i := range int64(requests) {
		go func() {
			<-start
			body, err := o.Encode(t.Context(), i)
			done <- result{i, body, err}
		}()
	}
	close(start)
	for range requests {
		r := <-done
		want := "{}"
		if r.number%2 == 0 {
			want = fmt.Sprintf(`{"even":%d}`, r.number)
		}
		if r.err != nil || string(r.body) != want {
			t.Errorf("request %d returned %s, %v", r.number, r.body, r.err)
		}
	}
}
