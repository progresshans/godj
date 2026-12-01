package templates_test

import (
	"context"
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

func TestFirstOfMatchesDjangoRendering(t *testing.T) {
	file, err := os.Open("testdata/firstof-django61.json")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var ref struct {
		Inputs map[string]any
		Files  map[string]string
		Cases  map[string]templateObservation
	}
	decoder := json.NewDecoder(file)
	decoder.UseNumber()
	if err := decoder.Decode(&ref); err != nil {
		t.Fatal(err)
	}
	inputs := make(map[string]templates.Value, len(ref.Inputs))
	for key, item := range ref.Inputs {
		inputs[key] = defaultFixtureValue(t, item)
	}
	raw, ok := inputs["trusted"].AsString()
	if !ok {
		t.Fatal("missing trusted reference input")
	}
	inputs["trusted"] = templates.TrustedHTML(raw)
	values := contextOf(t, inputs)
	for _, name := range slices.Sorted(maps.Keys(ref.Cases)) {
		t.Run(name, func(t *testing.T) {
			test := ref.Cases[name]
			files := fstest.MapFS{"page": &fstest.MapFile{Data: []byte("prefix\n" + test.Source)}}
			for path, content := range ref.Files {
				files[path] = &fstest.MapFile{Data: []byte(content)}
			}
			engine, err := templates.New(files, templates.Config{})
			var phase, code string
			want := test.Output
			switch {
			case test.Error == "TemplateSyntaxError" || name == "invalid_target":
				// Go template assignments use public identifiers.
				phase, code = "parse", "invalid_firstof"
			case test.Error == "VariableDoesNotExist":
				phase, code = "render", "evaluation_failed"
			case name == "container_display":
				// Lists and objects require an explicit display expression in GoDj.
				phase, code = "render", "unrenderable_value"
			case name == "literal_markup":
				// Quoted literals are ordinary text in GoDj.
				escaped := "&lt;b&gt;new&lt;/b&gt;"
				want = &escaped
			case test.Error != "":
				t.Fatalf("unexpected reference error %q", test.Error)
			}
			var out []byte
			if err == nil {
				out, err = engine.Render(t.Context(), "page", values, templates.Capabilities{})
			}
			if phase != "" {
				var problem *templates.Error
				if !errors.As(err, &problem) || problem.Phase != phase || problem.Code != code || problem.Template != "page" ||
					problem.Line != 2 || problem.Column != 1 || out != nil || (phase == "parse") != (engine == nil) {
					t.Fatalf("expected located %s %s without partial HTML, got %q, %v", phase, code, out, err)
				}
				return
			}
			if err != nil || want == nil || string(out) != "prefix\n"+*want {
				t.Fatalf("output %q, error %v, reference %#v", out, err, test)
			}
		})
	}
}

func TestFirstOfBoundsAndShortCircuit(t *testing.T) {
	t.Run("parse_budget", func(t *testing.T) {
		source := fstest.MapFS{"page": &fstest.MapFile{Data: []byte("{% firstof a b c as saved %}")}}
		_, err := templates.New(source, templates.Config{Limits: templates.Limits{MaxParseNodes: 3}})
		var bad *templates.Error
		if !errors.As(err, &bad) || bad.Code != "parse_nodes_exceeded" {
			t.Fatalf("uncharged candidates: %v", err)
		}
		if _, err := templates.New(source, templates.Config{Limits: templates.Limits{MaxParseNodes: 4}}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("hidden_assignments", func(t *testing.T) {
		files := map[string]string{"page": "x{% firstof text as saved %}{% firstof text as saved %}"}
		values := contextOf(t, map[string]templates.Value{"text": templates.String("&")})
		for _, size := range []int{9, 10} {
			engine := newEngine(t, files, templates.Config{Limits: templates.Limits{MaxOutputBytes: size}})
			out, err := engine.Render(t.Context(), "page", values, templates.Capabilities{})
			if size == 10 {
				if err != nil || string(out) != "x" {
					t.Fatalf("exact budget %q, %v", out, err)
				}
			} else {
				var bad *templates.Error
				if out != nil || !errors.As(err, &bad) || bad.Code != "output_exceeded" {
					t.Fatalf("oversized hidden output %q, %v", out, err)
				}
			}
		}
	})
	t.Run("filter_error_and_short_circuit", func(t *testing.T) {
		failure := errors.New("private callback message")
		var calls int
		filter := templates.Filter{Name: "fail", Apply: func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			calls++
			return templates.Value{}, failure
		}}
		cfg := templates.Config{Libraries: []templates.Library{{Name: "display", Filters: []templates.Filter{filter}}}}
		e := newEngine(t, map[string]string{"page": "prefix{% load display %}{% firstof value other|fail %}"}, cfg)
		got, err := e.Render(t.Context(), "page", contextOf(t, map[string]templates.Value{"value": templates.String("yes")}), templates.Capabilities{})
		if string(got) != "prefixyes" || err != nil || calls != 0 {
			t.Fatal(string(got), err, calls)
		}
		got, err = e.Render(t.Context(), "page", templates.Context{}, templates.Capabilities{})
		if got != nil || !errors.Is(err, failure) || strings.Contains(err.Error(), failure.Error()) || calls != 1 {
			t.Fatalf("reached filter %q, %v, %d calls", got, err, calls)
		}
	})
	t.Run("cancel_in_choice", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		filter := templates.Filter{Name: "stop", Apply: func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			cancel()
			return templates.String("selected"), nil
		}}
		cfg := templates.Config{Libraries: []templates.Library{{Name: "display", Filters: []templates.Filter{filter}}}}
		engine := newEngine(t, map[string]string{"page": "prefix{% load display %}{% firstof nil|stop 'other' %}"}, cfg)
		out, err := engine.Render(ctx, "page", templates.Context{}, templates.Capabilities{})
		if out != nil || !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled choice %q, %v", out, err)
		}
	})
}

func TestFirstOfKeepsAssignedMarkupRequestLocal(t *testing.T) {
	engine := newEngine(t, map[string]string{"page": "{% firstof name as saved %}{{ saved }}|{{ saved|lower }}|{{ saved|length }}"}, templates.Config{})
	for i := range 8 {
		t.Run(fmt.Sprintf("request_%d", i), func(t *testing.T) {
			t.Parallel()
			text := fmt.Sprintf("<EM>R&D %d</EM>", i)
			value := templates.String(text)
			escaped := fmt.Sprintf("&lt;EM&gt;R&amp;D %d&lt;/EM&gt;", i)
			want := fmt.Sprintf("%s|%s|%d", escaped, strings.ToLower(escaped), len(escaped))
			if i%2 == 0 {
				value = templates.TrustedHTML(text)
				want = fmt.Sprintf("%s|%s|%d", text, strings.ToLower(escaped), len(text))
			}
			out, err := engine.Render(t.Context(), "page", contextOf(t, map[string]templates.Value{"name": value}), templates.Capabilities{})
			if string(out) != want || err != nil {
				t.Fatalf("rendered %q, %v; want %q", out, err, want)
			}
		})
	}
}
