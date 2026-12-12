package query_test

import (
	"errors"
	"testing"

	"github.com/progresshans/godj/query"
	"github.com/progresshans/godj/timezone"
)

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
