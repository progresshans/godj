package consumer

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"example.com/godj-project-bundle/project"
	"example.com/godj-project-bundle/records"
	"github.com/progresshans/godj/db"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/query"
)

func testComposedTextSources(t *testing.T, backend relatedBackend) {
	probe := &relatedReadProbe{relatedBackend: backend}
	api, err := project.Using(probe)
	check(t, err)
	relations, err := project.BindRelations()
	check(t, err)
	f := records.MeasureFields
	code := orm.Text(orm.F(f.Code))
	caption := orm.Text(relations.RecordsMeasure.Datum.Caption).Trim()
	label := code.Concat(orm.Value[records.Measure](":"), caption)
	width := orm.F(f.Other)
	source := records.MeasureObjects.Using(probe).OrderBy(f.ID.Asc())
	typed, err := orm.SelectInto(t.Context(), source, orm.Project2(label, label.Right(width),
		func(full, tail orm.Optional[string]) []query.Value {
			return []query.Value{optionalText(full), optionalText(tail)}
		}))
	check(t, err)
	base := api.RecordsMeasure.OrderBy(f.ID.Asc())
	dynamic := orm.DynamicF("code").Concat(":", orm.DynamicF("datum__caption").Trim())
	projection, err := base.ProjectExpressions(dynamic, dynamic.Right(orm.DynamicF("other")))
	check(t, err)
	rows, err := project.SelectRecordsMeasureInto(t.Context(), base, projection)
	check(t, err)
	if !reflect.DeepEqual(typed, rows) || !probe.plans[0].Equal(probe.plans[1]) || len(rows) != 5 ||
		!rows[0][0].Equal(query.String("a:Ab&É한")) || !rows[0][1].Equal(query.String("É한")) ||
		!rows[2][0].Equal(query.String("c:")) || !rows[2][1].IsNull() {
		t.Fatal("typed/dynamic plans, related label or nullable width", rows)
	}
	named, col, err := project.AnnotateRecordsMeasure(base, "caption_key", caption)
	check(t, err)
	namedLabel := code.Concat(orm.OptionalOperand(col))
	namedQuery, err := project.SelectRecordsMeasureNamedQuery(named, orm.Project1(namedLabel, optionalText))
	check(t, err)
	labels, err := namedQuery.All(t.Context())
	check(t, err)
	if len(labels) != 5 || !labels[0].Equal(query.String("aAb&É한")) || !labels[2].Equal(query.String("c")) {
		t.Fatal("later operand lost its annotation", labels)
	}
	assertRelatedJSON(t, groupedTextSuffixes(t, probe), `[{"enabled":false,"suffix":"ef"},{"enabled":true,"suffix":"def"}]`)
	selected, err := orm.SelectQuery(source, orm.Project1(caption, optionalText))
	check(t, err)
	stage, err := orm.Derive(selected)
	check(t, err)
	prefix := orm.Text(orm.Value[orm.ResultOf[records.Measure]]("/"))
	resultLabel := prefix.Concat(orm.OptionalOperand(orm.SelectedField(stage, caption)))
	report := orm.Project1(resultLabel, optionalText)
	read, err := orm.SelectResults(stage, report)
	check(t, err)
	reportRows, err := read.OrderBy(resultLabel.Asc()).All(t.Context())
	check(t, err)
	if len(reportRows) != 5 || !reportRows[0].Equal(query.String("/")) || !reportRows[4].Equal(query.String("/Ab&É한")) {
		t.Fatal("composed result column", reportRows)
	}
	other, err := orm.Derive(selected)
	check(t, err)
	calls := probe.calls()
	if _, err := orm.SelectResults(other, report); err == nil {
		t.Fatal("accepted a selected field from another stage")
	}
	for _, invalid := range []orm.DynamicExpression{
		dynamic.Concat(orm.DynamicF("other")), dynamic.Right(orm.DynamicF("code")), dynamic.Replace("x", 1),
		dynamic.Substr(0), dynamic.Left(-2), dynamic.Right(-1), dynamic.Substr(1, 2, 3), dynamic.Replace("x", "y", "z"),
	} {
		if _, err := base.Expression(invalid); err == nil {
			t.Fatal("accepted the wrong position, type or arity")
		}
	}
	if probe.calls() != calls {
		t.Fatal("invalid text expression reached the database")
	}

	// More than PostgreSQL's maximum number of direct function arguments.
	parts := make([]any, 150)
	for i := range parts {
		parts[i] = orm.DynamicF("code")
	}
	wide := orm.DynamicF("code").Concat(orm.DynamicF("code"), parts...)
	selection, err := base.ProjectExpressions(wide)
	check(t, err)
	values, err := project.SelectRecordsMeasureInto(t.Context(), base.Filter(f.Code.Exact("a")), selection)
	check(t, err)
	if len(values) != 1 || !values[0][0].Equal(query.String(strings.Repeat("a", 152))) {
		t.Fatal("wide Concat", values)
	}
}

