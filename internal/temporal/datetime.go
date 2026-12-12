// Package temporal owns the common instant representation. Database wire
// encodings remain at the backend boundary; model values are UTC microseconds.
package temporal

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/progresshans/godj/internal/dateinput"
)

const WireLayout = "2006-01-02T15:04:05.000000Z"
const SQLiteLayout = "2006-01-02 15:04:05.000000"

var ErrInvalid = errors.New("datetime must be a valid instant in UTC years 1 through 9999")

// Canonical removes location/monotonic identity and truncates sub-microsecond
// precision, matching the documented common model and database precision.
// The Go zero time is the valid instant at the start of year 1, not NULL.
func Canonical(value time.Time) (time.Time, error) {
	value = value.UTC()
	if value.Year() < 1 || value.Year() > 9999 {
		return time.Time{}, ErrInvalid
	}
	return value.Truncate(time.Microsecond), nil
}

func Format(value time.Time) string { return value.Format(WireLayout) }

// NumericOffset prints the signed offset, including historic sub-minute
// offsets. time.Format determines the sign from truncated minutes.
func NumericOffset(value time.Time) string {
	_, seconds := value.Zone()
	if seconds%60 == 0 {
		return value.Format("-07:00")
	}
	sign := '+'
	if seconds < 0 {
		seconds = -seconds
		sign = '-'
	}
	return fmt.Sprintf("%c%02d:%02d:%02d", sign, seconds/3600, seconds/60%60, seconds%60)
}

var wirePattern = regexp.MustCompile(`^([0-9]{4})-([0-9]{2})-([0-9]{2})[Tt]([0-9]{2}):([0-9]{2}):([0-9]{2})(?:\.([0-9]+))?([Zz]|[+-][0-9]{2}:[0-9]{2})$`)
var formPattern = regexp.MustCompile(`^([0-9]{4})-([0-9]{1,2})-([0-9]{1,2})(?:[T ]([0-9]{1,2}):([0-9]{2})(?::([0-9]{2})(?:[.,]([0-9]+))?)?(Z|[+-][0-9]{2}(?::[0-9]{2}:[0-9]{2}|:?[0-9]{2})?)?)?$`)

// CPython fromisoformat also accepts compact calendar dates, ISO weeks and
// compact clocks. Date parsing is shared with the date transport boundary.
var isoForm = regexp.MustCompile(`^([0-9]{8}|[0-9]{4}-[0-9]{2}-[0-9]{2}|[0-9]{4}-W[0-9]{2}(?:-[1-7])?|[0-9]{4}W[0-9]{2}[1-7]?)(?:(?s:.)([0-9]{2}(?:[0-9]{2}(?:[0-9]{2})?|:[0-9]{2}(?::[0-9]{2})?)?)(?:[.,]([0-9]+))?(Z|[+-][0-9]{2}(?::[0-9]{2}(?::[0-9]{2})?|[0-9]{2}(?:[0-9]{2})?)?)?)?$`)

func isoFormParts(raw string) []string {
	match := isoForm.FindStringSubmatch(raw)
	if match == nil {
		return nil
	}
	d, err := dateinput.ISO(match[1])
	if err != nil {
		return nil
	}
	clock := strings.ReplaceAll(match[2], ":", "")
	if match[3] != "" && len(clock) != 6 {
		return nil
	}
	clock += "000000"
	return []string{raw, strconv.Itoa(d.Year), strconv.Itoa(int(d.Month)), strconv.Itoa(d.Day), clock[:2], clock[2:4], clock[4:6], match[3], match[4]}
}

// ParseRFC3339 requires an explicit offset and complete clock. Fractional
// seconds are truncated to microseconds without an intermediate float.
func ParseRFC3339(raw string) (time.Time, error) {
	return parseMatch(wirePattern.FindStringSubmatch(raw), false)
}

