package forms

import (
	"strconv"
	"strings"

	"github.com/progresshans/godj/duration"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/validation"
	"golang.org/x/text/language"
)

// WithErrorMessage gives a field its own wording for a validation code.
// The callback receives the request's messages and no submitted value. Like
// validators on a shared Spec, callbacks must be safe for concurrent calls.
func WithErrorMessage(code validation.Code, message func(i18n.Messages) i18n.Translation) FieldOption {
	return fieldOption(func(config *fieldConfig) {
		if config.errorMessages == nil {
			config.errorMessages = make(map[validation.Code]func(i18n.Messages) i18n.Translation)
		}
		config.errorMessages[code] = message
	})
}

// ErrorMessage presents a field, form or model diagnostic without changing
// its field, code, ordered parameters, submitted input or cleaned values.
func (s Spec) ErrorMessage(messages i18n.Messages, violation validation.Violation) i18n.Translation {
	var field Field
	if index, ok := s.index[string(violation.Field())]; ok {
		field = s.fields[index]
	}
	return field.ErrorMessage(messages, violation)
}

// ErrorMessage describes one violation. A zero Field handles non-field and
// management errors. Unrecognized codes have a translated, value-free fallback.
func (f Field) ErrorMessage(messages i18n.Messages, violation validation.Violation) i18n.Translation {
	if string(violation.Field()) != f.name {
		f = Field{}
	}
	if message := f.errorMessages[violation.Code()]; message != nil {
		return message(messages)
	}
	shown := f.builtinError(messages, violation)
	if shown.Language == language.Und {
		shown.Language = language.English
	}
	return shown
}

