package web_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/web"
)

func TestNegotiatedHTTPRepresentations(t *testing.T) {
	languages, err := i18n.NewLanguages(i18n.Config{Default: "en", Supported: []string{"en", "fr", "ko"}, CookieName: "lang"})
	if err != nil {
		t.Fatal(err)
	}
	typed := func(r *web.Request) (web.Response, error) {
		h := http.Header{"Vary": {"Origin, aCcEpT-LaNgUaGe"}, "Set-Cookie": {"two=2", "three=3"}}
		switch r.Path() {
		case "/multilingual/":
			h["Content-Language"] = []string{"en", "ko"}
			h.Set("Vary", "*")
		case "/fallback/":
		default:
			h.Set("Content-Language", "ko")
		}
		if r.Path() == "/stream/" {
			return web.NewStreamResponse(http.StatusOK, h, func(context.Context) (web.Stream, error) {
				return web.Stream{Reader: io.NopCloser(strings.NewReader("ok")), Size: 2}, nil
			})
		}
		return web.NewResponse(http.StatusOK, h, []byte("ok"))
	}
	var routes []web.Route
	for _, name := range []string{"book", "multilingual", "fallback", "authored", "stream"} {
		routes = append(routes, web.Route{Name: "articles:" + name, Method: http.MethodGet, Path: "/" + name + "/", Handler: typed})
	}
	routes = append(routes, web.Route{Name: "articles:head", Method: http.MethodHead, Path: "/book/", Handler: typed})
	app := languages.FormHandler(i18n.FormatOptions{}, newTestApplication(t, web.Config{Routes: routes}))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Vary", "Origin")
		w.Header().Add("Set-Cookie", "one=1")
		if r.URL.Path == "/authored/" {
			w.Header().Set("Content-Language", "de")
		}
		app.ServeHTTP(w, r)
	}))
	defer server.Close()
	for _, c := range []struct {
		method, path string
		audience     []string
	}{
		{"GET", "book", []string{"ko"}},
		{"HEAD", "book", []string{"ko"}},
		{"GET", "stream", []string{"ko"}},
		{"GET", "multilingual", []string{"en", "ko"}},
		{"GET", "fallback", []string{"fr"}},
		{"GET", "authored", []string{"de", "ko"}},
	} {
		t.Run(c.method+"_"+c.path, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), c.method, server.URL+"/"+c.path+"/", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Accept-Language", "fr")
			res, err := server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			body, err := io.ReadAll(res.Body)
			expected := "ok"
			if c.method == http.MethodHead {
				expected = ""
			}
			if err != nil || res.StatusCode != http.StatusOK || string(body) != expected || !slices.Equal(res.Header.Values("Content-Language"), c.audience) {
				t.Fatalf("status %d, audience %q, body %q, err %v", res.StatusCode, res.Header.Values("Content-Language"), body, err)
			}
			vary := []string{"Origin", "Accept-Language", "Cookie"}
			if c.path == "multilingual" {
				vary = []string{"*"}
			}
			if !slices.Equal(res.Header.Values("Vary"), vary) || !slices.Equal(res.Header.Values("Set-Cookie"), []string{"one=1", "two=2", "three=3"}) {
				t.Fatal(res.Header)
			}
		})
	}
}

func TestHTTPHandlerReadsTransportTrailers(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.Copy(io.Discard, r.Body); err != nil {
			http.Error(w, "body read failed", http.StatusBadRequest)
			return
		}
		w.Header().Set("X-Observed", r.PathValue("id")+"/"+r.Trailer.Get("X-Result"))
		w.WriteHeader(http.StatusNoContent)
	})
	site := httptest.NewServer(newTestApplication(t, web.Config{Routes: []web.Route{
		{Name: "articles:receive", Method: "POST", Path: "/items/<int64:id>/", Handler: web.HTTPHandler(handler)},
	}}))
	defer site.Close()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, site.URL+"/items/7/", io.NopCloser(strings.NewReader("note")))
	if err != nil {
		t.Fatal(err)
	}
	req.ContentLength = -1
	req.Trailer = http.Header{"X-Result": {"complete"}}
	res, err := site.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent || res.Header.Get("X-Observed") != "7/complete" {
		t.Fatalf("standard route received %d %q", res.StatusCode, res.Header.Get("X-Observed"))
	}
}

func TestHTTPHandlerMultipartOwnership(t *testing.T) {
	for _, mode := range []string{"return", "abort", "outer_middleware"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("TMPDIR", t.TempDir())
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			part, err := form.CreateFormFile("note", "note.txt")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(part, "example"); err != nil {
				t.Fatal(err)
			}
			if err := form.Close(); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/notes/", &body)
			req.Header.Set("Content-Type", form.FormDataContentType())
			if mode == "outer_middleware" {
				if err := req.ParseMultipartForm(1); err != nil {
					t.Fatal(err)
				}
				defer req.MultipartForm.RemoveAll()
			}

			var parsed *multipart.Form
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseMultipartForm(1); err != nil {
					t.Fatal(err)
				}
				parsed = r.MultipartForm
				if mode == "abort" {
					panic(http.ErrAbortHandler)
				}
				w.WriteHeader(http.StatusNoContent)
			})
			app := newTestApplication(t, web.Config{Routes: []web.Route{
				{Name: "articles:note", Method: "POST", Path: "/notes/", Handler: web.HTTPHandler(handler)},
			}})
			response := httptest.NewRecorder()
			func() {
				if mode == "abort" {
					defer func() {
						if recover() != http.ErrAbortHandler {
							t.Error("the handler's abort was not propagated")
						}
					}()
				}
				app.ServeHTTP(response, req)
			}()
			if parsed == nil || len(parsed.File["note"]) != 1 || (mode != "abort" && response.Code != http.StatusNoContent) {
				t.Fatal("standard route did not parse the note")
			}
			defer parsed.RemoveAll()
			file, err := parsed.File["note"][0].Open()
			if file != nil {
				defer file.Close()
			}
			if mode == "outer_middleware" {
				if err != nil {
					t.Fatalf("outer middleware lost its form: %v", err)
				}
			} else if !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("delegated form cleanup: %v", err)
			}
		})
	}
}
