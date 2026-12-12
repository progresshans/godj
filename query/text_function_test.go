package query_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/progresshans/godj/query"
	"github.com/progresshans/godj/timezone"
)

func TestComposedTextFunctionDomainsAndBudget(t *testing.T) {
	text := scalarLiteral(t, query.String("a"))
	position := scalarLiteral(t, query.Integer(1))
	null := scalarLiteral(t, query.Null())
	for _, test := range []struct {
		kind     query.FunctionKind
		inputs   []query.ScalarExpression
		result   query.FieldKind
		nullable bool
	}{
		{query.FunctionConcat, []query.ScalarExpression{null, text, null}, query.FieldString, false},
		{query.FunctionStrIndex, []query.ScalarExpression{text, null}, query.FieldInteger, true},
		{query.FunctionReplace, []query.ScalarExpression{text, text}, query.FieldString, false},
		{query.FunctionReplace, []query.ScalarExpression{text, text, null}, query.FieldString, true},
		{query.FunctionRepeat, []query.ScalarExpression{text, position}, query.FieldString, false},
		{query.FunctionRepeat, []query.ScalarExpression{null, null}, query.FieldString, true},
		{query.FunctionLPad, []query.ScalarExpression{text, position}, query.FieldString, false},
		{query.FunctionLPad, []query.ScalarExpression{text, position, null}, query.FieldString, true},
		{query.FunctionRPad, []query.ScalarExpression{null, null}, query.FieldString, true},
		{query.FunctionRPad, []query.ScalarExpression{text, position, text}, query.FieldString, false},
		{query.FunctionLeft, []query.ScalarExpression{text, position}, query.FieldString, false},
		{query.FunctionRight, []query.ScalarExpression{null, position}, query.FieldString, true},
		{query.FunctionSubstr, []query.ScalarExpression{text, null}, query.FieldString, true},
		{query.FunctionSubstr, []query.ScalarExpression{text, position, null}, query.FieldString, true},
	} {
		inputs := slices.Clone(test.inputs)
		value, err := query.FunctionExpression(test.kind, inputs...)
		if err != nil || value.ResultKind() != test.result || value.Nullable() != test.nullable ||
			value.NodeCount() != len(inputs)+1 || value.Depth() != 2 {
			t.Fatalf("function %d has the wrong result or resource counts: %v", test.kind, err)
		}
		inputs[0] = query.ScalarExpression{}
		_, arguments, _ := value.Function()
		for i, argument := range arguments {
			if argument.ResultKind() == "" {
				t.Fatalf("unknown NULL domain for function %d argument %d", test.kind, i)
			}
			wrong := slices.Clone(arguments)
			wrong[i] = scalarLiteral(t, query.Boolean(false))
			if _, err := query.FunctionExpression(test.kind, wrong...); !errors.Is(err, &query.Error{Category: query.CategoryQuery, Code: query.CodeUnsupported}) {
				t.Fatalf("function %d accepted boolean argument %d: %v", test.kind, i, err)
			}
		}
		if _, err := query.FunctionExpressionInZone(test.kind, timezone.UTC(), arguments...); err == nil {
			t.Fatal("text function accepted a calendar zone")
		}
	}
	for _, kind := range []query.FunctionKind{query.FunctionRepeat, query.FunctionLPad, query.FunctionRPad} {
		for _, bad := range [][]query.ScalarExpression{{text}, {position, position}, {text, text}, {text, position, position}, {text, position, text, text}} {
			if _, err := query.FunctionExpression(kind, bad...); err == nil {
				t.Fatalf("accepted invalid operands for %d", kind)
			}
		}
	}
	if _, err := query.FunctionExpression(query.FunctionRepeat, text, position, text); err == nil {
		t.Fatal("Repeat accepted a fill argument")
	}
	if null.ResultKind() != "" {
		t.Fatal("positional typing mutated the shared NULL")
	}
	wide := make([]query.ScalarExpression, query.MaximumScalarNodes-1)
	for i := range wide {
		wide[i] = text
	}
	value, err := query.FunctionExpression(query.FunctionConcat, wide...)
	if err != nil || value.NodeCount() != query.MaximumScalarNodes {
		t.Fatal("maximum arity", err)
	}
	for _, inputs := range [][]query.ScalarExpression{{text}, append(slices.Clone(wide), text), {text, value}} {
		if _, err := query.FunctionExpression(query.FunctionConcat, inputs...); err == nil {
			t.Fatal("accepted invalid concat width or subtree size")
		}
	}
	if _, err := query.FunctionExpression(query.FunctionSubstr, text, position, position, position); err == nil {
		t.Fatal("accepted an extra slice operand")
	}
}

func TestTextFunctionSignaturesAndSource(t *testing.T) {
	for _, function := range []query.FunctionKind{query.FunctionLength, query.FunctionLower, query.FunctionUpper, query.FunctionTrim, query.FunctionLTrim, query.FunctionRTrim, query.FunctionReverse} {
		want := query.FieldString
		if function == query.FunctionLength {
			want = query.FieldInteger
		}
		for _, nullable := range []bool{true, false} {
			field := query.NewFieldRef("caption", "caption", query.FieldString, nullable)
			input, err := query.FieldExpression(field)
			if err != nil {
				t.Fatal(err)
			}
			value, err := query.FunctionExpression(function, input)
			if err != nil || value.ResultKind() != want || value.Nullable() != nullable || value.Depth() != 2 || value.NodeCount() != 2 {
				t.Fatal("text function changed its output domain", function, nullable, err)
			}
			if fields := value.Fields(); len(fields) != 1 || !fields[0].Equal(field) {
				t.Fatal("text function lost its source", function, fields)
			}
			if _, err := query.FunctionExpressionInZone(function, timezone.UTC(), input); !errors.Is(err, &query.Error{Category: query.CategoryQuery, Code: query.CodeUnsupported}) {
				t.Fatal("explicit calendar zone accepted for text", function, err)
			}
			if _, err := query.FunctionExpression(function, input, input); err == nil {
				t.Fatal("unexpected second text operand", function)
			}
		}
		for _, kind := range []query.FieldKind{query.FieldInteger, query.FieldBinary, query.FieldJSON, query.FieldDateTime} {
			input, err := query.NullExpression(kind)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := query.FunctionExpression(function, input); !errors.Is(err, &query.Error{Category: query.CategoryQuery, Code: query.CodeUnsupported}) {
				t.Fatal("non-text NULL accepted", function, kind, err)
			}
		}
	}
}
