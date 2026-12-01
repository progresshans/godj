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

type templateObservation struct {
	Source string
	Output *string
	Error  string
}

func TestBindingsPreserveRenderOwnership(t *testing.T) {
	engine := newEngine(t, map[string]string{
		"page":    "{% with saved=value %}{% include 'section' only with text=saved html=trusted %}{% endwith %}|{{ saved }}",
		"section": "{{ text }}{{ html }}{{ outer }}{% csrf_token %}",
	}, templates.Config{})
	for index := range 8 {
		t.Run(fmt.Sprintf("request_%d", index), func(t *testing.T) {
			t.Parallel()
			id := fmt.Sprint(index)
			values := contextOf(t, map[string]templates.Value{
				"value": templates.String("A&B" + id), "trusted": templates.TrustedHTML("<em>ok</em>"),
				"outer": templates.String("outer"), "csrf_token": templates.String("data only"),
			})
			body, err := engine.Render(t.Context(), "page", values, templates.Capabilities{CSRF: CSRFProvider{token: "csrf-" + id}})
			want := "A&amp;B" + id + `<em>ok</em><input type="hidden" name="csrfmiddlewaretoken" value="csrf-` + id + `">|`
			if err != nil || string(body) != want {
				t.Fatalf("isolated include rendered %q, %v", body, err)
			}
			body, err = engine.Render(t.Context(), "page", values, templates.Capabilities{})
			var problem *templates.Error
			if body != nil || !errors.As(err, &problem) || problem.Code != "csrf_capability_missing" || problem.Template != "section" {
				t.Fatalf("missing render capability: %q, %v", body, err)
			}
			if _, ok := values.Get("saved"); ok {
				t.Fatal("render published a local binding into the caller")
			}
		})
	}
}

