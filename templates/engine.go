package templates

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Engine is an immutable, concurrent-safe collection of startup-compiled
// templates. It retains no filesystem handle or mutable loader cache.
type Engine struct {
	templates map[string]*compiledTemplate
	names     []string
	limits    Limits
}

// New compiles regular files under Config.Root from source, then Config.Fallbacks.
// Each name uses the first matching file. All selected templates and their
// references are validated before the immutable engine is returned.
func New(source fs.FS, config Config) (*Engine, error) {
	if source == nil {
		return nil, &Error{Phase: "load", Code: "nil_filesystem"}
	}
	limits, err := normalizeLimits(config.Limits)
	if err != nil {
		return nil, &Error{Phase: "load", Code: "invalid_limits", Cause: err}
	}
	registry, err := prepareLibraries(config.Libraries, limits.MaxLibraryEntries)
	if err != nil {
		return nil, &Error{Phase: "load", Code: "invalid_libraries", Cause: err}
	}
	root := config.Root
	if root == "" {
		root = "."
	}
	root = path.Clean(root)
	if !fs.ValidPath(root) || root == ".." || strings.HasPrefix(root, "../") {
		return nil, &Error{Phase: "load", Code: "invalid_root", Template: root}
	}
	if len(config.Fallbacks) >= limits.MaxSources {
		return nil, &Error{Phase: "load", Code: "source_count_exceeded"}
	}
	collection := sourceCompiler{compiled: make(map[string]*compiledTemplate), limits: limits, registry: registry}
	for position := 0; position <= len(config.Fallbacks); position++ {
		number := 0
		if len(config.Fallbacks) > 0 {
			number = position + 1
		}
		if position > 0 {
			source = config.Fallbacks[position-1]
		}
		if err := collection.load(source, root, number); err != nil {
			if located, ok := err.(*Error); ok {
				located.Source = number
			}
			return nil, err
		}
	}
	compiled, names := collection.compiled, collection.names
	if len(compiled) == 0 {
		return nil, &Error{Phase: "load", Code: "no_templates", Template: root}
	}
	sort.Strings(names)
	for _, name := range names {
		for _, reference := range compiled[name].refs {
			if _, ok := compiled[reference.name]; !ok {
				return nil, &Error{Phase: "link", Code: "missing_template", Template: name, Source: compiled[name].source,
					Line: reference.line, Column: reference.column, Cause: fmt.Errorf("reference %q", reference.name)}
			}
		}
	}
	if err := rejectReferenceCycles(compiled, names); err != nil {
		return nil, err
	}
	for _, template := range compiled {
		prepareInheritance(template, compiled, limits.MaxRenderDepth)
	}
	return &Engine{templates: compiled, names: names, limits: limits}, nil
}

type sourceCompiler struct {
	limits                 Limits
	registry               libraries
	compiled               map[string]*compiledTemplate
	names                  []string
	totalBytes, totalNodes int
}

func (c *sourceCompiler) load(source fs.FS, root string, number int) (err error) {
	// fs.FS implementations are supplied by the application. A panic during
	// startup cannot publish a partial engine or expose the driver's payload.
	defer func() {
		if recover() != nil {
			err = &Error{Phase: "load", Code: "source_panicked", Template: root}
		}
	}()
	if source == nil {
		return &Error{Phase: "load", Code: "nil_filesystem"}
	}
	rootFS := source
	if root != "." {
		var err error
		rootFS, err = fs.Sub(source, root)
		if err != nil {
			return &Error{Phase: "load", Code: "open_root", Template: root, Cause: err}
		}
	}
	return fs.WalkDir(rootFS, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return &Error{Phase: "load", Code: "walk", Template: name, Cause: walkErr}
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 || !entry.Type().IsRegular() {
			return &Error{Phase: "load", Code: "unsupported_file", Template: name}
		}
		if !validTemplateOrRouteName(name, true) {
			return &Error{Phase: "load", Code: "invalid_template_name", Template: name}
		}
		if c.compiled[name] != nil {
			return nil
		}
		if len(c.compiled) >= c.limits.MaxTemplates {
			return &Error{Phase: "load", Code: "template_count_exceeded", Template: name}
		}
		data, err := readBounded(rootFS, name, c.limits.MaxTemplateBytes)
		if err != nil {
			return err
		}
		if len(data) > c.limits.MaxTotalBytes-c.totalBytes {
			return &Error{Phase: "load", Code: "total_source_exceeded", Template: name}
		}
		template, nodes, err := parseTemplate(name, string(data), c.limits, c.registry)
		if err != nil {
			return err
		}
		if nodes > c.limits.MaxParseNodes-c.totalNodes {
			return &Error{Phase: "parse", Code: "parse_nodes_exceeded", Template: name}
		}
		c.totalBytes += len(data)
		c.totalNodes += nodes
		template.source = number
		c.compiled[name] = template
		c.names = append(c.names, name)
		return nil
	})
}

