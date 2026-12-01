package templates_test

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/progresshans/godj/templates"
)

func tagFixture() []templates.Library {
	text := func(args templates.Value, name, fallback string) string {
		v, ok := args.Member(name)
		if !ok {
			return fallback
		}
		s, _ := v.AsString()
		return s
	}
	value := templates.TagParameter{Name: "value"}
	suffix := templates.TagParameter{Name: "suffix", Optional: true}
	prefixed := func(prefix string) templates.TagFunc {
		return func(_ context.Context, args templates.Value) (templates.Value, error) {
			return templates.String(prefix + text(args, "value", "")), nil
		}
	}
	tags := []templates.SimpleTag{
		{Name: "echo_value", Parameters: []templates.TagParameter{value}, Apply: func(_ context.Context, args templates.Value) (templates.Value, error) {
			v, _ := args.Member("value")
			return v, nil
		}},
		{Name: "label", Parameters: []templates.TagParameter{value, suffix, {Name: "prefix", Optional: true, KeywordOnly: true}}, Apply: func(_ context.Context, args templates.Value) (templates.Value, error) {
			return templates.String(text(args, "prefix", "") + text(args, "value", "") + text(args, "suffix", "!")), nil
		}},
		{Name: "required_keyword", Parameters: []templates.TagParameter{value, {Name: "suffix", KeywordOnly: true}}, Apply: func(_ context.Context, args templates.Value) (templates.Value, error) {
			return templates.String(text(args, "value", "") + text(args, "suffix", "")), nil
		}},
		{Name: "argument_kind", Parameters: []templates.TagParameter{{Name: "value", Optional: true}}, Apply: func(_ context.Context, args templates.Value) (templates.Value, error) {
			v, ok := args.Member("value")
			switch {
			case !ok:
				return templates.String("omitted"), nil
			case v.IsNull():
				return templates.String("null"), nil
			}
			if s, ok := v.AsString(); ok && s == "" {
				return templates.String("empty"), nil
			}
			return templates.String("present"), nil
		}},
		{Name: "badge", Parameters: []templates.TagParameter{value}, Apply: func(_ context.Context, args templates.Value) (templates.Value, error) {
			return templates.TrustedHTML("<b>" + html.EscapeString(text(args, "value", "")) + "</b>"), nil
		}},
		{Name: "entries", Apply: func(context.Context, templates.Value) (templates.Value, error) {
			return templates.List(templates.String("one"), templates.String("two")), nil
		}},
		{Name: "nothing", Apply: func(context.Context, templates.Value) (templates.Value, error) { return templates.Null(), nil }},
		{Name: "failure", Apply: func(context.Context, templates.Value) (templates.Value, error) {
			return templates.Value{}, callbackDetail
		}},
		{Name: "shared", Parameters: []templates.TagParameter{value}, Apply: prefixed("tag ")},
	}
	shared := templates.Filter{Name: "shared", Apply: func(_ context.Context, input templates.Value, _ ...templates.Value) (templates.Value, error) {
		s, _ := input.AsString()
		return templates.String("filter " + s), nil
	}}
	return []templates.Library{{Name: "display.tags", Tags: tags, Filters: []templates.Filter{shared}},
		{Name: "alternatives", Tags: []templates.SimpleTag{{Name: "shared", Parameters: []templates.TagParameter{value}, Apply: prefixed("other ")}}}}
}

