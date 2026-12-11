package gettextcatalog

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

type ruleObservation struct {
	Rule     string
	Locales  []string
	Expected []int
}

func TestPluralRulesMatchDjangoCatalogs(t *testing.T) {
	raw, err := os.ReadFile("testdata/django61-plurals.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Django                string
		Counts                []string
		Installed, Additional []ruleObservation
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Django != "6.1" || len(fixture.Installed) == 0 || len(fixture.Additional) != 4 {
		t.Fatal("invalid plural reference")
	}
	for _, row := range append(fixture.Installed, fixture.Additional...) {
		if len(row.Expected) != len(fixture.Counts) {
			t.Fatal(row.Rule)
		}
		r, err := compileRule(row.Rule)
		if err != nil {
			t.Fatalf("%s: %v", row.Rule, err)
		}
		for i, rawCount := range fixture.Counts {
			n, err := strconv.ParseInt(rawCount, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := r.index(n)
			if !ok || got != row.Expected[i] {
				t.Errorf("%s %v n=%d: %d (%v), Django %d", row.Rule, row.Locales, n, got, ok, row.Expected[i])
			}
		}
	}
}

func TestPluralRulesRejectInvalidForms(t *testing.T) {
	for _, s := range []string{"", "nplurals=0; plural=n;", "nplurals=2; plural=other;", "nplurals=2; plural=n %;", "nplurals=2; plural=n ? 1;", "nplurals=2; plural=(n != 1;", "nplurals=2; plural=n 1;"} {
		if _, err := compileRule(s); err == nil {
			t.Error("accepted", s)
		}
	}
	r, err := compileRule("nplurals=2; plural=n == 1 ? 0 : 2 / n;")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r.index(0); ok {
		t.Fatal("division by zero yielded a translation index")
	}
	if _, ok := r.index(-1); ok {
		t.Fatal("negative translation index")
	}
}
