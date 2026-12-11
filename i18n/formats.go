package i18n

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/progresshans/godj/calendar"
	"github.com/progresshans/godj/clock"
	"github.com/progresshans/godj/internal/dateinput"
	"github.com/progresshans/godj/internal/httplanguage"
	"github.com/progresshans/godj/timezone"
	"golang.org/x/text/language"
)

type formatRules struct {
	decimal, thousands    string
	groupSize             int
	date, clock, dateTime []string
}

// FormatOptions selects numeric grouping and the zone for read-only instants.
// The default is ungrouped numbers and UTC. A form owns its editable time zone.
type FormatOptions struct {
	GroupThousands bool
	DisplayZone    timezone.Zone
}

// Formats is an immutable snapshot for one request. Its zero value uses
// the global reader presets and leaves automatic form localization disabled.
type Formats struct {
	selected        language.Tag
	rules           *formatRules
	grouped         bool
	display         *displayRules
	zone            timezone.Zone
	displayLanguage string
}

// FormatsFor resolves a BCP 47 tag through its regional and language settings.
// An unknown language uses the pinned Django global format settings.
func FormatsFor(tag language.Tag, options FormatOptions) Formats {
	for key := strings.ToLower(tag.String()); ; {
		if rules := rulesForTag(key); rules != nil {
			return Formats{selected: tag, rules: rules, grouped: options.GroupThousands, display: displayForTag(key), zone: options.DisplayZone, displayLanguage: key}
		}
		n := strings.LastIndexByte(key, '-')
		if n < 0 {
			break
		}
		key = key[:n]
	}
	return Formats{selected: tag, rules: &regionalRules[0], grouped: options.GroupThousands, display: &readerRules[0], zone: options.DisplayZone}
}

type formatsContextKey struct{}

// Options returns the active formatting policy so that a user can override
// one setting without losing the site's numeric grouping or display zone.
func (f Formats) Options() FormatOptions {
	return FormatOptions{GroupThousands: f.grouped, DisplayZone: f.zone}
}

// Language is the requested language. It can have a project message catalog
// even when its calendar uses global settings. The zero value selects English.
func (f Formats) Language() language.Tag {
	if f.selected == language.Und {
		return language.English
	}
	return f.selected
}

// WithFormats attaches the selected form formats to a single request.
// Admin uses them for presentation and for its final authorized rebind.
func WithFormats(ctx context.Context, formats Formats) context.Context {
	return context.WithValue(ctx, formatsContextKey{}, formats)
}

type userFormatsKey struct{}
type formRouteKey struct{}

type formRoute struct {
	languages *Languages
	public    Selection
}

// A mounted route can serve fewer languages than the account supports.
func (route formRoute) selectUser(preferred Selection) Selection {
	s := route.public
	if route.languages != nil {
		if tag, ok := route.languages.match(preferred.tag.String()); ok {
			s.tag = tag
		}
	}
	s.personalized = true
	s.varyCookie = s.varyCookie || preferred.varyCookie
	return s
}

type userFormats struct {
	selection Selection
	zone      timezone.Zone
}

func (user userFormats) formats(options FormatOptions) Formats {
	if user.zone.Name() != "" {
		options.DisplayZone = user.zone
	}
	return FormatsFor(user.selection.Tag(), options)
}

func (s Selection) applyHTTP(ctx context.Context, h http.Header) context.Context {
	tag := ""
	if s.tag != language.Und {
		tag = s.tag.String()
	}
	ctx = httplanguage.Begin(ctx, h, tag)
	s.addHeaders(h)
	return ctx
}

// WithUserFormats applies a user selection to request-local formats. An empty
// zone inherits the site's display zone. A surrounding FormHandler already
// owns the response defaults for this route, so update them before it serves
// the page. On mixed mounts, leave the headers to the actual representation.
func (s Selection) WithUserFormats(ctx context.Context, h http.Header, zone timezone.Zone) context.Context {
	s.personalized = true
	user := userFormats{selection: s, zone: zone}
	ctx = context.WithValue(ctx, userFormatsKey{}, user)
	if route, ok := ctx.Value(formRouteKey{}).(formRoute); ok {
		user.selection = route.selectUser(s)
		ctx = user.selection.applyHTTP(ctx, h)
	}
	return WithFormats(ctx, user.formats(FormatsFromContext(ctx).Options()))
}