func (f Field) builtinError(m i18n.Messages, v validation.Violation) i18n.Translation {
	switch v.Code() {
	case "required":
		return i18n.Translate(m, "This field is required.")
	case "blank":
		return i18n.Translate(m, "This field cannot be blank.")
	case "null":
		return i18n.Translate(m, "This field cannot be null.")
	case "invalid":
		return f.invalidMessage(m)
	case "invalid_choice", "invalid_pk_value":
		return i18n.Translate(m, "Select a valid choice. That choice is not one of the available choices.")
	case "invalid_list":
		return i18n.Translate(m, "Enter a list of values.")
	case "multiple":
		return i18n.Translate(m, "Submit this field once.")
	case "null_characters_not_allowed":
		return i18n.Translate(m, "Null characters are not allowed.")
	case "invalid_utf8":
		return i18n.Translate(m, "Enter valid UTF-8 text.")
	case "max_length", "min_length":
		limit, hasLimit := diagnosticNumber(v, "limit_value", "limit")
		length, hasLength := diagnosticNumber(v, "show_value", "actual")
		if f.widget != PasswordInput && hasLimit && hasLength && limit >= 0 && length >= 0 {
			var label i18n.Translation
			if v.Code() == "max_length" {
				label = i18n.TranslatePlural(m, "Ensure this value has at most %(limit_value)d character (it has %(show_value)d).", "Ensure this value has at most %(limit_value)d characters (it has %(show_value)d).", limit)
			} else {
				label = i18n.TranslatePlural(m, "Ensure this value has at least %(limit_value)d character (it has %(show_value)d).", "Ensure this value has at least %(limit_value)d characters (it has %(show_value)d).", limit)
			}
			return withNumbers(m, label, map[string]int64{"limit_value": limit, "show_value": length})
		}
		if v.Code() == "min_length" {
			return i18n.Translate(m, "This value is too short.")
		}
		if f.kind == FieldFile || f.kind == FieldImage {
			return i18n.Translate(m, "Use a shorter filename.")
		}
		return i18n.Translate(m, "This value is too long.")
	case "min_value", "max_value":
		if n, ok := diagnosticNumber(v, "limit_value", "limit"); ok {
			if v.Code() == "min_value" {
				return withNumbers(m, i18n.Translate(m, "Ensure this value is greater than or equal to %(limit_value)s."), map[string]int64{"limit_value": n})
			}
			return withNumbers(m, i18n.Translate(m, "Ensure this value is less than or equal to %(limit_value)s."), map[string]int64{"limit_value": n})
		}
		if v.Code() == "min_value" {
			return i18n.Translate(m, "Enter a larger number.")
		}
		return i18n.Translate(m, "Enter a smaller number.")
	case "max_digits", "max_decimal_places", "max_whole_digits":
		digits, places, ok := f.DecimalPrecision()
		if ok {
			var label i18n.Translation
			maximum := int64(digits)
			switch v.Code() {
			case "max_digits":
				label = i18n.TranslatePlural(m, "Ensure that there are no more than %(max)s digit in total.", "Ensure that there are no more than %(max)s digits in total.", maximum)
			case "max_decimal_places":
				maximum = int64(places)
				label = i18n.TranslatePlural(m, "Ensure that there are no more than %(max)s decimal place.", "Ensure that there are no more than %(max)s decimal places.", maximum)
			case "max_whole_digits":
				maximum = int64(digits - places)
				label = i18n.TranslatePlural(m, "Ensure that there are no more than %(max)s digit before the decimal point.", "Ensure that there are no more than %(max)s digits before the decimal point.", maximum)
			}
			return withNumbers(m, label, map[string]int64{"max": maximum})
		}
	case "overflow":
		if f.kind == FieldDuration {
			return withNumbers(m, i18n.Translate(m, "The number of days must be between {min_days} and {max_days}."), map[string]int64{"min_days": int64(duration.MinDays), "max_days": int64(duration.MaxDays)})
		}
	case "ambiguous_timezone":
		return i18n.Translate(m, "This local time is skipped or repeated. Enter the time with an explicit UTC offset.")
	case "max_bytes":
		if n, ok := diagnosticNumber(v, "max_bytes"); ok && n >= 0 {
			return withNumbers(m, i18n.TranslatePlural(m, "Use at most %(max)d byte.", "Use at most %(max)d bytes.", n), map[string]int64{"max": n})
		}
		return i18n.Translate(m, "This value is too large.")
	case "empty":
		return i18n.Translate(m, "The submitted file is empty.")
	case "contradiction":
		return i18n.Translate(m, "Please either submit a file or check the clear checkbox, not both.")
	case "unsupported_image":
		return i18n.Translate(m, "Choose a JPEG or a static PNG image.")
	case "invalid_image":
		return i18n.Translate(m, "Select an undamaged JPEG or static PNG image.")
	case "invalid_extension":
		return i18n.Translate(m, "Use a .jpg, .jpeg, .jpe or .png filename.")
	case "image_bytes":
		return i18n.Translate(m, "The image file is too large.")
	case "image_pixels":
		return i18n.Translate(m, "The image dimensions or total pixels exceed the allowed limit.")
	case "image_frames":
		return i18n.Translate(m, "The image has too many frames.")
	case "password_mismatch":
		return i18n.Translate(m, "The two passwords do not match.")
	case "password_too_short":
		return i18n.Translate(m, "This password is too short.")
	case "password_too_common":
		return i18n.Translate(m, "This password is too common.")
	case "password_entirely_numeric":
		return i18n.Translate(m, "This password is entirely numeric.")
	case "password_too_similar":
		return i18n.Translate(m, "This password is too similar to your account information.")
	case validation.CodeUnique, validation.CodeUniqueTogether:
		if v.Field() == validation.NonField {
			return i18n.Translate(m, "A record with these values already exists. Review the unique fields and try again.")
		}
		return i18n.Translate(m, "A record with this value already exists.")
	case "invalid_parent", "invalid_identity", "missing_management_form", "invalid_count":
		return i18n.Translate(m, "Reload the form and review the selected rows.")
	case "too_many_forms", "too_few_forms":
		if n, ok := diagnosticNumber(v, "num"); ok && n >= 0 {
			if v.Code() == "too_many_forms" {
				return withNumbers(m, i18n.TranslatePlural(m, "Please submit at most %(num)d form.", "Please submit at most %(num)d forms.", n), map[string]int64{"num": n})
			}
			return withNumbers(m, i18n.TranslatePlural(m, "Please submit at least %(num)d form.", "Please submit at least %(num)d forms.", n), map[string]int64{"num": n})
		}
	}
	if v.Field() == validation.NonField {
		return i18n.Translate(m, "Review the form and try again.")
	}
	return i18n.Translate(m, "Enter a valid value.")
}

