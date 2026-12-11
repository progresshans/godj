package forms_test

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/timezone"
	"github.com/progresshans/godj/validation"
	"golang.org/x/text/language"
)

func TestZonedDateTimeFormsAgainstDjango(t *testing.T) {
	raw, err := os.ReadFile("testdata/zoned-datetime-django61.json")
	if err != nil {
		t.Fatal(err)
	}
	var observations struct {
		Django string
		Digest string `json:"zoneinfo_sha256"`
		Cases  []struct {
			Zone, Input, Code, UTC, Wall string
			Offset                       int `json:"offset_seconds"`
		}
	}
	if err := json.Unmarshal(raw, &observations); err != nil {
		t.Fatal(err)
	}
	if observations.Django != "6.1" || observations.Digest != timezone.DataSHA256 || len(observations.Cases) != 32 {
		t.Fatal("incomplete zoned DateTime reference or different IANA data")
	}
	base := dateTimeSpec(t)
	for _, c := range observations.Cases {
		t.Run(c.Zone+"/"+c.Input, func(t *testing.T) {
			t.Parallel()
			zone, err := timezone.Parse(c.Zone)
			if err != nil {
				t.Fatal(err)
			}
			spec, err := base.InTimeZone(zone)
			if err != nil {
				t.Fatal(err)
			}
			bind := func(text string, initial map[string]forms.Value) forms.Form {
				t.Helper()
				result, err := spec.Bind(t.Context(), forms.NewData(map[string][]string{"at": {text}}), initial)
				if err != nil {
					t.Fatal(err)
				}
				return result
			}
			bound := bind(c.Input, nil)
			if c.Code != "" {
				all := bound.Errors().All()
				if bound.Valid() || len(all) != 1 || string(all[0].Code()) != c.Code || all[0].Field() != "at" {
					t.Fatalf("expected field error %q, got %v", c.Code, all)
				}
				if _, present := bound.Cleaned().Get("at"); present {
					t.Fatal("rejected wall time reached cleaned values")
				}
				return
			}
			value, ok := bound.Cleaned().Get("at")
			instant, okInstant := value.AsDateTime()
			if !ok || !okInstant || !bound.Valid() || instant.Format("2006-01-02T15:04:05.000000Z07:00") != c.UTC {
				t.Fatalf("expected UTC %q, got %v", c.UTC, instant)
			}
			text, ok := spec.Fields()[0].DateTimeText(value)
			if !ok || !strings.HasPrefix(text, c.Wall) {
				t.Fatalf("expected local clock %q, got %q", c.Wall, text)
			}
			display, err := time.Parse(time.RFC3339, text)
			if err != nil {
				display, err = time.Parse("2006-01-02T15:04:05.999999Z07:00:00", text)
			}
			_, offset := display.Zone()
			if err != nil || offset != c.Offset || !display.Equal(instant) {
				t.Fatalf("display %q differs from the observed offset %d or UTC %s", text, c.Offset, c.UTC)
			}
			edited := bind(text, map[string]forms.Value{"at": value})
			if !edited.Valid() || len(edited.Changed()) != 0 {
				t.Fatalf("reopening and submitting %q changed the instant", text)
			}
		})
	}
}

func dateTimeSpec(t *testing.T) forms.Spec {
	t.Helper()
	field, err := forms.DateTimeField("at")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := forms.NewSpec([]forms.Field{field})
	if err != nil {
		t.Fatal(err)
	}
	return spec
}

