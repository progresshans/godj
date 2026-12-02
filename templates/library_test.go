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

var callbackDetail = errors.New("private application detail")

func libraryFixture() []templates.Library {
	echo := func(_ context.Context, v templates.Value, _ ...templates.Value) (templates.Value, error) {
		return v, nil
	}
	text := func(v templates.Value) string { s, _ := v.AsString(); return s }
	describe := func(_ context.Context, v templates.Value, _ ...templates.Value) (templates.Value, error) {
		switch {
		case v.IsNull():
			return templates.String("none"), nil
		case v.Kind() == templates.ValueList:
			return templates.String("list"), nil
		case v.Kind() == templates.ValueString && text(v) == "":
			return templates.String("empty"), nil
		default:
			return templates.String("value"), nil
		}
	}
	local := []templates.Filter{
		{Name: "echo", Apply: echo},
		{Name: "pair", Arity: templates.FilterRequiredArgument, Apply: func(_ context.Context, v templates.Value, args ...templates.Value) (templates.Value, error) {
			return templates.String(text(v) + "/" + text(args[0])), nil
		}},
		{Name: "argument", Arity: templates.FilterRequiredArgument, Apply: func(_ context.Context, _ templates.Value, args ...templates.Value) (templates.Value, error) {
			return args[0], nil
		}},
		{Name: "suffix", Arity: templates.FilterOptionalArgument, Apply: func(_ context.Context, v templates.Value, args ...templates.Value) (templates.Value, error) {
			suffix := "!"
			if len(args) != 0 {
				suffix = text(args[0])
			}
			return templates.String(text(v) + suffix), nil
		}},
		{Name: "lower", Apply: func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			return templates.String("local"), nil
		}},
		{Name: "kind", Apply: describe},
		{Name: "argument_kind", Arity: templates.FilterOptionalArgument, Apply: func(ctx context.Context, _ templates.Value, args ...templates.Value) (templates.Value, error) {
			if len(args) == 0 {
				return templates.String("omitted"), nil
			}
			return describe(ctx, args[0])
		}},
		{Name: "badge", Apply: func(_ context.Context, v templates.Value, _ ...templates.Value) (templates.Value, error) {
			return templates.TrustedHTML("<em>" + html.EscapeString(text(v)) + "</em>"), nil
		}},
		{Name: "plain", Apply: func(_ context.Context, v templates.Value, _ ...templates.Value) (templates.Value, error) {
			return templates.String("text " + text(v)), nil
		}},
		{Name: "failure", Apply: func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			return templates.Value{}, callbackDetail
		}},
	}
	return []templates.Library{{Name: "sample.display", Filters: local}, {Name: "standard", Filters: []templates.Filter{
		{Name: "lower", Apply: func(_ context.Context, v templates.Value, _ ...templates.Value) (templates.Value, error) {
			return templates.String(strings.ToLower(text(v))), nil
		}},
	}}}
}

