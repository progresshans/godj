//go:build linux || darwin

package projectcheck

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDevelopmentComponentTextReplacement(t *testing.T) {
	root := t.TempDir()
	name := filepath.Join(root, "page.templ")
	source := &runserverSource{root: root, components: map[string][]byte{name: []byte("package page\n\ntempl Title() {\n<h1>첫 제목</h1>\n}\n")}}
	views, err := prepareDevelopmentViews(t.Context(), source, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	published := views.pages[name].text
	first, err := os.Open(published)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	source.components[name] = []byte("package page\n\ntempl Title() {\n<h1>새 제목</h1>\n}\n")
	if !views.refresh(t.Context(), source) || !views.matches(source) {
		t.Fatal("static edit did not publish")
	}
	old, err := io.ReadAll(first)
	if err != nil || !strings.Contains(string(old), "첫 제목") {
		t.Fatalf("reader of original literals: %q, %v", old, err)
	}
	checkCurrent := func() {
		t.Helper()
		body, err := os.ReadFile(published)
		if err != nil || !strings.Contains(string(body), "새 제목") || strings.Contains(string(body), "첫 제목") {
			t.Fatalf("reader of current literals: %q, %v", body, err)
		}
	}
	checkCurrent()
	for _, brokenOrStructural := range []string{"package page\n templ X(){\n", "package page\n\ntempl Title() {\n<h1>{ title }</h1>\n}\n"} {
		source.components[name] = []byte(brokenOrStructural)
		if views.refresh(t.Context(), source) {
			t.Fatal("edit requiring a new candidate replaced live literals")
		}
		checkCurrent()
	}
}

func TestDevelopmentLiteralPathsAreIndependentOfBuildWorkspace(t *testing.T) {
	root := t.TempDir()
	name := filepath.Join(root, "nested space", "welcome.templ")
	page := []byte("package page\n\ntempl Welcome(godj_devview string) {\n<p>templruntime.WriteString(example){ godj_devview }</p>\n}\n")
	source := &runserverSource{root: root, components: map[string][]byte{name: page}}
	build := func() string {
		t.Helper()
		workspace := t.TempDir()
		views, err := prepareDevelopmentViews(t.Context(), source, workspace)
		if err != nil {
			t.Fatal(err)
		}
		input, err := os.ReadFile(views.pages[name].compiled)
		if err != nil {
			t.Fatal(err)
		}
		s := string(input)
		if strings.Contains(s, workspace) || strings.Contains(s, root) || !strings.Contains(s, `godj_devview1.WriteString("nested space/welcome.templ", `) || !strings.Contains(s, "templruntime.WriteString(example)") {
			t.Fatal("compiled Go lost an authored literal or contains a workspace-dependent call")
		}
		env := environmentValues(views.environment([]string{"TEMPL_DEV_MODE=true"}))
		if env["TEMPL_DEV_MODE"] != "" || env["TEMPL_DEV_MODE_ROOT"] != views.textRoot || env["TEMPL_DEV_MODE_WATCH_ROOT"] != views.codeRoot {
			t.Fatal("development mode escaped the project overlay")
		}
		return s
	}
	if build() != build() {
		t.Fatal("equivalent views produced different compilation inputs")
	}
	out, generated, err := compileView(root, name, page)
	if err != nil || len(out.Literals) == 0 {
		t.Fatal("missing literal fixture", err)
	}
	out.Literals[0] = "different text"
	if _, err := bindViewLiterals(generated, "welcome.templ", out.Literals); err == nil {
		t.Fatal("mismatched literal accepted")
	}
	if _, err := bindViewLiterals(generated, "../outside.templ", out.Literals); err == nil {
		t.Fatal("nonlocal component accepted")
	}
}
