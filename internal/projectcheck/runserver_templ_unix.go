//go:build darwin || linux

package projectcheck

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/a-h/templ"
	"github.com/a-h/templ/generator"
	"github.com/a-h/templ/parser/v2"
	templruntime "github.com/a-h/templ/runtime"
)

// Each admitted process owns its generated code and literal files until all
// its requests finish. A rejected candidate cannot overwrite the active view.
type developmentViews struct {
	sourceRoot, codeRoot, textRoot, overlay string
	core                                    [sha256.Size]byte
	pages                                   map[string]developmentPage
}
type developmentPage struct {
	source [sha256.Size]byte
	output generator.GeneratorOutput
	text   string
}

func compileView(root, path string, content []byte) (generator.GeneratorOutput, []byte, error) {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return generator.GeneratorOutput{}, nil, err
	}
	tree, err := parser.ParseString(string(content))
	if err != nil {
		return generator.GeneratorOutput{}, nil, fmt.Errorf("%s: %w", rel, err)
	}
	var code bytes.Buffer
	output, err := generator.Generate(tree, &code, generator.WithVersion(templ.Version()), generator.WithFileName(filepath.ToSlash(rel)))
	if err != nil {
		return output, nil, fmt.Errorf("%s: %w", rel, err)
	}
	formatted, err := format.Source(code.Bytes())
	if err != nil {
		return output, nil, fmt.Errorf("%s: %w", rel, err)
	}
	return output, formatted, nil
}

func prepareDevelopmentViews(ctx context.Context, source *runserverSource, workspace string) (*developmentViews, error) {
	v := &developmentViews{sourceRoot: source.root, codeRoot: filepath.Join(workspace, "templ-source"), textRoot: filepath.Join(workspace, "templ-text"), overlay: filepath.Join(workspace, "templ-overlay.json"), pages: map[string]developmentPage{}}
	if err := os.Mkdir(v.textRoot, 0700); err != nil {
		return nil, err
	}
	replacements := map[string]string{}
	names := make([]string, 0, len(source.components))
	for name := range source.components {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		content := source.components[name]
		output, code, err := compileView(source.root, name, content)
		if err != nil {
			return nil, err
		}
		rel, err := filepath.Rel(source.root, name)
		if err != nil {
			return nil, err
		}
		staged := filepath.Join(v.codeRoot, rel)
		if err := os.MkdirAll(filepath.Dir(staged), 0700); err != nil {
			return nil, err
		}
		if err := os.WriteFile(staged, content, 0600); err != nil {
			return nil, err
		}
		target := strings.TrimSuffix(staged, ".templ") + "_templ.go"
		// The templ runtime locates the active generation's text using the
		// caller filename. The production checkout stays untouched.
		if strings.ContainsAny(target, "\r\n") {
			return nil, fmt.Errorf("invalid templ source path")
		}
		code = append([]byte("//line "+target+":1\n"), code...)
		// cmd/go maps the physical overlay input back to its logical source
		// name. Keep a distinct existing anchor for templ's runtime.Caller.
		if err := os.WriteFile(target, nil, 0600); err != nil {
			return nil, err
		}
		compiled := target + ".build.go"
		if err := os.WriteFile(compiled, code, 0600); err != nil {
			return nil, err
		}
		replacements[strings.TrimSuffix(name, ".templ")+"_templ.go"] = compiled
		text := filepath.Join(v.textRoot, filepath.Base(templruntime.GetDevModeTextFileName(staged)))
		if err := os.WriteFile(text, []byte(strings.Join(output.Literals, "\n")), 0600); err != nil {
			return nil, err
		}
		v.pages[name] = developmentPage{sha256.Sum256(content), output, text}
	}
	document, err := json.Marshal(struct{ Replace map[string]string }{replacements})
	if err != nil {
		return nil, err
	}
	return v, os.WriteFile(v.overlay, document, 0600)
}

func (v *developmentViews) environment(base []string) []string {
	values := environmentValues(base)
	values["TEMPL_DEV_MODE"] = "true"
	values["TEMPL_DEV_MODE_ROOT"] = v.textRoot
	values["TEMPL_DEV_MODE_WATCH_ROOT"] = v.codeRoot
	return sortedEnvironment(values)
}
func (v *developmentViews) matches(s *runserverSource) bool {
	if len(s.components) != len(v.pages) {
		return false
	}
	for name, data := range s.components {
		p, ok := v.pages[name]
		if !ok || p.source != sha256.Sum256(data) {
			return false
		}
	}
	return true
}
func (v *developmentViews) refresh(ctx context.Context, s *runserverSource) bool {
	if s.coreDigest != v.core || len(s.components) != len(v.pages) {
		return false
	}
	updates := map[string]developmentPage{}
	for name, data := range s.components {
		if ctx.Err() != nil {
			return false
		}
		p, found := v.pages[name]
		if !found {
			return false
		}
		digest := sha256.Sum256(data)
		if digest == p.source {
			continue
		}
		output, _, err := compileView(s.root, name, data)
		if err != nil || generator.HasGoChanged(p.output, output) {
			return false
		}
		updates[name] = developmentPage{digest, output, p.text}
	}
	// Change one component atomically. Multi-file edits use candidate
	// publication so a request cannot observe a partially updated set.
	if len(updates) != 1 {
		return false
	}
	for name, p := range updates {
		if err := os.WriteFile(p.text+".next", []byte(strings.Join(p.output.Literals, "\n")), 0600); err != nil {
			return false
		}
		if err := os.Rename(p.text+".next", p.text); err != nil {
			return false
		}
		v.pages[name] = p
	}
	return true
}
