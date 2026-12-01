package templates_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/progresshans/godj/templates"
)

func TestDefaultFiltersMatchDjangoRendering(t *testing.T) {
	file, err := os.Open("testdata/default-values-django61.json")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var reference struct {
		Inputs map[string]any
		Cases  map[string]templateObservation
	}
	decoder := json.NewDecoder(file)
	decoder.UseNumber()
	if err := decoder.Decode(&reference); err != nil {
		t.Fatal(err)
	}
	inputs := make(map[string]templates.Value, len(reference.Inputs))
	for key, item := range reference.Inputs {
		inputs[key] = defaultFixtureValue(t, item)
	}
	values := contextOf(t, inputs)
	for _, name := range slices.Sorted(maps.Keys(reference.Cases)) {
		t.Run(name, func(t *testing.T) {
			sample := reference.Cases[name]
			source := "first line\n" + sample.Source
			engine, err := templates.New(fstest.MapFS{"page": &fstest.MapFile{Data: []byte(source)}}, templates.Config{})
			var failure *templates.Error
			column := strings.IndexByte(sample.Source, '{') + 1
			if sample.Error == "TemplateSyntaxError" {
				if engine != nil || !errors.As(err, &failure) || failure.Phase != "parse" || failure.Code != "invalid_expression" || failure.Template != "page" || failure.Line != 2 || failure.Column != column {
					t.Fatalf("expected located syntax error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			body, err := engine.Render(t.Context(), "page", values, templates.Capabilities{})
			switch sample.Error {
			case "VariableDoesNotExist":
				if body != nil || !errors.As(err, &failure) || failure.Phase != "render" || failure.Code != "evaluation_failed" || failure.Template != "page" || failure.Line != 2 || failure.Column != column {
					t.Fatalf("expected located evaluation error without partial output, got %q, %v", body, err)
				}
			case "":
				if err != nil || sample.Output == nil || string(body) != "first line\n"+*sample.Output {
					t.Fatalf("rendered %q, %v; expected the Django output %#v", body, err, sample)
				}
			default:
				t.Fatalf("unexpected reference error: %s", sample.Error)
			}
		})
	}
}

// Decode the same closed data the Python observer passed to Django.
func defaultFixtureValue(t *testing.T, raw any) templates.Value {
	t.Helper()
	switch value := raw.(type) {
	case nil:
		return templates.Null()
	case string:
		return templates.String(value)
	case bool:
		return templates.Bool(value)
	case json.Number:
		n, err := value.Int64()
		if err != nil {
			t.Fatal(err)
		}
		return templates.Integer(n)
	case []any:
		items := make([]templates.Value, len(value))
		for i, item := range value {
			items[i] = defaultFixtureValue(t, item)
		}
		return templates.List(items...)
	case map[string]any:
		items := make(map[string]templates.Value, len(value))
		for name, item := range value {
			items[name] = defaultFixtureValue(t, item)
		}
		return objectOf(t, items)
	default:
		t.Fatalf("unsupported fixture value %T", raw)
		return templates.Value{}
	}
}

func TestDefaultFiltersPreserveValueTrust(t *testing.T) {
	engine := newEngine(t, map[string]string{
		"page": `{{ absent|default:text }}|{{ nil|default_if_none:trusted }}|{{ absent|default:"<i>" }}|{{ absent|default:0 }}|{{ absent|default:false }}|{{ absent|default:null|default_if_none:"ok" }}`,
	}, templates.Config{})
	for index := range 6 {
		t.Run(fmt.Sprintf("request_%d", index), func(t *testing.T) {
			t.Parallel()
			id := fmt.Sprint(index)
			values := contextOf(t, map[string]templates.Value{
				"nil": templates.Null(), "text": templates.String("<&" + id),
				"trusted": templates.TrustedHTML("<em>" + id + "</em>"),
			})
			body, err := engine.Render(t.Context(), "page", values, templates.Capabilities{})
			if want := "&lt;&amp;" + id + "|<em>" + id + "</em>|&lt;i&gt;|0|False|ok"; err != nil || string(body) != want {
				t.Fatalf("rendered %q, %v; want %q", body, err, want)
			}
		})
	}
}
