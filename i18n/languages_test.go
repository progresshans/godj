package i18n_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/timezone"
)

func TestRequestLanguagesAgainstDjango(t *testing.T) {
	raw, err := os.ReadFile("testdata/django61-language.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Django    string
		Supported []string
		Cases     []struct {
			Name, Cookie, Language string
			Header, Vary           []string
			Content                string `json:"content_language"`
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil || reference.Django != "6.1" || len(reference.Cases) != 24 {
		t.Fatal("invalid Django request-language observations", err)
	}
	const cookieName = "godj_language"
	languages, err := i18n.NewLanguages(i18n.Config{Default: "en", Supported: reference.Supported, CookieName: cookieName})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range reference.Cases {
		t.Run(c.Name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			for _, line := range c.Header {
				r.Header.Add("Accept-Language", line)
			}
			if c.Cookie != "" {
				r.AddCookie(&http.Cookie{Name: cookieName, Value: c.Cookie})
			}
			selected := languages.Select(r)
			existing := http.Header{"Vary": {"Origin"}}
			if c.Name == "explicit_response" {
				existing.Set("Content-Language", "de")
			}
			headers := selected.Headers(existing)
			if !strings.EqualFold(selected.Tag().String(), c.Language) || !strings.EqualFold(headers.Get("Content-Language"), c.Content) {
				t.Fatalf("selected %s, sent %q; expected %s, %s", selected.Tag(), headers.Get("Content-Language"), c.Language, c.Content)
			}
			want := append(slices.Clone(c.Vary), "Cookie")
			if !slices.Equal(headers.Values("Vary"), want) || existing.Get("Vary") != "Origin" || len(existing.Values("Vary")) != 1 {
				t.Fatalf("response Vary %v, initial %v, want %v", headers.Values("Vary"), existing, want)
			}
		})
	}
}

func TestRequestLanguagePreferenceAndHeaders(t *testing.T) {
	config := i18n.Config{Default: "en", Supported: []string{"en", "ko", "fr-CA"}, CookieName: "chosen_language"}
	p, err := i18n.NewLanguages(config)
	if err != nil {
		t.Fatal(err)
	}
	config.Supported[1] = "de"
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Accept-Language", "en")
	r.AddCookie(&http.Cookie{Name: "chosen_language", Value: "fr"})
	s := p.SelectForUser(r, "ko-KR")
	h := s.Headers(http.Header{"Vary": {"Origin, aCcEpT-LaNgUaGe", "COOKIE"}, "Cache-Control": {"public, max-age=60"}})
	if s.Tag().String() != "ko" || !slices.Equal(h.Values("Cache-Control"), []string{"public, max-age=60", "no-store"}) ||
		!slices.Equal(h.Values("Vary"), []string{"Origin, aCcEpT-LaNgUaGe", "COOKIE"}) {
		t.Fatal(s.Tag(), h)
	}
	unknown := p.SelectForUser(r, "unknown")
	if unknown.Tag().String() != "fr-CA" {
		t.Fatal("lost valid cookie after unsupported preference", unknown.Tag())
	}
	if wildcard := s.Headers(http.Header{"Vary": {"*"}}).Values("Vary"); !slices.Equal(wildcard, []string{"*"}) {
		t.Fatal(wildcard)
	}
	explicit := s.Headers(http.Header{"vary": {"*"}, "content-language": {"de"}})
	if explicit.Get("Content-Language") != "de" || !slices.Equal(explicit.Values("Vary"), []string{"*"}) {
		t.Fatal("lost explicit representation metadata", explicit)
	}
	single, err := i18n.NewLanguages(i18n.Config{Default: "ko", Supported: []string{"ko"}})
	if err != nil {
		t.Fatal(err)
	}
	if h := single.Select(nil).Headers(nil); !slices.Equal(h.Values("Vary"), []string{"Accept-Language"}) || h.Get("Content-Language") != "ko" || h.Get("Cache-Control") != "" {
		t.Fatal(h)
	}
	if guest := single.SelectForUser(nil, "").Headers(nil); guest.Get("Cache-Control") != "no-store" || guest.Get("Content-Language") != "ko" {
		t.Fatal("the guest response on a personalized route was cacheable", guest)
	}
	var unconfigured i18n.Languages
	if h := unconfigured.Select(r).Headers(nil); len(h) != 0 {
		t.Fatal(h)
	}
	for _, invalid := range []i18n.Config{
		{Default: "en"},
		{Default: "fr", Supported: []string{"en"}},
		{Default: "en", Supported: []string{"en", "EN"}},
		{Default: "en", Supported: []string{"en", "../ko"}},
		{Default: "en", Supported: []string{"en"}, CookieName: "bad name"},
	} {
		if _, err := i18n.NewLanguages(invalid); err == nil {
			t.Fatalf("accepted %+v", invalid)
		}
	}
}

func TestOverlappingRequestsKeepLanguageAndTimeZone(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	p, err := i18n.NewLanguages(i18n.Config{Default: "en", Supported: []string{"en", "ko"}})
	if err != nil {
		t.Fatal(err)
	}
	field, err := forms.DateTimeField("at")
	if err != nil {
		t.Fatal(err)
	}
	form, err := forms.NewSpec([]forms.Field{field})
	if err != nil {
		t.Fatal(err)
	}
	utc := time.Date(2024, 7, 15, 13, 12, 34, 123456000, time.UTC)
	both := make(chan struct{})
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		selected := p.Select(r)
		zone, err := timezone.Parse(r.Header.Get("X-Test-Timezone"))
		if err != nil {
			http.Error(w, "zone", 400)
			return
		}
		zoned, err := form.InTimeZone(zone)
		if err != nil {
			http.Error(w, "form", 500)
			return
		}
		if count.Add(1) == 2 {
			close(both)
		}
		select {
		case <-both:
		case <-ctx.Done():
			http.Error(w, "overlap timed out", 500)
			return
		}
		wall, ok := zoned.Fields()[0].DateTimeText(forms.DateTime(utc))
		if !ok {
			http.Error(w, "clock", 500)
			return
		}
		h := selected.Headers(nil)
		w.Header().Set("Content-Language", h.Get("Content-Language"))
		_ = json.NewEncoder(w).Encode([]string{selected.Tag().String(), wall, utc.Format(time.RFC3339Nano)})
	}))
	defer server.Close()
	result := make(chan error, 2)
	for _, c := range []struct{ lang, zone, wall string }{
		{"en", "America/New_York", "2024-07-15T09:12:34.123456-04:00"},
		{"ko", "Asia/Seoul", "2024-07-15T22:12:34.123456+09:00"},
	} {
		go func() {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
			if err != nil {
				result <- err
				return
			}
			req.Header.Set("Accept-Language", c.lang)
			req.Header.Set("X-Test-Timezone", c.zone)
			resp, err := server.Client().Do(req)
			if err != nil {
				result <- err
				return
			}
			defer resp.Body.Close()
			var out []string
			err = json.NewDecoder(resp.Body).Decode(&out)
			want := []string{c.lang, c.wall, "2024-07-15T13:12:34.123456Z"}
			if err == nil && (resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Language") != c.lang || !slices.Equal(out, want)) {
				err = fmt.Errorf("request %s received %v, headers %v", c.lang, out, resp.Header)
			}
			result <- err
		}()
	}
	for range 2 {
		if err := <-result; err != nil {
			t.Error(err)
		}
	}
}