func TestFilterLibrariesMatchDjangoRendering(t *testing.T) {
	data, err := os.Open("testdata/libraries-django61.json")
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	var reference struct {
		Inputs map[string]any
		Cases  map[string]struct {
			Files  map[string]string
			Output *string
			Error  string
		}
	}
	decoder := json.NewDecoder(data)
	decoder.UseNumber()
	if err := decoder.Decode(&reference); err != nil {
		t.Fatal(err)
	}
	inputs := make(map[string]templates.Value)
	for k, v := range reference.Inputs {
		inputs[k] = defaultFixtureValue(t, v)
	}
	trusted, ok := inputs["trusted"].AsString()
	if !ok {
		t.Fatal("missing trusted text in the reference")
	}
	inputs["trusted"] = templates.TrustedHTML(trusted)
	values := contextOf(t, inputs)
	for _, name := range slices.Sorted(maps.Keys(reference.Cases)) {
		t.Run(name, func(t *testing.T) {
			sample := reference.Cases[name]
			files := make(fstest.MapFS, len(sample.Files))
			for path, source := range sample.Files {
				files[path] = &fstest.MapFile{Data: []byte(source)}
			}
			engine, err := templates.New(files, templates.Config{Libraries: libraryFixture()})
			var located *templates.Error
			if sample.Error == "TemplateSyntaxError" {
				if engine != nil || !errors.As(err, &located) || located.Phase != "parse" || located.Line < 1 || located.Column < 1 || files[located.Template] == nil {
					t.Fatalf("expected a located syntax error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			body, err := engine.Render(t.Context(), "page", values, templates.Capabilities{})
			if sample.Error != "" {
				want := "evaluation_failed"
				switch sample.Error {
				case "ValueError":
					want = "filter_failed"
					if !errors.Is(err, callbackDetail) || strings.Contains(err.Error(), callbackDetail.Error()) {
						t.Fatalf("opaque callback error: %v", err)
					}
				case "VariableDoesNotExist":
				default:
					t.Fatalf("unrecognized reference error %q", sample.Error)
				}
				if body != nil || !errors.As(err, &located) || located.Code != want || located.Template != "page" || located.Line < 1 || located.Column < 1 {
					t.Fatalf("expected %s with no output, got %q, %v", want, body, err)
				}
				return
			}
			if sample.Output == nil {
				t.Fatal("missing reference output")
			}
			want := *sample.Output
			if name == "literal_argument" {
				want = html.EscapeString(want)
			}
			if err != nil || string(body) != want {
				t.Fatalf("rendered %q, %v; want %q", body, err, want)
			}
		})
	}
}

func TestFilterLibraryRegistrationAndIsolation(t *testing.T) {
	noArg := func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
		return templates.String("ok"), nil
	}
	lib := func(name string, filters ...templates.Filter) templates.Library {
		return templates.Library{Name: name, Filters: filters}
	}
	valid := templates.Filter{Name: "show", Apply: noArg}
	page := fstest.MapFS{"page": &fstest.MapFile{Data: []byte("{% load app %}{{ value|show }}")}}
	for _, tc := range []struct {
		name   string
		libs   []templates.Library
		limits templates.Limits
		code   string
	}{
		{"empty_name", []templates.Library{lib("")}, templates.Limits{}, "invalid_libraries"},
		{"empty_segment", []templates.Library{lib("app..tools")}, templates.Limits{}, "invalid_libraries"},
		{"private_segment", []templates.Library{lib("app._hidden")}, templates.Limits{}, "invalid_libraries"},
		{"duplicate_library", []templates.Library{lib("app", valid), lib("app")}, templates.Limits{}, "invalid_libraries"},
		{"duplicate_filter", []templates.Library{lib("app", valid, valid)}, templates.Limits{}, "invalid_libraries"},
		{"nil_callback", []templates.Library{lib("app", templates.Filter{Name: "broken"})}, templates.Limits{}, "invalid_libraries"},
		{"bad_filter_name", []templates.Library{lib("app", templates.Filter{Name: "bad.name", Apply: noArg})}, templates.Limits{}, "invalid_libraries"},
		{"unknown_arity", []templates.Library{lib("app", templates.Filter{Name: "broken", Apply: noArg, Arity: 99})}, templates.Limits{}, "invalid_libraries"},
		{"registration_budget", []templates.Library{lib("app", valid)}, templates.Limits{MaxLibraryEntries: 1}, "invalid_libraries"},
		{"load_budget", []templates.Library{lib("app", valid)}, templates.Limits{MaxParseNodes: 1}, "parse_nodes_exceeded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := templates.New(page, templates.Config{Libraries: tc.libs, Limits: tc.limits})
			var located *templates.Error
			if got != nil || !errors.As(err, &located) || located.Code != tc.code {
				t.Fatalf("published invalid library: %v, %v", got, err)
			}
		})
	}
	t.Run("compiled_snapshot", func(t *testing.T) {
		cfg := templates.Config{Libraries: []templates.Library{lib("app", valid)}, Limits: templates.Limits{MaxLibraryEntries: 2, MaxParseNodes: 3}}
		engine, err := templates.New(page, cfg)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Libraries[0].Filters[0].Apply = func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			return templates.String("changed"), nil
		}
		second, err := templates.New(page, cfg)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Libraries[0].Name = "missing"
		if bad, err := templates.New(page, cfg); bad != nil || err == nil {
			t.Fatal("failed replacement was published")
		}
		for i := range 6 {
			t.Run(fmt.Sprintf("request_%d", i), func(t *testing.T) {
				t.Parallel()
				for _, v := range []struct {
					e    *templates.Engine
					want string
				}{{engine, "ok"}, {second, "changed"}} {
					body, err := v.e.Render(t.Context(), "page", templates.Context{}, templates.Capabilities{})
					if err != nil || string(body) != v.want {
						t.Fatalf("compiled library returned %q, %v", body, err)
					}
				}
			})
		}
	})
}

