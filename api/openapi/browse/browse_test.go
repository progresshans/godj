package browse_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/api/openapi"
	"github.com/progresshans/godj/api/openapi/browse"
	"github.com/progresshans/godj/apps"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/settings"
	"github.com/progresshans/godj/web"
)

type browserProfile struct{}

func (browserProfile) DescribeAuthentication() (api.AuthenticationDescription, error) {
	return api.AuthenticationDescription{Kind: api.AuthenticationSession, SessionCookieName: "session", CSRFCookieName: "csrf", CSRFHeader: "X-CSRF"}, nil
}

func (browserProfile) Require(auth.Permission, api.AuthenticatedHandler, ...auth.Permission) (web.Handler, error) {
	return nil, errors.New("document construction must not invoke admission")
}

func explorerConfig(t *testing.T) browse.Config {
	t.Helper()
	operation := func(name, method string, permission auth.Permission) openapi.Operation {
		return openapi.Operation{
			Route:      web.Route{Name: name, Method: method, Path: "/books/", Handler: func(*web.Request) (web.Response, error) { return api.NoContent() }},
			Permission: permission, Responses: []openapi.Response{{Status: http.StatusNoContent, Description: "No content"}},
		}
	}
	contract, err := openapi.New(openapi.Config{Title: "Books", Version: "v1", Authentication: browserProfile{},
		Operations: []openapi.Operation{operation("library:read", "GET", "library.view"), operation("library:edit", "POST", "library.edit")}})
	if err != nil {
		t.Fatal(err)
	}
	return browse.Config{
		Name: "library:explore", Path: "/docs/api/", Title: "Library API",
		Documents: []browse.Document{{Label: "Current & stable", Path: "/api/v1/openapi.json", Contract: contract}, {Label: "Preview", Path: "/api/v2/openapi.json", Contract: contract}},
		Authorize: auth.PrincipalAuthorizer{}.Allowed,
		Protect: func(next api.AuthenticatedHandler) (web.Handler, error) {
			return func(req *web.Request) (web.Response, error) { return next(req, auth.Principal{}) }, nil
		},
	}
}

func TestExplorerSnapshotsDocumentsBehindPageAdmission(t *testing.T) {
	config := explorerConfig(t)
	principal, err := auth.NewPrincipal(auth.PrincipalConfig{ID: "reader", Active: true, Permissions: []auth.Permission{"library.view", "library.edit"}})
	if err != nil {
		t.Fatal(err)
	}
	admitted, edit := false, false
	checks := make(map[auth.Permission]int)
	config.Authorize = func(_ context.Context, actor auth.Principal, permission auth.Permission) (bool, error) {
		checks[permission]++
		return actor.Has(permission) && (permission != "library.edit" || edit), nil
	}
	config.Protect = func(next api.AuthenticatedHandler) (web.Handler, error) {
		return func(req *web.Request) (web.Response, error) {
			if !admitted {
				return web.NewResponse(http.StatusForbidden, nil, nil)
			}
			return next(req, principal)
		}, nil
	}
	routes, err := browse.Routes(config)
	if err != nil {
		t.Fatal(err)
	}
	config.Documents[0] = browse.Document{Label: "Changed", Path: "/other/"}
	var page web.Handler
	for _, route := range routes {
		if route.Path == config.Path {
			page = route.Handler
			continue
		}
		asset, err := route.Handler(nil)
		if err != nil {
			t.Fatal(err)
		}
		body, err := asset.Body()
		if err != nil || len(body) == 0 || !strings.Contains(route.Path, fmt.Sprintf(".%x.", sha256.Sum256(body))) ||
			!strings.Contains(asset.Header().Get("Cache-Control"), "immutable") {
			t.Fatal("static asset does not match its content-addressed route")
		}
	}
	if page == nil {
		t.Fatal("missing page handler")
	}
	denied, err := page(nil)
	if err != nil || denied.Status() != http.StatusForbidden {
		t.Fatal("page did not use its admission policy")
	}
	configured, err := settings.New(settings.Definition{ProjectName: "library", InstalledApps: []apps.Config{{Name: "example.test/library", Label: "library"}}})
	if err != nil {
		t.Fatal(err)
	}
	app, err := web.NewApplication(web.Config{Settings: configured, Routes: routes})
	if err != nil {
		t.Fatal(err)
	}
	open := func() *httptest.ResponseRecorder {
		r := httptest.NewRecorder()
		app.ServeHTTP(r, httptest.NewRequest("GET", config.Path, nil))
		return r
	}
	admitted = true
	response := open()
	body := response.Body.String()
	if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" ||
		!strings.Contains(body, "Current &amp; stable") || !strings.Contains(body, "/api/v2/openapi.json") || strings.Contains(body, "/other/") ||
		strings.Count(body, `data-forms="library:read"`) != 2 || checks["library.view"] != 1 || checks["library.edit"] != 1 {
		t.Fatal("response did not retain the prepared documents")
	}
	edit = true
	if strings.Count(open().Body.String(), `data-forms="library:read library:edit"`) != 2 || checks["library.edit"] != 2 {
		t.Fatal("the next request reused the preceding account permissions")
	}
}

func TestExplorerRejectsUnusableRoutesAndAdmission(t *testing.T) {
	for name, change := range map[string]func(*browse.Config){
		"missing admission":  func(c *browse.Config) { c.Protect = nil },
		"missing authorizer": func(c *browse.Config) { c.Authorize = nil },
		"missing contract":   func(c *browse.Config) { c.Documents[0].Contract = openapi.Document{} },
		"failed admission": func(c *browse.Config) {
			c.Protect = func(api.AuthenticatedHandler) (web.Handler, error) { return nil, errors.New("unavailable") }
		},
		"missing handler": func(c *browse.Config) {
			c.Protect = func(api.AuthenticatedHandler) (web.Handler, error) { return nil, nil }
		},
		"missing namespace": func(c *browse.Config) { c.Name = "explorer" },
		"missing documents": func(c *browse.Config) { c.Documents = nil },
		"dynamic prefix":    func(c *browse.Config) { c.Path = "/docs/<str:scope>/" },
		"relative document": func(c *browse.Config) { c.Documents[0].Path = "openapi.json" },
		"external document": func(c *browse.Config) { c.Documents[0].Path = "https://example.test/openapi.json" },
		"dynamic document":  func(c *browse.Config) { c.Documents[0].Path = "/api/<str:version>/schema/" },
		"page as document":  func(c *browse.Config) { c.Documents[0].Path = c.Path },
		"duplicate label":   func(c *browse.Config) { c.Documents[1].Label = c.Documents[0].Label },
		"duplicate path":    func(c *browse.Config) { c.Documents[1].Path = c.Documents[0].Path },
	} {
		t.Run(name, func(t *testing.T) {
			config := explorerConfig(t)
			change(&config)
			if routes, err := browse.Routes(config); err == nil || routes != nil {
				t.Fatal("invalid configuration published routes")
			}
		})
	}
}
