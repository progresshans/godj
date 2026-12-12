package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/chai2010/gettext-go/po"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/settings"
	"github.com/progresshans/godj/web"
	"golang.org/x/net/html"
	"golang.org/x/text/language"
)

func languageHeader(handler http.Handler, tag string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Accept-Language", tag)
		handler.ServeHTTP(w, r)
	})
}

type observedAdminPage struct {
	language string
	controls []string
	headings []string
}

func observeAdminPage(t *testing.T, body string) observedAdminPage {
	t.Helper()
	root, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	var page observedAdminPage
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		switch n.Data {
		case "html":
			for _, a := range n.Attr {
				if a.Key == "lang" {
					page.language = a.Val
				}
			}
		case "a", "button", "h1":
			var words strings.Builder
			for child := range n.Descendants() {
				if child.Type == html.TextNode {
					words.WriteString(child.Data)
				}
			}
			text := strings.TrimSpace(words.String())
			if n.Data == "h1" {
				page.headings = append(page.headings, text)
			} else {
				page.controls = append(page.controls, text)
			}
		}
	}
	return page
}

func TestAdminInterfaceMatchesMountedDjangoControls(t *testing.T) {
	var ref struct {
		Django    string
		Languages map[string]struct {
			BooleanOptions [][]string `json:"boolean_options"`
			Stock          map[string]string
			Controls       map[string]map[string]string
		}
	}
	b, err := os.ReadFile("testdata/django61-interface.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &ref); err != nil {
		t.Fatal(err)
	}
	if ref.Django != "6.1" || len(ref.Languages) != 4 {
		t.Fatal("incomplete Admin reference")
	}

	harness := newSiteApplicationHarness(t, 2)
	client := newSiteHTTPClient(harness.application)
	client.login(t, "admin", "secret", "/admin/articles/")
	for _, tag := range []string{"en", "ko", "fr", "pl"} {
		t.Run(tag, func(t *testing.T) {
			t.Parallel()
			observed := ref.Languages[tag]
			if len(observed.Stock) != 17 || len(observed.Controls["list"]) != 2 || len(observed.Controls["change"]) != 4 {
				t.Fatal("incomplete Django observations", tag)
			}
			m := harness.site.translations.catalog.For(language.MustParse(tag))
			for key, want := range observed.Stock {
				if got := i18n.Gettext(m, key); got != want {
					t.Errorf("%q: %q, want %q", key, got, want)
				}
			}
			boolean, err := forms.BooleanField("approved", forms.WithNullable(), forms.WithWidget(forms.NullBooleanSelect))
			if err != nil {
				t.Fatal(err)
			}
			options := choiceOptionValues(m, boolean, "false")
			if len(options) != 3 || len(observed.BooleanOptions) != len(options) {
				t.Fatal("missing nullable options")
			}
			for i, o := range options {
				want := observed.BooleanOptions[i]
				if len(want) != 2 || o.Value != want[0] || o.Label != want[1] || o.Selected != (o.Value == "false") {
					t.Fatalf("nullable boolean option: %+v, Django %v", o, want)
				}
			}
			app := languageHeader(harness.application, tag)
			page := func(path string) observedAdminPage {
				r := siteServeWithCookies(app, client.cookies, http.MethodGet, path, nil)
				if r.Code != http.StatusOK || r.Header().Get("Content-Language") != tag || !strings.Contains(strings.Join(r.Header().Values("Vary"), ","), "Accept-Language") {
					t.Fatalf("%s: HTTP %d, headers %v", path, r.Code, r.Header())
				}
				p := observeAdminPage(t, r.Body.String())
				if p.language != tag {
					t.Fatalf("%s: document language %q", path, p.language)
				}
				return p
			}
			list, edit := page("/admin/articles/"), page("/admin/articles/change/?id=1")
			for _, want := range observed.Controls["list"] {
				if !slices.Contains(list.controls, want) {
					t.Errorf("list missing %q: %v", want, list.controls)
				}
			}
			// GoDj puts per-row History and Delete in the list operations column.
			for caption, want := range observed.Controls["change"] {
				controls := edit.controls
				if caption == "History" || caption == "Delete" {
					controls = list.controls
				}
				if !slices.Contains(controls, want) {
					t.Errorf("missing %q: %v", want, controls)
				}
			}
			for _, path := range []string{"/admin/", "/admin/articles/add/", "/admin/articles/delete/?id=1", "/admin/articles/history/?id=1"} {
				if len(page(path).headings) != 1 {
					t.Errorf("missing heading on %s", path)
				}
			}
		})
	}
}

