package web_test

import (
	"bytes"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/progresshans/godj/web"
)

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
