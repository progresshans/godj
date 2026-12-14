package consumer

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"example.com/godj-project-bundle/project"
	"example.com/godj-project-bundle/records"
	"github.com/progresshans/godj/db"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/query"
)

func expandedSamples(t *testing.T, reader relatedBackend) []map[string]any {
	t.Helper()
	api, err := project.Using(reader)
	check(t, err)
	one := api.RecordsMeasure.Filter(records.MeasureFields.Code.Exact("a"))
	rows := []map[string]any{}
	for _, sample := range readRelatedInput(t).TextExpansions {
		text, fill := orm.DynamicValue(nil), orm.DynamicValue(nil)
		size := orm.DynamicValue(nil)
		if sample.Text != nil {
			text = orm.DynamicValue(*sample.Text)
		}
		if sample.Width != nil {
			size = orm.DynamicValue(*sample.Width)
		}
		if sample.Fill != nil {
			fill = orm.DynamicValue(*sample.Fill)
		}
		// Execute each operation separately: one NUL failure must not hide
		// a different result or error from either of the other functions.
		row := map[string]any{}
		for _, op := range []struct {
			name       string
			expression orm.DynamicExpression
		}{
			{"repeated", text.Repeat(size)},
			{"padded_left", text.LPad(size, fill)},
			{"padded_right", text.RPad(size, fill)},
		} {
			selection, err := one.ProjectExpressions(op.expression)
			check(t, err)
			values, err := project.SelectRecordsMeasureInto(t.Context(), one, selection)
			if err != nil {
				var native interface{ SQLState() string }
				if values == nil && sample.Text != nil && strings.ContainsRune(*sample.Text, 0) && errors.As(err, &native) && native.SQLState() == "22021" {
					row[op.name] = map[string]any{"rejected": "nul"}
					continue
				}
				t.Fatal(op.name, err)
			}
			if len(values) != 1 || len(values[0]) != 1 {
				t.Fatal("missing text expansion result", op.name, values)
			}
			row[op.name] = relatedValue(t, values[0][0])
		}
		rows = append(rows, row)
	}
	return rows
}

// A nested SELECT that counts its own row gives both groups width one.
func expandedGroups(t *testing.T, reader relatedBackend) []map[string]any {
	t.Helper()
	enabled := records.MeasureFields.Enabled
	keys, err := orm.SelectQuery(records.MeasureObjects.Using(reader).OrderBy(), orm.Project1(enabled, func(v bool) bool { return v }))
	check(t, err)
	grouped, n, err := orm.AnnotateAggregate(keys, "group_width", orm.CountRows[records.Measure]())
	check(t, err)
	text, fill := orm.Text(orm.Value[records.Measure]("x")), orm.Value[records.Measure]("가!")
	report, err := orm.SelectNamed(grouped, orm.Project4(enabled, text.Repeat(n), text.LPad(n, fill), text.RPad(n, fill),
		func(key bool, repeated, left, right orm.Optional[string]) map[string]any {
			return map[string]any{"enabled": key, "repeated": relatedValue(t, optionalText(repeated)),
				"padded_left": relatedValue(t, optionalText(left)), "padded_right": relatedValue(t, optionalText(right))}
		}))
	check(t, err)
	result, err := report.OrderBy(enabled.Asc()).All(t.Context())
	check(t, err)
	return result
}

func testExpansionSources(t *testing.T, backend relatedBackend) {
	ctx := t.Context()
	probe := &relatedReadProbe{relatedBackend: backend}
	api, err := project.Using(probe)
	check(t, err)
	relations, err := project.BindRelations()
	check(t, err)
	f := records.MeasureFields
	value, width, fill := orm.Text(relations.RecordsMeasure.Datum.Caption), orm.F(f.Other), orm.F(f.Code)
	source := records.MeasureObjects.Using(probe).OrderBy(f.ID.Asc())
	typed, err := orm.SelectInto(ctx, source, orm.Project3(value.Repeat(width), value.LPad(width, fill), value.RPad(width, fill),
		func(a, b, c orm.Optional[string]) []query.Value {
			return []query.Value{optionalText(a), optionalText(b), optionalText(c)}
		}))
	check(t, err)
	row := api.RecordsMeasure.OrderBy(f.ID.Asc())
	text, n, pad := orm.DynamicF("datum__caption"), orm.DynamicF("other"), orm.DynamicF("code")
	projection, err := row.ProjectExpressions(text.Repeat(n), text.LPad(n, pad), text.RPad(n, pad))
	check(t, err)
	dynamic, err := project.SelectRecordsMeasureInto(ctx, row, projection)
	check(t, err)
	if !reflect.DeepEqual(typed, dynamic) || len(typed) != 5 || probe.calls() != 2 || !probe.plans[0].Equal(probe.plans[1]) ||
		!typed[0][1].Equal(query.String("  ")) || !typed[2][0].IsNull() || !typed[2][2].IsNull() {
		t.Fatal("typed and dynamic padding, relationship or width", typed, dynamic)
	}
	before := probe.calls()
	for _, bad := range []orm.DynamicExpression{text.Repeat(-1), text.LPad(int64(-1)), text.RPad(-1), text.Repeat(pad), text.LPad(pad), text.RPad(n, n), text.LPad(n, "a", "b")} {
		if _, err := row.Expression(bad); err == nil {
			t.Fatal("invalid repetition or padding input was accepted")
		}
	}
	if _, err := orm.SelectInto(ctx, source, orm.Project1(value.RPad(width, fill, fill), optionalText)); err == nil {
		t.Fatal("multiple typed fills were accepted")
	}
	if probe.calls() != before {
		t.Fatal("invalid expression reached the backend")
	}
	assertRelatedJSON(t, expandedGroups(t, backend), `[{"enabled":false,"padded_left":"가x","padded_right":"x가","repeated":"xx"},{"enabled":true,"padded_left":"가!x","padded_right":"x가!","repeated":"xxx"}]`)
}

