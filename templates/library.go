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

// Library makes application filters available to templates that explicitly
// load it. New snapshots the declarations. Filter closures belong to the app.
type Library struct {
	Name    string
	Filters []Filter
}

type libraries map[string]map[string]Filter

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
		members := make(map[string]Filter, len(lib.Filters))
		for index, f := range lib.Filters {
			if !validIdentifier(f.Name) || f.Arity > FilterRequiredArgument || f.Apply == nil {
				return nil, fmt.Errorf("invalid filter at %s[%d]", lib.Name, index)
			}
			if _, found := members[f.Name]; found {
				return nil, fmt.Errorf("duplicate filter %q in %q", f.Name, lib.Name)
			}
			members[f.Name] = f
		}
		result[lib.Name] = members
	}
	return result, nil
}

func (p *parser) load(item *node, source string) error {
	words := strings.Fields(source)
	if p.filters == nil {
		p.filters = make(map[string]Filter)
	}
	if len(words) >= 3 && words[len(words)-2] == "from" {
		library := words[len(words)-1]
		filters, ok := p.libraries[library]
		if !ok {
			return parseError(p.name, item.line, item.column, "unknown_library", fmt.Errorf("library %q is not registered", library))
		}
		names := words[:len(words)-2]
		if err := p.chargeNodes(item, len(names)); err != nil {
			return err
		}
		for _, name := range names {
			f, ok := filters[name]
			if !ok {
				return parseError(p.name, item.line, item.column, "unknown_library_filter", fmt.Errorf("library %q has no filter %q", library, name))
			}
			p.filters[name] = f
		}
		return nil
	}
	for _, name := range words {
		filters, ok := p.libraries[name]
		if !ok {
			return parseError(p.name, item.line, item.column, "unknown_library", fmt.Errorf("library %q is not registered", name))
		}
		if err := p.chargeNodes(item, len(filters)); err != nil {
			return err
		}
		maps.Copy(p.filters, filters)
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
func (v Value) filterInput() Value {
	if v.missing {
		return String("")
	}
	if v.loopFrame {
		v.object = maps.Clone(v.object)
		v.object["parentloop"] = v.object["parentloop"].filterInput()
		v.loopFrame = false
	}
	return v
}

type filterError struct {
	code  string
	cause error
}

func (e *filterError) Error() string { return "application template filter" }
func (e *filterError) Unwrap() error { return e.cause }

// User data in an application error or panic must not become public diagnostics.
func invokeFilter(ctx context.Context, fn FilterFunc, input Value, args ...Value) (result Value, err error) {
	defer func() {
		if recover() != nil {
			result, err = Value{}, &filterError{code: "filter_panicked"}
		}
	}()
	result, err = fn(ctx, input, args...)
	if err != nil {
		code := "filter_failed"
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			code = "context_canceled"
		}
		return Value{}, &filterError{code: code, cause: err}
	}
	return result, nil
}

func (state *renderState) applyFilter(ctx context.Context, step *filter, values Context, input Value) (Value, error) {
	if err := ctx.Err(); err != nil {
		return Value{}, err
	}
	var result Value
	var err error
	if step.arg.literal != nil || len(step.arg.path) > 0 {
		var arg Value
		if !step.arg.resolve(values, &arg) {
			return Value{}, errFilterArgument
		}
		result, err = invokeFilter(ctx, step.apply, input.filterInput(), arg.filterInput())
	} else {
		result, err = invokeFilter(ctx, step.apply, input.filterInput())
	}
	if canceled := ctx.Err(); canceled != nil {
		if err != nil {
			return Value{}, &filterError{code: "context_canceled", cause: errors.Join(canceled, err)}
		}
		return Value{}, canceled
	}
	if err != nil {
		return Value{}, err
	}
	if err := validateValue(ctx, result, 1, state.engine.limits.MaxContextDepth, &state.intermediate); err != nil {
		if invalid, ok := err.(*ValueError); ok {
			return Value{}, &filterError{code: "invalid_filter_result", cause: invalid}
		}
		return Value{}, err
	}
	return result, nil
}