func TestFilterReceivesImmutableLoopValues(t *testing.T) {
	var saved, parents []templates.Value
	keep := templates.Filter{Name: "capture", Arity: templates.FilterRequiredArgument, Apply: func(_ context.Context, v templates.Value, args ...templates.Value) (templates.Value, error) {
		saved = append(saved, v)
		parents = append(parents, args[0])
		return templates.String(""), nil
	}}
	src := "{% load app %}{% for group in groups %}{% for item in group %}{% with loop=forloop %}{{ loop|capture:forloop.parentloop }}{% endwith %}{% endfor %}{% endfor %}"
	engine := newEngine(t, map[string]string{"page": src}, templates.Config{Libraries: []templates.Library{{Name: "app", Filters: []templates.Filter{keep}}}})
	values := contextOf(t, map[string]templates.Value{"groups": templates.List(templates.List(templates.Integer(1), templates.Integer(2)), templates.List(templates.Integer(3)))})
	if _, err := engine.Render(t.Context(), "page", values, templates.Capabilities{}); err != nil {
		t.Fatal(err)
	}
	if len(saved) != 3 || len(parents) != 3 {
		t.Fatalf("captured %d loop frames", len(saved))
	}
	counter := func(v templates.Value) int64 {
		val, ok := v.Member("counter")
		n, found := val.AsInteger()
		if !ok || !found {
			t.Fatal("missing integer counter")
		}
		return n
	}
	for i, want := range []struct{ child, parent int64 }{{1, 1}, {2, 1}, {1, 2}} {
		p, ok := saved[i].Member("parentloop")
		if !ok || counter(saved[i]) != want.child || counter(p) != want.parent || counter(parents[i]) != want.parent {
			t.Fatalf("retained frame changed after iteration %d", i)
		}
	}
}