// The named column and the joined model read the same nullable relation.
// A second row with the same target still has its own computed label.
func testNamedTextJoin(t *testing.T, backend relatedBackend) {
	ctx := t.Context()
	probe := &relatedReadProbe{relatedBackend: backend}
	api, err := project.Using(probe)
	check(t, err)
	relations, err := project.BindRelations()
	check(t, err)
	f := records.MeasureFields
	label := orm.Text(orm.F(f.Code)).Concat(orm.Value[records.Measure](":"), orm.Text(relations.RecordsMeasure.Datum.Caption).Trim())
	named, key, err := project.AnnotateRecordsMeasure(api.RecordsMeasure.OrderBy(f.ID.Asc()), "display_label", label)
	check(t, err)
	joined, err := named.SelectRelatedPaths("datum")
	check(t, err)
	want := []struct{ label, datum string }{
		{"a:Ab&É한", "d1"}, {"b:", "d2"}, {"c:", ""}, {"d:\t e\u0301 \t", "d3"}, {"e:Ab&É한", "d1"},
	}
	for read := range 2 {
		rows, err := joined.All(ctx)
		check(t, err)
		if len(rows) != len(want) {
			t.Fatalf("read %d returned %d rows", read, len(rows))
		}
		for i, row := range rows {
			value, err := key.Get(row)
			check(t, err)
			if got, ok := value.Get(); !ok || got != want[i].label {
				t.Fatalf("row %d display label %q, present %t", i, got, ok)
			}
			datum, found, err := row.Value.Datum(ctx)
			check(t, err)
			if found != (want[i].datum != "") || found && (datum == nil || datum.Code != want[i].datum) {
				t.Fatalf("row %d joined datum mismatch", i)
			}
		}
		if probe.calls() != 1 || probe.closed.Load() != 1 {
			t.Fatalf("read %d queries %d closed %d", read, probe.calls(), probe.closed.Load())
		}
	}
}

