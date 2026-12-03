package templates

import (
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type tokenKind uint8

const (
	tokenText tokenKind = iota
	tokenVariable
	tokenTag
)

type token struct {
	kind   tokenKind
	text   string
	line   int
	column int
}

type nodeKind uint8

const (
	nodeText nodeKind = iota
	nodeVariable
	nodeIf
	nodeFor
	nodeWith
	nodeInclude
	nodeExtends
	nodeBlock
	nodeURL
	nodeCSRF
	nodeLoad
	nodeSimpleTag
	nodeFirstOf
)

type node struct {
	kind        nodeKind
	line        int
	column      int
	text        string
	name        string
	reversed    bool
	isolated    bool
	writesScope bool
	tag         *registeredTag
	bindings    []binding
	choices     []expression
	expression  expression
	children    []*node
	alternate   []*node
}

type expression struct {
	operand
	filters []filter
	negate  bool
}

// A built-in name may have both a path and a literal. A local binding wins.
type operand struct {
	path    []string
	literal *Value
}

type filterKind uint8

const (
	filterDefault filterKind = iota + 1
	filterDefaultIfNone
	filterJoin
	filterLength
	filterLower
	filterApplication
)

type filter struct {
	kind  filterKind
	arg   operand
	apply FilterFunc
}

type compiledTemplate struct {
	source  int
	name    string
	nodes   []*node
	extends string
	blocks  map[string]*node
	refs    []*node

	writesScope      bool
	parent           *compiledTemplate
	inheritanceDepth int
	overrides        map[string]blockOverride
}

func tokenize(name, source string) ([]token, error) {
	if !utf8.ValidString(source) {
		return nil, parseError(name, 1, 1, "invalid_utf8", nil)
	}
	if strings.ContainsRune(source, 0) {
		return nil, parseError(name, 1, 1, "nul_source", nil)
	}
	result := make([]token, 0)
	offset, line, column := 0, 1, 1
	for offset < len(source) {
		relative, opener := nextOpener(source[offset:])
		if relative < 0 {
			result = append(result, token{kind: tokenText, text: source[offset:], line: line, column: column})
			break
		}
		if relative > 0 {
			text := source[offset : offset+relative]
			result = append(result, token{kind: tokenText, text: text, line: line, column: column})
			advancePosition(text, &line, &column)
			offset += relative
		}
		tokenLine, tokenColumn := line, column
		closer := "}}"
		kind := tokenVariable
		switch opener {
		case "{%":
			closer = "%}"
			kind = tokenTag
		case "{#":
			closer = "#}"
		}
		closeRelative := strings.Index(source[offset+2:], closer)
		if closeRelative < 0 {
			return nil, parseError(name, tokenLine, tokenColumn, "unclosed_delimiter", nil)
		}
		end := offset + 2 + closeRelative + 2
		if opener != "{#" {
			result = append(result, token{
				kind:   kind,
				text:   strings.TrimSpace(source[offset+2 : offset+2+closeRelative]),
				line:   tokenLine,
				column: tokenColumn,
			})
		}
		advancePosition(source[offset:end], &line, &column)
		offset = end
	}
	return result, nil
}

func nextOpener(source string) (int, string) {
	index := -1
	opener := ""
	for _, candidate := range []string{"{{", "{%", "{#"} {
		found := strings.Index(source, candidate)
		if found >= 0 && (index < 0 || found < index) {
			index, opener = found, candidate
		}
	}
	return index, opener
}

func advancePosition(text string, line, column *int) {
	for _, r := range text {
		if r == '\n' {
			*line++
			*column = 1
		} else {
			*column++
		}
	}
}

type parser struct {
	name      string
	tokens    []token
	index     int
	limits    Limits
	libraries libraries
	filters   map[string]Filter
	tags      map[string]*registeredTag
	nodeCount int
}

func parseTemplate(name, source string, limits Limits, registry libraries) (*compiledTemplate, int, error) {
	tokens, err := tokenize(name, source)
	if err != nil {
		return nil, 0, err
	}
	parser := &parser{name: name, tokens: tokens, limits: limits, libraries: registry}
	nodes, stop, _, err := parser.parseNodes(nil, 1)
	if err != nil {
		return nil, 0, err
	}
	if stop != "" {
		return nil, 0, parseError(name, 0, 0, "unexpected_end_tag", nil)
	}
	compiled := &compiledTemplate{name: name, nodes: nodes, blocks: make(map[string]*node)}
	if err := inspectTemplate(compiled); err != nil {
		return nil, 0, err
	}
	return compiled, parser.nodeCount, nil
}

func (p *parser) parseNodes(stops map[string]struct{}, depth int) ([]*node, string, string, error) {
	var opener token
	if len(stops) != 0 {
		opener = p.tokens[p.index-1]
	}
	if depth > p.limits.MaxParseDepth {
		return nil, "", "", parseError(p.name, opener.line, opener.column, "parse_depth_exceeded", nil)
	}
	nodes := make([]*node, 0)
	for p.index < len(p.tokens) {
		current := p.tokens[p.index]
		p.index++
		switch current.kind {
		case tokenText:
			if current.text != "" {
				item := &node{kind: nodeText, line: current.line, column: current.column, text: current.text}
				if err := p.addNode(item); err != nil {
					return nil, "", "", err
				}
				nodes = append(nodes, item)
			}
		case tokenVariable:
			expression, err := p.parseExpression(current.text, false)
			if err != nil {
				return nil, "", "", parseError(p.name, current.line, current.column, "invalid_expression", err)
			}
			item := &node{kind: nodeVariable, line: current.line, column: current.column, expression: expression}
			if err := p.addNode(item); err != nil {
				return nil, "", "", err
			}
			nodes = append(nodes, item)
		case tokenTag:
			command, rest := splitCommand(current.text)
			if command == "" {
				return nil, "", "", parseError(p.name, current.line, current.column, "empty_tag", nil)
			}
			if _, ok := stops[command]; ok {
				return nodes, command, rest, nil
			}
			item, err := p.parseTag(command, rest, current, depth)
			if err != nil {
				return nil, "", "", err
			}
			nodes = append(nodes, item)
		}
	}
	if len(stops) != 0 {
		return nil, "", "", parseError(p.name, opener.line, opener.column, "unclosed_block", nil)
	}
	return nodes, "", "", nil
}

func (p *parser) parseTag(command, rest string, current token, depth int) (*node, error) {
	positioned := func(kind nodeKind) *node {
		return &node{kind: kind, line: current.line, column: current.column}
	}
	if tag := p.tags[command]; tag != nil {
		item := positioned(nodeSimpleTag)
		item.tag = tag
		if err := p.bindTag(item, rest); err != nil {
			return nil, parseError(p.name, item.line, item.column, "invalid_tag_arguments", err)
		}
		if err := p.addNode(item); err != nil {
			return nil, err
		}
		return item, nil
	}
	switch command {
	case "firstof":
		item := positioned(nodeFirstOf)
		parts, err := item.splitTagArguments(rest)
		if err != nil || rest == "" {
			return nil, parseError(p.name, item.line, item.column, "invalid_firstof", err)
		}
		if err := p.chargeNodes(item, 1+len(parts)); err != nil {
			return nil, err
		}
		item.choices = make([]expression, len(parts))
		for i, part := range parts {
			item.choices[i], err = p.parseExpression(part, false)
			if err != nil {
				return nil, parseError(p.name, item.line, item.column, "invalid_firstof", err)
			}
		}
		return item, nil
	case "if":
		expression, err := p.parseExpression(rest, true)
		if err != nil {
			return nil, parseError(p.name, current.line, current.column, "invalid_if", err)
		}
		item := positioned(nodeIf)
		item.expression = expression
		if err := p.addNode(item); err != nil {
			return nil, err
		}
		children, stop, stopRest, err := p.parseNodes(stopSet("else", "endif"), depth+1)
		if err != nil {
			return nil, err
		}
		if stopRest != "" {
			return nil, parseError(p.name, current.line, current.column, "invalid_end_tag", nil)
		}
		item.children = children
		if stop == "else" {
			alternate, final, finalRest, err := p.parseNodes(stopSet("endif"), depth+1)
			if err != nil {
				return nil, err
			}
			if final != "endif" || finalRest != "" {
				return nil, parseError(p.name, current.line, current.column, "invalid_endif", nil)
			}
			item.alternate = alternate
		}
		return item, nil
	case "for":
		parts, err := splitUnquoted(rest, 0)
		if err != nil {
			return nil, parseError(p.name, current.line, current.column, "invalid_for", err)
		}
		reversed := len(parts) > 0 && parts[len(parts)-1] == "reversed"
		if reversed {
			parts = parts[:len(parts)-1]
		}
		if len(parts) != 3 || parts[1] != "in" || !validIdentifier(parts[0]) {
			return nil, parseError(p.name, current.line, current.column, "invalid_for", nil)
		}
		expression, err := p.parseExpression(parts[2], false)
		if err != nil {
			return nil, parseError(p.name, current.line, current.column, "invalid_for", err)
		}
		item := positioned(nodeFor)
		item.name, item.expression, item.reversed = parts[0], expression, reversed
		if err := p.addNode(item); err != nil {
			return nil, err
		}
		children, stop, stopRest, err := p.parseNodes(stopSet("empty", "endfor"), depth+1)
		if err != nil {
			return nil, err
		}
		if stopRest != "" {
			return nil, parseError(p.name, current.line, current.column, "invalid_end_tag", nil)
		}
		item.children = children
		if stop == "empty" {
			alternate, final, finalRest, err := p.parseNodes(stopSet("endfor"), depth+1)
			if err != nil {
				return nil, err
			}
			if final != "endfor" || finalRest != "" {
				return nil, parseError(p.name, current.line, current.column, "invalid_endfor", nil)
			}
			item.alternate = alternate
		}
		return item, nil
	case "block":
		if !validIdentifier(rest) {
			return nil, parseError(p.name, current.line, current.column, "invalid_block_name", nil)
		}
		item := positioned(nodeBlock)
		item.name = rest
		if err := p.addNode(item); err != nil {
			return nil, err
		}
		children, stop, stopRest, err := p.parseNodes(stopSet("endblock"), depth+1)
		if err != nil {
			return nil, err
		}
		if stop != "endblock" || stopRest != "" && stopRest != rest {
			return nil, parseError(p.name, current.line, current.column, "invalid_endblock", nil)
		}
		item.children = children
		return item, nil
	case "with":
		item := positioned(nodeWith)
		words, err := splitUnquoted(rest, 0)
		if err == nil {
			item.bindings, err = p.parseBindings(words, true)
		}
		if err != nil {
			return nil, parseError(p.name, current.line, current.column, "invalid_with", err)
		}
		if err := p.addNode(item); err != nil {
			return nil, err
		}
		children, _, trailing, err := p.parseNodes(stopSet("endwith"), depth+1)
		if err != nil {
			return nil, err
		}
		if trailing != "" {
			end := p.tokens[p.index-1]
			return nil, parseError(p.name, end.line, end.column, "invalid_endwith", nil)
		}
		item.children = children
		return item, nil
	case "include":
		item := positioned(nodeInclude)
		if err := p.parseInclude(item, rest); err != nil {
			return nil, parseError(p.name, current.line, current.column, "invalid_include", err)
		}
		if err := p.addNode(item); err != nil {
			return nil, err
		}
		return item, nil
	case "extends", "url":
		name, err := parseStringLiteral(rest)
		if err != nil || !validTemplateOrRouteName(name, command != "url") {
			return nil, parseError(p.name, current.line, current.column, "invalid_"+command, err)
		}
		kind := nodeExtends
		if command == "url" {
			kind = nodeURL
		}
		item := positioned(kind)
		item.name = name
		if err := p.addNode(item); err != nil {
			return nil, err
		}
		return item, nil
	case "csrf_token":
		if rest != "" {
			return nil, parseError(p.name, current.line, current.column, "invalid_csrf_token", nil)
		}
		item := positioned(nodeCSRF)
		if err := p.addNode(item); err != nil {
			return nil, err
		}
		return item, nil
	case "load":
		item := positioned(nodeLoad)
		if err := p.addNode(item); err != nil {
			return nil, err
		}
		if err := p.load(item, rest); err != nil {
			return nil, err
		}
		return item, nil
	default:
		return nil, parseError(p.name, current.line, current.column, "unknown_tag", nil)
	}
}

func (p *parser) addNode(item *node) error {
	return p.chargeNodes(item, 1+len(item.bindings))
}

func (p *parser) chargeNodes(item *node, n int) error {
	if n > p.limits.MaxParseNodes-p.nodeCount {
		return parseError(p.name, item.line, item.column, "parse_nodes_exceeded", nil)
	}
	p.nodeCount += n
	return nil
}

func inspectTemplate(compiled *compiledTemplate) error {
	semanticIndex := 0
	for _, item := range compiled.nodes {
		if item.kind == nodeText && strings.TrimSpace(item.text) == "" {
			continue
		}
		if item.kind == nodeExtends {
			if compiled.extends != "" {
				return parseError(compiled.name, item.line, item.column, "duplicate_extends", nil)
			}
			if semanticIndex != 0 {
				return parseError(compiled.name, item.line, item.column, "extends_not_first", nil)
			}
			compiled.extends = item.name
			compiled.refs = append(compiled.refs, item)
		}
		semanticIndex++
	}
	if compiled.extends != "" {
		for _, item := range compiled.nodes {
			if item.kind == nodeText && strings.TrimSpace(item.text) == "" || item.kind == nodeExtends || item.kind == nodeBlock || item.kind == nodeLoad {
				continue
			}
			return parseError(compiled.name, item.line, item.column, "content_outside_extending_block", nil)
		}
	}
	var err error
	compiled.writesScope, err = inspectNodes(compiled, compiled.nodes)
	return err
}

// A template, block or empty loop branch needs a private assignment frame
// only when it (or an if in the same scope) can write a local variable.
func inspectNodes(compiled *compiledTemplate, nodes []*node) (bool, error) {
	writes := false
	for _, item := range nodes {
		switch item.kind {
		case nodeBlock:
			if _, duplicate := compiled.blocks[item.name]; duplicate {
				return false, parseError(compiled.name, item.line, item.column, "duplicate_block", nil)
			}
			compiled.blocks[item.name] = item
		case nodeInclude:
			compiled.refs = append(compiled.refs, item)
		}
		children, err := inspectNodes(compiled, item.children)
		if err != nil {
			return false, err
		}
		alternate, err := inspectNodes(compiled, item.alternate)
		if err != nil {
			return false, err
		}
		switch item.kind {
		case nodeBlock:
			item.writesScope = children
		case nodeFor:
			item.writesScope = alternate
		case nodeIf:
			writes = writes || children || alternate
		case nodeSimpleTag, nodeFirstOf:
			writes = writes || item.name != ""
		}
	}
	return writes, nil
}

func (p *parser) parseExpression(source string, allowNot bool) (expression, error) {
	source = strings.TrimSpace(source)
	result := expression{}
	if allowNot && strings.HasPrefix(source, "not ") {
		result.negate = true
		source = strings.TrimSpace(strings.TrimPrefix(source, "not "))
	}
	parts, err := splitUnquoted(source, '|')
	if err != nil || len(parts) == 0 {
		return expression{}, fmt.Errorf("empty expression")
	}
	result.operand, err = parseOperand(strings.TrimSpace(parts[0]))
	if err != nil {
		return expression{}, err
	}
	for _, raw := range parts[1:] {
		name, argument, hasArgument, err := splitFilter(strings.TrimSpace(raw))
		if err != nil {
			return expression{}, err
		}
		if f, ok := p.filters[name]; ok {
			step, err := f.compile(argument, hasArgument)
			if err != nil {
				return expression{}, err
			}
			result.filters = append(result.filters, step)
			continue
		}
		switch name {
		case "default", "default_if_none", "join":
			if !hasArgument {
				return expression{}, fmt.Errorf("%s requires an argument", name)
			}
			arg, err := parseOperand(argument)
			if err != nil {
				return expression{}, err
			}
			kind := filterDefaultIfNone
			switch name {
			case "join":
				kind = filterJoin
			case "default":
				kind = filterDefault
				// The original default filter also accepts lowercase literals.
				switch argument {
				case "true", "false", "null":
					value, _ := parseLiteral(argument)
					arg = operand{literal: &value}
				}
			}
			result.filters = append(result.filters, filter{kind: kind, arg: arg})
		case "length":
			if hasArgument {
				return expression{}, fmt.Errorf("length rejects arguments")
			}
			result.filters = append(result.filters, filter{kind: filterLength})
		case "lower":
			if hasArgument {
				return expression{}, fmt.Errorf("lower rejects arguments")
			}
			result.filters = append(result.filters, filter{kind: filterLower})
		default:
			return expression{}, fmt.Errorf("unknown filter %q", name)
		}
	}
	return result, nil
}

func parseOperand(source string) (operand, error) {
	if source == "" {
		return operand{}, fmt.Errorf("empty operand")
	}
	if c := source[0]; c == '\'' || c == '"' || c == '-' || c == '+' || c >= '0' && c <= '9' {
		value, err := parseLiteral(source)
		return operand{literal: &value}, err
	}
	result := operand{path: strings.Split(source, ".")}
	for i, segment := range result.path {
		if i > 0 {
			if n, err := strconv.Atoi(segment); err == nil && n >= 0 {
				continue
			}
		}
		if !validIdentifier(segment) {
			return operand{}, fmt.Errorf("invalid path segment")
		}
	}
	switch root := result.path[0]; root {
	case "True", "False", "None":
		value, _ := parseLiteral(root)
		result.literal = &value
	}
	return result, nil
}

func splitFilter(source string) (string, string, bool, error) {
	parts, err := splitUnquoted(source, ':')
	if err != nil || len(parts) > 2 || len(parts) == 0 {
		return "", "", false, fmt.Errorf("invalid filter")
	}
	name := strings.TrimSpace(parts[0])
	if !validIdentifier(name) {
		return "", "", false, fmt.Errorf("invalid filter name")
	}
	if len(parts) == 1 {
		return name, "", false, nil
	}
	return name, strings.TrimSpace(parts[1]), true, nil
}

func splitUnquoted(source string, separator rune) ([]string, error) {
	// A zero separator splits tag arguments on unquoted whitespace.
	if separator == 0 && !strings.ContainsAny(source, `"'`) {
		return strings.Fields(source), nil
	}
	parts := make([]string, 0, 2)
	start := 0
	quote := rune(0)
	escaped := false
	for index, current := range source {
		if escaped {
			escaped = false
			continue
		}
		if current == '\\' && quote != 0 {
			escaped = true
			continue
		}
		if current == '\'' || current == '"' {
			if quote == 0 {
				quote = current
			} else if quote == current {
				quote = 0
			}
			continue
		}
		if quote == 0 && (current == separator || separator == 0 && unicode.IsSpace(current)) {
			if separator != 0 || start < index {
				parts = append(parts, source[start:index])
			}
			start = index + utf8.RuneLen(current)
		}
	}
	if quote != 0 || escaped {
		return nil, fmt.Errorf("unclosed quote")
	}
	if separator != 0 || start < len(source) {
		parts = append(parts, source[start:])
	}
	return parts, nil
}

func parseLiteral(source string) (Value, error) {
	source = strings.TrimSpace(source)
	if strings.HasPrefix(source, "\"") || strings.HasPrefix(source, "'") {
		value, err := parseStringLiteral(source)
		if err != nil {
			return Value{}, err
		}
		return String(value), nil
	}
	switch source {
	case "true", "True":
		return Bool(true), nil
	case "false", "False":
		return Bool(false), nil
	case "null", "None":
		return Null(), nil
	}
	integer, err := strconv.ParseInt(source, 10, 64)
	if err != nil {
		return Value{}, fmt.Errorf("invalid literal")
	}
	return Integer(integer), nil
}

func parseStringLiteral(source string) (string, error) {
	source = strings.TrimSpace(source)
	if len(source) < 2 || source[0] != source[len(source)-1] || source[0] != '\'' && source[0] != '"' {
		return "", fmt.Errorf("expected quoted literal")
	}
	quote := source[0]
	var builder strings.Builder
	for index := 1; index < len(source)-1; index++ {
		current := source[index]
		if current == '\\' {
			index++
			if index >= len(source)-1 {
				return "", fmt.Errorf("invalid escape")
			}
			escaped := source[index]
			// Only the matching delimiter and another backslash consume the prefix.
			if escaped != quote && escaped != '\\' {
				builder.WriteByte('\\')
			}
			builder.WriteByte(escaped)
			continue
		}
		if current == quote {
			return "", fmt.Errorf("unescaped quote")
		}
		builder.WriteByte(current)
	}
	value := builder.String()
	if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
		return "", fmt.Errorf("invalid literal")
	}
	return value, nil
}

func splitCommand(source string) (string, string) {
	source = strings.TrimSpace(source)
	index := strings.IndexFunc(source, unicode.IsSpace)
	if index < 0 {
		return source, ""
	}
	return source[:index], strings.TrimSpace(source[index:])
}

func stopSet(names ...string) map[string]struct{} {
	result := make(map[string]struct{}, len(names))
	for _, name := range names {
		result[name] = struct{}{}
	}
	return result
}

func validTemplateOrRouteName(name string, template bool) bool {
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") || strings.ContainsRune(name, 0) {
		return false
	}
	if template {
		return fs.ValidPath(name) && name != "." && path.Clean(name) == name
	}
	if !utf8.ValidString(name) {
		return false
	}
	for _, current := range name {
		if unicode.IsLetter(current) || unicode.IsDigit(current) || strings.ContainsRune("_:-./", current) {
			continue
		}
		return false
	}
	return true
}

func parseError(name string, line, column int, code string, cause error) error {
	return &Error{Phase: "parse", Code: code, Template: name, Line: line, Column: column, Cause: cause}
}
