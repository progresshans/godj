package templates

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
)

// FilterArity counts explicit arguments after the input value.
type FilterArity uint8

const (
	FilterNoArgument FilterArity = iota
	FilterOptionalArgument
	FilterRequiredArgument
)

// FilterFunc receives immutable values. A registered function may be called
// concurrently and must respect context cancellation during its own work.
type FilterFunc func(context.Context, Value, ...Value) (Value, error)

// Filter declares one template name, its accepted argument count, and the Go
// operation bound to an expression when its library is loaded.
type Filter struct {
	Name  string
	Arity FilterArity
	Apply FilterFunc
}

// Library registers application filters and simple tags for explicit template loads.
// New snapshots the declarations. The application owns its callback closures.
type Library struct {
	Name    string
	Filters []Filter
	Tags    []SimpleTag
}

type libraryMembers struct {
	filters map[string]Filter
	tags    map[string]*registeredTag
}

type libraries map[string]libraryMembers

func prepareLibraries(input []Library, maxEntries int) (libraries, error) {
	if len(input) == 0 {
		return nil, nil
	}
	remaining := maxEntries - len(input)
	if remaining < 0 {
		return nil, errors.New("library entry limit exceeded")
	}
	result := make(libraries, len(input))
	for i, lib := range input {
		for segment := range strings.SplitSeq(lib.Name, ".") {
			if !validIdentifier(segment) {
				return nil, fmt.Errorf("invalid library name at index %d", i)
			}
		}
		if _, found := result[lib.Name]; found {
			return nil, fmt.Errorf("duplicate library %q", lib.Name)
		}
		if len(lib.Filters) > remaining {
			return nil, errors.New("library entry limit exceeded")
		}
		remaining -= len(lib.Filters)
		if len(lib.Tags) > remaining {
			return nil, errors.New("library entry limit exceeded")
		}
		remaining -= len(lib.Tags)
		members := libraryMembers{filters: make(map[string]Filter, len(lib.Filters)), tags: make(map[string]*registeredTag, len(lib.Tags))}
		for index, f := range lib.Filters {
			if !validIdentifier(f.Name) || f.Arity > FilterRequiredArgument || f.Apply == nil {
				return nil, fmt.Errorf("invalid filter at %s[%d]", lib.Name, index)
			}
			if _, found := members.filters[f.Name]; found {
				return nil, fmt.Errorf("duplicate filter %q in %q", f.Name, lib.Name)
			}
			members.filters[f.Name] = f
		}
		for index, tag := range lib.Tags {
			if len(tag.Parameters) > remaining {
				return nil, errors.New("library entry limit exceeded")
			}
			remaining -= len(tag.Parameters)
			if _, duplicate := members.tags[tag.Name]; duplicate {
				return nil, fmt.Errorf("duplicate tag %q in %q", tag.Name, lib.Name)
			}
			registered, err := prepareTag(tag)
			if err != nil {
				return nil, fmt.Errorf("invalid tag at %s[%d]: %w", lib.Name, index, err)
			}
			members.tags[tag.Name] = registered
		}
		result[lib.Name] = members
	}
	return result, nil
}

func (p *parser) load(item *node, source string) error {
	words := strings.Fields(source)
	if p.filters == nil {
		p.filters = make(map[string]Filter)
		p.tags = make(map[string]*registeredTag)
	}
	if len(words) >= 3 && words[len(words)-2] == "from" {
		library := words[len(words)-1]
		members, ok := p.libraries[library]
		if !ok {
			return parseError(p.name, item.line, item.column, "unknown_library", fmt.Errorf("library %q is not registered", library))
		}
		names := words[:len(words)-2]
		if err := p.chargeNodes(item, len(names)); err != nil {
			return err
		}
		for _, name := range names {
			filter, hasFilter := members.filters[name]
			tag, hasTag := members.tags[name]
			if !hasFilter && !hasTag {
				return parseError(p.name, item.line, item.column, "unknown_library_filter", fmt.Errorf("library %q has no filter or tag %q", library, name))
			}
			if hasFilter && hasTag {
				if err := p.chargeNodes(item, 1); err != nil {
					return err
				}
			}
			if hasFilter {
				p.filters[name] = filter
			}
			if hasTag {
				p.tags[name] = tag
			}
		}
		return nil
	}
	for _, name := range words {
		members, ok := p.libraries[name]
		if !ok {
			return parseError(p.name, item.line, item.column, "unknown_library", fmt.Errorf("library %q is not registered", name))
		}
		if err := p.chargeNodes(item, len(members.filters)+len(members.tags)); err != nil {
			return err
		}
		maps.Copy(p.filters, members.filters)
		maps.Copy(p.tags, members.tags)
	}
	return nil
}

func (f Filter) compile(argument string, present bool) (filter, error) {
	if f.Arity == FilterRequiredArgument && !present || f.Arity == FilterNoArgument && present {
		return filter{}, fmt.Errorf("incorrect argument count for %q", f.Name)
	}
	step := filter{kind: filterApplication, apply: f.Apply}
	if present {
		arg, err := parseOperand(argument)
		if err != nil {
			return filter{}, err
		}
		step.arg = arg
	}
	return step, nil
}

// The runtime reuses an internal forloop map between iterations. Only these
// borrowed frames need copying when an application can retain a Value.
func (v Value) extensionInput() Value {
	if v.missing {
		return String("")
	}
	if v.loopFrame {
		v.object = maps.Clone(v.object)
		v.object["parentloop"] = v.object["parentloop"].extensionInput()
		v.loopFrame = false
	}
	return v
}

type extensionError struct {
	kind  string
	code  string
	cause error
}

func (e *extensionError) Error() string { return "application template " + e.kind }
func (e *extensionError) Unwrap() error { return e.cause }

// A callback's private message or panic can never enter a public diagnostic.
func invokeExtension(ctx context.Context, state *renderState, kind string, invoke func() (Value, error)) (value Value, err error) {
	if err := ctx.Err(); err != nil {
		return Value{}, err
	}
	defer func() {
		if recover() != nil {
			value, err = Value{}, &extensionError{kind: kind, code: kind + "_panicked"}
		}
		if canceled := ctx.Err(); canceled != nil {
			value, err = Value{}, &extensionError{kind: kind, code: "context_canceled", cause: errors.Join(canceled, err)}
		}
	}()
	value, err = invoke()
	if err != nil {
		code := kind + "_failed"
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			code = "context_canceled"
		}
		return Value{}, &extensionError{kind: kind, code: code, cause: err}
	}
	if err := validateValue(ctx, value, 1, state.engine.limits.MaxContextDepth, &state.intermediate); err != nil {
		if invalid, ok := err.(*ValueError); ok {
			return Value{}, &extensionError{kind: kind, code: "invalid_" + kind + "_result", cause: invalid}
		}
		return Value{}, err
	}
	return value, nil
}

func (state *renderState) applyFilter(ctx context.Context, step *filter, values Context, input Value) (Value, error) {
	if err := ctx.Err(); err != nil {
		return Value{}, err
	}
	if step.arg.literal != nil || len(step.arg.path) > 0 {
		var arg Value
		if !step.arg.resolve(values, &arg) {
			return Value{}, errFilterArgument
		}
		return invokeExtension(ctx, state, "filter", func() (Value, error) {
			return step.apply(ctx, input.extensionInput(), arg.extensionInput())
		})
	}
	return invokeExtension(ctx, state, "filter", func() (Value, error) {
		return step.apply(ctx, input.extensionInput())
	})
}
