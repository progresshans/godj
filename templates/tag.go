package templates

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// TagFunc receives a closed object containing the supplied parameters by name.
// Omitted optional parameters have no member. An application may retain the
// immutable arguments and must support concurrent calls with distinct contexts.
type TagFunc func(context.Context, Value) (Value, error)

// TagParameter declares a positional or keyword-only input. The application
// supplies any default when an optional parameter is absent.
type TagParameter struct {
	Name        string
	Optional    bool
	KeywordOnly bool
}

// SimpleTag declares one startup-registered tag. An invocation prints the
// escaped result or stores the Value in the current scope with "as name".
type SimpleTag struct {
	Name       string
	Parameters []TagParameter
	Apply      TagFunc
}

type registeredTag struct {
	declaration SimpleTag
	parameters  map[string]struct{}
}

func prepareTag(tag SimpleTag) (*registeredTag, error) {
	if !validIdentifier(tag.Name) || tag.Apply == nil {
		return nil, fmt.Errorf("expected a named tag and callback")
	}
	if tag.Name == "url" || tag.Name == "csrf_token" {
		return nil, fmt.Errorf("tag %q requires a request capability", tag.Name)
	}
	names := make(map[string]struct{}, len(tag.Parameters))
	optional, keywords := false, false
	for _, param := range tag.Parameters {
		if !validIdentifier(param.Name) {
			return nil, fmt.Errorf("invalid parameter name")
		}
		if _, duplicate := names[param.Name]; duplicate {
			return nil, fmt.Errorf("duplicate parameter %q", param.Name)
		}
		if !param.KeywordOnly && (keywords || optional && !param.Optional) {
			return nil, fmt.Errorf("misordered positional parameter %q", param.Name)
		}
		names[param.Name] = struct{}{}
		optional = optional || param.Optional
		keywords = keywords || param.KeywordOnly
	}
	tag.Parameters = slices.Clone(tag.Parameters)
	return &registeredTag{declaration: tag, parameters: names}, nil
}

func (item *node) splitTagArguments(source string) ([]string, error) {
	parts, err := splitUnquoted(source, 0)
	if err != nil {
		return nil, err
	}
	if n := len(parts); n >= 2 && parts[n-2] == "as" {
		if !validIdentifier(parts[n-1]) {
			return nil, fmt.Errorf("invalid assignment name")
		}
		item.name = parts[n-1]
		parts = parts[:n-2]
	}
	return parts, nil
}

func (p *parser) bindTag(item *node, source string) error {
	parts, err := item.splitTagArguments(source)
	if err != nil {
		return err
	}
	params := item.tag.declaration.Parameters
	if len(parts) > len(params) {
		return fmt.Errorf("too many arguments")
	}
	supplied := make(map[string]struct{}, len(parts))
	keyword := false
	for position, part := range parts {
		name, expr, hasEquals := strings.Cut(part, "=")
		if hasEquals && validIdentifier(name) {
			keyword = true
			if _, ok := item.tag.parameters[name]; !ok {
				return fmt.Errorf("unknown tag parameter %q", name)
			}
		} else {
			if keyword || params[position].KeywordOnly {
				return fmt.Errorf("unexpected positional argument")
			}
			name, expr = params[position].Name, part
		}
		if _, duplicate := supplied[name]; duplicate {
			return fmt.Errorf("duplicate argument %q", name)
		}
		value, err := p.parseExpression(expr, false)
		if err != nil {
			return err
		}
		supplied[name] = struct{}{}
		item.bindings = append(item.bindings, binding{name: name, value: value})
	}
	for _, param := range params {
		if _, ok := supplied[param.Name]; !ok && !param.Optional {
			return fmt.Errorf("missing argument %q", param.Name)
		}
	}
	return nil
}

func (state *renderState) evalTag(ctx context.Context, item *node, values Context) (Value, error) {
	args := Value{kind: ValueObject}
	if len(item.bindings) > 0 {
		args.object = make(map[string]Value, len(item.bindings))
	}
	for i := range item.bindings {
		if err := ctx.Err(); err != nil {
			return Value{}, err
		}
		arg := &item.bindings[i]
		value, err := arg.value.evaluate(ctx, state, values, outputExpression)
		if err != nil {
			return Value{}, err
		}
		args.object[arg.name] = value.extensionInput()
	}
	return invokeExtension(ctx, state, "tag", func() (Value, error) { return item.tag.declaration.Apply(ctx, args) })
}