func testExpansionComposition(t *testing.T, backend relatedBackend) {
	ctx := t.Context()
	probe := &relatedReadProbe{relatedBackend: backend}
	api, err := project.Using(probe)
	check(t, err)
	f := records.MeasureFields
	two, three := orm.Value[records.Measure](int64(2)), orm.Value[records.Measure](int64(3))
	fill := []orm.ScalarOperand[records.Measure, string]{orm.Value[records.Measure]("x")}
	label := orm.Text(orm.F(f.Code)).Repeat(two).LPad(three, fill...)
	fill[0] = orm.Value[records.Measure]("not captured")
	filtered := records.MeasureObjects.Using(probe).Filter(label.GreaterThan("xcc")).OrderBy(label.Desc())
	selected, err := orm.SelectQuery(filtered, orm.Project1(label, optionalText))
	check(t, err)
	before := probe.calls()
	for range 2 {
		values, err := selected.All(ctx)
		check(t, err)
		if len(values) != 2 || !values[0].Equal(query.String("xee")) || !values[1].Equal(query.String("xdd")) || probe.calls() != before+1 {
			t.Fatal("padding filter, order or cache", values)
		}
		values[0] = query.Null()
	}
	stage, err := orm.Derive(selected)
	check(t, err)
	result := orm.Text(orm.OptionalOperand(orm.SelectedField(stage, label))).RPad(orm.Value[orm.ResultOf[records.Measure]](int64(4)))
	projection := orm.Project1(result, optionalText)
	derived, err := orm.SelectResults(stage, projection)
	check(t, err)
	values, err := derived.OrderBy(result.Asc()).All(ctx)
	check(t, err)
	if len(values) != 2 || !values[0].Equal(query.String("xdd ")) || !values[1].Equal(query.String("xee ")) {
		t.Fatal("later padded selection", values)
	}
	other, err := orm.Derive(selected)
	check(t, err)
	before = probe.calls()
	if _, err := orm.SelectResults(other, projection); err == nil || probe.calls() != before {
		t.Fatal("another result source accepted the selected label")
	}

	named, column, err := project.AnnotateRecordsMeasure(api.RecordsMeasure.OrderBy(f.ID.Asc()), "display_key", label)
	check(t, err)
	report, err := project.SelectRecordsMeasureNamedQuery(named, orm.Project1(orm.Text(orm.OptionalOperand(column)).Repeat(two), optionalText))
	check(t, err)
	values, err = report.All(ctx)
	check(t, err)
	if len(values) != 5 || !values[0].Equal(query.String("xaaxaa")) {
		t.Fatal("lost named label", values)
	}

	grouped, err := project.GroupRecordsMeasureBy(api.RecordsMeasure.OrderBy(), orm.Project1(label, optionalText),
		orm.Aggregate1(orm.Count(f.ID), func(n int64) int64 { return n }),
		func(key query.Value, count int64) map[string]any {
			return map[string]any{"key": relatedValue(t, key), "count": count}
		})
	check(t, err)
	groups, err := grouped.OrderBy(orm.GroupKey(label).Asc()).All(ctx)
	check(t, err)
	if len(groups) != 5 || groups[0]["key"] != "xaa" || groups[4]["count"] != int64(1) {
		t.Fatal("padded group key", groups)
	}
}