func TestRequestUsesItsOwnEditableTimeZone(t *testing.T) {
	base := dateTimeSpec(t)
	for _, tc := range []struct {
		zone string
		tag  language.Tag
		hour int
	}{
		{"America/New_York", language.English, 15},
		{"Asia/Seoul", language.Korean, 1},
	} {
		t.Run(tc.zone, func(t *testing.T) {
			t.Parallel()
			zone, err := timezone.Parse(tc.zone)
			if err != nil {
				t.Fatal(err)
			}
			ctx, err := forms.WithTimeZone(t.Context(), zone)
			if err != nil {
				t.Fatal(err)
			}
			ctx = i18n.WithFormats(ctx, i18n.FormatsFor(tc.tag, i18n.FormatOptions{DisplayZone: zone}))
			spec := base.ForRequest(ctx)
			bound, err := spec.Bind(ctx, forms.NewData(map[string][]string{"at": {"2026-12-11 10:04:05.123456"}}), nil)
			if err != nil {
				t.Fatal(err)
			}
			instant, ok := bound.Cleaned().DateTime("at")
			want := time.Date(2026, 12, 11, tc.hour, 4, 5, 123456000, time.UTC)
			if !bound.Valid() || !ok || !instant.Equal(want) || spec.Fields()[0].DateTimeZoneName() != tc.zone || base.Fields()[0].DateTimeZoneName() != "UTC" {
				t.Fatalf("request zone %s produced %v, expected %v", tc.zone, instant, want)
			}
		})
	}
}

func TestZonedDateTimeRetainsOriginalSpecAndModelYearBounds(t *testing.T) {
	base := dateTimeSpec(t)
	if _, err := base.InTimeZone(timezone.Zone{}); !errors.Is(err, timezone.ErrInvalid) {
		t.Fatalf("invalid zone: %v", err)
	}
	if _, err := (forms.Spec{}).InTimeZone(timezone.UTC()); err == nil {
		t.Fatal("accepted an uninitialized spec")
	}
	for _, tc := range []struct{ zone, raw, utc string }{
		{"America/New_York", "0001-01-01T00:00:00Z", "0001-01-01T00:00:00.000000Z"},
		{"Asia/Seoul", "9999-12-31T23:59:59.999999Z", "9999-12-31T23:59:59.999999Z"},
	} {
		zone, err := timezone.Parse(tc.zone)
		if err != nil {
			t.Fatal(err)
		}
		spec, err := base.InTimeZone(zone)
		if err != nil {
			t.Fatal(err)
		}
		form, err := spec.Bind(t.Context(), forms.NewData(map[string][]string{"at": {tc.raw}}), nil)
		if err != nil || !form.Valid() {
			t.Fatalf("model boundary %s: %v", tc.raw, err)
		}
		v, _ := form.Cleaned().Get("at")
		if text, ok := spec.Fields()[0].DateTimeText(v); !ok || text != tc.utc {
			t.Fatalf("expected representable boundary %q, got %q", tc.utc, text)
		}
	}
	form, err := base.Bind(t.Context(), forms.NewData(map[string][]string{"at": {"2024-11-03 01:30"}}), nil)
	v, _ := form.Cleaned().Get("at")
	text, ok := base.Fields()[0].DateTimeText(v)
	if err != nil || !form.Valid() || !ok || text != "2024-11-03T01:30:00.000000Z" {
		t.Fatal("derived forms changed the reusable UTC spec", form.Errors(), err)
	}
}

func TestZonedDateTimeChangeDetectionAfterFieldValidation(t *testing.T) {
	field, err := forms.DateTimeField("at", forms.WithValidators(forms.FieldValidatorFunc(func(forms.Value) validation.Errors {
		return validation.NewErrors(validation.New("at", "closed_for_editing"))
	})))
	if err != nil {
		t.Fatal(err)
	}
	base, err := forms.NewSpec([]forms.Field{field})
	if err != nil {
		t.Fatal(err)
	}
	seoul, err := timezone.Parse("Asia/Seoul")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := base.InTimeZone(seoul)
	if err != nil {
		t.Fatal(err)
	}
	initial := map[string]forms.Value{"at": forms.DateTime(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))}
	for raw, changed := range map[string]bool{"2024-01-01 09:00": false, "2024-01-01 09:01": true} {
		form, err := spec.Bind(t.Context(), forms.NewData(map[string][]string{"at": {raw}}), initial)
		if err != nil || form.Valid() || (len(form.Changed()) != 0) != changed {
			t.Fatalf("rejected field %q reported changes %v, error %v", raw, form.Changed(), err)
		}
	}
}