func TestBindingLimitsAndLocations(t *testing.T) {
	for _, tc := range []struct {
		name, source, code string
		limits             templates.Limits
		line               int
	}{
		{"binding_count", "{% with a=1 b=2 c=3 %}{% endwith %}", "parse_nodes_exceeded", templates.Limits{MaxParseNodes: 3}, 1},
		{"nested_opener", "first\n{% with x=1 %}\n{% with y=2 %}{% endwith %}{% endwith %}", "parse_depth_exceeded", templates.Limits{MaxParseDepth: 2}, 3},
		{"unclosed", "first\n{% with x=1 %}text", "unclosed_block", templates.Limits{}, 2},
		{"closing_arguments", "{% with x=1 %}\n{% endwith extra %}", "invalid_endwith", templates.Limits{}, 2},
		{"private_name", "\n{% with _value=1 %}{% endwith %}", "invalid_with", templates.Limits{}, 2},
		{"static_target", "\n{% include target only %}", "invalid_include", templates.Limits{}, 2},
		{"backslash_template_name", `{% include "partials\card.html" %}`, "invalid_include", templates.Limits{}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine, err := templates.New(fstest.MapFS{"page": &fstest.MapFile{Data: []byte(tc.source)}}, templates.Config{Limits: tc.limits})
			var failure *templates.Error
			if engine != nil || !errors.As(err, &failure) || failure.Code != tc.code || failure.Template != "page" || failure.Line != tc.line || failure.Column != 1 {
				t.Fatalf("parse returned %v, %v", engine, err)
			}
		})
	}
	t.Run("shared_loop_budget", func(t *testing.T) {
		engine := newEngine(t, map[string]string{
			"page": "before{% include 'part' with rows=words only %}{% include 'part' with rows=words only %}",
			"part": "{% for row in rows %}{{ row }}{% endfor %}",
		}, templates.Config{Limits: templates.Limits{MaxLoopItems: 3}})
		out, err := engine.Render(t.Context(), "page", contextOf(t, map[string]templates.Value{
			"words": templates.List(templates.String("a"), templates.String("b")),
		}), templates.Capabilities{})
		var problem *templates.Error
		if out != nil || !errors.As(err, &problem) || problem.Code != "loop_items_exceeded" || problem.Template != "part" {
			t.Fatalf("included loop returned %q, %v", out, err)
		}
	})
	t.Run("assignment_error", func(t *testing.T) {
		engine := newEngine(t, map[string]string{"page": "prefix\n{% include 'part' with v=42|lower only %}", "part": "ok"}, templates.Config{})
		out, err := engine.Render(t.Context(), "page", templates.Context{}, templates.Capabilities{})
		var problem *templates.Error
		if out != nil || !errors.As(err, &problem) || problem.Code != "evaluation_failed" || problem.Template != "page" || problem.Line != 2 {
			t.Fatalf("invalid assignment returned %q, %v", out, err)
		}
	})
	t.Run("cancellation", func(t *testing.T) {
		engine := newEngine(t, map[string]string{"page": "prefix\n{% with a=1 b=2 c=42|lower %}text{% endwith %}"}, templates.Config{})
		var problem *templates.Error
		out, err := engine.Render(t.Context(), "page", templates.Context{}, templates.Capabilities{})
		if out != nil || !errors.As(err, &problem) || problem.Code != "evaluation_failed" {
			t.Fatalf("last assignment returned %q, %v", out, err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		// Cancel after entering the binding group and before its last expression.
		out, err = engine.Render(&cancelAfterContextChecks{Context: ctx, cancel: cancel, at: 7}, "page", templates.Context{}, templates.Capabilities{})
		if out != nil || !errors.Is(err, context.Canceled) || !errors.As(err, &problem) || problem.Code != "context_canceled" || problem.Line != 2 {
			t.Fatalf("interrupted bindings returned %q, %v", out, err)
		}
	})
}

func TestBindingsMatchDjangoRendering(t *testing.T) {
	data, err := os.ReadFile("testdata/bindings-django61.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Inputs struct {
			Outer, Local, Name string
			Words              []string
			CSRFToken          string `json:"csrf_token"`
		}
		Partials    map[string]string
		Cases       map[string]templateObservation
		Differences map[string]templateObservation
		CSRF        map[string]templateObservation
	}
	if err := json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	partials := fstest.MapFS{}
	for name, source := range reference.Partials {
		partials[name] = &fstest.MapFile{Data: []byte(source)}
	}
	var words []templates.Value
	for _, word := range reference.Inputs.Words {
		words = append(words, templates.String(word))
	}
	values := contextOf(t, map[string]templates.Value{
		"outer": templates.String(reference.Inputs.Outer), "local": templates.String(reference.Inputs.Local),
		"name": templates.String(reference.Inputs.Name), "words": templates.List(words...), "csrf_token": templates.String(reference.Inputs.CSRFToken),
	})
	observe := func(t *testing.T, sample templateObservation, expected string, errorCode string, capabilities templates.Capabilities) {
		t.Helper()
		files := maps.Clone(partials)
		files["page"] = &fstest.MapFile{Data: []byte(sample.Source)}
		engine, err := templates.New(files, templates.Config{})
		if errorCode != "" {
			var problem *templates.Error
			if engine != nil || !errors.As(err, &problem) || problem.Phase != "parse" || problem.Code != errorCode || problem.Template != "page" || problem.Line != 1 {
				t.Fatalf("expected located %s, got %v", errorCode, err)
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		result, err := engine.Render(t.Context(), "page", values, capabilities)
		if err != nil || string(result) != expected {
			t.Fatalf("rendered %q, %v; expected %q", result, err, expected)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(reference.Cases)) {
		t.Run(name, func(t *testing.T) {
			sample := reference.Cases[name]
			if sample.Error != "" {
				if sample.Error != "TemplateSyntaxError" || sample.Output != nil {
					t.Fatalf("unexpected upstream observation %#v", sample)
				}
				tag := strings.Fields(sample.Source)[1]
				observe(t, sample, "", "invalid_"+tag, templates.Capabilities{})
				return
			}
			if sample.Output == nil {
				t.Fatal("missing upstream rendered output")
			}
			observe(t, sample, *sample.Output, "", templates.Capabilities{})
		})
	}
	// GoDj's public value and syntax contracts apply inside bindings too.
	for _, tc := range []struct{ name, django, godj, errorCode string }{
		{"html_literal", "<b>example</b>", "&lt;b&gt;example&lt;/b&gt;", ""},
		{"explicit_null", "None", "", ""},
		{"endwith_arguments", "A&amp;B", "", "invalid_endwith"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sample := reference.Differences[tc.name]
			if sample.Output == nil || *sample.Output != tc.django {
				t.Fatalf("upstream result changed: %#v", sample)
			}
			observe(t, sample, tc.godj, tc.errorCode, templates.Capabilities{})
		})
	}
	for _, name := range []string{"inherited_csrf", "isolated_csrf", "forwarded_csrf"} {
		t.Run(name, func(t *testing.T) {
			sample := reference.CSRF[name]
			input := `<input type="hidden" name="csrfmiddlewaretoken" value="` + reference.Inputs.CSRFToken + `">`
			django := input
			if name == "isolated_csrf" {
				django = ""
			}
			if sample.Output == nil || *sample.Output != django {
				t.Fatalf("upstream CSRF output changed: %#v", sample)
			}
			observe(t, sample, input, "", templates.Capabilities{CSRF: CSRFProvider{token: reference.Inputs.CSRFToken}})
		})
	}
}