// FormHandler declares a language-negotiated representation. An authenticated
// selection, in either middleware order, takes precedence over public defaults.
// The downstream handler receives the original response writer.
func (p *Languages) FormHandler(options FormatOptions, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		route := formRoute{p, p.Select(r)}
		user, personalized := ctx.Value(userFormatsKey{}).(userFormats)
		if personalized {
			user.selection = route.selectUser(user.selection)
		} else {
			user.selection = route.public
		}
		ctx = context.WithValue(ctx, formRouteKey{}, route)
		ctx = user.selection.applyHTTP(ctx, w.Header())
		ctx = WithFormats(ctx, user.formats(options))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// FormatsFromContext returns the selected formats, or the zero value.
func FormatsFromContext(ctx context.Context) Formats {
	f, _ := ctx.Value(formatsContextKey{}).(Formats)
	return f
}

func (f Formats) Enabled() bool { return f.rules != nil }

func (f Formats) inputs() *formatRules {
	if f.rules != nil {
		return f.rules
	}
	return rulesForTag("en")
}

// NormalizeNumber converts the locale's separators to canonical decimal text.
// Digit validation, exact precision and overflow belong to the numeric field.
func (f Formats) NormalizeNumber(raw string) string {
	if f.rules == nil {
		return raw
	}
	r := f.rules
	integer, fraction, point := strings.Cut(raw, r.decimal)
	if f.grouped && r.thousands != "" {
		// For dot-grouping locales Django treats a lone dot followed by a
		// non-three-digit suffix as a decimal point (including "1.25").
		_, suffix, dot := strings.Cut(integer, ".")
		keepDot := r.thousands == "." && dot && !strings.Contains(suffix, ".") && utf8.RuneCountInString(suffix) != 3
		if !keepDot {
			integer = strings.ReplaceAll(integer, r.thousands, "")
			if r.thousands == "\u00a0" {
				integer = strings.ReplaceAll(integer, " ", "")
			}
		}
	}
	if point {
		return integer + "." + fraction
	}
	return integer
}

// Number formats canonical ASCII numeric text without converting it through a
// float. Any exponent is kept separate from the grouped integer digits.
func (f Formats) Number(canonical string) string {
	if f.rules == nil {
		return canonical
	}
	r := f.rules
	coefficient, exponent := canonical, ""
	if idx := strings.IndexAny(canonical, "eE"); idx >= 0 {
		coefficient, exponent = canonical[:idx], canonical[idx:]
	}
	whole, fraction, point := strings.Cut(coefficient, ".")
	sign := ""
	if strings.HasPrefix(whole, "-") || strings.HasPrefix(whole, "+") {
		sign, whole = whole[:1], whole[1:]
	}
	var text strings.Builder
	text.WriteString(sign)
	if f.grouped && r.groupSize > 0 && r.thousands != "" {
		for i := range len(whole) {
			if i > 0 && (len(whole)-i)%r.groupSize == 0 {
				text.WriteString(r.thousands)
			}
			text.WriteByte(whole[i])
		}
	} else {
		text.WriteString(whole)
	}
	if point {
		text.WriteString(r.decimal)
		text.WriteString(fraction)
	}
	text.WriteString(exponent)
	return text.String()
}

// Float formats a finite binary64 with its shortest round-tripping digits.
// The pinned Django formatter expands scientific notation within its 200-digit
// limit and retains the decimal point of an integral ordinary float.
func (f Formats) Float(value float64) (string, bool) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "", false
	}
	scientific := strconv.FormatFloat(value, 'e', -1, 64)
	coefficient, power, _ := strings.Cut(scientific, "e")
	exp, _ := strconv.Atoi(power)
	digits := len(strings.ReplaceAll(strings.TrimPrefix(coefficient, "-"), ".", ""))
	decimalExponent := exp - digits + 1
	if decimalExponent < 0 {
		decimalExponent = -decimalExponent
	}
	if decimalExponent+digits > 200 {
		sign := "+"
		if exp < 0 {
			sign = "-"
			exp = -exp
		}
		return f.Number(coefficient) + "e" + sign + strconv.Itoa(exp), true
	}
	text := strconv.FormatFloat(value, 'f', -1, 64)
	if exp >= -4 && exp < 16 && !strings.Contains(text, ".") {
		text += ".0"
	}
	return f.Number(text), true
}

func (f Formats) ParseDate(raw string) (calendar.Date, error) {
	civil, ok := dateinput.ParseLayouts(f.inputs().date, raw)
	if !ok {
		return calendar.Date{}, calendar.ErrInvalid
	}
	return calendar.New(civil.Year(), civil.Month(), civil.Day())
}

func (f Formats) Date(d calendar.Date) string {
	if !d.Valid() {
		return ""
	}
	return dateinput.FormatLayouts(f.inputs().date, time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC))
}

func (f Formats) ParseTime(raw string) (clock.Time, error) {
	civil, ok := dateinput.ParseLayouts(f.inputs().clock, raw)
	if !ok {
		return clock.Time{}, clock.ErrInvalid
	}
	return clock.New(civil.Hour(), civil.Minute(), civil.Second(), civil.Nanosecond()/1000)
}

func (f Formats) Time(c clock.Time) string {
	if !c.Valid() {
		return ""
	}
	return dateinput.FormatLayouts(f.inputs().clock, time.Date(1900, 1, 1, c.Hour, c.Minute, c.Second, c.Microsecond*1000, time.UTC))
}

// ParseCivil reads the wall-clock components only. The form's explicit IANA
// policy resolves them, including rejection of a skipped or repeated clock.
func (f Formats) ParseCivil(raw string) (time.Time, bool) {
	rules := f.inputs()
	if value, ok := dateinput.ParseLayouts(rules.dateTime, raw); ok {
		return value, true
	}
	return dateinput.ParseLayouts(rules.date, raw)
}

// Civil formats the wall clock in the supplied time's location.
func (f Formats) Civil(t time.Time) string { return dateinput.FormatLayouts(f.inputs().dateTime, t) }

func (f Formats) DateHint() string     { return dateinput.LayoutHint(f.inputs().date[0]) }
func (f Formats) TimeHint() string     { return dateinput.LayoutHint(f.inputs().clock[0]) }
func (f Formats) DateTimeHint() string { return dateinput.LayoutHint(f.inputs().dateTime[0]) }
