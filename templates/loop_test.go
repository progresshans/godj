package templates_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"github.com/progresshans/godj/templates"
)

func TestListLoopMatchesDjangoRendering(t *testing.T) {
	raw, err := os.ReadFile("testdata/for-loops-django61.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Values struct {
			Words  []string
			Groups [][]string
			Root   string
		}
		Partial string
		Cases   []struct {
			Name    string
			Source  string
			HasRoot bool `json:"has_root"`
			Output  *string
			Error   string
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil {
		t.Fatal(err)
	}
	list := func(words []string) templates.Value {
		values := make([]templates.Value, len(words))
		for i, word := range words {
			values[i] = templates.String(word)
		}
		return templates.List(values...)
	}
	groups := make([]templates.Value, len(reference.Values.Groups))
	for i, group := range reference.Values.Groups {
		groups[i] = list(group)
	}
	if reference.Partial == "" || len(reference.Cases) == 0 {
		t.Fatal("missing Django loop observations")
	}
	for _, observed := range reference.Cases {
		t.Run(observed.Name, func(t *testing.T) {
			files := fstest.MapFS{
				"page":    &fstest.MapFile{Data: []byte(observed.Source)},
				"partial": &fstest.MapFile{Data: []byte(reference.Partial)},
			}
			engine, err := templates.New(files, templates.Config{})
			if observed.Error != "" {
				var failure *templates.Error
				if observed.Error != "TemplateSyntaxError" || observed.Output != nil || !errors.As(err, &failure) ||
					failure.Code != "invalid_for" || failure.Template != "page" || failure.Line != 1 || failure.Column != 1 {
					t.Fatalf("expected a located loop syntax error, got %v", err)
				}
				return
			}
			if err != nil || observed.Output == nil {
				t.Fatalf("expected a renderable loop, got %v", err)
			}
			words := list(reference.Values.Words)
			values := map[string]templates.Value{"words": words, "groups": templates.List(groups...), "reversed": words}
			if observed.HasRoot {
				values["forloop"] = templates.String(reference.Values.Root)
			}
			got, err := engine.Render(t.Context(), "page", contextOf(t, values), templates.Capabilities{})
			if err != nil || string(got) != *observed.Output {
				t.Fatalf("rendered %q, %v; Django rendered %q", got, err, *observed.Output)
			}
		})
	}
}

func TestReversedLoopRetainsRenderLimits(t *testing.T) {
	engine := newEngine(t, map[string]string{"page": "before{% for entry in words reversed %}{{ entry }}{% endfor %}"},
		templates.Config{Limits: templates.Limits{MaxLoopItems: 1}})
	values := contextOf(t, map[string]templates.Value{"words": templates.List(templates.String("one"), templates.String("two"))})
	got, err := engine.Render(t.Context(), "page", values, templates.Capabilities{})
	var limit *templates.Error
	if got != nil || !errors.As(err, &limit) || limit.Code != "loop_items_exceeded" {
		t.Fatalf("reversed loop exceeded its budget: %q, %v", got, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got, err := engine.Render(ctx, "page", values, templates.Capabilities{}); got != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled render: %q, %v", got, err)
	}
}

func TestRenderReportsNestedValuePathBeforeWriting(t *testing.T) {
	rows := make([]templates.Value, 12)
	rows[11] = objectOf(t, map[string]templates.Value{"labels": templates.List(templates.String("ok"), templates.String("bad\x00text"))})
	values := contextOf(t, map[string]templates.Value{"rows": templates.List(rows...)})
	for _, tc := range []struct {
		name  string
		depth int
		path  string
		code  string
	}{
		{"text", 4, "rows.11.labels.1", "invalid_text"},
		{"depth", 2, "rows.11.labels", "context_depth_exceeded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := newEngine(t, map[string]string{"page": "prefix"}, templates.Config{Limits: templates.Limits{MaxContextDepth: tc.depth}})
			got, err := engine.Render(t.Context(), "page", values, templates.Capabilities{})
			var render *templates.Error
			var field *templates.ValueError
			if got != nil || !errors.As(err, &render) || render.Code != "invalid_context" ||
				!errors.As(err, &field) || field.Code != tc.code || field.Path != tc.path {
				t.Fatalf("render returned %q, %v; expected %s at %s", got, err, tc.code, tc.path)
			}
		})
	}
}

type cancelAfterContextChecks struct {
	context.Context
	cancel context.CancelFunc
	calls  atomic.Int32
	at     int32
}

func (c *cancelAfterContextChecks) Err() error {
	if c.calls.Add(1) == c.at {
		c.cancel()
	}
	return c.Context.Err()
}

func TestRenderObservesCancellationDuringValueValidation(t *testing.T) {
	engine := newEngine(t, map[string]string{"page": "prefix"}, templates.Config{})
	rows := make([]templates.Value, 512)
	rows[len(rows)-1] = templates.String("invalid\x00")
	for _, tc := range []struct {
		name    string
		value   templates.Value
		already bool
	}{
		{"before_traversal", templates.List(rows...), true},
		{"within_list", templates.List(rows...), false},
		{"within_text", templates.String(strings.Repeat("a", 1<<20) + "\x00"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc.already {
				cancel()
			}
			probe := &cancelAfterContextChecks{Context: ctx, cancel: cancel, at: 4}
			got, err := engine.Render(probe, "page", contextOf(t, map[string]templates.Value{"input": tc.value}), templates.Capabilities{})
			var failure *templates.Error
			if got != nil || !errors.Is(err, context.Canceled) || !errors.As(err, &failure) || failure.Code != "context_canceled" {
				t.Fatalf("cancellation during input validation returned %q, %v", got, err)
			}
		})
	}
	t.Run("deadline", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 0)
		defer cancel()
		got, err := engine.Render(ctx, "page", contextOf(t, map[string]templates.Value{"rows": templates.List(rows...)}), templates.Capabilities{})
		if got != nil || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expired deadline returned %q, %v", got, err)
		}
	})
}

func TestLargeTemplateValuesKeepUTF8AndErrorPaths(t *testing.T) {
	engine := newEngine(t, map[string]string{"page": "valid"}, templates.Config{})
	for _, ctx := range []context.Context{t.Context(), context.Background()} {
		checkLargeTemplateValues(t, engine, ctx)
	}
}

func checkLargeTemplateValues(t *testing.T, engine *templates.Engine, ctx context.Context) {
	t.Helper()
	for offset := 1; offset <= 3; offset++ {
		text := strings.Repeat("a", (64<<10)-offset) + "📚" + strings.Repeat("b", 64<<10)
		for _, tail := range []string{"", "\x00", "\xf0\x9f"} {
			got, err := engine.Render(ctx, "page", contextOf(t, map[string]templates.Value{"entry": templates.String(text + tail)}), templates.Capabilities{})
			if tail == "" {
				if string(got) != "valid" || err != nil {
					t.Fatalf("valid split rune at offset %d: %q, %v", offset, got, err)
				}
			} else {
				var field *templates.ValueError
				if got != nil || !errors.As(err, &field) || field.Path != "entry" || field.Code != "invalid_text" {
					t.Fatalf("invalid suffix at offset %d: %q, %v", offset, got, err)
				}
			}
		}
	}
}
