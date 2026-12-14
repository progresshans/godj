package consumer

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"example.com/godj-project-bundle/project"
	"example.com/godj-project-bundle/records"
	"github.com/progresshans/godj/db"
	"github.com/progresshans/godj/decimal"
	"github.com/progresshans/godj/duration"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/query"
)

type relatedInput struct {
	TextExpansions []struct {
		Text  *string
		Width *int64
		Fill  *string
	} `json:"text_expansions"`
	TextSamples    []*string   `json:"text_samples"`
	SlicePositions [][2]*int64 `json:"slice_positions"`
	Groups         []struct {
		Key   string
		Limit int64
	}
	Data []struct {
		Key     string
		Caption *string
		Amount  *int64
		Score   *float64
		Price   *string
		Elapsed *int64
		Flag    bool
		Group   *string
	}
	Measures []struct {
		Code    string
		Amount  int64
		Other   *int64
		Enabled bool
		Datum   *string
	}
	Details []struct {
		Measure string
		Bonus   int64
		Enabled bool
	}
}

type relatedSeed struct {
	groups   map[string]records.Group
	data     map[string]records.Datum
	measures map[string]records.Measure
	details  map[string]records.Detail
}

func readRelatedInput(t *testing.T) relatedInput {
	t.Helper()
	data, err := os.ReadFile("input.json")
	check(t, err)
	var input relatedInput
	check(t, json.Unmarshal(data, &input))
	return input
}

func seedRelated(t *testing.T, backend db.Mutator) relatedSeed {
	t.Helper()
	input := readRelatedInput(t)
	result := relatedSeed{groups: map[string]records.Group{}, data: map[string]records.Datum{}, measures: map[string]records.Measure{}, details: map[string]records.Detail{}}
	for _, row := range input.Groups {
		value, err := records.GroupObjects.Create(t.Context(), backend, records.NewGroupCreate(row.Limit))
		check(t, err)
		result.groups[row.Key] = value
	}
	for _, row := range input.Data {
		input := records.NewDatumCreate(row.Key, row.Flag)
		if row.Caption != nil {
			input = input.WithCaption(*row.Caption)
		}
		if row.Amount != nil {
			input = input.WithAmount(*row.Amount)
		}
		if row.Score != nil {
			input = input.WithScore(*row.Score)
		}
		if row.Price != nil {
			value, err := decimal.Parse(*row.Price)
			check(t, err)
			input = input.WithPrice(value)
		}
		if row.Elapsed != nil {
			input = input.WithElapsed(duration.FromMicroseconds(*row.Elapsed))
		}
		if row.Group != nil {
			input = input.WithGroupID(result.groups[*row.Group].ID)
		}
		value, err := records.DatumObjects.Create(t.Context(), backend, input)
		check(t, err)
		result.data[row.Key] = value
	}
	for _, row := range input.Measures {
		input := records.NewMeasureCreate(row.Code, row.Amount, row.Enabled)
		if row.Other != nil {
			input = input.WithOther(*row.Other)
		}
		if row.Datum != nil {
			input = input.WithDatumID(result.data[*row.Datum].ID)
		}
		value, err := records.MeasureObjects.Create(t.Context(), backend, input)
		check(t, err)
		result.measures[row.Code] = value
	}
	for _, row := range input.Details {
		value, err := records.DetailObjects.Create(t.Context(), backend, records.NewDetailCreate(result.measures[row.Measure].ID, row.Bonus, row.Enabled))
		check(t, err)
		result.details[row.Measure] = value
	}
	return result
}

func relatedValue(t *testing.T, value query.Value) any {
	t.Helper()
	switch value.Kind() {
	case query.ValueNull:
		return nil
	case query.ValueInteger:
		n, _ := value.Integer()
		return n
	case query.ValueFloat:
		n, _ := value.Float()
		return n
	case query.ValueString:
		n, _ := value.String()
		return n
	case query.ValueBoolean:
		n, _ := value.Boolean()
		return n
	case query.ValueDecimal:
		n, _ := value.Decimal()
		return n.String()
	case query.ValueDuration:
		n, _ := value.Duration()
		micros, err := n.TotalMicroseconds()
		check(t, err)
		return micros
	default:
		t.Fatalf("unowned related reference value: %s", value.Kind())
		return nil
	}
}