func TestAdminInterfaceCatalogsPreserveNamedValues(t *testing.T) {
	source, err := po.LoadFile("locale/admin.pot")
	if err != nil {
		t.Fatal(err)
	}
	names := regexp.MustCompile(`\{[a-z]+\}`)
	type key struct{ context, singular string }
	for _, tag := range []string{"en", "fr", "ko", "pl"} {
		translation, err := po.LoadFile("locale/" + tag + "/LC_MESSAGES/admin.po")
		if err != nil {
			t.Fatal(err)
		}
		entries := make(map[key]po.Message)
		for _, m := range translation.Messages {
			entries[key{m.MsgContext, m.MsgId}] = m
		}
		if len(entries) != len(source.Messages) {
			t.Fatalf("%s domain membership differs", tag)
		}
		for _, id := range source.Messages {
			m, ok := entries[key{id.MsgContext, id.MsgId}]
			if !ok || m.MsgIdPlural != id.MsgIdPlural {
				t.Fatalf("%s missing %q", tag, id.MsgId)
			}
			values := m.MsgStrPlural
			if id.MsgIdPlural == "" {
				values = []string{m.MsgStr}
			}
			if len(values) == 0 {
				t.Fatalf("%s empty plural for %q", tag, id.MsgId)
			}
			want := names.FindAllString(id.MsgId, -1)
			slices.Sort(want)
			for _, value := range values {
				got := names.FindAllString(value, -1)
				slices.Sort(got)
				if value == "" || !slices.Equal(want, got) {
					t.Fatalf("%s lost named values in %q: %q", tag, id.MsgId, value)
				}
			}
		}
	}
	// Explicit English still wins when the project's fallback language is French.
	policy, err := i18n.NewLanguages(i18n.Config{Default: "fr", Supported: []string{"fr", "en"}})
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := loadSiteTranslations(policy, nil)
	if err != nil {
		t.Fatal(err)
	}
	en := catalog.catalog.For(language.English)
	if i18n.Gettext(en, "Save") != "Save" || en.Language() != language.English {
		t.Fatal("lost English to the project fallback")
	}
	if got := replaceText("{actor} / {label}", "{actor}", "{label}", "{label}", "Catalog & Co."); got != "{label} / Catalog & Co." {
		t.Fatal("rescanned a substituted value", got)
	}
}

