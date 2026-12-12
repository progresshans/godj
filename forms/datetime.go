package forms

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/progresshans/godj/internal/temporal"
	"github.com/progresshans/godj/internal/zonerules"
	"github.com/progresshans/godj/timezone"
	"github.com/progresshans/godj/validation"
)

// DateTime records a canonical UTC microsecond value. An unsupported instant
// is invalid and cannot be used as a default or initial value; it is not NULL.
func DateTime(value time.Time) Value {
	canonical, err := temporal.Canonical(value)
	if err != nil {
		return Value{kind: ValueKind(255)}
	}
	return Value{kind: ValueDateTime, integer: canonical.UnixMicro()}
}
func (value Value) AsDateTime() (time.Time, bool) {
	if value.kind != ValueDateTime {
		return time.Time{}, false
	}
	return time.UnixMicro(value.integer).UTC(), true
}
func (values Values) DateTime(name string) (time.Time, bool) {
	value, ok := values.Get(name)
	if !ok {
		return time.Time{}, false
	}
	return value.AsDateTime()
}

// DateTimeField accepts ISO/calendar input. A missing offset means UTC unless
// the form has been configured with Spec.InTimeZone.
func DateTimeField(name string, options ...FieldOption) (Field, error) {
	config := fieldConfig{label: name, required: true, widget: DateTimeInput}
	for _, option := range options {
		if option == nil {
			return Field{}, &ConfigError{Path: "fields." + name, Code: "nil_option"}
		}
		option.apply(&config)
	}
	return makeField(name, FieldDateTime, config)
}

// InTimeZone returns a form definition whose DateTime fields use zone for
// input and display. It is safe to derive different users' forms from the
// same spec concurrently. Cleaned values and model initial values stay in UTC.
func (s Spec) InTimeZone(zone timezone.Zone) (Spec, error) {
	if !s.valid {
		return Spec{}, &ConfigError{Path: "spec", Code: "uninitialized"}
	}
	zoned, err := prepareTimeZone(zone)
	if err != nil {
		return Spec{}, err
	}
	return s.withTimeZone(zoned), nil
}

func prepareTimeZone(zone timezone.Zone) (*formTimeZone, error) {
	location, err := zone.Location()
	if err != nil {
		return nil, err
	}
	rules, err := zonerules.Load(zone.Name())
	if err != nil {
		return nil, err
	}
	return &formTimeZone{location: location, rules: rules}, nil
}

type requestTimeZoneKey struct{}

// WithTimeZone prepares the editable wall-clock rules once for a request.
// ForRequest applies them to ordinary forms, model forms and Admin formsets.
func WithTimeZone(ctx context.Context, zone timezone.Zone) (context.Context, error) {
	if ctx == nil {
		return nil, &ConfigError{Path: "context", Code: "nil"}
	}
	zoned, err := prepareTimeZone(zone)
	if err != nil {
		return nil, err
	}
	return context.WithValue(ctx, requestTimeZoneKey{}, zoned), nil
}

func (s Spec) withTimeZone(zoned *formTimeZone) Spec {
	s.fields = slices.Clone(s.fields)
	for i := range s.fields {
		if s.fields[i].kind == FieldDateTime {
			s.fields[i].timeZone = zoned
		}
	}
	return s
}

type formTimeZone struct {
	location *time.Location
	rules    zonerules.Rules
}

// DateTimeZoneName is the zone used for an offset-free entry. It is empty
// for other field kinds.
func (f Field) DateTimeZoneName() string {
	if f.kind != FieldDateTime {
		return ""
	}
	if f.timeZone == nil {
		return "UTC"
	}
	return f.timeZone.location.String()
}

func (z *formTimeZone) resolveCivil(clock time.Time) (time.Time, error) {
	offset, err := z.rules.UniqueOffsetForCivil(clock.Unix())
	if err != nil {
		return time.Time{}, err
	}
	return temporal.Canonical(clock.Add(-time.Duration(offset) * time.Second))
}

// DateTimeText formats an initial instant for this field's input. The offset
// distinguishes both occurrences of a repeated clock. At the model year
// boundary, use UTC if the projected local year cannot be entered in the form.
func (f Field) DateTimeText(value Value) (string, bool) {
	instant, ok := value.AsDateTime()
	if !ok || f.kind != FieldDateTime {
		return "", false
	}
	if f.formats.Enabled() {
		local := instant
		if f.timeZone != nil {
			local = instant.In(f.timeZone.location)
		}
		if local.Year() >= 1 && local.Year() <= 9999 {
			text := f.formats.Civil(local)
			// Two occurrences of a repeated hour share a wall-clock spelling.
			// In that case display the explicit ISO offset below.
			if cleaned, code := f.cleanDateTime(text); code == "" && cleaned.Equal(value) {
				return text, true
			}
		}
	}
	if f.timeZone != nil {
		local := instant.In(f.timeZone.location)
		if local.Year() >= 1 && local.Year() <= 9999 {
			_, offset := local.Zone()
			if offset%60 != 0 {
				return local.Format("2006-01-02T15:04:05.000000") + temporal.NumericOffset(local), true
			}
			return local.Format("2006-01-02T15:04:05.000000Z07:00"), true
		}
	}
	return temporal.Format(instant), true
}

func (f Field) cleanDateTime(raw string) (Value, validation.Code) {
	if raw == "" {
		return Null(), ""
	}
	var parsed time.Time
	var err error
	if f.timeZone == nil {
		parsed, err = temporal.ParseFormUTC(raw)
	} else {
		parsed, err = temporal.ParseFormIn(raw, f.timeZone.resolveCivil)
	}
	if err != nil && !errors.Is(err, zonerules.ErrNonUniqueCivil) && f.formats.Enabled() {
		if civil, ok := f.formats.ParseCivil(raw); ok {
			parsed, err = civil, nil
			if f.timeZone != nil {
				parsed, err = f.timeZone.resolveCivil(civil)
			}
		}
	}
	if errors.Is(err, zonerules.ErrNonUniqueCivil) {
		return Null(), "ambiguous_timezone"
	}
	if err != nil {
		return Null(), "invalid"
	}
	return DateTime(parsed), ""
}
