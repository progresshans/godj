package identityaccount

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/progresshans/godj/i18n"
	accountmodel "github.com/progresshans/godj/identity/model"
	"github.com/progresshans/godj/sessions"
	"github.com/progresshans/godj/timezone"
	"github.com/progresshans/godj/web/sessionauth"
)

type readerPreferences struct {
	manager   *sessions.Manager
	languages *i18n.Languages
	reader    sessions.ID
	reads     atomic.Int32
}

func (p *readerPreferences) Sessions() *sessions.Manager { return p.manager }
func (p *readerPreferences) Languages() *i18n.Languages  { return p.languages }
func (p *readerPreferences) Read(_ context.Context, id sessions.ID) (accountmodel.LocaleSettings, bool, error) {
	p.reads.Add(1)
	return accountmodel.LocaleSettings{Language: "ko", TimeZone: "Asia/Seoul", Revision: 1}, id == p.reader, nil
}
func (*readerPreferences) Save(context.Context, sessions.ID, accountmodel.LocaleSettings) error {
	return errors.New("unexpected write while serving a reader")
}

func TestAccountLocaleOnStandardHandlers(t *testing.T) {
	store, err := sessions.NewMemoryStore(2)
	if err != nil {
		t.Fatal(err)
	}
	manager, err := sessions.NewManager(store, sessions.Config{})
	if err != nil {
		t.Fatal(err)
	}
	record, err := manager.Create(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	guard := constructionGuard{t, manager}
	auth, err := sessionauth.New(sessionauth.Config{Sessions: manager, Authenticator: guard, Authorizer: guard,
		LoginPath: "/login/", FallbackPath: "/page/", AllowedNextPaths: []string{"/page/"}})
	if err != nil {
		t.Fatal(err)
	}
	languages, err := i18n.NewLanguages(i18n.Config{Default: "en", Supported: []string{"en", "fr", "ko"}, CookieName: "reader_language"})
	if err != nil {
		t.Fatal(err)
	}
	english, err := i18n.NewLanguages(i18n.Config{Default: "en", Supported: []string{"en"}})
	if err != nil {
		t.Fatal(err)
	}
	zone, err := timezone.Parse("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	options := i18n.FormatOptions{GroupThousands: true, DisplayZone: zone}
	preferences := &readerPreferences{manager: manager, languages: languages, reader: record.ID()}
	account := &Application{auth: auth, preferences: preferences}
	page := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		formats := i18n.FormatsFromContext(r.Context())
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Errorf("standard writer lost flush: %v", err)
			return
		}
		fmt.Fprint(w, formats.Language(), " ", formats.Options().DisplayZone.Name(), " ", formats.Number("12345"))
	})
	mux := http.NewServeMux()
	mux.Handle("/outer-account/", account.Localize(languages.FormHandler(options, page)))
	mux.Handle("/outer-language/", account.LocalizeHTML(options, account.Localize(page)))
	mux.Handle("/english/", account.Localize(english.FormHandler(options, page)))
	mux.Handle("/english-outside/", english.FormHandler(options, account.Localize(page)))
	server := httptest.NewServer(mux)
	defer server.Close()
	for _, c := range []struct {
		name, path, language, body string
		signedIn                   bool
	}{
		{"outer_account", "/outer-account/", "ko", "ko Asia/Seoul 12,345", true},
		{"outer_language", "/outer-language/", "ko", "ko Asia/Seoul 12,345", true},
		{"narrow_inside", "/english/", "en", "en Asia/Seoul 12,345", true},
		{"narrow_outside", "/english-outside/", "en", "en Asia/Seoul 12,345", true},
		{"guest", "/outer-language/", "fr", "fr Europe/Paris 12\u00a0345", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+c.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			req.AddCookie(&http.Cookie{Name: "reader_language", Value: "fr"})
			before := preferences.reads.Load()
			wantReads := int32(0)
			if c.signedIn {
				req.AddCookie(&http.Cookie{Name: sessionauth.DefaultSessionCookieName, Value: record.ID().Encoded()})
				wantReads = 1
			}
			res, err := server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			body, err := io.ReadAll(res.Body)
			if err != nil || string(body) != c.body || res.StatusCode != http.StatusOK ||
				!slices.Equal(res.Header.Values("Content-Language"), []string{c.language}) ||
				!slices.Equal(res.Header.Values("Vary"), []string{"Accept-Language", "Cookie"}) ||
				res.Header.Get("Cache-Control") != "no-store" || preferences.reads.Load()-before != wantReads {
				t.Fatalf("body %q, headers %v, reads %d, err %v", body, res.Header, preferences.reads.Load()-before, err)
			}
		})
	}
}
