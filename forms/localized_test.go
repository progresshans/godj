package forms_test

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/progresshans/godj/calendar"
	"github.com/progresshans/godj/clock"
	"github.com/progresshans/godj/decimal"
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/timezone"
	"golang.org/x/text/language"
)

type localeScope struct {
	Grouped bool
	Tags    []string
}
type localeObservations struct {
	Django  string
	Locales []string
	Fields  map[string]struct {
		Inputs  []string
		Results []struct {
			Scopes []localeScope
			Values []string
		}
	}
	Display []struct {
		localeScope
		Values []string
	}
}

func referenceFormats(t *testing.T, name string, group bool) i18n.Formats {
	t.Helper()
	tag, err := language.Parse(name)
	if err != nil {
		t.Fatal(name, err)
	}
	return i18n.FormatsFor(tag, i18n.FormatOptions{GroupThousands: group})
}

func formObservations(t *testing.T) localeObservations {
	t.Helper()
	content, err := os.ReadFile("testdata/localized-django61.json")
	if err != nil {
		t.Fatal(err)
	}
	var result localeObservations
	if err = json.Unmarshal(content, &result); err != nil {
		t.Fatal(err)
	}
	if result.Django != "6.1" || len(result.Locales) < 100 || len(result.Fields) != 6 {
		t.Fatal("incomplete locale observations")
	}
	return result
}

func localizedSpec(t *testing.T, build func() (forms.Field, error)) forms.Spec {
	t.Helper()
	field, err := build()
	if err != nil {
		t.Fatal(err)
	}
	spec, err := forms.NewSpec([]forms.Field{field})
	if err != nil {
		t.Fatal(err)
	}
	return spec
}

func localizedResult(t *testing.T, form forms.Form) string {
	t.Helper()
	if es := form.Errors().All(); len(es) > 0 {
		return "!" + string(es[0].Code())
	}
	clean := form.Cleaned()
	switch v, _ := clean.Get("v"); v.Kind() {
	case forms.ValueDate:
		d, _ := v.AsDate()
		return d.String()
	case forms.ValueTime:
		c, _ := v.AsTime()
		return fmt.Sprintf("%02d:%02d:%02d.%06d", c.Hour, c.Minute, c.Second, c.Microsecond)
	case forms.ValueDateTime:
		stamp, _ := v.AsDateTime()
		return stamp.Format("2006-01-02T15:04:05.000000Z")
	case forms.ValueInteger:
		n, _ := v.AsInteger()
		return strconv.FormatInt(n, 10)
	case forms.ValueFloat:
		n, _ := v.AsFloat()
		return fmt.Sprintf("%016x", math.Float64bits(n))
	case forms.ValueDecimal:
		n, _ := v.AsDecimal()
		return n.String()
	default:
		t.Fatal("unexpected cleaned kind", v.Kind())
		return ""
	}
}

func TestLocalizedFormInputMatchesDjango(t *testing.T) {
	ref := formObservations(t)
	fields := map[string]func() (forms.Field, error){
		"date":     func() (forms.Field, error) { return forms.DateField("v") },
		"time":     func() (forms.Field, error) { return forms.TimeField("v") },
		"datetime": func() (forms.Field, error) { return forms.DateTimeField("v") },
		"integer":  func() (forms.Field, error) { return forms.IntegerField("v") },
		"float":    func() (forms.Field, error) { return forms.FloatField("v") },
		"decimal":  func() (forms.Field, error) { return forms.DecimalField("v", 24, 6) },
	}
	for kind, build := range fields {
		base := localizedSpec(t, build)
		observed := ref.Fields[kind]
		if len(observed.Inputs) == 0 || len(observed.Results) == 0 {
			t.Fatal("empty category", kind)
		}
		for _, row := range observed.Results {
			if len(row.Values) != len(observed.Inputs) {
				t.Fatal("incomplete inputs", kind)
			}
			for _, scope := range row.Scopes {
				for _, tag := range scope.Tags {
					spec := base.WithFormats(referenceFormats(t, tag, scope.Grouped))
					for i, raw := range observed.Inputs {
						result, err := spec.Bind(t.Context(), forms.NewData(map[string][]string{"v": {raw}}), nil)
						if err != nil {
							t.Fatal(err)
						}
						if got, want := localizedResult(t, result), row.Values[i]; got != want {
							t.Fatalf("%s %s grouped=%v input %q: got %q want %q", tag, kind, scope.Grouped, raw, got, want)
						}
					}
				}
			}
		}
	}
}

