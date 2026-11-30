package serializers_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/progresshans/godj/serializers"
)

func TestFilteredObjectProjectionAdmitsActualMembersAndBoundsSelection(t *testing.T) {
	var checked, read []int
	choose := func(_ context.Context, i int) bool {
		checked = append(checked, i)
		return i == 2
	}
	field := func(_ context.Context, i int) (string, serializers.Projection, error) {
		read = append(read, i)
		return "value", serializers.ValueProjection(serializers.Integer(0)), nil
	}
	body, err := serializers.EncodeProjection(t.Context(), serializers.FilteredObjectProjection(4, choose, field),
		serializers.Limits{MaxObjectMembers: 1, MaxValues: 2, MaxDocumentBytes: len(`{"value":0}`)})
	if err != nil || string(body) != `{"value":0}` || !slices.Equal(checked, []int{0, 1, 2, 3}) || !slices.Equal(read, []int{2}) {
		t.Fatal(string(body), err, checked, read)
	}
	rejected := func(p serializers.Projection, limits serializers.Limits) {
		t.Helper()
		if body, err := serializers.EncodeProjection(t.Context(), p, limits); err == nil || body != nil {
			t.Fatal("invalid filtered projection produced a document", string(body), err)
		}
	}
	checked, read = nil, nil
	rejected(serializers.FilteredObjectProjection(1<<30, choose, field), serializers.Limits{})
	rejected(serializers.FilteredObjectProjection(0, nil, field), serializers.Limits{})
	rejected(serializers.FilteredObjectProjection(0, choose, nil), serializers.Limits{})
	if len(checked)+len(read) != 0 {
		t.Fatal("invalid field inventory accessed the source")
	}
	rejected(serializers.FilteredObjectProjection(3, func(context.Context, int) bool { return true }, field), serializers.Limits{MaxObjectMembers: 2})
	if len(read) != 0 {
		t.Fatal("ineligible count ran value getters")
	}
	probes := 0
	sparse := serializers.FilteredObjectProjection(1<<14, func(context.Context, int) bool {
		probes++
		return false
	}, field)
	array := serializers.ArrayProjection(5, func(context.Context, int) (serializers.Projection, error) { return sparse, nil })
	body, err = serializers.EncodeProjection(t.Context(), array, serializers.Limits{})
	if !errors.Is(err, &serializers.Error{Code: serializers.CodeResourceLimit}) || body != nil || probes != 1<<16 || len(read) != 0 {
		t.Fatal("cumulative work from omitted fields escaped the traversal bound", probes, err)
	}
}