// COUNT(*) must stay in the outer row group's scope when it supplies
// a character count. An inner SELECT can count its own single row.
func groupedTextSuffixes(t *testing.T, reader relatedBackend) []map[string]any {
	t.Helper()
	fields := records.MeasureFields
	keys, err := orm.SelectQuery(records.MeasureObjects.Using(reader).OrderBy(), orm.Project1(fields.Enabled, func(v bool) bool { return v }))
	check(t, err)
	grouped, count, err := orm.AnnotateAggregate(keys, "group_width", orm.CountRows[records.Measure]())
	check(t, err)
	suffix := orm.Text(orm.Value[records.Measure]("abcdef")).Right(count)
	report, err := orm.SelectNamed(grouped, orm.Project2(fields.Enabled, suffix,
		func(enabled bool, v orm.Optional[string]) map[string]any {
			return map[string]any{"enabled": enabled, "suffix": relatedValue(t, optionalText(v))}
		}))
	check(t, err)
	rows, err := report.OrderBy(fields.Enabled.Asc()).All(t.Context())
	check(t, err)
	return rows
}

func observeRelated(t *testing.T, reader relatedBackend, name string) any {
	t.Helper()
	api, err := project.Using(reader)
	check(t, err)
	base := api.RecordsMeasure.OrderBy(records.MeasureFields.ID.Asc())
	amount, target := orm.DynamicF("amount"), orm.DynamicF("datum__amount")
	added := amount.Add(target)
	equal := amount.Add(int64(1)).Exact(target.Multiply(int64(2)))
	projectRows := func(source project.RecordsMeasureQuery, names []string, inputs ...orm.DynamicExpression) []map[string]any {
		selection, err := source.ProjectExpressions(inputs...)
		check(t, err)
		values, err := project.SelectRecordsMeasureInto(t.Context(), source, selection)
		check(t, err)
		rows := make([]map[string]any, 0, len(values))
		for _, values := range values {
			row := map[string]any{}
			for index, value := range values {
				row[names[index]] = relatedValue(t, value)
			}
			rows = append(rows, row)
		}
		return rows
	}
	rows := func(value orm.DynamicExpression) any {
		return projectRows(base, []string{"code", "value"}, orm.DynamicF("code"), value)
	}
	codes := func(input orm.DynamicPredicate) any {
		predicate, err := base.ExpressionPredicate(input)
		check(t, err)
		values, err := project.SelectRecordsMeasureInto(t.Context(), base.Filter(predicate), orm.Project1(records.MeasureFields.Code, func(value string) string { return value }))
		check(t, err)
		return values
	}
	switch name {
	case "forward_add":
		return rows(added)
	case "forward_chain_add":
		return rows(amount.Add(orm.DynamicF("datum__group__limit")))
	case "rhs_exact":
		return codes(equal)
	case "rhs_ordered":
		return codes(amount.Add(int64(1)).LessThan(target.Multiply(int64(2))))
	case "rhs_not":
		return codes(orm.DynamicNot(equal))
	case "related_both_sides":
		return codes(target.LessThan(orm.DynamicF("detail__bonus")))
	case "predicate_or_missing":
		predicate, err := base.ExpressionPredicate(equal)
		check(t, err)
		relations, err := project.BindRelations()
		check(t, err)
		values, err := project.SelectRecordsMeasureInto(t.Context(), base.Filter(orm.Or(predicate, relations.RecordsMeasure.Datum.IsNull(true))), orm.Project1(records.MeasureFields.Code, func(value string) string { return value }))
		check(t, err)
		return values
	case "case_rhs_related":
		return rows(orm.DynamicCase("other", orm.DynamicWhen(equal, "same")))
	case "case_related_predicate":
		// A direct relation lookup inside CASE exercises the field-lookup path,
		// while the chosen result still uses the common related scalar operand.
		relations, err := project.BindRelations()
		check(t, err)
		value := orm.Case(orm.F(records.MeasureFields.Amount), orm.When(relations.RecordsMeasure.Datum.Flag.Exact(true), relations.RecordsMeasure.Datum.Amount))
		values, err := project.SelectRecordsMeasureInto(t.Context(), base, orm.Project2(records.MeasureFields.Code, value, func(code string, value orm.Optional[int64]) map[string]any {
			var raw any
			if number, present := value.Get(); present {
				raw = number
			}
			return map[string]any{"code": code, "value": raw}
		}))
		check(t, err)
		return values
	case "reverse_add":
		return rows(amount.Add(orm.DynamicF("detail__bonus")))
	case "mixed_route":
		return rows(orm.DynamicF("detail__measure__datum__amount"))
	case "related_group":
		key, err := base.Expression(target)
		check(t, err)
		value, err := base.Expression(added)
		check(t, err)
		grouped, err := project.GroupRecordsMeasureBy(base.OrderBy(), orm.Project1(key, func(key query.Value) query.Value { return key }),
			orm.Aggregate3(value.Sum(), value.Avg(), orm.Count(value), func(sum, avg query.Value, count int64) map[string]any {
				return map[string]any{"sum": relatedValue(t, sum), "avg": relatedValue(t, avg), "count": count}
			}), func(key query.Value, row map[string]any) map[string]any {
				row["key"] = relatedValue(t, key)
				return row
			})
		check(t, err)
		values, err := grouped.OrderBy(orm.GroupKey(key).Asc().NullsFirst()).All(t.Context())
		check(t, err)
		return values
	case "filtered_count":
		predicate, err := base.ExpressionPredicate(equal)
		check(t, err)
		field := records.MeasureFields.Enabled
		grouped, err := project.GroupRecordsMeasureBy(base.OrderBy(), orm.Project1(field, func(value bool) bool { return value }),
			orm.Aggregate1(orm.Count(records.MeasureFields.ID).Where(predicate), func(value int64) int64 { return value }),
			func(enabled bool, count int64) map[string]any {
				return map[string]any{"enabled": enabled, "count": count}
			})
		check(t, err)
		values, err := grouped.OrderBy(orm.GroupKey(field).Asc()).All(t.Context())
		check(t, err)
		return values
	case "order_slice":
		value, err := base.Expression(added)
		check(t, err)
		source, err := base.OrderBy(value.Desc().NullsLast(), records.MeasureFields.ID.Asc()).Offset(1)
		check(t, err)
		source, err = source.Limit(3)
		check(t, err)
		return projectRows(source, []string{"code", "value"}, orm.DynamicF("code"), added)
	case "distinct_computed":
		value, err := base.Expression(added)
		check(t, err)
		values, err := project.SelectRecordsMeasureInto(t.Context(), base.OrderBy(value.Asc().NullsFirst()).Distinct(), orm.Project1(value, func(value query.Value) any { return relatedValue(t, value) }))
		check(t, err)
		return values
	case "aggregate_computed":
		value, err := base.Expression(added)
		check(t, err)
		row, err := orm.AggregateInto(t.Context(), records.MeasureObjects.Using(reader), orm.Aggregate3(value.Sum(), value.Avg(), orm.Count(value), func(sum, avg query.Value, count int64) map[string]any {
			return map[string]any{"sum": relatedValue(t, sum), "avg": relatedValue(t, avg), "count": count}
		}))
		check(t, err)
		return row
	case "related_codecs":
		return projectRows(base, []string{"code", "price", "elapsed", "score", "flag"}, orm.DynamicF("code"), orm.DynamicF("datum__price"), orm.DynamicF("datum__elapsed"), orm.DynamicF("datum__score"), orm.DynamicF("datum__flag"))
	case "text_values":
		value := orm.DynamicF("datum__caption")
		return projectRows(base, []string{"code", "width", "lower", "upper", "both", "left_trim", "right_trim", "backwards"},
			orm.DynamicF("code"), value.Length(), value.Lower(), value.Upper(), value.Trim(), value.LTrim(), value.RTrim(), value.Reverse())
	case "text_filter_order":
		trimmed := orm.DynamicF("datum__caption").Trim()
		order, err := base.Expression(trimmed.Lower())
		check(t, err)
		predicate, err := base.ExpressionPredicate(trimmed.Length().GreaterThan(int64(0)))
		check(t, err)
		return projectRows(base.Filter(predicate).OrderBy(order.Asc(), records.MeasureFields.ID.Asc()), []string{"code", "label", "width"},
			orm.DynamicF("code"), trimmed.Lower(), trimmed.Length())
	case "text_groups":
		key, err := base.Expression(orm.DynamicF("datum__caption").Trim().Lower())
		check(t, err)
		grouped, err := project.GroupRecordsMeasureBy(base.OrderBy(), orm.Project1(key, func(key query.Value) any { return relatedValue(t, key) }),
			orm.Aggregate1(orm.Count(records.MeasureFields.ID), func(count int64) int64 { return count }),
			func(label any, count int64) map[string]any { return map[string]any{"label": label, "count": count} })
		check(t, err)
		values, err := grouped.OrderBy(orm.GroupKey(key).Asc().NullsLast()).All(t.Context())
		check(t, err)
		return values
	case "text_literals":
		one, err := base.Limit(1)
		check(t, err)
		var rows []map[string]any
		for _, sample := range readRelatedInput(t).TextSamples {
			value := orm.DynamicNull(query.FieldString)
			if sample != nil {
				value = orm.DynamicValue(*sample)
			}
			rows = append(rows, projectRows(one, []string{"width", "lower", "upper", "both", "left_trim", "right_trim", "backwards"},
				value.Length(), value.Lower(), value.Upper(), value.Trim(), value.LTrim(), value.RTrim(), value.Reverse())...)
		}
		return rows
	case "text_composed_rows", "text_composed_search":
		code, caption := orm.DynamicF("code"), orm.DynamicF("datum__caption")
		width := orm.DynamicF("other")
		label := orm.DynamicValue("[").Concat(code, "]", caption.Trim(), nil)
		if name == "text_composed_search" {
			found := label.StrIndex("한")
			predicate, err := base.ExpressionPredicate(found.GreaterThan(int64(0)))
			check(t, err)
			order, err := base.Expression(label)
			check(t, err)
			return projectRows(base.Filter(predicate).OrderBy(order.Asc(), records.MeasureFields.ID.Asc()),
				[]string{"code", "label", "found"}, code, label, found)
		}
		return projectRows(base, []string{"code", "label", "found", "edited", "removed", "first_chars", "last_chars", "tail", "section"},
			code, label, caption.StrIndex("한"), caption.Replace(" ", code), caption.Replace(" "), caption.Left(width),
			caption.Right(width), caption.Substr(width), caption.Substr(width, 2))
	case "text_composed_groups":
		key, err := base.Expression(orm.DynamicValue("#").Concat(orm.DynamicF("datum__caption").Trim().Replace(" ")))
		check(t, err)
		grouped, err := project.GroupRecordsMeasureBy(base.OrderBy(), orm.Project1(key, func(v query.Value) any { return relatedValue(t, v) }),
			orm.Aggregate1(orm.Count(records.MeasureFields.ID), func(n int64) int64 { return n }),
			func(label any, count int64) map[string]any { return map[string]any{"label": label, "count": count} })
		check(t, err)
		values, err := grouped.OrderBy(orm.GroupKey(key).Asc()).All(t.Context())
		check(t, err)
		return values
	case "text_composed_literals":
		one, err := base.Limit(1)
		check(t, err)
		var rows []map[string]any
		for _, sample := range readRelatedInput(t).TextSamples {
			value := orm.DynamicValue(nil)
			if sample != nil {
				value = orm.DynamicValue(*sample)
			}
			rows = append(rows, projectRows(one, []string{"joined", "empty_needle", "empty_search", "null_fill", "suffix", "section"},
				value.Concat(nil, value), value.StrIndex(""), value.Replace("", "x"), value.Replace("A", nil),
				value.Right(2), value.Substr(2, 2))...)
		}
		return rows
	case "text_expansion_arguments":
		one, err := base.Limit(1)
		check(t, err)
		text := orm.DynamicValue("ab")
		for _, invalid := range []orm.DynamicExpression{text.Repeat(-1), text.LPad(int64(-1)), text.RPad(-1)} {
			if _, err := one.Expression(invalid); !errors.Is(err, &query.Error{Category: query.CategoryQuery, Code: query.CodeInvalidValue}) {
				t.Fatal("expected rejection of direct negative argument", err)
			}
		}
		return projectRows(one, []string{"default_left", "default_right", "zero", "negative"},
			text.LPad(4), text.RPad(4), text.Repeat(0), orm.DynamicValue("abc").LPad(orm.DynamicValue(int64(-1))))[0]
	case "text_expansion_samples":
		return expandedSamples(t, reader)
	case "text_expansion_rows":
		code, caption, n := orm.DynamicF("code"), orm.DynamicF("datum__caption"), orm.DynamicF("other")
		return projectRows(base, []string{"code", "repeated", "padded_left", "padded_right"},
			code, caption.Repeat(n), caption.LPad(n, code), caption.RPad(n, code))
	case "text_expansion_groups":
		return expandedGroups(t, reader)
	case "text_expansion_large":
		one, err := base.Limit(1)
		check(t, err)
		text := orm.DynamicValue("a")
		const width = 1_048_577
		return projectRows(one, []string{"repeated", "padded_left", "padded_right"},
			text.Repeat(width).Length(), text.LPad(width, "a").Length(), text.RPad(width, "a").Length())[0]
	case "text_expansion_name":
		name := strings.Repeat("표시", 24)
		label := orm.Text(orm.F(records.MeasureFields.Code)).Repeat(orm.Value[records.Measure](int64(2)))
		named, column, err := project.AnnotateRecordsMeasure(base, name, label)
		check(t, err)
		key, err := named.Column(name)
		check(t, err)
		_, err = named.Expression(orm.DynamicF(name))
		check(t, err)
		rows, err := named.All(t.Context())
		check(t, err)
		if len(rows) == 0 || column.Name() != name || key.Name() != name {
			t.Fatal("named result lost its original key")
		}
		typed, err := column.Get(rows[0])
		check(t, err)
		value, err := key.Get(rows[0])
		check(t, err)
		if !value.Equal(optionalText(typed)) {
			t.Fatal("typed and dynamic names produced different results")
		}
		return relatedValue(t, value)
	case "text_slice_groups":
		return groupedTextSuffixes(t, reader)
	case "text_slice_positions":
		one, err := base.Limit(1)
		check(t, err)
		cell := func(expression orm.DynamicExpression) any {
			projection, err := one.ProjectExpressions(expression)
			check(t, err)
			values, err := project.SelectRecordsMeasureInto(t.Context(), one, projection)
			if err != nil {
				var native interface{ SQLState() string }
				if values == nil && errors.As(err, &native) && (native.SQLState() == "22003" || native.SQLState() == "22011") {
					return map[string]string{"sqlstate": native.SQLState()}
				}
				t.Fatal(err)
			}
			return relatedValue(t, values[0][0])
		}
		position := func(n *int64) orm.DynamicExpression {
			if n == nil {
				return orm.DynamicNull(query.FieldInteger)
			}
			return orm.DynamicValue(*n)
		}
		source := orm.DynamicValue("ab한é")
		var rows []map[string]any
		for _, pair := range readRelatedInput(t).SlicePositions {
			at, size := position(pair[0]), position(pair[1])
			rows = append(rows, map[string]any{"prefix": cell(source.Left(at)), "suffix": cell(source.Right(at)),
				"tail": cell(source.Substr(at)), "section": cell(source.Substr(at, size))})
		}
		return rows
	default:
		t.Fatal("unknown related observation", name)
		return nil
	}
}