func (f Field) invalidMessage(m i18n.Messages) i18n.Translation {
	switch f.kind {
	case FieldInteger:
		return i18n.Translate(m, "Enter a whole number.")
	case FieldFloat, FieldDecimal:
		return i18n.Translate(m, "Enter a number.")
	case FieldDate:
		return i18n.Translate(m, "Enter a valid date.")
	case FieldDateTime:
		return i18n.Translate(m, "Enter a valid date/time.")
	case FieldTime:
		return i18n.Translate(m, "Enter a valid time.")
	case FieldDuration:
		return i18n.Translate(m, "Enter a valid duration.")
	case FieldUUID:
		return i18n.Translate(m, "Enter a valid UUID.")
	case FieldJSON:
		return i18n.Translate(m, "Enter a valid JSON.")
	case FieldEmail:
		return i18n.Translate(m, "Enter a valid email address.")
	case FieldURL:
		return i18n.Translate(m, "Enter a valid URL.")
	case FieldSlug:
		if f.allowUnicode {
			return i18n.Translate(m, "Enter a valid “slug” consisting of Unicode letters, numbers, underscores, or hyphens.")
		}
		return i18n.Translate(m, "Enter a valid “slug” consisting of letters, numbers, underscores or hyphens.")
	case FieldBinary:
		return i18n.Translate(m, "Enter valid Base64 data.")
	case FieldFile, FieldImage:
		return i18n.Translate(m, "No file was submitted. Check the encoding type on the form.")
	}
	return i18n.Translate(m, "Enter a valid value.")
}

// Only canonical integer metadata belongs in built-in messages. No submitted
// value, arbitrary parameter or diagnostic name is interpolated into text.
func diagnosticNumber(v validation.Violation, keys ...string) (int64, bool) {
	var value int64
	found := false
	for _, p := range v.Params() {
		for _, key := range keys {
			if p.Key() != key {
				continue
			}
			n, err := strconv.ParseInt(p.Value(), 10, 64)
			if found || err != nil || strconv.FormatInt(n, 10) != p.Value() {
				return 0, false
			}
			value, found = n, true
		}
	}
	return value, found
}

// Django's built-ins use named percent substitutions and the duration bounds
// use braces. Treat the catalog as text, with only the supplied numeric names.
func withNumbers(m i18n.Messages, label i18n.Translation, values map[string]int64) i18n.Translation {
	var b strings.Builder
	text := label.Text
	for len(text) > 0 {
		i := strings.IndexAny(text, "%{")
		if i < 0 {
			b.WriteString(text)
			break
		}
		b.WriteString(text[:i])
		text = text[i:]
		if strings.HasPrefix(text, "%%") {
			b.WriteByte('%')
			text = text[2:]
			continue
		}
		var name string
		var ok bool
		if strings.HasPrefix(text, "%(") {
			name, text, ok = strings.Cut(text[2:], ")")
			if !ok || len(text) == 0 || (text[0] != 's' && text[0] != 'd') {
				return i18n.Translate(m, "Enter a valid value.")
			}
			text = text[1:]
		} else if text[0] == '{' {
			name, text, ok = strings.Cut(text[1:], "}")
		}
		n, known := values[name]
		if !ok || !known {
			return i18n.Translate(m, "Enter a valid value.")
		}
		b.WriteString(strconv.FormatInt(n, 10))
	}
	label.Text = b.String()
	return label
}
