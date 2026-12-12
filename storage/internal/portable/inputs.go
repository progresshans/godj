package portable

import (
	"context"
	"net/url"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"
)

func IsNil(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	}
	return false
}

// ParseURL returns nil for an invalid storage URL or endpoint.
func ParseURL(value string) *url.URL {
	if value == "" || !utf8.ValidString(value) || strings.ContainsFunc(value, unicode.IsControl) || strings.Contains(value, `\`) {
		return nil
	}
	u, err := url.Parse(value)
	if err != nil || u.Opaque != "" || u.User != nil || u.Fragment != "" || u.RawFragment != "" || strings.Contains(value, "#") {
		return nil
	}
	if u.Scheme == "" {
		if u.Host != "" || !strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") {
			return nil
		}
	} else if u.Scheme != "http" && u.Scheme != "https" || u.Host == "" || u.Hostname() == "" {
		return nil
	}
	if _, err := url.QueryUnescape(u.RawQuery); err != nil {
		return nil
	}
	return u
}

// ContextFailure reports a rejected operation before it touches the backend.
func ContextFailure(ctx context.Context) (code string, cause error) {
	if IsNil(ctx) {
		return "invalid_context", nil
	}
	if err := ctx.Err(); err != nil {
		return "canceled", err
	}
	return "", nil
}
