package godj

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"testing"

	"github.com/progresshans/godj/templates"
)

// Startup callbacks operate only on closed values. Their signatures are part of
// the construction boundary.
var _ func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) = templates.FilterFunc(nil)
var _ func(context.Context, templates.Value) (templates.Value, error) = templates.TagFunc(nil)

type templateCallableViews struct {
	closed   map[string]templateFormASTTypeDefinition
	startup  map[string]templateFormASTTypeDefinition
	compiled map[string]templateFormASTTypeDefinition
}

// Verify the exact declaration at each approved edge. The generic detector
// checks every sibling against the complete, unmodified type definitions.
func templateRegistryStruct(defs map[string]templateFormASTTypeDefinition, name string, approved map[string]string) (templateFormASTTypeDefinition, error) {
	def := defs[name]
	s, ok := def.expression.(*ast.StructType)
	if !ok {
		return def, fmt.Errorf("missing registry struct %s", name)
	}
	untouched := make([]*ast.Field, 0, len(s.Fields.List))
	seen := 0
	for _, field := range s.Fields.List {
		if len(field.Names) == 1 {
			key := field.Names[0].Name
			if want, allowed := approved[key]; allowed {
				if types.ExprString(field.Type) != want {
					return def, fmt.Errorf("unexpected callable declaration in %s.%s", name, key)
				}
				seen++
				continue
			}
		}
		untouched = append(untouched, field)
	}
	if seen != len(approved) {
		return def, fmt.Errorf("incomplete registry path in %s", name)
	}
	def.expression = &ast.StructType{Fields: &ast.FieldList{List: untouched}}
	if cause := templateFormCallableBoundary(def.expression, defs, def.imports, make(map[string]bool)); cause != "" {
		return def, fmt.Errorf("%s contains another callable path: %s", name, cause)
	}
	return def, nil
}

func templateRegisteredCallbackViews(defs map[string]templateFormASTTypeDefinition) (templateCallableViews, error) {
	views := templateCallableViews{closed: defs, startup: maps.Clone(defs), compiled: maps.Clone(defs)}
	for _, path := range []struct {
		name   string
		fields map[string]string
	}{
		{"Config", map[string]string{"Libraries": "[]Library"}},
		{"Library", map[string]string{"Filters": "[]Filter", "Tags": "[]SimpleTag"}},
		{"Filter", map[string]string{"Apply": "FilterFunc"}},
		{"SimpleTag", map[string]string{"Apply": "TagFunc"}},
		{"filter", map[string]string{"apply": "FilterFunc"}},
	} {
		checked, err := templateRegistryStruct(defs, path.name, path.fields)
		if err != nil {
			return views, err
		}
		switch path.name {
		case "Config":
			views.startup["Config"] = checked
		case "Filter", "filter", "SimpleTag":
			views.compiled[path.name] = checked
		}
	}
	return views, nil
}

// Public data inputs and results are always checked in full. Only New accepts
// the audited registry, and only the opaque engine and internal compiler can
// retain the approved callbacks.
func (v templateCallableViews) boundary(fn *ast.FuncDecl, imports map[string]string) string {
	internal := fn.Recv != nil && !ast.IsExported(fn.Name.Name)
	constructing := fn.Recv == nil && fn.Name.Name == "New"
	for _, group := range []struct {
		name   string
		fields *ast.FieldList
	}{
		{"receiver", fn.Recv}, {"type parameters", fn.Type.TypeParams},
		{"parameters", fn.Type.Params}, {"results", fn.Type.Results},
	} {
		if group.fields == nil {
			continue
		}
		for _, field := range group.fields.List {
			defs := v.closed
			switch {
			case internal:
				defs = v.compiled
			case constructing && group.name == "parameters" && types.ExprString(field.Type) == "Config":
				defs = v.startup
			case group.name == "receiver" && (types.ExprString(field.Type) == "*Engine" || types.ExprString(field.Type) == "Engine"),
				constructing && group.name == "results" && types.ExprString(field.Type) == "*Engine":
				defs = v.compiled
			}
			if cause := templateFormCallableBoundary(field.Type, defs, imports, make(map[string]bool)); cause != "" {
				return group.name + ": " + cause
			}
		}
	}
	return ""
}