func TestSimpleTagsMatchDjangoRendering(t *testing.T) {
	f, err := os.Open("testdata/simple-tags-django61.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := json.NewDecoder(f)
	decoder.UseNumber()
	var fixture struct {
		Inputs map[string]any
		Cases  map[string]struct {
			Files        map[string]string
			Output       *string
			Phase, Error string
		}
	}
	if err := decoder.Decode(&fixture); err != nil {
		t.Fatal(err)
	}
	inputs := make(map[string]templates.Value)
	for k, v := range fixture.Inputs {
		inputs[k] = defaultFixtureValue(t, v)
	}
	trusted, ok := inputs["trusted"].AsString()
	if !ok {
		t.Fatal("reference lacks trusted input")
	}
	inputs["trusted"] = templates.TrustedHTML(trusted)
	values := contextOf(t, inputs)
	for _, name := range slices.Sorted(maps.Keys(fixture.Cases)) {
		t.Run(name, func(t *testing.T) {
			sample := fixture.Cases[name]
			files := make(fstest.MapFS, len(sample.Files))
			for file, text := range sample.Files {
				files[file] = &fstest.MapFile{Data: []byte(text)}
			}
			engine, err := templates.New(files, templates.Config{Libraries: tagFixture()})
			var located *templates.Error
			phase := sample.Phase
			switch name {
			case "required_missing", "duplicate_position":
				if sample.Error != "TypeError" || phase != "render" {
					t.Fatal("changed reference argument error")
				}
				phase = "parse"
			case "unloaded_include":
				if sample.Error != "TemplateSyntaxError" || phase != "render" {
					t.Fatal("changed reference include error")
				}
				phase = "parse"
			}
			if phase == "parse" {
				if engine != nil || !errors.As(err, &located) || located.Phase != phase || files[located.Template] == nil || located.Line < 1 || located.Column < 1 {
					t.Fatalf("expected a located parse error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			body, err := engine.Render(t.Context(), "page", values, templates.Capabilities{})
			if phase == "render" {
				code := "evaluation_failed"
				switch sample.Error {
				case "ValueError":
					code = "tag_failed"
					if !errors.Is(err, callbackDetail) || strings.Contains(err.Error(), callbackDetail.Error()) {
						t.Fatalf("callback error %v", err)
					}
				case "VariableDoesNotExist":
				default:
					t.Fatalf("unexpected reference error %q", sample.Error)
				}
				if body != nil || !errors.As(err, &located) || located.Code != code || located.Phase != phase || located.Template != "page" || located.Line < 1 || located.Column < 1 {
					t.Fatalf("got %q, %v", body, err)
				}
				return
			}
			if sample.Output == nil {
				t.Fatal("reference output missing")
			}
			want := *sample.Output
			switch name {
			case "literal_markup":
				want = html.EscapeString(want)
			case "direct_null":
				if want != "None" {
					t.Fatalf("changed reference null %q", want)
				}
				want = ""
			}
			if err != nil || string(body) != want {
				t.Fatalf("got %q, %v; want %q", body, err, want)
			}
			marker, _ := values.Get("marker")
			if s, ok := marker.AsString(); !ok || s != "outer" {
				t.Fatalf("render modified shared input %v", marker)
			}
		})
	}
}

func TestSimpleTagDeclarationsAndScope(t *testing.T) {
	constant := func(_ context.Context, _ templates.Value) (templates.Value, error) {
		return templates.String("original"), nil
	}
	named := func(params ...templates.TagParameter) templates.SimpleTag {
		return templates.SimpleTag{Name: "show", Parameters: params, Apply: constant}
	}
	valid := named(templates.TagParameter{Name: "v"})
	fs := fstest.MapFS{"page": &fstest.MapFile{Data: []byte("{% load app %}{% show input as old %}{{ old }}:{{ input }}")}}
	for _, tc := range []struct {
		name  string
		tags  []templates.SimpleTag
		limit int
	}{
		{"missing_callback", []templates.SimpleTag{{Name: "show"}}, 0},
		{"invalid_name", []templates.SimpleTag{{Name: "not.a.tag", Apply: constant}}, 0},
		{"duplicate_tag", []templates.SimpleTag{valid, valid}, 0},
		{"private_parameter", []templates.SimpleTag{named(templates.TagParameter{Name: "_x"})}, 0},
		{"duplicate_parameter", []templates.SimpleTag{named(templates.TagParameter{Name: "v"}, templates.TagParameter{Name: "v"})}, 0},
		{"required_after_optional", []templates.SimpleTag{named(templates.TagParameter{Name: "a", Optional: true}, templates.TagParameter{Name: "b"})}, 0},
		{"positional_after_keyword_only", []templates.SimpleTag{named(templates.TagParameter{Name: "a", KeywordOnly: true}, templates.TagParameter{Name: "b"})}, 0},
		{"url_capability", []templates.SimpleTag{{Name: "url", Apply: constant}}, 0},
		{"csrf_capability", []templates.SimpleTag{{Name: "csrf_token", Apply: constant}}, 0},
		{"parameter_budget", []templates.SimpleTag{valid}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, err := templates.New(fs, templates.Config{Libraries: []templates.Library{{Name: "app", Tags: tc.tags}}, Limits: templates.Limits{MaxLibraryEntries: tc.limit}})
			var located *templates.Error
			if e != nil || !errors.As(err, &located) || located.Code != "invalid_libraries" {
				t.Fatalf("accepted invalid registry %v", err)
			}
		})
	}
	t.Run("snapshot_and_concurrent_requests", func(t *testing.T) {
		lib := templates.Library{Name: "app", Tags: []templates.SimpleTag{valid}}
		e, err := templates.New(fs, templates.Config{Libraries: []templates.Library{lib}})
		if err != nil {
			t.Fatal(err)
		}
		lib.Tags[0].Parameters[0].Name = "renamed"
		lib.Tags[0].Apply = nil
		var wg sync.WaitGroup
		for _, input := range []string{"first", "second", "third", "fourth"} {
			wg.Go(func() {
				v := contextOf(t, map[string]templates.Value{"input": templates.String(input)})
				b, err := e.Render(t.Context(), "page", v, templates.Capabilities{})
				if err != nil || string(b) != "original:"+input {
					t.Errorf("render %q, %v", b, err)
				}
				if _, ok := v.Get("old"); ok {
					t.Error("assignment escaped request scope")
				}
			})
		}
		wg.Wait()
	})
	for _, tc := range []struct {
		name, body string
		limits     templates.Limits
		code       string
	}{
		{"private_assignment", "{% load app %}{% show input as _saved %}", templates.Limits{}, "invalid_tag_arguments"},
		{"arguments_charge_parse_nodes", "{% load show from app %}{% show input %}", templates.Limits{MaxParseNodes: 3}, "parse_nodes_exceeded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, err := templates.New(fstest.MapFS{"page": &fstest.MapFile{Data: []byte(tc.body)}}, templates.Config{Libraries: []templates.Library{{Name: "app", Tags: []templates.SimpleTag{named(templates.TagParameter{Name: "v"})}}}, Limits: tc.limits})
			var located *templates.Error
			if e != nil || !errors.As(err, &located) || located.Code != tc.code {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestSimpleTagCallbackBoundary(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	for _, tc := range []struct {
		name   string
		apply  templates.TagFunc
		limits templates.Limits
		code   string
		cause  error
	}{
		{"private_error", func(context.Context, templates.Value) (templates.Value, error) {
			return templates.Value{}, callbackDetail
		}, templates.Limits{}, "tag_failed", callbackDetail},
		{"private_panic", func(context.Context, templates.Value) (templates.Value, error) { panic(callbackDetail) }, templates.Limits{}, "tag_panicked", nil},
		{"hidden_result_bytes", func(context.Context, templates.Value) (templates.Value, error) {
			return templates.List(templates.String(strings.Repeat("x", 80))), nil
		}, templates.Limits{MaxOutputBytes: 24}, "output_exceeded", nil},
		{"hidden_result_depth", func(context.Context, templates.Value) (templates.Value, error) {
			return templates.List(templates.List(templates.String("x"))), nil
		}, templates.Limits{MaxContextDepth: 1}, "invalid_tag_result", nil},
		{"cancel_and_error", func(context.Context, templates.Value) (templates.Value, error) {
			cancel()
			return templates.Value{}, callbackDetail
		}, templates.Limits{}, "context_canceled", callbackDetail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEngine(t, map[string]string{"page": "before{% load app %}{% show as saved %}after"}, templates.Config{Libraries: []templates.Library{{Name: "app", Tags: []templates.SimpleTag{{Name: "show", Apply: tc.apply}}}}, Limits: tc.limits})
			b, err := e.Render(ctx, "page", templates.Context{}, templates.Capabilities{})
			var located *templates.Error
			if b != nil || !errors.As(err, &located) || located.Code != tc.code || located.Line != 1 || located.Column != 21 || strings.Contains(err.Error(), callbackDetail.Error()) || tc.cause != nil && !errors.Is(err, tc.cause) {
				t.Fatalf("body=%q error=%v", b, err)
			}
			if tc.code == "context_canceled" && !errors.Is(err, context.Canceled) {
				t.Fatal("lost context cancellation")
			}
		})
	}
	t.Run("retained_nested_loop_arguments", func(t *testing.T) {
		var snapshots []templates.Value
		tag := templates.SimpleTag{Name: "save", Parameters: []templates.TagParameter{{Name: "row"}}, Apply: func(_ context.Context, args templates.Value) (templates.Value, error) {
			snapshots = append(snapshots, args)
			return templates.Null(), nil
		}}
		e := newEngine(t, map[string]string{"page": "{% load app %}{% for x in rows %}{% for y in rows %}{% save forloop %}{% endfor %}{% endfor %}"}, templates.Config{Libraries: []templates.Library{{Name: "app", Tags: []templates.SimpleTag{tag}}}})
		values := contextOf(t, map[string]templates.Value{"rows": templates.List(templates.Integer(1), templates.Integer(2))})
		if body, err := e.Render(t.Context(), "page", values, templates.Capabilities{}); err != nil || len(body) != 0 || len(snapshots) != 4 {
			t.Fatalf("render %q, %v, %d snapshots", body, err, len(snapshots))
		}
		for i, s := range snapshots {
			row, _ := s.Member("row")
			counter, _ := row.Member("counter")
			parent, _ := row.Member("parentloop")
			outer, _ := parent.Member("counter")
			x, _ := counter.AsInteger()
			y, _ := outer.AsInteger()
			if x != int64(i%2+1) || y != int64(i/2+1) {
				t.Fatalf("snapshot %d has %d/%d", i, x, y)
			}
		}
	})
}
