package devview

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	templruntime "github.com/a-h/templ/runtime"
)

func TestDevelopmentLiteralsUseTheOwningProcessDirectory(t *testing.T) {
	before := current
	current = sync.OnceValues(openDirectory)
	t.Cleanup(func() { current = before })
	root := t.TempDir()
	t.Setenv("TEMPL_DEV_MODE_WATCH_ROOT", root)
	t.Setenv("TEMPL_DEV_MODE_ROOT", t.TempDir())
	_, loader := current()
	now := time.Now()
	loader.Now = func() time.Time { return now }
	for _, component := range []string{"first", "second"} {
		name := filepath.Join(component, "page.templ")
		target := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, nil, 0600); err != nil {
			t.Fatal(err)
		}
		text := templruntime.GetDevModeTextFileName(target)
		if err := os.WriteFile(text, []byte("unused\n"+component+"\\n한글"), 0600); err != nil {
			t.Fatal(err)
		}
		var got strings.Builder
		if err := WriteString(name, &got, 2, "static"); err != nil || got.String() != component+"\n한글" {
			t.Fatal("wrong development literal", got.String(), err)
		}
		// Replace the live text without rebuilding or restarting. Control
		// both clocks instead of guessing at the filesystem's resolution.
		now = now.Add(time.Minute)
		if err := os.WriteFile(text+".new", []byte("edited\n"+component), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(text+".new", now, now); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(text+".new", text); err != nil {
			t.Fatal(err)
		}
		got.Reset()
		if err := WriteString(name, &got, 1, "static"); err != nil || got.String() != "edited" {
			t.Fatal("old text survived the refresh", got.String(), err)
		}
		if err := WriteString(name, io.Discard, 3, "static"); err == nil {
			t.Fatal("absent literal was silently replaced")
		}
	}
	for _, name := range []string{"", "/page.templ", "../page.templ", "a/../page.templ", "missing.templ", "page.go"} {
		if err := WriteString(name, io.Discard, 1, "static"); err == nil {
			t.Errorf("accepted invalid or missing page %q", name)
		}
	}
	if err := WriteString("first/page.templ", io.Discard, 0, "static"); err == nil {
		t.Fatal("index zero accepted")
	}
}