func testExpansionNative(t *testing.T, backend relatedBackend, vendor string, physical relatedPhysicalWriter, reopen relatedReopen, datum records.Datum) {
	ctx := t.Context()
	api, err := project.Using(backend)
	check(t, err)
	row := api.RecordsMeasure.Filter(records.MeasureFields.Code.Exact("a"))
	// Both engines accept these values, including text consumed by another
	// function before the result leaves the database.
	assertRelatedJSON(t, observeRelated(t, backend, "text_expansion_large"),
		`{"repeated":1048577,"padded_left":1048577,"padded_right":1048577}`)
	assertRelatedJSON(t, observeRelated(t, backend, "text_expansion_name"), `"aa"`)
	const count = int64(1<<18 + 1) // Four-byte code points cross the former 1 MiB boundary.
	text := orm.DynamicValue("🍊")
	for _, n := range []int64{count - 1, count} {
		checks, err := row.ProjectExpressions(text.Repeat(n).Length(), text.LPad(n, "🍊").Length(),
			text.RPad(n, "🍊").Length(), text.Repeat(n).Left(1))
		check(t, err)
		got, err := project.SelectRecordsMeasureInto(ctx, row, checks)
		check(t, err)
		want := []query.Value{query.Integer(n), query.Integer(n), query.Integer(n), query.String("🍊")}
		if len(got) != 1 || !reflect.DeepEqual(got[0], want) {
			t.Fatal("unexpected Unicode expansion", n, got)
		}
	}
	assertRangeError := func(err error) {
		t.Helper()
		if vendor == "sqlite" {
			if !errors.Is(err, &query.Error{Category: query.CategoryField, Code: query.CodeInvalidValue}) {
				t.Fatal("expected SQLite result size error", err)
			}
		} else {
			var native interface{ SQLState() string }
			if !errors.As(err, &native) || native.SQLState() != "22003" {
				t.Fatal("expected PostgreSQL integer range error", err)
			}
		}
	}
	// Use a row-dependent count so a planner cannot fold an invalid constant
	// before CASE selects the branch. Each code is one character.
	measure := records.MeasureFields
	code := orm.Text(orm.F(measure.Code))
	huge := code.Repeat(orm.Multiply(code.Length(), int64(math.MaxInt64)))
	conditional := orm.Case(orm.Value[records.Measure]("ok"), orm.When(measure.Code.Exact("e"), huge))
	probe := &relatedReadProbe{relatedBackend: backend}
	valid := records.MeasureObjects.Using(probe).Filter(measure.Code.Exact("a"))
	built := 0
	selected := orm.Project1(conditional, func(v orm.Optional[string]) query.Value {
		built++
		return optionalText(v)
	})
	cached, err := orm.SelectQuery(valid, selected)
	check(t, err)
	initial, err := cached.All(ctx)
	check(t, err)
	if len(initial) != 1 || !initial[0].Equal(query.String("ok")) || built != 1 || probe.calls() != 1 {
		t.Fatal("unselected expansion changed the result", initial)
	}
	// Earlier rows must not escape when the last row exceeds the limit.
	all, err := orm.SelectQuery(records.MeasureObjects.Using(probe).OrderBy(measure.ID.Asc()), selected)
	check(t, err)
	for i := 0; i < 2; i++ {
		failed, err := all.All(ctx)
		assertRangeError(err)
		if failed != nil || built != 1 || probe.calls() != i+2 {
			t.Fatal("failed expansion published a partial result or cached its failure", failed)
		}
	}
	again, err := cached.All(ctx)
	check(t, err)
	if !reflect.DeepEqual(again, initial) || probe.calls() != 3 {
		t.Fatal("independent cached result lost after failure", again)
	}

	for _, tooLarge := range []orm.DynamicExpression{
		text.Repeat(int64(math.MaxInt64)), text.LPad(int64(math.MaxInt64), "x"),
		text.RPad(int64(math.MaxInt64), "x"), text.Repeat(int64(math.MaxInt64)).Left(1),
	} {
		selection, err := row.ProjectExpressions(tooLarge.Length())
		check(t, err)
		values, err := project.SelectRecordsMeasureInto(ctx, row, selection)
		if values != nil {
			t.Fatal("over-budget read exposed values")
		}
		assertRangeError(err)
	}

	// Valid groups are checked in expandedGroups. A width obtained from
	// COUNT(*) must also preserve the backend's own range errors.
	keys, err := orm.SelectQuery(records.MeasureObjects.Using(backend).OrderBy(), orm.Project1(measure.Enabled, func(v bool) bool { return v }))
	check(t, err)
	grouped, groupCount, err := orm.AnnotateAggregate(keys, "group_width", orm.CountRows[records.Measure]())
	check(t, err)
	wide := orm.Multiply(groupCount, int64(math.MaxInt32))
	letter := orm.Text(orm.Value[records.Measure]("x"))
	for _, tooLarge := range []orm.TextExpression[records.Measure]{letter.Repeat(wide), letter.LPad(wide), letter.RPad(wide)} {
		expanded, err := orm.SelectNamed(grouped, orm.Project1(tooLarge, optionalText))
		check(t, err)
		result, err := expanded.All(ctx)
		if result != nil {
			t.Fatal("over-budget group exposed a result")
		}
		assertRangeError(err)
	}

	// A valid prior write and the oversized write must both roll back.
	f := records.DatumFields
	target := records.DatumObjects.Using(backend).Filter(f.ID.Exact(datum.ID))
	stored, err := target.Get(ctx)
	check(t, err)
	err = backend.Atomic(ctx, func(session db.Session) error {
		current := records.DatumObjects.Using(session).Filter(f.ID.Exact(datum.ID))
		letter := func(s string) orm.ScalarExpression[records.Datum, string] { return orm.Value[records.Datum](s) }
		size := func(n int64) orm.ScalarExpression[records.Datum, int64] { return orm.Value[records.Datum](n) }
		word := orm.Text(orm.F(f.Caption)).Trim().LPad(size(6), letter("0")).Repeat(size(2)).RPad(size(13), letter("!"))
		n, err := current.Update(ctx, orm.AssignExpression(f.Caption, word))
		check(t, err)
		result, err := current.Get(ctx)
		check(t, err)
		if n != 1 || result.Caption == nil || *result.Caption != "0Ab&É한0Ab&É한!" {
			t.Fatal("wrong composed text update", result.Caption)
		}
		large := orm.Text(letter("🍊")).Repeat(size(count))
		n, err = current.Update(ctx, orm.AssignExpression(f.Caption, large))
		check(t, err)
		result, err = current.Fresh().Get(ctx)
		check(t, err)
		if n != 1 || result.Caption == nil || *result.Caption != strings.Repeat("🍊", int(count)) {
			t.Fatal("large text update was truncated")
		}
		n, err = current.Update(ctx, orm.AssignExpression(f.Caption, orm.Text(orm.F(f.Caption)).Repeat(size(math.MaxInt64))))
		if n != 0 {
			t.Fatal("failed update published a row count", n)
		}
		return err
	})
	assertRangeError(err)
	other, err := reopen(ctx)
	check(t, err)
	after, err := records.DatumObjects.Using(other).Filter(f.ID.Exact(datum.ID)).Get(ctx)
	check(t, other.Close())
	check(t, err)
	if !reflect.DeepEqual(stored, after) {
		t.Fatal("text expansion failure changed stored data")
	}

	if vendor == "sqlite" {
		defer func() {
			_, err := target.Update(ctx, orm.Assign(f.Caption, *datum.Caption), orm.Assign(f.Amount, *datum.Amount))
			check(t, err)
		}()
		check(t, physical("datum", "caption", "CAST(X'FF' AS TEXT)", datum.ID))
		check(t, physical("datum", "amount", "'bad-width'", datum.ID))
		for _, bad := range []orm.DynamicExpression{
			text.LPad(1, orm.DynamicF("datum__caption")),
			orm.DynamicF("datum__caption").Repeat(0),
			text.RPad(orm.DynamicF("datum__amount")),
		} {
			p, err := row.ProjectExpressions(bad)
			check(t, err)
			values, err := project.SelectRecordsMeasureInto(ctx, row, p)
			if values != nil || !errors.Is(err, &query.Error{Category: query.CategoryField, Code: query.CodeInvalidValue}) {
				t.Fatal("invalid physical type was hidden", values, err)
			}
		}
	}
}

func testExpansionHTTP(t *testing.T, backend relatedBackend) {
	relations, err := project.BindRelations()
	check(t, err)
	value := orm.Text(relations.RecordsMeasure.Datum.Caption).Trim()
	marker := orm.Text(orm.Value[records.Measure]("<")).Repeat(orm.Value[records.Measure](int64(2)))
	label := value.LPad(orm.Value[records.Measure](int64(7)), marker).RPad(orm.Value[records.Measure](int64(8)), orm.Value[records.Measure](">"))
	checkTextHTTP(t, backend, label, []textHTTPCase{
		{"/measures/a", "<p>&lt;&lt;Ab&amp;É한&gt;</p>"}, {"/api/measures/a", `{"label":"<<Ab&É한>"}`},
		{"/measures/b", "<p>&lt;&lt;&lt;&lt;&lt;&lt;&lt;&gt;</p>"}, {"/api/measures/b", `{"label":"<<<<<<<>"}`},
		{"/measures/c", "<p>—</p>"}, {"/api/measures/c", `{"label":null}`},
	})
}
