//go:build darwin || linux

package projectcheck

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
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
	sourceBytes                             uint64
}
type developmentPage struct {
	source   [sha256.Size]byte
	output   generator.GeneratorOutput
	text     string
	compiled string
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
	if _, err := v.expand(ctx, source); err != nil {
		return nil, err
	}
	return v, nil
}

// Keep generated inputs across discovery rounds: an authored view may import
// another package whose checked-in Go has not picked up its own new imports.
func (v *developmentViews) expand(ctx context.Context, source *runserverSource) (bool, error) {
	previous := len(v.pages)
	limits := defaultMakemigrationsBuildInputLimits()
	names := make([]string, 0, len(source.components))
	for name := range source.components {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		content := source.components[name]
		digest := sha256.Sum256(content)
		if page, staged := v.pages[name]; staged {
			if page.source != digest {
				return false, errRunserverSource
			}
			continue
		}
		if len(v.pages) >= limits.memberCount || uint64(len(content)) > limits.documentBytes-v.sourceBytes {
			return false, errors.New("templ dependency inventory exceeds the development source limit")
		}
		output, code, err := compileView(source.root, name, content)
		if err != nil {
			return false, err
		}
		rel, err := filepath.Rel(source.root, name)
		if err != nil {
			return false, err
		}
		staged := filepath.Join(v.codeRoot, rel)
		if err := os.MkdirAll(filepath.Dir(staged), 0700); err != nil {
			return false, err
		}
		if err := os.WriteFile(staged, content, 0600); err != nil {
			return false, err
		}
		target := strings.TrimSuffix(staged, ".templ") + "_templ.go"
		// The templ runtime locates the active generation's text using the
		// caller filename. The production checkout stays untouched.
		if strings.ContainsAny(target, "\r\n") {
			return false, fmt.Errorf("invalid templ source path")
		}
		code = append([]byte("//line "+target+":1\n"), code...)
		// cmd/go maps the physical overlay input back to its logical source
		// name. Keep a distinct existing anchor for templ's runtime.Caller.
		if err := os.WriteFile(target, nil, 0600); err != nil {
			return false, err
		}
		compiled := target + ".build.go"
		if err := os.WriteFile(compiled, code, 0600); err != nil {
			return false, err
		}
		text := filepath.Join(v.textRoot, filepath.Base(templruntime.GetDevModeTextFileName(staged)))
		if err := os.WriteFile(text, []byte(strings.Join(output.Literals, "\n")), 0600); err != nil {
			return false, err
		}
		v.pages[name] = developmentPage{source: digest, output: output, text: text, compiled: compiled}
		v.sourceBytes += uint64(len(content))
	}
	grew := len(v.pages) > previous
	if !grew {
		// Every reachable view is staged. A removed import must stop contributing
		// to the active overlay and to literal-only refresh decisions.
		for name := range v.pages {
			if _, active := source.components[name]; !active {
				delete(v.pages, name)
			}
		}
	}
	replacements := make(map[string]string, len(v.pages))
	for name, page := range v.pages {
		replacements[strings.TrimSuffix(name, ".templ")+"_templ.go"] = page.compiled
	}
	document, err := json.Marshal(struct{ Replace map[string]string }{replacements})
	if err != nil {
		return false, err
	}
	return grew, os.WriteFile(v.overlay, document, 0600)
}

func prepareRunserverViews(input RunServerInvocation, prepared *preparedProjectRuntime, report *RunServerReport) *RunServerFailure {
	reject := func(err error) *RunServerFailure {
		if terminal := runserverBarrier(input, nil); terminal != nil {
			return terminal
		}
		if errors.Is(err, errRunserverSource) {
			return runserverSourceFailure(RunServerCodeSourceChanged)
		}
		report.BuildDiagnostic = err.Error()
		return runserverSourceFailure(RunServerCodeRuntimeBuildFailed)
	}

	source := prepared.source
	views, err := prepareDevelopmentViews(input.Context, source, prepared.command.workspace.root)
	if err != nil {
		return reject(err)
	}
	prepared.views = views
	prepared.command.workspace.overlay = views.overlay
	for {
		next, failure := captureRunserverSource(input, prepared.command, report, true)
		prepared.source = next
		if failure != nil {
			return failure
		}
		if views.matches(next) {
			break
		}
		// Re-observe the previous graph without another go list. Only a change
		// in reachability can extend this candidate; a concurrent edit rejects it.
		digest, err := source.observePreparation(input.Context, true)
		if err != nil || digest != source.digest {
			// The reload supervisor compares against this earlier digest to retry
			// an edit that arrived while the overlay was being prepared.
			prepared.source = source
			return reject(errRunserverSource)
		}
		grew, err := views.expand(input.Context, next)
		if err != nil {
			return reject(err)
		}
		if !grew {
			break
		}
		source = next
	}
	views.core = prepared.source.coreDigest
	return nil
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
		p.source, p.output = digest, output
		updates[name] = p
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
