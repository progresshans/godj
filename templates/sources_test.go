package templates_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/progresshans/godj/templates"
)

func loaderFiles(files map[string]string) fstest.MapFS {
	source := fstest.MapFS{}
	for name, text := range files {
		source[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return source
}

func TestOrderedSourcesMatchDjango(t *testing.T) {
	raw, err := os.ReadFile("testdata/sources-django61.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Cases map[string]struct {
			Target  string
			Sources []map[string]string
			Output  *string
			Error   string
			Origin  int
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil {
		t.Fatal(err)
	}
	for _, name := range slices.Sorted(maps.Keys(reference.Cases)) {
		t.Run(name, func(t *testing.T) {
			sample := reference.Cases[name]
			layers := make([]fs.FS, len(sample.Sources))
			for n, contents := range sample.Sources {
				layers[n] = loaderFiles(contents)
			}
			e, err := templates.New(layers[0], templates.Config{Fallbacks: layers[1:]})
			var out []byte
			if err == nil {
				out, err = e.Render(t.Context(), sample.Target, contextOf(t, map[string]templates.Value{"label": templates.String("R&D")}), templates.Capabilities{})
			}
			var phase, code string
			var source, line, column int
			switch name {
			case "invalid_first":
				if sample.Error != "TemplateSyntaxError" {
					t.Fatal(sample)
				}
				phase, code, source, line, column = "parse", "unknown_tag", 1, 2, 1
			case "missing_include":
				if sample.Error != "TemplateDoesNotExist" {
					t.Fatal(sample)
				}
				phase, code, source, line, column = "link", "missing_template", sample.Origin, 1, 7
			case "missing_name":
				if sample.Error != "TemplateDoesNotExist" {
					t.Fatal(sample)
				}
				phase, code = "render", "unknown_template"
			case "same_name_parent":
				if sample.Output == nil || *sample.Output != "[R&amp;D]" {
					t.Fatal(sample)
				}
				// Static GoDj references resolve in the public namespace.
				phase, code, source, line, column = "link", "template_cycle", sample.Origin, 1, 1
			default:
				if err != nil || sample.Error != "" || sample.Output == nil || string(out) != *sample.Output {
					t.Fatalf("rendered %q, %v; reference %#v", out, err, sample)
				}
				return
			}
			var problem *templates.Error
			if !errors.As(err, &problem) || problem.Phase != phase || problem.Code != code || problem.Source != source ||
				problem.Template != sample.Target || problem.Line != line || problem.Column != column || out != nil || (e == nil) != (phase != "render") {
				t.Fatalf("unexpected %q, %v (%#v)", out, err, problem)
			}
		})
	}
}

type rejectReadFS struct {
	fs.FS
	name string
}

func (s rejectReadFS) Open(name string) (fs.File, error) {
	if name == s.name {
		return nil, fs.ErrPermission
	}
	return s.FS.Open(name)
}

func TestOrderedSourcesAreBounded(t *testing.T) {
	defaults := loaderFiles(map[string]string{"views/home": "a", "views/title": "long shadowed text"})
	primary := loaderFiles(map[string]string{"views/title": "b"})
	files := rejectReadFS{FS: defaults, name: "views/title"}
	e, err := templates.New(primary, templates.Config{Root: "views", Fallbacks: []fs.FS{files},
		Limits: templates.Limits{MaxSources: 2, MaxTemplates: 2, MaxTemplateBytes: 1, MaxTotalBytes: 2, MaxParseNodes: 2}})
	if err != nil || !slices.Equal(e.Names(), []string{"home", "title"}) {
		t.Fatal(e, err)
	}
	for _, tc := range []struct {
		name     string
		primary  fs.FS
		root     string
		fallback fs.FS
		limits   templates.Limits
		code     string
		source   int
	}{
		{"source_count", primary, "views", defaults, templates.Limits{MaxSources: 1}, "source_count_exceeded", 0},
		{"nil_fallback", primary, "views", nil, templates.Limits{}, "nil_filesystem", 2},
		{"unusable_driver", primary, "views", (*fstest.MapFS)(nil), templates.Limits{}, "source_panicked", 2},
		{"missing_root", primary, "views", loaderFiles(map[string]string{"other": "x"}), templates.Limits{}, "walk", 2},
		{"selected_read_error", files, "views", primary, templates.Limits{}, "open", 1},
		{"unique_count", primary, "views", defaults, templates.Limits{MaxTemplates: 1}, "template_count_exceeded", 2},
		{"source_bytes", primary, "views", defaults, templates.Limits{MaxTotalBytes: 1}, "total_source_exceeded", 2},
		{"parse_nodes", primary, "views", defaults, templates.Limits{MaxParseNodes: 1}, "parse_nodes_exceeded", 2},
		{"selected_file_size", loaderFiles(nil), ".", loaderFiles(map[string]string{"title": "large"}), templates.Limits{MaxTemplateBytes: 2}, "template_source_exceeded", 2},
		{"unsupported_file", loaderFiles(nil), ".", fstest.MapFS{"name": &fstest.MapFile{Mode: fs.ModeNamedPipe}}, templates.Limits{}, "unsupported_file", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := templates.New(tc.primary, templates.Config{Root: tc.root, Fallbacks: []fs.FS{tc.fallback}, Limits: tc.limits})
			var problem *templates.Error
			if got != nil || !errors.As(err, &problem) || problem.Code != tc.code || problem.Source != tc.source {
				t.Fatalf("unexpected result %v, %#v", err, problem)
			}
			if tc.name == "selected_read_error" && !errors.Is(err, fs.ErrPermission) {
				t.Fatal("source read error lost its cause", err)
			}
		})
	}
}

func TestOrderedSourcesKeepPublishedEngines(t *testing.T) {
	primary := loaderFiles(map[string]string{"part": "old {{ value }}"})
	shared := loaderFiles(map[string]string{"page": `{% include "part" %}`, "part": "shared"})
	config := templates.Config{Fallbacks: []fs.FS{shared}}
	older, err := templates.New(primary, config)
	if err != nil {
		t.Fatal(err)
	}
	primary["part"].Data = []byte("line one\n{% invalid %}")
	if bad, err := templates.New(primary, config); bad != nil || err == nil {
		t.Fatal("invalid project template was replaced with its fallback")
	}
	primary["part"].Data = []byte("new {{ value }}")
	newer, err := templates.New(primary, config)
	if err != nil {
		t.Fatal(err)
	}
	delete(primary, "part")
	delete(shared, "page")
	config.Fallbacks[0] = nil
	for i := range 6 {
		t.Run(fmt.Sprintf("request_%d", i), func(t *testing.T) {
			t.Parallel()
			values := contextOf(t, map[string]templates.Value{"value": templates.String(fmt.Sprintf("R&D %d", i))})
			for _, pair := range []struct {
				engine *templates.Engine
				prefix string
			}{{older, "old"}, {newer, "new"}} {
				got, err := pair.engine.Render(t.Context(), "page", values, templates.Capabilities{})
				if err != nil || string(got) != fmt.Sprintf("%s R&amp;D %d", pair.prefix, i) {
					t.Fatalf("got %q, %v", got, err)
				}
			}
		})
	}
}

func TestOrderedSourcesDiagnoseIncludedFile(t *testing.T) {
	e, err := templates.New(loaderFiles(map[string]string{"page": `prefix{% include "part" %}`}), templates.Config{Fallbacks: []fs.FS{loaderFiles(map[string]string{"part": "first\n{{ value }}"})}})
	if err != nil {
		t.Fatal(err)
	}
	out, err := e.Render(t.Context(), "page", contextOf(t, map[string]templates.Value{"value": templates.List(templates.String("x"))}), templates.Capabilities{})
	var problem *templates.Error
	if out != nil || !errors.As(err, &problem) || problem.Code != "unrenderable_value" || problem.Source != 2 || problem.Template != "part" || problem.Line != 2 || problem.Column != 1 {
		t.Fatalf("got %q, %#v", out, problem)
	}
}
