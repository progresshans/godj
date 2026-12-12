// Package httplanguage tracks language defaults supplied by HTTP middleware.
package httplanguage

import (
	"context"
	"net/http"
	"slices"
	"strings"
)

type defaultKey struct{}

// Default reports whether this request entered a language-negotiated route.
// An empty tag means the writer already had an independently authored audience.
func Default(ctx context.Context) (string, bool) {
	tag, ok := ctx.Value(defaultKey{}).(string)
	return tag, ok
}

// Begin installs a default only while the writer still has no explicit
// audience. The context records the value, never the writer or its cookies.
func Begin(ctx context.Context, h http.Header, tag string) context.Context {
	for name, values := range h {
		key := http.CanonicalHeaderKey(name)
		if name != key && (key == "Content-Language" || key == "Vary" || key == "Cache-Control") {
			h[key] = append(h[key], values...)
			delete(h, name)
		}
	}
	previous, active := Default(ctx)
	owned := ""
	if tag != "" && (len(h.Values("Content-Language")) == 0 || Owns(previous, h)) {
		h.Set("Content-Language", tag)
		owned = tag
	}
	if active && owned == previous {
		return ctx
	}
	return context.WithValue(ctx, defaultKey{}, owned)
}

func Owns(tag string, h http.Header) bool {
	values := h.Values("Content-Language")
	return tag != "" && len(values) == 1 && strings.EqualFold(values[0], tag)
}

// AddNoStore appends a complete directive. Do not interpret a token inside
// an extension's quoted value as the cache policy.
func AddNoStore(h http.Header) {
	if !slices.ContainsFunc(h.Values("Cache-Control"), func(v string) bool { return strings.EqualFold(strings.TrimSpace(v), "no-store") }) {
		h.Add("Cache-Control", "no-store")
	}
}

// AddVary merges field names without changing other dimensions of the cache
// key. A wildcard describes the whole key and stands alone.
func AddVary(h http.Header, lines ...string) {
	contains := func(want string) bool {
		for _, line := range h.Values("Vary") {
			for field := range strings.SplitSeq(line, ",") {
				if strings.EqualFold(strings.TrimSpace(field), want) {
					return true
				}
			}
		}
		return false
	}
	if contains("*") {
		h.Set("Vary", "*")
		return
	}
	for _, line := range lines {
		for field := range strings.SplitSeq(line, ",") {
			field = strings.TrimSpace(field)
			if field == "*" {
				h.Set("Vary", "*")
				return
			}
			if field != "" && !contains(field) {
				h.Add("Vary", field)
			}
		}
	}
}
