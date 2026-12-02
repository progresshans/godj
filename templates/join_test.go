package templates_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/progresshans/godj/templates"
)

func TestJoinMatchesDjangoRendering(t *testing.T) {
	data, err := os.Open("testdata/join-django61.json")
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	var reference struct {
		Variables map[string]any
		Trusted   []string
		Lists     map[string][]string
		Cases     map[string]templateObservation
	}
	decoder := json.NewDecoder(data)
	decoder.UseNumber()
	if err := decoder.Decode(&reference); err != nil {
		t.Fatal(err)
	}
	inputs := make(map[string]templates.Value)
	for key, value := range reference.Variables {
		inputs[key] = defaultFixtureValue(t, value)
	}
	for _, key := range reference.Trusted {
		text, ok := inputs[key].AsString()
		if !ok {
			t.Fatalf("trusted fixture %q must contain a string", key)
		}
		inputs[key] = templates.TrustedHTML(text)
	}
	for key, names := range reference.Lists {
		items := make([]templates.Value, len(names))
		for i, name := range names {
			var ok bool
			items[i], ok = inputs[name]
			if !ok {
				t.Fatalf("no fixture value named %q", name)
			}
		}
		inputs[key] = templates.List(items...)
	}
	values := contextOf(t, inputs)
	for _, name := range slices.Sorted(maps.Keys(reference.Cases)) {
		t.Run(name, func(t *testing.T) {
			sample := reference.Cases[name]
			src := "first line\n" + sample.Source
			engine, err := templates.New(fstest.MapFS{"page": &fstest.MapFile{Data: []byte(src)}}, templates.Config{})
			col := strings.IndexByte(sample.Source, '{') + 1
			if sample.Error == "TemplateSyntaxError" {
				var problem *templates.Error
				if engine != nil || !errors.As(err, &problem) || problem.Phase != "parse" || problem.Code != "invalid_expression" ||
					problem.Template != "page" || problem.Line != 2 || problem.Column != col {
					t.Fatalf("expected a located syntax error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := engine.Render(t.Context(), "page", values, templates.Capabilities{})
			if sample.Error == "VariableDoesNotExist" || name == "nested_values" || name == "object_separator" {
				var problem *templates.Error
				if got != nil || !errors.As(err, &problem) || problem.Code != "evaluation_failed" ||
					problem.Template != "page" || problem.Line != 2 || problem.Column != col {
					t.Fatalf("expected a located evaluation failure and no partial HTML, got %q, %v", got, err)
				}
				return
			}
			if sample.Error != "" || sample.Output == nil {
				t.Fatalf("unknown reference result %#v", sample)
			}
			want := *sample.Output
			switch name {
			case "literal_markup":
				// Only a trusted Go value can supply raw markup in the separator.
				want = strings.ReplaceAll(want, "<br>", "&lt;br&gt;")
			case "quoted_text":
				want = strings.NewReplacer("&#x27;", "&#39;", "&quot;", "&#34;").Replace(want)
			case "null_input":
				want = "[]"
			case "object_keys":
				want = "a,z" // GoDj objects have deterministic lexical key order.
			case "lower_after_trusted_join", "lower_trusted_input", "lower_trusted_unicode":
				// Transforming application-supplied markup discards its trust.
				want = html.EscapeString(want)
			}
			if err != nil || string(got) != "first line\n"+want {
				t.Fatalf("rendered %q, %v; want %q", got, err, want)
			}
		})
	}
}

func TestJoinRespectsRenderBudgets(t *testing.T) {
	rows := templates.List(templates.String("abc"), templates.String("de"))
	values := contextOf(t, map[string]templates.Value{
		"rows": rows, "one": templates.List(templates.String("one")), "sep": templates.String(strings.Repeat("&", 1<<16)),
		"dotted": templates.String("İ"),
		"amps":   templates.List(templates.String("&&")), "obj": objectOf(t, map[string]templates.Value{"a": templates.Null(), "b": templates.Null()}),
	})
	for _, tc := range []struct {
		name, source string
		limits       templates.Limits
		want, code   string
	}{
		{"lower_expanded_exact", "{{ dotted|lower }}", templates.Limits{MaxOutputBytes: 3}, "i\u0307", ""},
		{"lower_expanded_limit", "{{ dotted|lower }}", templates.Limits{MaxOutputBytes: 2}, "", "output_exceeded"},
		{"lower_expanded_length", "{{ dotted|lower|length }}", templates.Limits{MaxOutputBytes: 1}, "2", ""},
		{"exact_html", "{{ amps|join:'' }}", templates.Limits{MaxOutputBytes: 10}, "&amp;&amp;", ""},
		{"expanded_html", "{{ amps|join:''|length }}", templates.Limits{MaxOutputBytes: 9}, "", "output_exceeded"},
		{"unused_separator", "{{ one|join:sep }}", templates.Limits{MaxOutputBytes: 3}, "one", ""},
		{"combined_temporaries", "{% with x=rows|join:'' y=rows|join:'' %}x{% endwith %}", templates.Limits{MaxOutputBytes: 9}, "", "output_exceeded"},
		{"nested_loop", "{% for row in rows %}{{ rows|join:'' }}{% endfor %}", templates.Limits{MaxLoopItems: 3}, "", "loop_items_exceeded"},
		{"text_runes", "{{ '한글'|join:'' }}", templates.Limits{MaxLoopItems: 1}, "", "loop_items_exceeded"},
		{"object_keys", "{{ obj|join:',' }}", templates.Limits{MaxLoopItems: 1}, "", "loop_items_exceeded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := newEngine(t, map[string]string{"page": tc.source}, templates.Config{Limits: tc.limits})
			body, err := engine.Render(t.Context(), "page", values, templates.Capabilities{})
			if tc.code == "" {
				if err != nil || string(body) != tc.want {
					t.Fatalf("got %q, %v; want %q", body, err, tc.want)
				}
				return
			}
			var failure *templates.Error
			if body != nil || !errors.As(err, &failure) || failure.Code != tc.code || failure.Template != "page" || failure.Line != 1 {
				t.Fatalf("got %q, %v; want %q with no partial output", body, err, tc.code)
			}
		})
	}
}

func TestJoinChecksCancellationWhileCombiningText(t *testing.T) {
	values := contextOf(t, map[string]templates.Value{"items": templates.List(templates.String(strings.Repeat("x", 1<<19)))})
	control := newEngine(t, map[string]string{"page": "start\n{{ items|length }}"}, templates.Config{})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	count := &cancelAfterContextChecks{Context: ctx, cancel: cancel}
	if _, err := control.Render(count, "page", values, templates.Capabilities{}); err != nil {
		t.Fatal(err)
	}
	// Arm after validation of the identical context and entry into the expression.
	check := &cancelAfterContextChecks{Context: ctx, cancel: cancel, at: count.calls.Load() + 2}
	engine := newEngine(t, map[string]string{"page": "start\n{{ items|join:'' }}"}, templates.Config{})
	body, err := engine.Render(check, "page", values, templates.Capabilities{})
	var failure *templates.Error
	if body != nil || !errors.Is(err, context.Canceled) || !errors.As(err, &failure) ||
		failure.Code != "context_canceled" || failure.Template != "page" || failure.Line != 2 || failure.Column != 1 {
		t.Fatalf("canceled join returned %q, %v", body, err)
	}
}

func TestJoinSharesEngineAcrossRequests(t *testing.T) {
	engine := newEngine(t, map[string]string{"page": "{{ items|join:',' }}"}, templates.Config{Limits: templates.Limits{MaxLoopItems: 2}})
	for index := range 6 {
		t.Run(fmt.Sprintf("request_%d", index), func(t *testing.T) {
			t.Parallel()
			first := strings.Repeat("a", (32<<10)-1) + "😀&" + fmt.Sprint(index)
			items := templates.List(templates.String(first), templates.String("last"))
			got, err := engine.Render(t.Context(), "page", contextOf(t, map[string]templates.Value{"items": items}), templates.Capabilities{})
			if err != nil || string(got) != html.EscapeString(first)+",last" {
				t.Fatalf("joined text across UTF-8 boundary in request %d: error %v, length %d", index, err, len(got))
			}
		})
	}
}
