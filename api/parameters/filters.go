package parameters

import (
	"errors"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/progresshans/godj/validation"
)

// NewFilterQuery binds named filters using the same codecs, DTO setters and
// schema as New. It decodes UTF-8 names and values separated by '&', rejects
// NUL and invalid escapes, and treats an unescaped semicolon as data. Unknown
// names are reported once in sorted order before any field is validated.
// Known fields then report duplicates and scalar errors in declaration order.
func NewFilterQuery[T any](maximumBytes int, fields ...Parameter[T]) (Query[T], error) {
	query, err := New(maximumBytes, fields...)
	if err != nil {
		return Query[T]{}, err
	}
	query.namedFilters = true
	return query, nil
}

// WithInvalidCode assigns the public diagnostic for an invalid scalar. Missing
// required fields and structural errors retain their own codes.
func (field Parameter[T]) WithInvalidCode(code validation.Code, params ...validation.Param) Parameter[T] {
	if code == "" {
		field.err = configError("invalid scalar diagnostic must have a code", nil)
		return field
	}
	violation := validation.New(validation.Field(field.metadata.Name), code, params...)
	field.invalid = &violation
	return field
}

func decodeFilterValues(raw string) (url.Values, error) {
	if raw == "" {
		return nil, nil
	}
	values := make(url.Values)
	for part := range strings.SplitSeq(raw, "&") {
		key, text, _ := strings.Cut(part, "=")
		name, err := url.QueryUnescape(key)
		if err != nil || !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
			return nil, errors.New("invalid filter name")
		}
		value, err := url.QueryUnescape(text)
		if err != nil || !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
			return nil, errors.New("invalid filter value")
		}
		values.Add(name, value)
	}
	return values, nil
}

func (q Query[T]) checkNames(values url.Values) []validation.Violation {
	var unknown []string
	for name, entries := range values {
		if !q.namedFilters && (!q.names[name] || len(entries) != 1) {
			return []validation.Violation{validation.New(validation.NonField, "invalid")}
		}
		if !q.names[name] {
			unknown = append(unknown, name)
		}
	}
	slices.Sort(unknown)
	var diagnostics []validation.Violation
	for _, name := range unknown {
		diagnostics = append(diagnostics, validation.New(validation.Field(name), "unknown"))
	}
	return diagnostics
}
