package storage_test

import (
	"errors"
	"testing"

	"github.com/progresshans/godj/storage"
)

func TestLimitsResolveDoesNotChangeBackendOrRelaxItsPolicy(t *testing.T) {
	limits := storage.Limits{MaxNameLength: 64}
	for _, tc := range []struct{ requested, want int }{{0, 64}, {8, 8}, {80, 64}} {
		got, err := limits.Resolve(storage.SaveOptions{MaxLength: tc.requested})
		want := storage.DefaultLimits()
		want.MaxNameLength = tc.want
		if err != nil || got != want || limits != (storage.Limits{MaxNameLength: 64}) {
			t.Fatalf("Resolve(%d) = %+v, %v, backend %+v", tc.requested, got, err, limits)
		}
	}
	for _, tc := range []struct {
		limits  storage.Limits
		maximum int
		code    string
	}{
		{storage.Limits{MaxFileBytes: -1}, 8, "invalid_limits"},
		{storage.Limits{MaxNameLength: storage.MaximumNameLength + 1}, 8, "invalid_limits"},
		{storage.Limits{MaxAttempts: -1}, 0, "invalid_limits"},
		{limits, -1, "invalid_name_limit"},
	} {
		got, err := tc.limits.Resolve(storage.SaveOptions{MaxLength: tc.maximum})
		if got != (storage.Limits{}) || !errors.Is(err, &storage.Error{Code: tc.code, Outcome: storage.NotPublished}) {
			t.Fatalf("Resolve(%+v,%d) = %+v, %v, want %s", tc.limits, tc.maximum, got, err, tc.code)
		}
	}
}
