package templates_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/progresshans/godj/templates"
)

func TestProjectTemplateFilesCanBeReplaced(t *testing.T) {
	const name = "parts/title.html"
	root := t.TempDir()
	dir := filepath.Join(root, "parts")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	stock := loaderFiles(map[string]string{
		"page.html": `<h1>{% include "parts/title.html" %}</h1>`,
		name:        "기본 {{ site }}",
	})
	compile := func() (*templates.Engine, error) {
		return templates.New(os.DirFS(root), templates.Config{Fallbacks: []fs.FS{stock}})
	}
	publish := func() *templates.Engine {
		t.Helper()
		engine, err := compile()
		if err != nil {
			t.Fatal(err)
		}
		return engine
	}
	replace := func(body string) {
		t.Helper()
		next := filepath.Join(dir, "title.next")
		if err := os.WriteFile(next, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(next, filepath.Join(dir, "title.html")); err != nil {
			t.Fatal(err)
		}
	}
	data := contextOf(t, map[string]templates.Value{"site": templates.String("Book & Tea")})
	check := func(engine *templates.Engine, title string) {
		t.Helper()
		out, err := engine.Render(t.Context(), "page.html", data, templates.Capabilities{})
		want := "<h1>" + title + " Book &amp; Tea</h1>"
		if err != nil || string(out) != want {
			t.Fatalf("got %q, want %q, error %v", out, want, err)
		}
	}

	initial := publish()
	replace("첫 서가 {{ site }}")
	first := publish()
	replace("수정 중\n{% unknown_shelf %}")
	candidate, err := compile()
	var located *templates.Error
	if candidate != nil || !errors.As(err, &located) || located.Phase != "parse" || located.Code != "unknown_tag" ||
		located.Source != 1 || located.Template != name || located.Line != 2 || located.Column != 1 {
		t.Fatalf("malformed project file produced %v, %v", candidate, err)
	}
	check(first, "첫 서가")
	replace("새 서가 {{ site }}")
	revised := publish()
	if err := os.Remove(filepath.Join(dir, "title.html")); err != nil {
		t.Fatal(err)
	}
	check(publish(), "기본")
	check(revised, "새 서가")
	check(first, "첫 서가")
	check(initial, "기본")
}
