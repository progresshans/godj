// Package templates implements a bounded, startup-compiled template language
// over a closed immutable value algebra. Template text cannot call arbitrary Go
// functions or methods and never receives raw application values.
package templates

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

// ValueKind identifies every value the template resolver can observe.
type ValueKind uint8

const (
	ValueNull ValueKind = iota
	ValueString
	ValueBoolean
	ValueInteger
	ValueList
	ValueObject
	ValueSafeHTML
)

// Value is a closed immutable template value. Composite constructors snapshot
// caller-owned containers and share already immutable child values.
type Value struct {
	kind        ValueKind
	missing     bool // An unresolved output or binding renders empty, distinct from explicit null.
	escapedText bool // The entire HTML value was built by escaping plain text in the renderer.
	loopFrame   bool // The per-render counter map is borrowed until the next loop iteration.
	text        string
	boolean     bool
	integer     int64
	list        []Value
	object      map[string]Value
}

func Null() Value               { return Value{kind: ValueNull} }
func String(value string) Value { return Value{kind: ValueString, text: value} }
func Bool(value bool) Value     { return Value{kind: ValueBoolean, boolean: value} }
func Integer(value int64) Value { return Value{kind: ValueInteger, integer: value} }

// TrustedHTML is the only opt-in escape bypass. Callers must pass a literal or
// HTML constructed by trusted framework code, never untrusted request data.
func TrustedHTML(value string) Value { return Value{kind: ValueSafeHTML, text: value} }

func List(values ...Value) Value {
	return Value{kind: ValueList, list: slices.Clone(values)}
}

// Object copies a closed string-to-Value object. Private/underscore names are
// rejected before template publication.
func Object(values map[string]Value) (Value, error) {
	clone := make(map[string]Value, len(values))
	for name, value := range values {
		if !validIdentifier(name) {
			return Value{}, &ValueError{Path: name, Code: "invalid_key"}
		}
		clone[name] = value
	}
	return Value{kind: ValueObject, object: clone}, nil
}

func (v Value) Kind() ValueKind { return v.kind }
func (v Value) IsNull() bool    { return v.kind == ValueNull }

func (v Value) AsString() (string, bool) {
	return v.text, v.kind == ValueString || v.kind == ValueSafeHTML
}

func (v Value) AsBool() (bool, bool) {
	return v.boolean, v.kind == ValueBoolean
}

func (v Value) AsInteger() (int64, bool) {
	return v.integer, v.kind == ValueInteger
}

func (v Value) Items() ([]Value, bool) {
	if v.kind != ValueList {
		return nil, false
	}
	return slices.Clone(v.list), true
}

// Member returns an immutable object member.
func (v Value) Member(name string) (Value, bool) {
	if v.kind != ValueObject || !validIdentifier(name) {
		return Value{}, false
	}
	value, ok := v.object[name]
	return value, ok
}

// Members returns object entries sorted by name so no map iteration order leaks
// into a public result.
func (v Value) Members() ([]Member, bool) {
	if v.kind != ValueObject {
		return nil, false
	}
	names := make([]string, 0, len(v.object))
	for name := range v.object {
		names = append(names, name)
	}
	sort.Strings(names)
	items := make([]Member, len(names))
	for index, name := range names {
		items[index] = Member{name: name, value: v.object[name]}
	}
	return items, true
}

type Member struct {
	name  string
	value Value
}

func (m Member) Name() string { return m.name }
func (m Member) Value() Value { return m.value }

func (v Value) truth() bool {
	switch v.kind {
	case ValueNull:
		return false
	case ValueString, ValueSafeHTML:
		return v.text != ""
	case ValueBoolean:
		return v.boolean
	case ValueInteger:
		return v.integer != 0
	case ValueList:
		return len(v.list) != 0
	case ValueObject:
		return len(v.object) != 0
	default:
		return false
	}
}

// ValueError reports an invalid closed-value construction.
type ValueError struct {
	Path string
	Code string
}

func (e *ValueError) Error() string {
	return fmt.Sprintf("templates: value %q: %s", e.Path, e.Code)
}

// Context is an immutable top-level name resolver.
type Context struct {
	values map[string]Value
	scope  *renderScope
}

// A loop or a single alias uses the direct slot. Larger binding groups share
// a separate name map. No render changes the caller's root values.
type renderScope struct {
	parent *renderScope
	name   string
	value  Value
	loop   Value
	names  map[string]Value
}

func (c Context) assignmentScope(needed bool) Context {
	if needed {
		c.scope = &renderScope{parent: c.scope}
	}
	return c
}

func (s *renderScope) assign(name string, value Value) {
	if s.name == "" || s.name == name {
		s.name, s.value = name, value
		return
	}
	if s.names == nil {
		s.names = make(map[string]Value)
	}
	s.names[name] = value
}

func NewContext(values map[string]Value) (Context, error) {
	clone := make(map[string]Value, len(values))
	for name, value := range values {
		if !validIdentifier(name) {
			return Context{}, &ValueError{Path: name, Code: "invalid_context_name"}
		}
		clone[name] = value
	}
	return Context{values: clone}, nil
}

func (c Context) Get(name string) (Value, bool) {
	if !validIdentifier(name) {
		return Value{}, false
	}
	return c.lookup(name)
}

func (c Context) lookup(name string) (Value, bool) {
	for scope := c.scope; scope != nil; scope = scope.parent {
		if name == scope.name {
			return scope.value, true
		}
		if scope.names != nil {
			if value, ok := scope.names[name]; ok {
				return value, true
			}
		}
		if name == "forloop" && scope.loop.kind == ValueObject {
			return scope.loop, true
		}
	}
	value, ok := c.values[name]
	return value, ok
}

func validIdentifier(name string) bool {
	if name == "" || strings.HasPrefix(name, "_") || !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
		return false
	}
	for index, r := range name {
		if r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || index > 0 && r >= '0' && r <= '9' {
			continue
		}
		return false
	}
	return true
}