// prepareInheritance links the already-validated DAG once. Root defaults need
// no override entries, and a child with no blocks shares its parent's map.
// Chains that cannot render under this engine's limit need no prepared map.
func prepareInheritance(template *compiledTemplate, compiled map[string]*compiledTemplate, maxDepth int) {
	if template.inheritanceDepth != 0 {
		return
	}
	template.inheritanceDepth = 1
	if template.extends == "" {
		return
	}
	parent := compiled[template.extends]
	prepareInheritance(parent, compiled, maxDepth)
	template.parent = parent
	template.inheritanceDepth += parent.inheritanceDepth
	if template.inheritanceDepth > maxDepth {
		return
	}
	if len(template.blocks) == 0 {
		template.overrides = parent.overrides
		return
	}
	template.overrides = make(map[string]blockOverride, len(parent.overrides)+len(template.blocks))
	for name, override := range parent.overrides {
		template.overrides[name] = override
	}
	for name, block := range template.blocks {
		template.overrides[name] = blockOverride{owner: template.name, node: block}
	}
}

func readBounded(source fs.FS, name string, limit int) ([]byte, error) {
	file, err := source.Open(name)
	if err != nil {
		return nil, &Error{Phase: "load", Code: "open", Template: name, Cause: err}
	}
	data, readErr := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	closeErr := file.Close()
	if readErr != nil {
		return nil, &Error{Phase: "load", Code: "read", Template: name, Cause: readErr}
	}
	if closeErr != nil {
		return nil, &Error{Phase: "load", Code: "close", Template: name, Cause: closeErr}
	}
	if len(data) > limit {
		return nil, &Error{Phase: "load", Code: "template_source_exceeded", Template: name}
	}
	return data, nil
}

func rejectReferenceCycles(templates map[string]*compiledTemplate, names []string) error {
	const (
		unseen uint8 = iota
		visiting
		visited
	)
	state := make(map[string]uint8, len(templates))
	var visit func(string) error
	visit = func(name string) error {
		if state[name] == visited {
			return nil
		}
		state[name] = visiting
		for _, reference := range templates[name].refs {
			if state[reference.name] == visiting {
				return &Error{Phase: "link", Code: "template_cycle", Template: name, Source: templates[name].source, Line: reference.line, Column: reference.column}
			}
			if err := visit(reference.name); err != nil {
				return err
			}
		}
		state[name] = visited
		return nil
	}
	for _, name := range names {
		if err := visit(name); err != nil {
			return err
		}
	}
	return nil
}

// Names returns compiled template names in deterministic lexical order.
func (e *Engine) Names() []string {
	if e == nil {
		return nil
	}
	return append([]string(nil), e.names...)
}

