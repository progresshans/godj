package helpdesk

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"github.com/progresshans/godj/templates"
)

type countedPageSource struct {
	fs.FS
	reads atomic.Int64
}

func (source *countedPageSource) Open(name string) (fs.File, error) {
	if name == "editor_templates/page.html" {
		source.reads.Add(1)
	}
	return source.FS.Open(name)
}

type requestPageToken string

func (token requestPageToken) Token(context.Context) (string, error) { return string(token), nil }

func TestHelpdeskPageTemplateLifetime(t *testing.T) {
	const path = "editor_templates/page.html"
	t.Run("concurrent_profiles_and_request_values", func(t *testing.T) {
		source := &countedPageSource{FS: fstest.MapFS{path: {Data: []byte(`{{ label }} {% csrf_token %}`)}}}
		pages := newPageEngines(source)
		if source.reads.Load() != 0 {
			t.Fatal("application construction read a page")
		}
		var results [12]*templates.Engine
		var wait sync.WaitGroup
		ready := make(chan struct{})
		for i := range results {
			wait.Go(func() {
				<-ready
				load := pages.standard.load
				if i%2 == 1 {
					load = pages.editor.load
				}
				engine, err := load()
				if err != nil {
					t.Error(err)
					return
				}
				results[i] = engine
				label, token := fmt.Sprintf("row-%d", i), fmt.Sprintf("token-%d", i)
				values, err := templates.NewContext(map[string]templates.Value{"label": templates.String(label)})
				if err != nil {
					t.Error(err)
					return
				}
				got, err := engine.Render(t.Context(), "page.html", values, templates.Capabilities{CSRF: requestPageToken(token)})
				want := label + ` <input type="hidden" name="csrfmiddlewaretoken" value="` + token + `">`
				if err != nil || string(got) != want {
					t.Errorf("render %d produced %q, %v", i, got, err)
				}
			})
		}
		close(ready)
		wait.Wait()
		if source.reads.Load() != 2 || results[0] == results[1] {
			t.Fatalf("two profiles read the page %d times", source.reads.Load())
		}
		for i, engine := range results {
			if engine == nil || engine != results[i%2] {
				t.Fatalf("request %d received a different engine for its profile", i)
			}
		}
	})

	t.Run("editor_and_standard_limits", func(t *testing.T) {
		pages := newPageEngines(fstest.MapFS{path: {Data: []byte(`{{ body }}{% for row in rows %}.{% endfor %}`)}})
		standard, err := pages.standard.load()
		if err != nil {
			t.Fatal(err)
		}
		editor, err := pages.editor.load()
		if err != nil {
			t.Fatal(err)
		}
		limits := templates.DefaultLimits()
		for _, tc := range []struct {
			key    string
			input  templates.Value
			code   string
			length int
		}{
			{"body", templates.String(strings.Repeat("a", limits.MaxOutputBytes+1)), "output_exceeded", limits.MaxOutputBytes + 1},
			{"rows", templates.List(make([]templates.Value, limits.MaxLoopItems+1)...), "loop_items_exceeded", limits.MaxLoopItems + 1},
		} {
			values, err := templates.NewContext(map[string]templates.Value{tc.key: tc.input})
			if err != nil {
				t.Fatal(err)
			}
			got, err := standard.Render(t.Context(), "page.html", values, templates.Capabilities{})
			var failure *templates.Error
			if got != nil || !errors.As(err, &failure) || failure.Code != tc.code {
				t.Fatalf("standard %s produced %d bytes, %v", tc.key, len(got), err)
			}
			got, err = editor.Render(t.Context(), "page.html", values, templates.Capabilities{})
			if err != nil || len(got) != tc.length {
				t.Fatalf("editor %s produced %d bytes, %v", tc.key, len(got), err)
			}
		}
	})

	t.Run("failed_source_and_new_application", func(t *testing.T) {
		files := fstest.MapFS{path: {Data: []byte("first")}}
		source := &countedPageSource{FS: files}
		first, err := newPageEngines(source).standard.load()
		if err != nil {
			t.Fatal(err)
		}
		files[path] = &fstest.MapFile{Data: []byte("{% invalid %}")}
		broken := newPageEngines(source)
		engine, err := broken.standard.load()
		var failure *templates.Error
		if engine != nil || !errors.As(err, &failure) || failure.Template != "page.html" || failure.Line != 1 {
			t.Fatalf("expected a located startup error, got %v", err)
		}
		files[path] = &fstest.MapFile{Data: []byte("second")}
		second, err := broken.standard.load()
		if err != nil {
			t.Fatal(err)
		}
		if first == second {
			t.Fatal("applications with different sources shared their compiled engines")
		}
		for engine, want := range map[*templates.Engine]string{first: "first", second: "second"} {
			got, err := engine.Render(t.Context(), "page.html", templates.Context{}, templates.Capabilities{})
			if err != nil || string(got) != want {
				t.Fatalf("snapshot rendered %q, %v", got, err)
			}
		}
		if source.reads.Load() != 3 {
			t.Fatalf("the initial, failed and repaired compilations read the source %d times", source.reads.Load())
		}
	})
}
