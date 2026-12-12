package consumer

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"example.com/godj-project-bundle/project"
	"example.com/godj-project-bundle/records"
	"github.com/progresshans/godj/db"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/query"
)

func optionalText(value orm.Optional[string]) query.Value {
	if s, ok := value.Get(); ok {
		return query.String(s)
	}
	return query.Null()
}

func testTextExpressions(t *testing.T, backend relatedBackend) {
	probe := &relatedReadProbe{relatedBackend: backend}
	api, err := project.Using(probe)
	check(t, err)
	relations, err := project.BindRelations()
	check(t, err)
	f := records.MeasureFields
	value := orm.Text(relations.RecordsMeasure.Datum.Caption)
	trimmed := value.Trim()
	base := records.MeasureObjects.Using(probe).OrderBy(f.ID.Asc())
	typed, err := orm.SelectInto(t.Context(), base, orm.Project3(orm.F(f.Code), trimmed.Lower(), value.Reverse(),
		func(code, label, reverse orm.Optional[string]) []query.Value {
			return []query.Value{optionalText(code), optionalText(label), optionalText(reverse)}
		}))
	check(t, err)
	path := orm.DynamicF("datum__caption")
	rows := api.RecordsMeasure.OrderBy(f.ID.Asc())
	projection, err := rows.ProjectExpressions(orm.DynamicF("code"), path.Trim().Lower(), path.Reverse())
	check(t, err)
	dynamic, err := project.SelectRecordsMeasureInto(t.Context(), rows, projection)
	check(t, err)
	if !reflect.DeepEqual(typed, dynamic) || len(typed) != 5 || !probe.plans[0].Equal(probe.plans[1]) ||
		!typed[1][1].Equal(query.String("")) || !typed[2][1].IsNull() || !typed[3][2].Equal(query.String("\t \u0301e \t")) {
		t.Fatalf("typed and dynamic text rows or plans differ: %v / %v", typed, dynamic)
	}

	named, column, err := project.AnnotateRecordsMeasure(rows, "clean_caption", trimmed)
	check(t, err)
	width := orm.Text(orm.OptionalOperand(column)).Length()
	lengths, err := project.SelectRecordsMeasureNamedQuery(named, orm.Project1(width, func(n orm.Optional[int64]) orm.Optional[int64] { return n }))
	check(t, err)
	measured, err := lengths.All(t.Context())
	check(t, err)
	if n, ok := measured[0].Get(); !ok || n != 5 || measured[2].Valid() {
		t.Fatalf("length of named text lost width or nullability: %v", measured)
	}

	selected, err := orm.SelectQuery(base, orm.Project1(trimmed, func(v orm.Optional[string]) orm.Optional[string] { return v }))
	check(t, err)
	stage, err := orm.Derive(selected)
	check(t, err)
	reverse := orm.Text(orm.OptionalOperand(orm.SelectedField(stage, trimmed))).Reverse()
	second, err := orm.SelectResults(stage, orm.Project1(reverse, optionalText))
	check(t, err)
	values, err := second.OrderBy(reverse.Asc().NullsLast()).All(t.Context())
	check(t, err)
	if len(values) != 5 || !values[0].Equal(query.String("")) || !values[4].IsNull() {
		t.Fatalf("selected text ordering or NULL placement: %v", values)
	}
	other, err := orm.Derive(selected)
	check(t, err)
	count := probe.calls()
	if _, err := orm.SelectResults(other, orm.Project1(reverse, optionalText)); err == nil || probe.calls() != count {
		t.Fatal("text function accepted another result scope")
	}
	if _, err := rows.Expression(orm.DynamicF("amount").Upper()); !errors.Is(err, &query.Error{Category: query.CategoryQuery, Code: query.CodeUnsupported}) || probe.calls() != count {
		t.Fatal("numeric dynamic text operand reached the database", err)
	}
	minMax, err := orm.AggregateInto(t.Context(), base.OrderBy(), orm.Aggregate2(orm.Min(trimmed), orm.Max(trimmed),
		func(a, b orm.Optional[string]) []query.Value { return []query.Value{optionalText(a), optionalText(b)} }))
	check(t, err)
	if !minMax[0].Equal(query.String("")) || !minMax[1].Equal(query.String("Ab&É한")) {
		t.Fatal("text MIN/MAX", minMax)
	}
}