// Render evaluates one template into an internal bounded buffer. Errors and
// cancellation always return nil output, never partially rendered bytes.
func (e *Engine) Render(ctx context.Context, name string, values Context, capabilities Capabilities) ([]byte, error) {
	if e == nil {
		return nil, &Error{Phase: "render", Code: "nil_engine", Template: name}
	}
	if ctx == nil {
		return nil, &Error{Phase: "render", Code: "nil_context", Template: name}
	}
	if _, ok := e.templates[name]; !ok {
		return nil, &Error{Phase: "render", Code: "unknown_template", Template: name}
	}
	if err := validateContext(ctx, values, e.limits.MaxContextDepth); err != nil {
		if _, invalid := err.(*ValueError); invalid {
			return nil, &Error{Phase: "render", Code: "invalid_context", Template: name, Cause: err}
		}
		return nil, renderError(name, 0, 0, "context_canceled", err)
	}
	state := renderState{
		engine:       e,
		capabilities: capabilities,
		output:       boundedOutput{limit: e.limits.MaxOutputBytes},
		intermediate: valueBudget{bytes: e.limits.MaxOutputBytes, items: e.limits.MaxLoopItems},
	}
	if err := state.renderTemplate(ctx, name, values, 1); err != nil {
		if located, ok := err.(*Error); ok {
			if owner := e.templates[located.Template]; owner != nil {
				located.Source = owner.source
			}
		}
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, renderError(name, 0, 0, "context_canceled", err)
	}
	return state.output.bytes, nil
}

func validateContext(ctx context.Context, values Context, maxDepth int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for name, value := range values.values {
		if !validIdentifier(name) {
			return &ValueError{Path: name, Code: "invalid_context_name"}
		}
		if err := validateValue(ctx, value, 1, maxDepth, nil); err != nil {
			return prependValuePath(name, err)
		}
	}
	return nil
}

// Each enclosing object or list adds its segment only to a data error.
func prependValuePath(prefix string, err error) error {
	if field, ok := err.(*ValueError); ok {
		field.Path = prefix + field.Path
	}
	return err
}

// The input context is already owned by the caller. New values made by
// filters must additionally fit the remaining per-render budget.
type valueBudget struct {
	bytes int
	items int
}

func (b *valueBudget) takeBytes(n int) bool {
	if b == nil {
		return true
	}
	if n > b.bytes {
		return false
	}
	b.bytes -= n
	return true
}

func (b *valueBudget) takeItems(n int) bool {
	if b == nil {
		return true
	}
	if n > b.items {
		return false
	}
	b.items -= n
	return true
}

func validateValue(ctx context.Context, value Value, depth, maxDepth int, budget *valueBudget) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if depth > maxDepth {
		return &ValueError{Code: "context_depth_exceeded"}
	}
	switch value.kind {
	case ValueNull, ValueBoolean, ValueInteger:
		return nil
	case ValueString, ValueSafeHTML:
		if !budget.takeBytes(len(value.text)) {
			return errOutputLimit
		}
		return validateContextText(ctx, value.text)
	case ValueList:
		if !budget.takeItems(len(value.list)) {
			return errLoopLimit
		}
		for index, item := range value.list {
			if err := validateValue(ctx, item, depth+1, maxDepth, budget); err != nil {
				return prependValuePath("."+strconv.Itoa(index), err)
			}
		}
		return nil
	case ValueObject:
		if !budget.takeItems(len(value.object)) {
			return errLoopLimit
		}
		for name, item := range value.object {
			if !budget.takeBytes(len(name)) {
				return errOutputLimit
			}
			if !validIdentifier(name) {
				return &ValueError{Path: "." + name, Code: "invalid_key"}
			}
			if err := validateValue(ctx, item, depth+1, maxDepth, budget); err != nil {
				return prependValuePath("."+name, err)
			}
		}
		return nil
	default:
		return &ValueError{Code: "unknown_kind"}
	}
}

func validateContextText(ctx context.Context, text string) error {
	const chunk = 64 << 10
	if len(text) > chunk && ctx.Done() != nil {
		for len(text) > chunk {
			end := chunk
			// A valid rune can straddle this boundary by up to three bytes.
			for end > chunk-(utf8.UTFMax-1) && !utf8.RuneStart(text[end]) {
				end--
			}
			if !validTextValue(text[:end]) {
				return &ValueError{Code: "invalid_text"}
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			text = text[end:]
		}
	}
	if !validTextValue(text) {
		return &ValueError{Code: "invalid_text"}
	}
	return nil
}

func validTextValue(value string) bool {
	return utf8.ValidString(value) && !strings.ContainsRune(value, 0)
}
