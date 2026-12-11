// Calendar and clock layouts are the input settings observed from Django, under
// the reference runner's C locale for textual month and weekday names.
package dateinput

import (
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/progresshans/godj/calendar"
)

type layout struct {
	match  *regexp.Regexp
	fields string
	output string
}

var layouts sync.Map // keys are exclusively trusted, pinned format strings

type directive struct{ expression, output string }

var directives = map[byte]directive{
	'Y': {`(\p{Nd}{4})`, "2006"},
	'y': {`(\p{Nd}{2})`, "06"},
	'm': {`(1[0-2]|0[1-9]|[1-9])`, "01"},
	'd': {`(3[01]|[0-2]\p{Nd}|\p{Nd}| [1-9])`, "02"},
	'H': {`(2[0-3]|[0-1]\p{Nd}|\p{Nd}| \p{Nd})`, "15"},
	'M': {`([0-5]\p{Nd}|\p{Nd})`, "04"},
	'S': {`(6[01]|[0-5]\p{Nd}|\p{Nd})`, "05"},
	'f': {`([0-9]{1,6})`, "000000"},
	'b': {`(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)`, "Jan"},
	'B': {`(January|February|March|April|May|June|July|August|September|October|November|December)`, "January"},
	'A': {`(Monday|Tuesday|Wednesday|Thursday|Friday|Saturday|Sunday)`, "Monday"},
}

func compileLayout(pattern string) *layout {
	var re, fields, output strings.Builder
	re.WriteString("(?i)^")
	for len(pattern) > 0 {
		i := strings.IndexAny(pattern, "% ")
		if i == -1 {
			i = len(pattern)
		}
		re.WriteString(regexp.QuoteMeta(pattern[:i]))
		output.WriteString(pattern[:i])
		pattern = pattern[i:]
		if len(pattern) == 0 {
			break
		}
		if pattern[0] == ' ' {
			re.WriteString(`[\p{Z}\t\n\v\f\r\x{001c}-\x{001f}\x{0085}]+`)
			output.WriteByte(' ')
			pattern = strings.TrimLeft(pattern, " ")
			continue
		}
		if len(pattern) < 2 {
			return &layout{}
		}
		spec := pattern[1]
		d, ok := directives[spec]
		if !ok {
			// Some upstream zh patterns contain %n, which Python strptime
			// rejects. Later usable alternatives must still be attempted.
			return &layout{}
		}
		re.WriteString(d.expression)
		fields.WriteByte(spec)
		output.WriteString(d.output)
		pattern = pattern[2:]
	}
	re.WriteByte('$')
	return &layout{regexp.MustCompile(re.String()), fields.String(), output.String()}
}

func getLayout(pattern string) *layout {
	if value, ok := layouts.Load(pattern); ok {
		return value.(*layout)
	}
	l, _ := layouts.LoadOrStore(pattern, compileLayout(pattern))
	return l.(*layout)
}

// ParseLayouts parses an unzoned civil date/time in the configured order.
// Clock-only layouts use 1900-01-01, as does the reference strptime.
func ParseLayouts(patterns []string, raw string) (time.Time, bool) {
	raw = strings.TrimFunc(raw, func(r rune) bool { return unicode.IsSpace(r) || r >= 0x1c && r <= 0x1f })
	for _, pattern := range patterns {
		l := getLayout(pattern)
		if l.match == nil {
			continue
		}
		parts := l.match.FindStringSubmatch(raw)
		if parts == nil {
			continue
		}
		year, month, day := 1900, time.January, 1
		var hour, minute, second, micro int
		for i, spec := range []byte(l.fields) {
			text := strings.TrimSpace(parts[i+1])
			switch spec {
			case 'Y':
				year = number(text)
			case 'y':
				year = number(text) + 1900
				if year <= 1968 {
					year += 100
				}
			case 'm':
				month = time.Month(number(text))
			case 'b', 'B':
				month = englishMonth(text)
			case 'd':
				day = number(text)
			case 'H':
				hour = number(text)
			case 'M':
				minute = number(text)
			case 'S':
				second = number(text)
			case 'f':
				micro = number(text + strings.Repeat("0", 6-len(text)))
			}
		}
		if (calendar.Date{Year: year, Month: month, Day: day}).Valid() && hour < 24 && minute < 60 && second < 60 {
			return time.Date(year, month, day, hour, minute, second, micro*1000, time.UTC), true
		}
	}
	return time.Time{}, false
}

// FormatLayouts chooses the first editable layout that represents the supplied
// clock precision. A nonzero second or microsecond must survive a form repost.
func FormatLayouts(patterns []string, civil time.Time) string {
	for _, pattern := range patterns {
		l := getLayout(pattern)
		if l.match == nil || civil.Nanosecond() != 0 && !strings.Contains(l.fields, "f") ||
			civil.Second() != 0 && !strings.Contains(l.fields, "S") {
			continue
		}
		return civil.Format(l.output)
	}
	return ""
}

var hintNames = strings.NewReplacer("%Y", "YYYY", "%y", "YY", "%m", "MM", "%d", "DD", "%H", "HH", "%M", "MM", "%S", "SS")

// LayoutHint returns the input mask for the locale's preferred layout.
func LayoutHint(pattern string) string {
	return hintNames.Replace(pattern)
}