func TestAdminInterfaceProjectOverridesAndSelectedLanguage(t *testing.T) {
	base := newSiteApplicationHarness(t, 2)
	languages, err := i18n.NewLanguages(i18n.Config{Default: "en", Supported: []string{"en", "fr-CA", "de", "ko"}, CookieName: "desk_language"})
	if err != nil {
		t.Fatal(err)
	}
	config := SiteConfig{Apps: mustApps(t), Namespace: "godj_conformance", Registry: base.site.registry, Auth: base.site.auth,
		Title: "Catalog {principal} & Co.", Languages: languages, LocaleFS: os.DirFS("testdata/browser/locale")}
	site, err := NewSite(config)
	if err != nil {
		t.Fatal(err)
	}
	appSettings, err := settings.New(settings.Definition{ProjectName: "localized_admin", InstalledApps: config.Apps.All()})
	if err != nil {
		t.Fatal(err)
	}
	app, err := web.NewApplication(web.Config{Settings: appSettings, Routes: site.Routes()})
	if err != nil {
		t.Fatal(err)
	}
	client := newSiteHTTPClient(app)
	client.login(t, "admin", "secret", "/admin/articles/")
	client.cookies["desk_language"] = &http.Cookie{Name: "desk_language", Value: "fr-CA"}
	get := func(view http.Handler, path string) (string, observedAdminPage) {
		r := siteServeWithCookies(view, client.cookies, http.MethodGet, path, nil)
		if r.Code != 200 {
			t.Fatalf("%s: HTTP %d", path, r.Code)
		}
		values := r.Header().Values("Content-Language")
		if len(values) != 1 {
			t.Fatalf("%s: expected one Content-Language value, got %v", path, values)
		}
		return values[0], observeAdminPage(t, r.Body.String())
	}
	tag, home := get(languageHeader(app, "ko"), "/admin/")
	if tag != "fr-CA" || home.language != "fr-CA" || !slices.Contains(home.controls, "Déconnexion") || !slices.Contains(home.headings, config.Title) {
		t.Fatalf("project title, cookie or parent translation: %s %+v", tag, home)
	}
	_, edit := get(languageHeader(app, "ko"), "/admin/articles/change/?id=1")
	if !slices.Contains(edit.controls, "Enregistrer la fiche") || !slices.Contains(edit.headings, "Modifier First article") {
		t.Fatal("regional project override or parent fallback", edit)
	}
	// An authenticated application's prior selection takes precedence over the site's cookie.
	outer := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.ServeHTTP(w, r.WithContext(i18n.WithFormats(r.Context(), i18n.FormatsFor(language.Korean, i18n.FormatOptions{}))))
	})
	tag, korean := get(outer, "/admin/articles/change/?id=1")
	if tag != "ko" || korean.language != "ko" || !slices.Contains(korean.controls, "저장") {
		t.Fatal("input and interface language diverged", tag, korean)
	}
	wrapped := languages.FormHandler(i18n.FormatOptions{}, app)
	tag, regional := get(languageHeader(wrapped, "ko"), "/admin/articles/change/?id=1")
	if tag != "fr-CA" || regional.language != "fr-CA" || !slices.Contains(regional.controls, "Enregistrer la fiche") {
		t.Fatal("form middleware and Admin published different languages", tag, regional)
	}
	delete(client.cookies, "desk_language")
	tag, german := get(languageHeader(app, "de"), "/admin/articles/change/?id=1")
	if tag != "de" || german.language != "en" || !slices.Contains(german.controls, "Save") {
		t.Fatal("missing catalog fallback", tag, german)
	}
	config.LocaleFS = fstest.MapFS{"fr_CA/LC_MESSAGES/admin.mo": {Data: []byte("incomplete")}}
	if _, err := NewSite(config); err == nil {
		t.Fatal("published a site with an unreadable project catalog")
	}
}

func TestAdminInterfacePluralNoticesOnRealAction(t *testing.T) {
	confirmed := 0
	client, _, _ := newManagementFormSite(t, auth.PrincipalAuthorizer{}, func(c *ModelConfig[managementFormRow]) {
		c.Actions = []ActionConfig{{Name: "count", Label: "Save", Permission: "accounts.change", Run: func(_ context.Context, _ auth.Principal, ids []int64) (ActionResult, error) {
			return ActionResult{MatchedIDs: ids[:confirmed]}, nil
		}}}
	})
	client.login(t, "admin", "secret", "/admin/accounts/")
	page := client.do("GET", "/admin/accounts/", nil)
	token := siteCSRFToken(t, page.Body.String())
	for _, test := range []struct {
		count int
		want  string
	}{{0, "Zmieniono 0 obiektów."}, {1, "Zmieniono 1 obiekt."}, {2, "Zmieniono 2 obiekty."}, {5, "Zmieniono 5 obiektów."}} {
		confirmed = test.count
		values := url.Values{"csrfmiddlewaretoken": {token}}
		for n := 1; n <= max(1, confirmed); n++ {
			values.Add("selected", strconv.Itoa(n))
		}
		response := client.do("POST", "/admin/accounts/action/count/", values)
		if response.Code != http.StatusFound {
			t.Fatalf("action: HTTP %d %s", response.Code, response.Body.String())
		}
		got := siteServeWithCookies(languageHeader(client.application, "pl"), client.cookies, "GET", response.Header().Get("Location"), nil)
		if got.Code != 200 || !strings.Contains(got.Body.String(), test.want) || !slices.Contains(observeAdminPage(t, got.Body.String()).controls, "Save") {
			t.Fatalf("confirmed count or project action label: %s", got.Body.String())
		}
	}
}