func testTextDomains(t *testing.T, backend relatedBackend, vendor string, physical relatedPhysicalWriter, datum records.Datum) {
	rollback := errors.New("roll back the text update")
	err := backend.Atomic(t.Context(), func(session db.Session) error {
		row := records.DatumObjects.Using(session).Filter(records.DatumFields.ID.Exact(datum.ID))
		text := orm.Text(orm.F(records.DatumFields.Caption))
		updated, err := row.Update(t.Context(), orm.AssignExpression(records.DatumFields.Caption, text.Trim().Reverse()))
		check(t, err)
		actual, err := row.Get(t.Context())
		check(t, err)
		if updated != 1 || actual.Caption == nil || *actual.Caption != "한É&bA" {
			t.Fatal("text expression update did not use the stored source", updated, actual.Caption)
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal("text update did not roll back", err)
	}
	base := records.MeasureObjects.Using(backend).Filter(records.MeasureFields.Code.Exact("a"))
	literal := orm.Text(orm.Value[records.Measure]("a\x00B"))
	values, err := orm.SelectInto(t.Context(), base, orm.Project3(literal.Length(), literal.Lower(), literal.Reverse(),
		func(n orm.Optional[int64], lower, reversed orm.Optional[string]) []any {
			length, _ := n.Get()
			folded, _ := lower.Get()
			back, _ := reversed.Get()
			return []any{length, folded, back}
		}))
	if vendor == "postgres" {
		var native interface{ SQLState() string }
		if values != nil || !errors.As(err, &native) || native.SQLState() != "22021" {
			t.Fatal("PostgreSQL did not reject NUL text at the native boundary", err)
		}
		return
	}
	check(t, err)
	if !reflect.DeepEqual(values, [][]any{{int64(1), "a\x00b", "B\x00a"}}) {
		t.Fatal("SQLite native length and full text after NUL", values)
	}
	defer func() {
		_, err := records.DatumObjects.Using(backend).Filter(records.DatumFields.ID.Exact(datum.ID)).Update(t.Context(), orm.Assign(records.DatumFields.Caption, *datum.Caption))
		check(t, err)
	}()
	relations, err := project.BindRelations()
	check(t, err)
	text := orm.Text(relations.RecordsMeasure.Datum.Caption)
	for _, invalid := range []string{"X'0011'", "CAST(X'FF' AS TEXT)"} {
		check(t, physical("datum", "caption", invalid, datum.ID))
		for _, transform := range []orm.TextExpression[records.Measure]{text.Reverse(), text.Trim()} {
			built := 0
			results, err := orm.SelectInto(t.Context(), base, orm.Project1(transform, func(v orm.Optional[string]) string { built++; return "" }))
			if !errors.Is(err, &query.Error{Category: query.CategoryField, Code: query.CodeInvalidValue}) || results != nil || built != 0 {
				t.Fatal("physical text error published a value", invalid, results, built, err)
			}
		}
	}
}

type textHTTPCase struct{ path, expected string }

func testTextHTTP(t *testing.T, backend relatedBackend) {
	relations, err := project.BindRelations()
	check(t, err)
	value := orm.Text(relations.RecordsMeasure.Datum.Caption).Trim()
	checkTextHTTP(t, backend, value, []textHTTPCase{
		{"/measures/a", "<p>Ab&amp;É한</p>"}, {"/api/measures/a", `{"label":"Ab&É한"}`},
		{"/measures/b", "<p></p>"}, {"/api/measures/b", `{"label":""}`},
		{"/measures/c", "<p>—</p>"}, {"/api/measures/c", `{"label":null}`},
	})
}

func checkTextHTTP(t *testing.T, backend relatedBackend, value orm.TextExpression[records.Measure], samples []textHTTPCase) {
	t.Helper()
	api, err := project.Using(backend)
	check(t, err)
	// Both representations use a fresh public ORM query for the current request.
	app := http.NewServeMux()
	handler := func(w http.ResponseWriter, r *http.Request) {
		rows := api.RecordsMeasure.Filter(records.MeasureFields.Code.Exact(r.PathValue("code")))
		result, err := project.SelectRecordsMeasureInto(r.Context(), rows, orm.Project1(value, func(v orm.Optional[string]) orm.Optional[string] { return v }))
		if err != nil || len(result) > 1 {
			http.Error(w, "read failed", http.StatusInternalServerError)
			return
		}
		if len(result) == 0 {
			http.NotFound(w, r)
			return
		}
		var label *string
		if text, present := result[0].Get(); present {
			label = &text
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]*string{"label": label})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		display := "—"
		if label != nil {
			display = html.EscapeString(*label)
		}
		_, _ = fmt.Fprintf(w, "<p>%s</p>", display)
	}
	app.HandleFunc("GET /measures/{code}", handler)
	app.HandleFunc("GET /api/measures/{code}", handler)
	server := httptest.NewServer(app)
	defer server.Close()
	for _, sample := range samples {
		response, err := server.Client().Get(server.URL + sample.path)
		check(t, err)
		contents, err := io.ReadAll(response.Body)
		check(t, err)
		check(t, response.Body.Close())
		if response.StatusCode != http.StatusOK {
			t.Fatal(sample.path, response.StatusCode)
		}
		if strings.HasPrefix(sample.path, "/api/") {
			assertRelatedJSON(t, json.RawMessage(contents), sample.expected)
		} else if string(contents) != sample.expected {
			t.Fatalf("%s: got %q", sample.path, contents)
		}
	}
}
