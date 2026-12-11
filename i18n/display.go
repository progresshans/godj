package i18n

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/progresshans/godj/calendar"
	"github.com/progresshans/godj/clock"
	"github.com/progresshans/godj/internal/temporal"
	"github.com/progresshans/godj/internal/zonerules"
	"github.com/progresshans/godj/timezone"
)

// DateStyle selects a named date preset from the locale.
type DateStyle uint8

const (
	LongDate DateStyle = iota
	ShortDate
	YearMonth
	MonthDay
)

// DateTimeStyle selects a named date and time preset from the locale.
type DateTimeStyle uint8

const (
	LongDateTime DateTimeStyle = iota
	ShortDateTime
)

var ErrDisplayStyle = errors.New("unknown calendar display style")
var ErrDisplayRange = errors.New("local date outside years 1 through 9999")

// InstantDisplay keeps the localized reading and its exact UTC timestamp
// together. HTMLDateTime is the millisecond HTML time attribute; UTC retains
// all six model digits. Zone and Offset distinguish a repeated wall clock.
type InstantDisplay struct {
	Text, UTC, HTMLDateTime, Zone, Offset string
}

type displayNames struct{ full, alternate, short, press, weekdays, periods uint16 }
type displayRules struct {
	dates    [4]string
	clock    string
	instants [2]string
	names    displayNames
}

// DisplayLanguage identifies the language of the resolved date vocabulary,
// including the English vocabulary used by the global fallback.
func (f Formats) DisplayLanguage() string {
	if f.displayLanguage == "" {
		return "en"
	}
	return f.displayLanguage
}

func (f Formats) reader() *displayRules {
	if f.display == nil {
		return &readerRules[0]
	}
	return f.display
}

// DisplayDate formats a civil date without applying a time zone.
func (f Formats) DisplayDate(date calendar.Date, style DateStyle) (string, error) {
	if !date.Valid() {
		return "", calendar.ErrInvalid
	}
	r := f.reader()
	if int(style) >= len(r.dates) {
		return "", ErrDisplayStyle
	}
	v := time.Date(date.Year, date.Month, date.Day, 0, 0, 0, 0, time.UTC)
	return r.render(r.dates[style], v, ""), nil
}

// DisplayTime formats a wall clock with the locale's TIME_FORMAT preset.
func (f Formats) DisplayTime(c clock.Time) (string, error) {
	if !c.Valid() {
		return "", clock.ErrInvalid
	}
	r := f.reader()
	v := time.Date(1, 1, 1, c.Hour, c.Minute, c.Second, c.Microsecond*1000, time.UTC)
	return r.render(r.clock, v, ""), nil
}

// DisplayDateTime projects a model instant into the selected IANA zone before
// formatting. The UTC member retains the full model microsecond precision.
func (f Formats) DisplayDateTime(value time.Time, style DateTimeStyle) (InstantDisplay, error) {
	r := f.reader()
	if int(style) >= len(r.instants) {
		return InstantDisplay{}, ErrDisplayStyle
	}
	utc, err := temporal.Canonical(value)
	if err != nil {
		return InstantDisplay{}, err
	}
	zone := f.zone
	if zone.Name() == "" {
		zone = timezone.UTC()
	}
	loc, err := zonerules.Borrow(zone.Name())
	if err != nil {
		return InstantDisplay{}, err
	}
	local := utc.In(loc)
	if local.Year() < 1 || local.Year() > 9999 {
		return InstantDisplay{}, ErrDisplayRange
	}
	pattern := r.instants[style]
	abbreviation, seconds := local.Zone()
	if strings.ContainsRune(pattern, 'T') {
		// Django omits T at a repeated wall clock, even for an aware instant.
		rules, err := zonerules.Load(zone.Name())
		if err != nil {
			return InstantDisplay{}, err
		}
		_, err = rules.UniqueOffsetForCivil(utc.Unix() + int64(seconds))
		if errors.Is(err, zonerules.ErrNonUniqueCivil) {
			abbreviation = ""
		} else if err != nil {
			return InstantDisplay{}, err
		}
	}
	return InstantDisplay{
		Text:         r.render(pattern, local, abbreviation),
		UTC:          temporal.Format(utc),
		HTMLDateTime: utc.Format("2006-01-02T15:04:05.000Z"),
		Zone:         zone.Name(),
		Offset:       temporal.NumericOffset(local),
	}, nil
}

// Only pinned named presets enter here. The reference generator rejects new
// directives until their behavior has been implemented and observed.
func (r *displayRules) render(pattern string, v time.Time, abbreviation string) string {
	var b strings.Builder
	escaped := false
	month := int(v.Month()) - 1
	half := v.Hour() / 12
	hour12 := (v.Hour()+11)%12 + 1
	for _, c := range pattern {
		if escaped {
			b.WriteRune(c)
			escaped = false
			continue
		}
		switch c {
		case '\\':
			escaped = true
		case 'Y':
			b.WriteString(v.Format("2006"))
		case 'm':
			b.WriteString(v.Format("01"))
		case 'n':
			b.WriteString(strconv.Itoa(month + 1))
		case 'd':
			b.WriteString(v.Format("02"))
		case 'j':
			b.WriteString(strconv.Itoa(v.Day()))
		case 'F':
			b.WriteString(readerWords[r.names.full][month])
		case 'E':
			b.WriteString(readerWords[r.names.alternate][month])
		case 'M':
			b.WriteString(readerWords[r.names.short][month])
		case 'N':
			b.WriteString(readerWords[r.names.press][month])
		case 'l':
			b.WriteString(readerWords[r.names.weekdays][v.Weekday()])
		case 'G':
			b.WriteString(strconv.Itoa(v.Hour()))
		case 'H':
			b.WriteString(v.Format("15"))
		case 'g':
			b.WriteString(strconv.Itoa(hour12))
		case 'h':
			b.WriteString(v.Format("03"))
		case 'i':
			b.WriteString(v.Format("04"))
		case 'a':
			b.WriteString(readerWords[r.names.periods][half])
		case 'A':
			b.WriteString(readerWords[r.names.periods][2+half])
		case 'P':
			periods := readerWords[r.names.periods]
			if v.Hour()%12 == 0 && v.Minute() == 0 {
				b.WriteString(periods[4+half])
			} else {
				b.WriteString(strconv.Itoa(hour12))
				if v.Minute() != 0 {
					b.WriteByte(':')
					b.WriteString(v.Format("04"))
				}
				b.WriteByte(' ')
				b.WriteString(periods[half])
			}
		case 'T':
			b.WriteString(abbreviation)
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}
