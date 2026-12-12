package sqlite

import (
	"database/sql/driver"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/progresshans/godj/query"
)

func TestSQLiteTextExpansionBudgets(t *testing.T) {
	const budget = 12
	for _, tc := range []struct {
		text      string
		count     int64
		want      string
		excessive bool
	}{
		{"a", 11, "aaaaaaaaaaa", false}, {"a", 12, "aaaaaaaaaaaa", false}, {"a", 13, "", true},
		{"한", 4, "한한한한", false}, {"한", 5, "", true}, {"한", math.MaxInt64, "", true},
		{"", math.MaxInt64, "", false}, {"abc", math.MinInt64, "", false}, {"a\x00b", 2, "a\x00ba\x00b", false},
	} {
		got, err := repeatText(tc.text, tc.count, budget)
		if got != tc.want || (err != nil) != tc.excessive || tc.excessive && !errors.Is(err, errTextExpansion) {
			t.Fatalf("repeat(%q,%d) = %q, %v", tc.text, tc.count, got, err)
		}
	}
	for _, tc := range []struct {
		text              string
		width             int64
		fill, left, right string
		excessive         bool
	}{
		{"a", 11, "a", "aaaaaaaaaaa", "aaaaaaaaaaa", false},
		{"a", 12, "a", "aaaaaaaaaaaa", "aaaaaaaaaaaa", false},
		{"a", 13, "a", "", "", true},
		{"한", 4, "가", "가가가한", "한가가가", false},
		{"한", 5, "가", "", "", true},
		{"한", 5, "가a", "가a가a한", "한가a가a", false},
		{"한", 6, "가a", "", "", true},
		{"🍊🍊🍊🍊", 3, "", "🍊🍊🍊", "🍊🍊🍊", false},
		{"🍊🍊🍊🍊", 4, "", "", "", true},
		{"abc", math.MaxInt64, "", "abc", "abc", false},
		{"abc", math.MaxInt64, "x", "", "", true},
		{"abc", math.MinInt64, "x", "", "", false},
		{"e\u0301", -1, "x", "e", "e", false},
		{"a\x00b", 4, "x", "xa\x00b", "a\x00bx", false},
		{"a", 2, strings.Repeat("🍊", 100), "🍊a", "a🍊", false},
	} {
		for left, want := range map[bool]string{true: tc.left, false: tc.right} {
			got, err := padText(tc.text, tc.width, tc.fill, left, budget)
			if got != want || (err != nil) != tc.excessive || tc.excessive && !errors.Is(err, errTextExpansion) {
				t.Fatalf("pad(%q,%d,left=%t) = %q, %v", tc.text, tc.width, left, got, err)
			}
		}
	}
	pad := sqliteTextExpansion(query.FunctionLPad).Scalar
	for _, args := range [][]driver.Value{{"abc", int64(0), nil}, {nil, int64(1), "!"}, {"abc", nil, ""}} {
		if got, err := pad(nil, args); got != nil || err != nil {
			t.Fatalf("NULL argument returned %v, %v", got, err)
		}
	}
	for _, args := range [][]driver.Value{{"abc", int64(0), "\xff"}, {nil, 1.2, "x"}, {[]byte("blob"), int64(2), nil}, {"x", int64(2)}} {
		if _, err := pad(nil, args); err == nil {
			t.Fatalf("accepted invalid input types %v", args)
		}
	}
}