func TestFilterResultLimitsAndErrors(t *testing.T) {
	tests := []struct {
		name, source string
		limits       templates.Limits
		apply        templates.FilterFunc
		want         string
	}{
		{"invalid_text", "{{ value|f }}", templates.Limits{}, func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			return templates.String("bad\x00data"), nil
		}, "invalid_filter_result"},
		{"invalid_nested_text", "{{ value|f|length }}", templates.Limits{}, func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			return templates.List(templates.TrustedHTML("\xff")), nil
		}, "invalid_filter_result"},
		{"depth", "{{ value|f|length }}", templates.Limits{MaxContextDepth: 2}, func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			return templates.List(templates.List(templates.Integer(1))), nil
		}, "invalid_filter_result"},
		{"hidden_bytes", "{% with x=value|f %}ok{% endwith %}", templates.Limits{MaxOutputBytes: 12}, func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			return templates.String(strings.Repeat("r", 13)), nil
		}, "output_exceeded"},
		{"hidden_items", "{{ value|f|length }}", templates.Limits{MaxLoopItems: 2}, func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			return templates.List(templates.Null(), templates.Null(), templates.Null()), nil
		}, "loop_items_exceeded"},
		{"aggregate_items", "{{ value|f|f|length }}", templates.Limits{MaxLoopItems: 3}, func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			return templates.List(templates.Null(), templates.Null()), nil
		}, "loop_items_exceeded"},
		{"object_keys", "{{ value|f|length }}", templates.Limits{MaxOutputBytes: 12}, func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			return templates.Object(map[string]templates.Value{strings.Repeat("a", 13): templates.Null()})
		}, "output_exceeded"},
		{"shared_join_budget", "{{ value|f|join:''|length }}", templates.Limits{MaxOutputBytes: 10}, func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			return templates.List(templates.String("123456")), nil
		}, "output_exceeded"},
		{"callback_error", "{{ value|f }}", templates.Limits{}, func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			return templates.String("partial"), callbackDetail
		}, "filter_failed"},
		{"panic", "{{ value|f }}", templates.Limits{}, func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			panic(callbackDetail)
		}, "filter_panicked"},
		{"wrapped_deadline", "{{ value|f }}", templates.Limits{}, func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			return templates.Null(), errors.Join(callbackDetail, context.DeadlineExceeded)
		}, "context_canceled"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			conf := templates.Config{Limits: test.limits, Libraries: []templates.Library{{Name: "app", Filters: []templates.Filter{{Name: "f", Apply: test.apply}}}}}
			engine := newEngine(t, map[string]string{"page": "{% load app %}start\n" + test.source}, conf)
			body, err := engine.Render(t.Context(), "page", templates.Context{}, templates.Capabilities{})
			var problem *templates.Error
			if body != nil || !errors.As(err, &problem) || problem.Code != test.want || problem.Template != "page" || problem.Line != 2 || problem.Column != 1 || strings.Contains(err.Error(), "private application detail") {
				t.Fatalf("unexpected filter result %q, %v", body, err)
			}
			if test.name == "callback_error" && !errors.Is(err, callbackDetail) || test.name == "wrapped_deadline" && (!errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, callbackDetail)) {
				t.Fatal("caller lost the original error classification")
			}
		})
	}
	t.Run("exact_members_then_iterate", func(t *testing.T) {
		items := templates.List(templates.Integer(1), templates.Integer(2))
		conf := templates.Config{Limits: templates.Limits{MaxLoopItems: 2}, Libraries: []templates.Library{{Name: "app", Filters: []templates.Filter{
			{Name: "rows", Apply: func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) { return items, nil }},
		}}}}
		engine := newEngine(t, map[string]string{"page": "{% load app %}{% for item in value|rows %}{{ item }}{% endfor %}"}, conf)
		body, err := engine.Render(t.Context(), "page", templates.Context{}, templates.Capabilities{})
		if err != nil || string(body) != "12" {
			t.Fatalf("returned list could not be iterated: %q, %v", body, err)
		}
	})
	t.Run("cancel_during_result_validation", func(t *testing.T) {
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		probe := &cancelAfterContextChecks{Context: ctx, cancel: stop}
		conf := templates.Config{Libraries: []templates.Library{{Name: "app", Filters: []templates.Filter{
			{Name: "large", Apply: func(ctx context.Context, _ templates.Value, _ ...templates.Value) (templates.Value, error) {
				if ctx != probe {
					t.Fatal("lost the request context")
				}
				probe.at = probe.calls.Load() + 4
				return templates.String(strings.Repeat("x", 512<<10)), nil
			}},
		}}}}
		engine := newEngine(t, map[string]string{"page": "{% load app %}header\n{{ value|large|length }}"}, conf)
		body, err := engine.Render(probe, "page", templates.Context{}, templates.Capabilities{})
		var problem *templates.Error
		if body != nil || !errors.Is(err, context.Canceled) || !errors.As(err, &problem) || problem.Code != "context_canceled" || problem.Line != 2 || problem.Column != 1 {
			t.Fatalf("canceled validation returned %q, %v", body, err)
		}
	})
	t.Run("cancel_in_chain", func(t *testing.T) {
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		calls := 0
		conf := templates.Config{Libraries: []templates.Library{{Name: "app", Filters: []templates.Filter{
			{Name: "stop", Apply: func(ctx context.Context, v templates.Value, _ ...templates.Value) (templates.Value, error) {
				calls++
				stop()
				return v, nil
			}},
		}}}}
		engine := newEngine(t, map[string]string{"page": "{% load app %}header\n{{ value|stop|stop }}"}, conf)
		body, err := engine.Render(ctx, "page", templates.Context{}, templates.Capabilities{})
		if body != nil || !errors.Is(err, context.Canceled) || calls != 1 {
			t.Fatalf("cancellation after %d calls: %q, %v", calls, body, err)
		}
	})
	t.Run("cancel_and_fail", func(t *testing.T) {
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		fail := templates.Filter{Name: "fail", Apply: func(context.Context, templates.Value, ...templates.Value) (templates.Value, error) {
			stop()
			return templates.String("unpublished"), callbackDetail
		}}
		conf := templates.Config{Libraries: []templates.Library{{Name: "app", Filters: []templates.Filter{fail}}}}
		engine := newEngine(t, map[string]string{"page": "{% load app %}header\n{{ value|fail }}"}, conf)
		body, err := engine.Render(ctx, "page", templates.Context{}, templates.Capabilities{})
		var problem *templates.Error
		if body != nil || !errors.Is(err, context.Canceled) || !errors.Is(err, callbackDetail) || !errors.As(err, &problem) ||
			problem.Code != "context_canceled" || strings.Contains(err.Error(), callbackDetail.Error()) {
			t.Fatalf("lost cancellation or application error: %q, %v", body, err)
		}
	})
}
