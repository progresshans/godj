//go:build darwin || linux

package projectcheck

import (
	"bytes"
	"errors"
	"go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
)

// bindViewLiterals gives only templ's generated literal writes a stable
// project-relative path. No search-and-replace in user code or literal data.
// If the generator changes shape, reject the candidate instead of serving a
// mixture of live and frozen strings.
func bindViewLiterals(source []byte, relative string, literals []string) ([]byte, error) {
	if len(literals) == 0 {
		return source, nil
	}
	if !filepath.IsLocal(relative) || filepath.Clean(relative) != relative || !strings.HasSuffix(relative, ".templ") {
		return nil, errRunserverSource
	}
	files := token.NewFileSet()
	f, err := goparser.ParseFile(files, relative, source, goparser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	const prefix = "godj_devview"
	var calls []*ast.CallExpr
	used := make(map[string]bool)
	ast.Inspect(f, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.Ident:
			if strings.HasPrefix(n.Name, prefix) {
				used[n.Name] = true
			}
		case *ast.CallExpr:
			fun, ok := n.Fun.(*ast.SelectorExpr)
			if !ok || fun.Sel.Name != "WriteString" || len(n.Args) != 3 {
				return true
			}
			pkg, _ := fun.X.(*ast.Ident)
			buf, _ := n.Args[0].(*ast.Ident)
			if pkg != nil && pkg.Name == "templruntime" && buf != nil && strings.HasPrefix(buf.Name, "templ_") && strings.HasSuffix(buf.Name, "_Buffer") {
				calls = append(calls, n)
			}
		}
		return true
	})
	if len(calls) != len(literals) {
		return nil, errors.New("cannot bind templ development literals")
	}
	alias := prefix
	for i := 1; used[alias]; i++ {
		alias = prefix + strconv.Itoa(i)
	}
	binding := alias + ".WriteString(" + strconv.Quote(relative) + ", "
	// A long path repeated at every call must not grow an overlay without bound.
	limit := defaultMakemigrationsBuildInputLimits().fileBytes
	if uint64(len(source))+uint64(len(binding))*uint64(len(calls))+256 > limit {
		return nil, errors.New("templ development overlay exceeds the source file limit")
	}
	var output bytes.Buffer
	offset := func(p token.Pos) int { return files.PositionFor(p, false).Offset }
	end := offset(f.Name.End())
	output.Write(source[:end])
	output.WriteString("\n\nimport " + alias + " \"github.com/progresshans/godj/project/devview\"")
	for i, call := range calls {
		slot, _ := call.Args[1].(*ast.BasicLit)
		value, _ := call.Args[2].(*ast.BasicLit)
		if slot == nil || slot.Kind != token.INT || slot.Value != strconv.Itoa(i+1) || value == nil || value.Kind != token.STRING || value.Value != "\""+literals[i]+"\"" {
			return nil, errors.New("templ development literal index or value differs")
		}
		start := offset(call.Fun.Pos())
		if start < end {
			return nil, errRunserverSource
		}
		output.Write(source[end:start])
		output.WriteString(binding)
		end = offset(call.Lparen) + 1
	}
	output.Write(source[end:])
	return output.Bytes(), nil
}
