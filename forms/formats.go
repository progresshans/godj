package forms

import (
	"context"
	"slices"
	"strconv"

	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/internal/floatvalue"
	"github.com/progresshans/godj/validation"
)

// ForRequest derives the input formats and editable time zone selected by
// this request. A form with no request override keeps its own configuration.
func (s Spec) ForRequest(ctx context.Context) Spec {
	if formats := i18n.FormatsFromContext(ctx); formats.Enabled() {
		s = s.WithFormats(formats)
	}
	if zoned, ok := ctx.Value(requestTimeZoneKey{}).(*formTimeZone); ok {
		s = s.withTimeZone(zoned)
	}
	return s
}

// InputLocale identifies the request's wall-clock and number parsing settings.
// An HTML form can echo it and ask the user to reload if it differs on POST.
// The submitted string never selects formats, a time zone, or an identity.
func InputLocale(ctx context.Context) string {
	formats := i18n.FormatsFromContext(ctx)
	zoned, _ := ctx.Value(requestTimeZoneKey{}).(*formTimeZone)
	if !formats.Enabled() && zoned == nil {
		return ""
	}
	var tag, zone string
	if formats.Enabled() {
		tag = formats.Language().String()
		if formats.Options().GroupThousands {
			tag += ",grouped"
		}
	}
	if zoned != nil {
		zone = zoned.location.String()
	}
	return tag + "|" + zone
}

// WithFormats derives an immutable form for a locale. Numeric and calendar
// inputs use these formats for initial display, cleaning and change detection.
// Choice values, relation keys and hidden identities retain their wire spelling.
func (s Spec) WithFormats(formats i18n.Formats) Spec {
	s.fields = slices.Clone(s.fields)
	for i := range s.fields {
		f := &s.fields[i]
		if !f.modelChoice && f.choices == nil && f.widget != HiddenInput {
			switch f.kind {
			case FieldInteger, FieldFloat, FieldDecimal, FieldDate, FieldTime, FieldDateTime:
				f.formats = formats
			}
		}
	}
	return s
}

func (f Field) cleanScalar(raw string) (Value, validation.Code) {
	if raw == "" {
		return Null(), ""
	}
	switch f.kind {
	case FieldDate:
		value, err := f.formats.ParseDate(raw)
		if err == nil {
			return Date(value), ""
		}
	case FieldTime:
		value, err := f.formats.ParseTime(raw)
		if err == nil {
			return Time(value), ""
		}
	case FieldDateTime:
		return f.cleanDateTime(raw)
	default:
		raw = f.formats.NormalizeNumber(raw)
		if raw != "" {
			switch f.kind {
			case FieldInteger:
				return cleanInteger(raw)
			case FieldFloat:
				return cleanFloat(raw)
			case FieldDecimal:
				return cleanDecimal(f, raw)
			}
		}
	}
	return Null(), "invalid"
}

// InputText formats a typed numeric or calendar initial for this field. Its
// result can also be used by project-authored templ controls. A bound form
// should redisplay the original submission so the user can correct it.
func (f Field) InputText(v Value) (string, bool) {
	switch f.kind {
	case FieldInteger:
		n, ok := v.AsInteger()
		if ok {
			return f.formats.Number(strconv.FormatInt(n, 10)), true
		}
	case FieldFloat:
		n, ok := v.AsFloat()
		if ok {
			if f.formats.Enabled() {
				return f.formats.Float(n)
			}
			text, err := floatvalue.JSON(n)
			return text, err == nil
		}
	case FieldDecimal:
		d, ok := v.AsDecimal()
		if ok {
			text, err := d.Fixed(f.decimalPlaces)
			if err != nil {
				text = d.String()
			} // never round a stored initial to make it fit
			return f.formats.Number(text), true
		}
	case FieldDate:
		d, ok := v.AsDate()
		if ok {
			if f.formats.Enabled() {
				return f.formats.Date(d), true
			}
			return d.String(), true
		}
	case FieldTime:
		c, ok := v.AsTime()
		if ok {
			if f.formats.Enabled() {
				return f.formats.Time(c), true
			}
			return c.String(), true
		}
	case FieldDateTime:
		return f.DateTimeText(v)
	}
	return "", false
}

// InputHint describes the locale's preferred date or clock input.
func (f Field) InputHint() string {
	switch f.kind {
	case FieldDate:
		return f.formats.DateHint()
	case FieldTime:
		return f.formats.TimeHint()
	case FieldDateTime:
		return f.formats.DateTimeHint()
	default:
		return ""
	}
}
