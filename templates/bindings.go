package templates

import (
	"context"
	"fmt"
	"strings"
)

type binding struct {
	name  string
	value expression
}

// Keyword and legacy forms both resolve their right-hand sides in the caller.
// Repeated names retain their first position and their final expression.
func (p *parser) parseBindings(words []string, allowLegacy bool) ([]binding, error) {
	if len(words) == 0 {
		return nil, fmt.Errorf("expected a variable assignment")
	}
	legacy := allowLegacy && len(words) >= 3 && words[1] == "as"
	result := make([]binding, 0, 1)
	positions := make(map[string]int)
	for len(words) != 0 {
		var name, source string
		if legacy {
			if len(words) < 3 || words[1] != "as" {
				return nil, fmt.Errorf("expected expression as name")
			}
			source, name = words[0], words[2]
			words = words[3:]
			if len(words) != 0 {
				if words[0] != "and" {
					return nil, fmt.Errorf("expected and between assignments")
				}
				words = words[1:]
			}
		} else {
			var ok bool
			name, source, ok = strings.Cut(words[0], "=")
			if !ok {
				return nil, fmt.Errorf("expected name=expression")
			}
			words = words[1:]
		}
		if !validIdentifier(name) {
			return nil, fmt.Errorf("invalid binding name")
		}
		value, err := p.parseExpression(source, false)
		if err != nil {
			return nil, err
		}
		if index, exists := positions[name]; exists {
			result[index].value = value
		} else {
			positions[name] = len(result)
			result = append(result, binding{name: name, value: value})
		}
	}
	return result, nil
}

func (p *parser) parseInclude(item *node, source string) error {
	words, err := splitUnquoted(source, 0)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return fmt.Errorf("expected a quoted template name")
	}
	name, err := parseStringLiteral(words[0])
	if err != nil {
		return err
	}
	if !validTemplateOrRouteName(name, true) {
		return fmt.Errorf("invalid included template name")
	}
	item.name = name
	for words = words[1:]; len(words) != 0; {
		switch words[0] {
		case "with":
			if len(item.bindings) != 0 {
				return fmt.Errorf("repeated include with")
			}
			end := 1
			for end < len(words) && words[end] != "only" && words[end] != "with" {
				end++
			}
			item.bindings, err = p.parseBindings(words[1:end], false)
			if err != nil {
				return err
			}
			words = words[end:]
		case "only":
			if item.isolated {
				return fmt.Errorf("repeated include only")
			}
			item.isolated = true
			words = words[1:]
		default:
			return fmt.Errorf("unknown include option")
		}
	}
	return nil
}

func (item *node) boundContext(ctx context.Context, state *renderState, owner string, caller Context) (Context, error) {
	child := caller
	if item.isolated {
		child = Context{}
	}
	if len(item.bindings) == 0 {
		return child, nil
	}
	scope := &renderScope{parent: child.scope}
	if len(item.bindings) > 1 {
		scope.names = make(map[string]Value, len(item.bindings)-1)
	}
	for index := range item.bindings {
		binding := &item.bindings[index]
		if err := ctx.Err(); err != nil {
			return Context{}, renderError(owner, item.line, item.column, "context_canceled", err)
		}
		value, err := binding.value.evaluate(ctx, state, caller, outputExpression)
		if err != nil {
			return Context{}, expressionError(owner, item, err)
		}
		if index == 0 {
			scope.name, scope.value = binding.name, value
		} else {
			scope.names[binding.name] = value
		}
	}
	child.scope = scope
	return child, nil
}
