package messagecatalog

import (
	"bytes"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vorlif/spreak/catalog/po"
)

func TestExtractAuthoredGoAndTempl(t *testing.T) {
	fsys := fstest.MapFS{
		"main.go": {Data: []byte(`package desk
import l "github.com/progresshans/godj/i18n"
func handler(m l.Messages) {
 // Translators: A navigation link.
 l.Pgettext(m,"nav",("Set"+"tings"))
 { l := other; l.Gettext(m,"unrelated") }
}`)},
		"view.templ":    {Data: []byte("package desk\nimport . \"github.com/progresshans/godj/i18n\"\ntempl view(m Messages) {\n\t<h1>{ Ngettext(m, `line`, `lines`, 2) }</h1>\n}\n")},
		"view_templ.go": {Data: []byte("unbuilt previous template")}, "other/go.mod": {}, "other/broken.templ": {Data: []byte("not our module")}, "testdata/broken.templ": {Data: []byte("fixture")},
	}
	actual, err := Extract(t.Context(), fsys, "desk")
	if err != nil {
		t.Fatal(err)
	}
	again, err := Extract(t.Context(), fsys, "desk")
	if err != nil || !bytes.Equal(actual, again) {
		t.Fatal("unstable extraction", err)
	}
	doc, err := po.Parse(actual)
	if err != nil {
		t.Fatal(err)
	}
	title := doc.GetMessage("nav", "Settings")
	if title == nil || title.Comment.Extracted != "A navigation link." || len(title.Comment.References) != 1 || title.Comment.References[0].Path != "main.go" || title.Comment.References[0].Line != 5 {
		t.Fatalf("wrong source or translator note: %s", actual)
	}
	count := doc.GetMessage("", "line")
	if count == nil || count.IDPlural != "lines" || len(count.Comment.References) != 1 || count.Comment.References[0].Path != "view.templ" || count.Comment.References[0].Line != 4 || doc.GetMessage("", "unrelated") != nil {
		t.Fatalf("wrong authored messages: %s", actual)
	}
}

func TestExtractReportsConflictingOrDynamicMessages(t *testing.T) {
	const prefix = "package test\nimport l \"github.com/progresshans/godj/i18n\"\nfunc f(m l.Messages, s string){\n"
	for _, calls := range []string{`l.Gettext(m,s)`, `l.Ngettext(m,"book","books",2);l.Gettext(m,"book")`, `l.Gettext(m,"")`} {
		fsys := fstest.MapFS{"bad.go": {Data: []byte(prefix + calls + "\n}")}}
		if _, err := Extract(t.Context(), fsys, "app"); err == nil || !strings.Contains(err.Error(), "bad.go:4:") {
			t.Fatalf("missing source diagnostic for %s: %v", calls, err)
		}
	}
}
