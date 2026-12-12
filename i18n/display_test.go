package i18n_test

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/progresshans/godj/calendar"
	"github.com/progresshans/godj/clock"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/timezone"
	"golang.org/x/text/language"
)

func TestReaderFormatsAgainstDjango(t *testing.T) {
	var reference struct {
		Django   string
		ZoneHash string `json:"zoneinfo_sha256"`
		Dates    []calendar.Date
		Clocks   []clock.Time
		Instants []struct {
			Zone   timezone.Zone
			UTC    time.Time
			Offset string
		}
		Digests map[string]string `json:"sha256_by_locale"`
	}
	data, err := os.ReadFile("testdata/django61-display.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.Django != "6.1" || reference.ZoneHash != timezone.DataSHA256 || len(reference.Digests) != 112 ||
		len(reference.Dates) != 16 || len(reference.Clocks) != 18 || len(reference.Instants) != 9 {
		t.Fatal("incomplete reader reference")
	}
	for tag, want := range reference.Digests {
		languageTag := language.MustParse(tag)
		f := i18n.FormatsFor(languageTag, i18n.FormatOptions{})
		digest := sha256.New()
		record := func(text string, err error) {
			if err != nil {
				t.Fatalf("%s: %v", tag, err)
			}
			fmt.Fprintln(digest, text)
		}
		for _, date := range reference.Dates {
			for _, style := range []i18n.DateStyle{i18n.LongDate, i18n.ShortDate, i18n.YearMonth, i18n.MonthDay} {
				record(f.DisplayDate(date, style))
			}
		}
		for _, wall := range reference.Clocks {
			record(f.DisplayTime(wall))
		}
		for _, c := range reference.Instants {
			local := i18n.FormatsFor(languageTag, i18n.FormatOptions{DisplayZone: c.Zone})
			for _, style := range []i18n.DateTimeStyle{i18n.LongDateTime, i18n.ShortDateTime} {
				shown, err := local.DisplayDateTime(c.UTC, style)
				record(shown.Text, err)
				if shown.Offset != c.Offset || shown.Zone != c.Zone.Name() || shown.UTC != c.UTC.Format("2006-01-02T15:04:05.000000Z") {
					t.Fatalf("%s changed the instant or zone: %+v", tag, shown)
				}
			}
		}
		if got := fmt.Sprintf("%x", digest.Sum(nil)); got != want {
			t.Errorf("Django %s: got %s, want %s", tag, got, want)
		}
	}
}

func TestReaderCalendarBoundsAndRepeatedClock(t *testing.T) {
	ny, err := timezone.Parse("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	local := i18n.FormatsFor(language.MustParse("bs"), i18n.FormatOptions{DisplayZone: ny})
	var global i18n.Formats
	first, err := global.DisplayDateTime(time.Time{}, i18n.LongDateTime)
	if err != nil || first.UTC != "0001-01-01T00:00:00.000000Z" || first.Zone != "UTC" {
		t.Fatal(first, err)
	}
	if _, err := local.DisplayDateTime(time.Time{}, i18n.LongDateTime); !errors.Is(err, i18n.ErrDisplayRange) {
		t.Fatal(err)
	}
	if _, err := local.DisplayDateTime(time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC), i18n.LongDateTime); err == nil {
		t.Fatal("unrepresentable UTC instant accepted")
	}
	if _, err := local.DisplayDate(calendar.Date{}, i18n.LongDate); !errors.Is(err, calendar.ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := local.DisplayTime(clock.Time{Hour: 24}); !errors.Is(err, clock.ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := local.DisplayDate(calendar.Date{Year: 2026, Month: 1, Day: 1}, 255); !errors.Is(err, i18n.ErrDisplayStyle) {
		t.Fatal(err)
	}
	if _, err := local.DisplayDateTime(time.Time{}, 255); !errors.Is(err, i18n.ErrDisplayStyle) {
		t.Fatal(err)
	}
	repeated := time.Date(2026, 11, 1, 5, 30, 0, 123456999, time.UTC)
	earlier, err := local.DisplayDateTime(repeated, i18n.LongDateTime)
	if err != nil {
		t.Fatal(err)
	}
	later, err := local.DisplayDateTime(repeated.Add(time.Hour), i18n.LongDateTime)
	if err != nil || earlier.Text != later.Text || earlier.Offset != "-04:00" || later.Offset != "-05:00" ||
		earlier.UTC != "2026-11-01T05:30:00.123456Z" || later.UTC != "2026-11-01T06:30:00.123456Z" {
		t.Fatal(earlier, later, err)
	}
	paris, err := timezone.Parse("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	historical, err := i18n.FormatsFor(language.French, i18n.FormatOptions{DisplayZone: paris}).DisplayDateTime(
		time.Date(1890, 1, 20, 12, 34, 56, 0, time.UTC), i18n.LongDateTime)
	if err != nil || historical.Offset != "+00:09:21" {
		t.Fatal(historical, err)
	}
	polish := i18n.FormatsFor(language.Polish, i18n.FormatOptions{})
	dec := calendar.Date{Year: 2026, Month: 12, Day: 11}
	day, err := polish.DisplayDate(dec, i18n.LongDate)
	if err != nil || day != "11 grudnia 2026" {
		t.Fatal(day, err)
	}
	month, err := polish.DisplayDate(dec, i18n.YearMonth)
	if err != nil || month != "Grudzień 2026" {
		t.Fatal(month, err)
	}
}