func TestLocalizedFieldDisplayMatchesDjango(t *testing.T) {
	ref := formObservations(t)
	amount, err := decimal.Parse("9007199254740993.10")
	if err != nil {
		t.Fatal(err)
	}
	builds := []func() (forms.Field, error){
		func() (forms.Field, error) { return forms.DateField("v") },
		func() (forms.Field, error) { return forms.TimeField("v") },
		func() (forms.Field, error) { return forms.DateTimeField("v") },
		func() (forms.Field, error) { return forms.DecimalField("v", 20, 2) },
		func() (forms.Field, error) { return forms.IntegerField("v") },
		func() (forms.Field, error) { return forms.FloatField("v") },
	}
	var specs []forms.Spec
	for _, build := range builds {
		specs = append(specs, localizedSpec(t, build))
	}
	stamp := time.Date(2026, 12, 11, 15, 4, 0, 0, time.UTC)
	values := []forms.Value{forms.Date(calendar.Date{Year: 2026, Month: 12, Day: 11}), forms.Time(clock.Time{Hour: 15, Minute: 4}), forms.DateTime(stamp), forms.Decimal(amount), forms.Integer(math.MaxInt64)}
	for _, n := range []float64{1234.5, 1e6, 1e16, 1e200, 1e-201, math.Copysign(0, -1)} {
		values = append(values, forms.Float(n))
	}
	count := 0
	for _, row := range ref.Display {
		for _, tag := range row.Tags {
			count++
			formats := referenceFormats(t, tag, row.Grouped)
			if len(row.Values) != len(values) {
				t.Fatal("incomplete display")
			}
			for i, v := range values {
				spec := specs[min(i, len(specs)-1)].WithFormats(formats)
				text, ok := spec.Fields()[0].InputText(v)
				if !ok || text != row.Values[i] {
					t.Fatalf("%s display %d grouped=%v: got %q want %q", tag, i, row.Grouped, text, row.Values[i])
				}
				bound, err := spec.Bind(t.Context(), forms.NewData(map[string][]string{"v": {text}}), map[string]forms.Value{"v": v})
				actual, present := bound.Cleaned().Get("v")
				if err != nil || !bound.Valid() || !present || !v.Equal(actual) || len(bound.Changed()) != 0 {
					t.Fatalf("%s item %d failed round trip for %q: %v, %v", tag, i, text, bound.Errors(), err)
				}
			}
		}
	}
	if count != 2*len(ref.Locales) {
		t.Fatal("missing locale or grouping mode", count)
	}
}

func TestLocalizedTimePreservesPrecisionAndOffset(t *testing.T) {
	base := localizedSpec(t, func() (forms.Field, error) { return forms.DateTimeField("v") })
	zone, err := timezone.Parse("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	base, err = base.InTimeZone(zone)
	if err != nil {
		t.Fatal(err)
	}
	for _, tag := range formObservations(t).Locales {
		spec := base.WithFormats(referenceFormats(t, tag, true))
		for _, stamp := range []time.Time{time.Date(2026, 12, 11, 16, 41, 13, 712345000, time.UTC), time.Date(2024, 11, 3, 5, 30, 0, 0, time.UTC), time.Date(2024, 11, 3, 6, 30, 0, 0, time.UTC)} {
			initial := forms.DateTime(stamp)
			text, ok := spec.Fields()[0].InputText(initial)
			result, err := spec.Bind(t.Context(), forms.NewData(map[string][]string{"v": {text}}), map[string]forms.Value{"v": initial})
			value, _ := result.Cleaned().Get("v")
			if !ok || err != nil || !value.Equal(initial) || len(result.Changed()) != 0 {
				t.Fatalf("%s %s: %q, %v", tag, stamp, text, err)
			}
		}
	}
	fr := base.WithFormats(referenceFormats(t, "fr", true))
	for _, bad := range []string{"10/03/2024 02:30", "03/11/2024 01:30"} {
		form, err := fr.Bind(t.Context(), forms.NewData(map[string][]string{"v": {bad}}), nil)
		if err != nil || localizedResult(t, form) != "!ambiguous_timezone" || !slices.Equal(form.Changed(), []string{"v"}) {
			t.Fatal(bad, form.Errors(), err)
		}
	}
}

func TestLocalizedFormsIsolateSimultaneousRequestsAndWireKeys(t *testing.T) {
	amount, err := forms.DecimalField("amount", 10, 2)
	if err != nil {
		t.Fatal(err)
	}
	day, err := forms.DateField("day")
	if err != nil {
		t.Fatal(err)
	}
	key, err := forms.InlineParentField("parent", forms.Integer(1234))
	if err != nil {
		t.Fatal(err)
	}
	base, err := forms.NewSpec([]forms.Field{amount, day, key})
	if err != nil {
		t.Fatal(err)
	}
	type run struct{ tag, amount, day string }
	cases := []run{{"fr", "1\u00a0234,50", "11/12/2026"}, {"en", "1,234.50", "12/11/2026"}}
	results := make(chan error, len(cases))
	for _, c := range cases {
		formats := referenceFormats(t, c.tag, true)
		go func() {
			spec := base.WithFormats(formats)
			for range 25 {
				bound, err := spec.Bind(t.Context(), forms.NewData(map[string][]string{"amount": {c.amount}, "day": {c.day}, "parent": {"1234"}}), nil)
				d, _ := bound.Cleaned().Date("day")
				n, _ := bound.Cleaned().Decimal("amount")
				if err != nil || !bound.Valid() || d.String() != "2026-12-11" || n.String() != "1234.5" {
					results <- fmt.Errorf("request %s: %v %v", c.tag, bound.Errors(), err)
					return
				}
				if text, _ := spec.Fields()[2].InputText(forms.Integer(1234)); text != "1234" {
					results <- fmt.Errorf("localized hidden identity %q", text)
					return
				}
			}
			results <- nil
		}()
	}
	for range cases {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	if base.Fields()[0].Widget() != forms.NumberInput {
		t.Fatal("shared form widget changed")
	}
	form, err := base.WithFormats(referenceFormats(t, "fr", true)).Bind(t.Context(), forms.NewData(map[string][]string{"amount": {"1,00"}, "day": {"11/12/2026"}, "parent": {"1 234"}}), nil)
	if err != nil || len(form.Errors().All()) != 1 || form.Errors().All()[0].Code() != "invalid_choice" {
		t.Fatal(form.Errors(), err)
	}
}