func testComposedTextNative(t *testing.T, backend relatedBackend, vendor string, physical relatedPhysicalWriter, datum records.Datum) {
	rollback := errors.New("revert composed text")
	err := backend.Atomic(t.Context(), func(session db.Session) error {
		row := records.DatumObjects.Using(session).Filter(records.DatumFields.ID.Exact(datum.ID))
		word := orm.Text(orm.F(records.DatumFields.Caption)).Trim()
		rewritten := word.Replace(orm.Value[records.Datum]("&"), orm.Value[records.Datum]("/")).Right(orm.Value[records.Datum](int64(3))).Concat(orm.Value[records.Datum]("!"))
		n, err := row.Update(t.Context(), orm.AssignExpression(records.DatumFields.Caption, rewritten))
		check(t, err)
		stored, err := row.Get(t.Context())
		check(t, err)
		if n != 1 || stored.Caption == nil || *stored.Caption != "/É한!" {
			t.Fatal("update changed placeholder order or contents", stored.Caption)
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal("text update did not roll back", err)
	}
	api, err := project.Using(backend)
	check(t, err)
	row := api.RecordsMeasure.Filter(records.MeasureFields.Code.Exact("a"))
	expanded := orm.DynamicValue(strings.Repeat("ab", 1000)).Replace("a", strings.Repeat("한", 64))
	width, err := row.ProjectExpressions(expanded.Length())
	check(t, err)
	length, err := project.SelectRecordsMeasureInto(t.Context(), row, width)
	check(t, err)
	if len(length) != 1 || !length[0][0].Equal(query.Integer(65000)) {
		t.Fatal("replacement result lost characters", length)
	}
	source := orm.DynamicValue("a\x00Bc")
	proj, err := row.ProjectExpressions(source.Concat("z"), source.StrIndex("B"), source.Replace("B", "!"), source.Substr(1, 4), source.Right(2))
	check(t, err)
	values, err := project.SelectRecordsMeasureInto(t.Context(), row, proj)
	if vendor == "postgres" {
		var native interface{ SQLState() string }
		if values != nil || !errors.As(err, &native) || native.SQLState() != "22021" {
			t.Fatal("PostgreSQL text NUL", values, err)
		}
		return
	}
	check(t, err)
	want := [][]query.Value{{query.String("a\x00Bcz"), query.Integer(3), query.String("a\x00!c"), query.String("a"), query.String("a")}}
	if !reflect.DeepEqual(values, want) {
		t.Fatal("SQLite NUL behavior", values)
	}
	restore := records.DatumObjects.Using(backend).Filter(records.DatumFields.ID.Exact(datum.ID))
	defer func() {
		_, err := restore.Update(t.Context(), orm.Assign(records.DatumFields.Caption, *datum.Caption), orm.Assign(records.DatumFields.Amount, *datum.Amount))
		check(t, err)
	}()
	check(t, physical("datum", "caption", "CAST(X'FF' AS TEXT)", datum.ID))
	check(t, physical("datum", "amount", "'not an integer'", datum.ID))
	for _, bad := range []orm.DynamicExpression{
		orm.DynamicValue("ok").Concat(orm.DynamicF("datum__caption")),
		orm.DynamicValue("ok").Replace("o", orm.DynamicF("datum__caption")),
		orm.DynamicValue("ok").Right(orm.DynamicF("datum__amount")),
	} {
		p, err := row.ProjectExpressions(bad)
		check(t, err)
		values, err := project.SelectRecordsMeasureInto(t.Context(), row, p)
		if values != nil || !errors.Is(err, &query.Error{Category: query.CategoryField, Code: query.CodeInvalidValue}) {
			t.Fatal("invalid later operand produced a value", values, err)
		}
	}
}

func testComposedTextHTTP(t *testing.T, backend relatedBackend) {
	relations, err := project.BindRelations()
	check(t, err)
	title := orm.Text(relations.RecordsMeasure.Datum.Caption).Trim()
	type hit struct {
		Code    string
		Excerpt string
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /search", func(w http.ResponseWriter, r *http.Request) {
		word := r.URL.Query().Get("q")
		if word == "" {
			http.Error(w, "missing search term", http.StatusBadRequest)
			return
		}
		fields := records.MeasureFields
		at := title.StrIndex(orm.Value[records.Measure](word))
		excerpt := title.Substr(at, orm.Value[records.Measure](int64(2)))
		rows, err := orm.SelectInto(r.Context(), records.MeasureObjects.Using(backend).Filter(at.GreaterThan(0)).OrderBy(fields.Code.Asc()),
			orm.Project2(fields.Code, excerpt, func(code string, text orm.Optional[string]) hit {
				s, _ := text.Get()
				return hit{code, s}
			}))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(rows)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	response, err := server.Client().Get(server.URL + "/search?q=" + url.QueryEscape("É"))
	check(t, err)
	defer response.Body.Close()
	var found []hit
	check(t, json.NewDecoder(response.Body).Decode(&found))
	if response.StatusCode != http.StatusOK || !reflect.DeepEqual(found, []hit{{"a", "É한"}, {"e", "É한"}}) {
		t.Fatal("search did not return the matching related excerpts", response.StatusCode, found)
	}
}
