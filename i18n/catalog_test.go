package i18n_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strconv"
	"testing"
	"testing/fstest"

	"github.com/progresshans/godj/i18n"
	"golang.org/x/text/language"
)

func TestProjectCatalogMatchesDjango(t *testing.T) {
	const base = "../examples/localized"
	raw, err := os.ReadFile(base + "/testdata/django61-catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Django, Domain string
		Files          map[string]string `json:"mo_sha256"`
		Cases          []struct {
			Locale, Count, Title, Action, State, Books, Reserved string
			DueLabel                                             string `json:"due_label"`
			MissingContext                                       string `json:"missing_context"`
			MissingPluralContext                                 string `json:"missing_plural_context"`
			MissingPlural                                        string `json:"missing_plural"`
		}
	}
	if err := json.Unmarshal(raw, &golden); err != nil || golden.Django != "6.1" || len(golden.Cases) != 36 || len(golden.Files) != 3 {
		t.Fatalf("incomplete reference: %v", err)
	}
	files := os.DirFS(base + "/locale")
	for filename, want := range golden.Files {
		b, e := fs.ReadFile(files, filename)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(b)
		if hex.EncodeToString(h[:]) != want {
			t.Fatalf("reference used different %s", filename)
		}
	}
	langs, err := i18n.NewLanguages(i18n.Config{Default: "en", Supported: []string{"en", "fr-CA", "pl", "es"}})
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := langs.LoadCatalog(t.Context(), files, golden.Domain)
	if err != nil {
		t.Fatal(err)
	}
	if got := i18n.Pgettext(catalog.For(language.MustParse("pl-PL")), "catalog action", "Open"); got != "Otwórz" {
		t.Fatal("regional API lookup missed the supported Polish catalog", got)
	}
	for _, c := range golden.Cases {
		t.Run(c.Locale+"/"+c.Count, func(t *testing.T) {
			t.Parallel()
			count, err := strconv.ParseInt(c.Count, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			m := catalog.For(language.MustParse(c.Locale))
			got := [...]string{
				i18n.Gettext(m, "Library desk"), i18n.Gettext(m, "Return by"), i18n.Pgettext(m, "catalog action", "Open"), i18n.Pgettext(m, "catalog state", "Open"), i18n.Ngettext(m, "book", "books", count), i18n.Npgettext(m, "reserved", "book", "books", count), i18n.Pgettext(m, "absent context", "Open"), i18n.Npgettext(m, "absent context", "book", "books", count), i18n.Ngettext(m, "spare copy", "spare copies", count),
			}
			want := [...]string{c.Title, c.DueLabel, c.Action, c.State, c.Books, c.Reserved, c.MissingContext, c.MissingPluralContext, c.MissingPlural}
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestProjectCatalogFallbackAndSnapshot(t *testing.T) {
	langs, err := i18n.NewLanguages(i18n.Config{Default: "fr", Supported: []string{"es", "fr"}})
	if err != nil {
		t.Fatal(err)
	}
	name := "fr/LC_MESSAGES/library.mo"
	source, err := os.ReadFile("../examples/localized/locale/" + name)
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{name: {Data: source}}
	c, err := langs.LoadCatalog(t.Context(), files, "library")
	if err != nil {
		t.Fatal(err)
	}
	if got := i18n.Gettext(c.For(language.Spanish), "Library desk"); got != "Accueil de la bibliothèque" {
		t.Fatal(got)
	}
	if got := i18n.Gettext(c.For(language.Japanese), "Library desk"); got != "Accueil de la bibliothèque" {
		t.Fatal(got)
	}
	files[name].Data = []byte("incomplete")
	if bad, err := langs.LoadCatalog(t.Context(), files, "library"); err == nil || bad != nil {
		t.Fatal("published invalid catalog", err)
	}
	if got := i18n.Ngettext(c.For(language.French), "book", "books", 0); got != "livre" {
		t.Fatal("existing snapshot changed", got)
	}
	delete(files, name)
	files["es/LC_MESSAGES/library.mo"] = &fstest.MapFile{Data: source}
	if _, err := langs.LoadCatalog(t.Context(), files, "library"); err == nil {
		t.Fatal("accepted a mislabeled catalog")
	}
	if _, err := langs.LoadCatalog(t.Context(), files, "../another"); err == nil {
		t.Fatal("accepted an invalid domain")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := langs.LoadCatalog(ctx, files, "library"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	var empty i18n.Messages
	if i18n.Gettext(empty, "100% ready") != "100% ready" || i18n.Gettext(empty, "") != "" || i18n.Npgettext(empty, "action", "one", "many", 0) != "many" {
		t.Fatal("source fallback changed")
	}
}
