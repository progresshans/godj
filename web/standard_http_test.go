package web_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/progresshans/godj/storage"
	"github.com/progresshans/godj/web"
)

func TestNamedRouterAndServeMuxDispatch(t *testing.T) {
	for _, prefix := range []string{"/admin", "/staff"} {
		app := newTestApplication(t, web.Config{Routes: []web.Route{{Name: "articles:entry", Method: "GET", Path: prefix + "/<int64:id>/", Handler: textHandler("entry")}}})
		path, err := app.ReverseWith("articles:entry", web.Int64Argument("id", 7))
		if err != nil || path != prefix+"/7/" {
			t.Fatalf("reverse: %q, %v", path, err)
		}
		mux := http.NewServeMux()
		mux.HandleFunc("GET "+prefix+"/{id}/{$}", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, r.PathValue("id")) })
		for _, tc := range []struct {
			method, path    string
			godj, stdlib    int
			allow, muxAllow string
		}{
			{"GET", path, 200, 200, "", ""}, {"HEAD", path, 405, 200, "GET", ""}, {"POST", path, 405, 405, "GET", "GET, HEAD"},
			{"GET", prefix + "/cat/", 404, 200, "", ""}, {"GET", prefix + "/7", 404, 307, "", ""},
			{"GET", prefix + "/a%2Fb/", 404, 200, "", ""}, {"GET", "/missing", 404, 404, "", ""},
		} {
			t.Run(prefix[1:]+"/"+tc.method+tc.path, func(t *testing.T) {
				for _, probe := range []struct {
					handler http.Handler
					status  int
					allow   string
				}{{app, tc.godj, tc.allow}, {mux, tc.stdlib, tc.muxAllow}} {
					res := httptest.NewRecorder()
					probe.handler.ServeHTTP(res, httptest.NewRequest(tc.method, "http://example.test"+tc.path, nil))
					if res.Code != probe.status || res.Header().Get("Allow") != probe.allow {
						t.Fatalf("%T %s %s status=%d Allow=%q", probe.handler, tc.method, tc.path, res.Code, res.Header().Get("Allow"))
					}
				}
			})
		}
	}
}

func TestStoredDownloadAndServeContentPolicies(t *testing.T) {
	backend := newFileHTTPMemory(t)
	if _, err := backend.Save(t.Context(), "file.bin", strings.NewReader("0123456789"), storage.SaveOptions{}); err != nil {
		t.Fatal(err)
	}
	app, _ := fileHTTPApplication(t, backend, 0)
	etag := fileHTTPRequest(t, app, "GET", nil).Header().Get("ETag")
	if etag == "" {
		t.Fatal("missing opened-file version")
	}
	standard := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, err := backend.Open(r.Context(), "file.bin")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		w.Header().Set("ETag", etag)
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Cache-Control", "no-store")
		http.ServeContent(w, r, "file.bin", time.Time{}, file.(io.ReadSeeker))
	})
	for _, tc := range []struct {
		name, method string
		headers      http.Header
		ours, theirs int
	}{
		{"full", "GET", nil, 200, 200}, {"partial", "GET", http.Header{"Range": {"bytes=2-4"}}, 206, 206},
		{"head_range", "HEAD", http.Header{"Range": {"bytes=2-4"}}, 200, 206},
		{"current", "GET", http.Header{"If-None-Match": {etag}}, 304, 304},
		{"stale", "GET", http.Header{"If-Match": {`"other"`}}, 412, 412},
		{"no_overlap", "GET", http.Header{"Range": {"bytes=20-"}}, 416, 416},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := fileHTTPRequest(t, app, tc.method, tc.headers), fileHTTPRequest(t, standard, tc.method, tc.headers)
			if a.Code != tc.ours || b.Code != tc.theirs {
				t.Fatalf("GoDj=%d ServeContent=%d", a.Code, b.Code)
			}
			if tc.name == "partial" && (a.Body.String() != "234" || b.Body.String() != a.Body.String()) {
				t.Fatal("invalid selected bytes")
			}
			if tc.name == "no_overlap" && (a.Header().Get("Cache-Control") != "no-store" || a.Body.Len() != 0 || b.Body.Len() == 0) {
				t.Fatal("error response policy changed")
			}
		})
	}
}

func TestConflictingStandardPatternsAndNamedConverters(t *testing.T) {
	routes := []web.Route{
		{Name: "articles:integer", Method: "GET", Path: "/admin/<int64:id>/", Handler: textHandler("number")},
		{Name: "articles:text", Method: "GET", Path: "/admin/<str:text>/", Handler: textHandler("text")},
	}
	if err := web.ValidateRouteDeclarations(routes); err == nil {
		t.Fatal("ambiguous converters were accepted")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /admin/{id}/{$}", func(http.ResponseWriter, *http.Request) {})
	defer func() {
		if recover() == nil {
			t.Error("expected ServeMux to report the overlapping pattern")
		}
	}()
	mux.HandleFunc("GET /admin/{text}/{$}", func(http.ResponseWriter, *http.Request) {})
}
