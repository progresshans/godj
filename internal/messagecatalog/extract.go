// Package messagecatalog prepares project gettext files for translators.
package messagecatalog

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/a-h/templ/generator"
	templparser "github.com/a-h/templ/parser/v2"
	"github.com/vorlif/spreak/catalog/po"
)

const localizationImport = "github.com/progresshans/godj/i18n"

// Extract reads authored Go and templ, including templates whose generated Go
// is absent or stale. Translation files and generated code are never inputs.
func Extract(ctx context.Context, project fs.FS, domain string) ([]byte, error) {
	catalog := po.NewFile()
	catalog.Header.ProjectIDVersion = domain
	catalog.Header.MimeVersion = "1.0"
	catalog.Header.ContentType = "text/plain; charset=UTF-8"
	catalog.Header.ContentTransferEncoding = "8bit"
	err := fs.WalkDir(project, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() {
			if name == "." {
				return nil
			}
			base := d.Name()
			if strings.HasPrefix(base, ".") || base == "vendor" || base == "node_modules" || base == "testdata" {
				return fs.SkipDir
			}
			if _, e := fs.Stat(project, path.Join(name, "go.mod")); e == nil {
				return fs.SkipDir
			} else if !errors.Is(e, fs.ErrNotExist) {
				return e
			}
			return nil
		}
		ext := path.Ext(name)
		if ext != ".go" && ext != ".templ" || strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_templ.go") {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s: expected a regular source file", name)
		}
		data, err := fs.ReadFile(project, name)
		if err != nil {
			return err
		}
		return extractFile(name, data, catalog)
	})
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	enc := po.NewEncoder(&out)
	enc.SetWriteEmptyHeader(false)
	enc.SetSortFunction(func(a, b *po.Message) int {
		if c := strings.Compare(a.Context, b.Context); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	if err := enc.Encode(catalog); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

type keyword struct{ ctx, one, many, arity int }

// Argument zero is the selected Messages value. Negative indexes are absent.
var keywords = map[string]keyword{
	"Gettext":         {-1, 1, -1, 2},
	"Translate":       {-1, 1, -1, 2},
	"TranslatePlural": {-1, 1, 2, 4},
	"Pgettext":        {1, 2, -1, 3},
	"Ngettext":        {-1, 1, 2, 4},
	"Npgettext":       {1, 2, 3, 5},
}

func extractFile(name string, data []byte, catalog *po.File) error {
	source := data
	var positions *templparser.SourceMap
	if path.Ext(name) == ".templ" {
		f, err := templparser.ParseString(string(data))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		var out bytes.Buffer
		generated, err := generator.Generate(f, &out, generator.WithFileName(name))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		positions = generated.SourceMap
		source = out.Bytes()
	}
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, name, source, parser.ParseComments)
	if err != nil {
		return err
	}
	if positions == nil && ast.IsGenerated(f) {
		return nil
	}
	aliases := map[string]bool{}
	for _, imp := range f.Imports {
		pkg, e := strconv.Unquote(imp.Path.Value)
		if e != nil {
			return e
		}
		if pkg != localizationImport {
			continue
		}
		alias := "i18n"
		if imp.Name != nil {
			alias = imp.Name.Name
		}
		aliases[alias] = true
	}
	if len(aliases) == 0 {
		return nil
	}
	srcLines := strings.Split(string(data), "\n")
	ast.Inspect(f, func(n ast.Node) bool {
		if err != nil {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		var function string
		switch fun := call.Fun.(type) {
		case *ast.SelectorExpr:
			pkg, ok := fun.X.(*ast.Ident)
			if !ok || pkg.Obj != nil || !aliases[pkg.Name] {
				return true
			}
			function = fun.Sel.Name
		case *ast.Ident:
			if !aliases["."] || fun.Obj != nil {
				return true
			}
			function = fun.Name
		default:
			return true
		}
		spec, ok := keywords[function]
		if !ok {
			return true
		}
		pos := set.PositionFor(call.Pos(), false)
		line := pos.Line
		if positions != nil {
			p, ok := positions.SourcePositionFromTarget(uint32(line-1), uint32(pos.Column-1))
			if !ok {
				err = fmt.Errorf("%s: no authored position for %s", name, function)
				return false
			}
			line = int(p.Line) + 1
		}
		note := ""
		if line > 1 && line-2 < len(srcLines) {
			comment := strings.TrimSpace(srcLines[line-2])
			if v, ok := strings.CutPrefix(comment, "// Translators:"); ok {
				note = strings.TrimSpace(v)
			}
		}
		if e := addCall(catalog, call, spec, name, line, note); e != nil {
			err = fmt.Errorf("%s:%d: %s: %w", name, line, function, e)
			return false
		}
		return true
	})
	return err
}

func addCall(catalog *po.File, call *ast.CallExpr, spec keyword, file string, line int, note string) error {
	if len(call.Args) != spec.arity {
		return errors.New("wrong number of translation arguments")
	}
	msg := po.NewMessage()
	for _, arg := range []struct {
		index int
		out   *string
	}{{spec.ctx, &msg.Context}, {spec.one, &msg.ID}, {spec.many, &msg.IDPlural}} {
		if arg.index < 0 {
			continue
		}
		s, ok := literal(call.Args[arg.index])
		if !ok || s == "" || !utf8.ValidString(s) || strings.ContainsAny(s, "\x00\x04") {
			return fmt.Errorf("argument %d must be a nonempty literal UTF-8 message", arg.index+1)
		}
		*arg.out = s
	}
	if previous := catalog.GetMessage(msg.Context, msg.ID); previous != nil && previous.IDPlural != msg.IDPlural {
		return fmt.Errorf("conflicting plural for %q in context %q", msg.ID, msg.Context)
	}
	msg.Str[0] = ""
	if spec.many >= 0 {
		msg.Str[1] = ""
	}
	msg.Comment.AddReference(&po.Reference{Path: file, Line: line})
	msg.Comment.Extracted = note
	catalog.AddMessage(msg)
	return nil
}
func literal(expr ast.Expr) (string, bool) {
	switch v := expr.(type) {
	case *ast.BasicLit:
		if v.Kind == token.STRING {
			s, err := strconv.Unquote(v.Value)
			return s, err == nil
		}
	case *ast.ParenExpr:
		return literal(v.X)
	case *ast.BinaryExpr:
		if v.Op == token.ADD {
			a, ok := literal(v.X)
			if ok {
				b, ok := literal(v.Y)
				return a + b, ok
			}
		}
	}
	return "", false
}