// ParseCanonical is the exact historical/default wire shape, independent of
// the more permissive user input parser.
func ParseCanonical(raw string) (time.Time, error) {
	if len(raw) != len(WireLayout) {
		return time.Time{}, ErrInvalid
	}
	value, err := ParseRFC3339(raw)
	if err != nil || Format(value) != raw {
		return time.Time{}, ErrInvalid
	}
	return value, nil
}

// ParseFormUTC gives offset-free ISO/calendar input an explicit UTC meaning.
func ParseFormUTC(raw string) (time.Time, error) {
	return ParseFormIn(raw, nil)
}

// ParseFormIn gives an offset-free clock to resolveCivil after validating its
// calendar fields. Explicit offsets identify the instant directly. A zoned
// form also accepts second-precision offsets found in historical IANA data.
func ParseFormIn(raw string, resolveCivil func(time.Time) (time.Time, error)) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if value, err := ParseRFC3339(raw); err == nil {
		return value, nil
	}
	parts := formPattern.FindStringSubmatch(raw)
	if parts == nil {
		parts = isoFormParts(raw)
	}
	if parts == nil || resolveCivil == nil && len(parts[8]) > len("+00:00") {
		return time.Time{}, ErrInvalid
	}
	clock, err := parseMatch(parts, true)
	if err != nil || parts[8] != "" || resolveCivil == nil {
		return clock, err
	}
	return resolveCivil(clock)
}

func parseMatch(parts []string, allowEndOfDay bool) (time.Time, error) {
	if len(parts) != 9 {
		return time.Time{}, ErrInvalid
	}
	number := func(raw string) int { value, _ := strconv.Atoi(raw); return value }
	year, month, day := number(parts[1]), number(parts[2]), number(parts[3])
	hour, minute, second := number(parts[4]), number(parts[5]), number(parts[6])
	if year < 1 || month < 1 || month > 12 || day < 1 || day > 31 || hour > 24 || minute > 59 || second > 59 {
		return time.Time{}, ErrInvalid
	}
	fraction := parts[7]
	if len(fraction) > 6 {
		fraction = fraction[:6]
	}
	micros := number(fraction + strings.Repeat("0", 6-len(fraction)))
	endOfDay := hour == 24
	if endOfDay {
		if !allowEndOfDay || minute != 0 || second != 0 || micros != 0 {
			return time.Time{}, ErrInvalid
		}
		hour = 0
	}
	offset := 0
	if zone := parts[8]; zone != "" && zone != "Z" && zone != "z" {
		digits := strings.ReplaceAll(zone[1:], ":", "")
		hours, minutes, seconds := number(digits[:2]), 0, 0
		if len(digits) >= 4 {
			minutes = number(digits[2:4])
		}
		if len(digits) == 6 {
			seconds = number(digits[4:])
		}
		if hours > 23 || minutes > 59 || seconds > 59 {
			return time.Time{}, ErrInvalid
		}
		offset = (hours*60+minutes)*60 + seconds
		if zone[0] == '-' {
			offset = -offset
		}
	}
	local := time.Date(year, time.Month(month), day, hour, minute, second, micros*1000, time.UTC)
	if local.Year() != year || int(local.Month()) != month || local.Day() != day {
		return time.Time{}, ErrInvalid
	}
	if endOfDay {
		local = local.AddDate(0, 0, 1)
		if local.Year() > 9999 {
			return time.Time{}, ErrInvalid
		}
	}
	return Canonical(local.Add(-time.Duration(offset) * time.Second))
}

// FromDatabase accepts the native PostgreSQL/SQLite column value and SQLite's
// text-valued aggregates. It rejects NULL and unrelated scalar types.
func FromDatabase(raw any) (time.Time, error) {
	switch value := raw.(type) {
	case time.Time:
		return Canonical(value)
	case string:
		parsed, err := time.Parse("2006-01-02 15:04:05.999999999", value)
		if err != nil {
			return time.Time{}, ErrInvalid
		}
		return Canonical(parsed)
	case []byte:
		return FromDatabase(string(value))
	default:
		return time.Time{}, ErrInvalid
	}
}