func TestTemplateRegistryCannotOpenValueOrRequestData(t *testing.T) {
	defs := make(map[string]templateFormASTTypeDefinition)
	add := func(table map[string]templateFormASTTypeDefinition, name, shape string) {
		x, err := parser.ParseExpr(shape)
		if err != nil {
			t.Fatal(err)
		}
		table[name] = templateFormASTTypeDefinition{expression: x}
	}
	add(defs, "Config", "struct{Libraries []Library; Limits int}")
	add(defs, "Library", "struct{Filters []Filter; Tags []SimpleTag}")
	add(defs, "Filter", "struct{Apply FilterFunc}")
	add(defs, "filter", "struct{apply FilterFunc}")
	add(defs, "SimpleTag", "struct{Parameters []TagParameter; Apply TagFunc}")
	add(defs, "TagParameter", "struct{Name string}")
	add(defs, "TagFunc", "func(context.Context, Value)(Value,error)")
	add(defs, "FilterFunc", "func(context.Context, Value, ...Value)(Value,error)")
	add(defs, "Value", "struct{text string}")
	add(defs, "Engine", "struct{steps []filter}")
	for _, tc := range []struct{ name, owner, shape string }{
		{"extra_config_function", "Config", "struct{Libraries []Library; Other FilterFunc}"},
		{"second_registry_path", "Config", "struct{Libraries []Library; Other []Library}"},
		{"library_field", "Library", "struct{Filters []Filter; Tags []SimpleTag; Other any}"},
		{"second_filter_callback", "Filter", "struct{Apply, Other FilterFunc}"},
		{"second_tag_callback", "SimpleTag", "struct{Apply TagFunc; Fallback TagFunc}"},
		{"tag_parameter_callback", "TagParameter", "struct{Default TagFunc}"},
		{"changed_callback_type", "Filter", "struct{Apply func() any}"},
		{"compiled_sibling", "filter", "struct{apply FilterFunc; extra map[string]any}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := maps.Clone(defs)
			add(changed, tc.owner, tc.shape)
			if _, err := templateRegisteredCallbackViews(changed); err == nil {
				t.Fatal("accepted an unreviewed callback path")
			}
		})
	}
	t.Run("registered_filter_in_value", func(t *testing.T) {
		changed := maps.Clone(defs)
		add(changed, "Value", "struct{ application Filter }")
		if cause := templateFormCallableBoundary(ast.NewIdent("Value"), changed, nil, make(map[string]bool)); cause == "" {
			t.Fatal("a request value retained an application callback")
		}
	})
	views, err := templateRegisteredCallbackViews(defs)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, declaration string
		allowed           bool
	}{
		{"startup", "func New(cfg Config) (*Engine,error)", true},
		{"compiled_engine", "func (e *Engine) Render(input Value) error", true},
		{"tag_request_value", "func NewValue(input SimpleTag)", false},
		{"tag_callback_result", "func (e *Engine) Callback() TagFunc", false},
		{"dynamic_value", "func NewValue(input Filter)", false},
		{"request_configuration", "func (e *Engine) Render(input Config) error", false},
		{"exported_callback", "func (e *Engine) Callback() FilterFunc", false},
		{"unapproved_constructor_result", "func New(cfg Config) Filter", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := parser.ParseFile(token.NewFileSet(), "contract.go", "package boundary\n"+tc.declaration, 0)
			if err != nil {
				t.Fatal(err)
			}
			funcDecl := f.Decls[0].(*ast.FuncDecl)
			if got := views.boundary(funcDecl, nil); (got == "") != tc.allowed {
				t.Fatalf("boundary=%q, allowed=%v", got, tc.allowed)
			}
		})
	}
}
