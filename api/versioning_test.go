package api_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/apps"
	"github.com/progresshans/godj/settings"
	"github.com/progresshans/godj/web"
)

func TestPathVersionsKeepRegistrationAndReversalTogether(t *testing.T) {
	other := []string{"v2", "1.0", "1_2e0", "v2~rc"}
	versions, err := api.NewPathVersions("/api/", "v1", other...)
	if err != nil {
		t.Fatal(err)
	}
	other[0] = "changed"
	names := versions.Names()
	names[0] = "changed"
	if !slices.Equal(versions.Names(), []string{"v1", "v2", "1.0", "1_2e0", "v2~rc"}) {
		t.Fatal("version registry retained caller storage")
	}
	defaultMount, found := versions.Select("")
	if !found || defaultMount.Value() != "v1" {
		t.Fatal("default selection")
	}
	mounts := []api.PathVersion{{}}
	for _, name := range versions.Names() {
		mount, ok := versions.Select(name)
		if !ok || mount.Value() != name {
			t.Fatal("version not selectable", name)
		}
		mounts = append(mounts, mount)
	}
	var routes []web.Route
	for _, mount := range mounts {
		route, err := mount.Route(web.Route{Name: "catalog:item", Path: "/api/items/<int64:item>/", Method: http.MethodGet,
			Handler: func(request *web.Request) (web.Response, error) {
				id, ok := request.Int64Parameter("item")
				if !ok {
					t.Fatal("lost typed route parameter")
				}
				target, err := mount.Reverse(request, "catalog:item", web.Int64Argument("item", id))
				if err != nil {
					return web.Response{}, err
				}
				return web.NewResponse(http.StatusOK, nil, []byte(target))
			}})
		if err != nil {
			t.Fatal(err)
		}
		routes = append(routes, route)
	}
	conf, err := settings.New(settings.Definition{ProjectName: "versions", InstalledApps: []apps.Config{{Name: "example.test/catalog", Label: "catalog"}}})
	if err != nil {
		t.Fatal(err)
	}
	application, err := web.NewApplication(web.Config{Settings: conf, Routes: routes})
	if err != nil {
		t.Fatal(err)
	}
	for i, mount := range mounts {
		path := "/api/items/7/"
		if mount.Value() != "" {
			path = "/api/" + mount.Value() + "/items/7/"
		}
		rec := httptest.NewRecorder()
		application.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		reversed, err := application.ReverseWith(routes[i].Name, web.Int64Argument("item", 7))
		if err != nil || reversed != path || rec.Code != 200 || rec.Body.String() != path {
			t.Fatalf("%q: reverse %q, HTTP %d %q, error %v", mount.Value(), reversed, rec.Code, rec.Body.String(), err)
		}
	}
	if _, ok := versions.Select("V2"); ok {
		t.Fatal("unsupported spelling selected")
	}
}

func TestPathVersionsRejectAmbiguousMounts(t *testing.T) {
	for _, version := range []string{"", ".", "..", "a/b", "v%2f2", "staging?", "<str:v>", "two versions", "v#two"} {
		if _, err := api.NewPathVersions("/api/", version); err == nil {
			t.Fatalf("accepted ambiguous version %q", version)
		}
	}
	if _, err := api.NewPathVersions("/api/<str:scope>/", "v1"); err == nil {
		t.Fatal("version root contains a parameter")
	}
	if _, err := api.NewPathVersions("/api/", "v1", "v1"); err == nil {
		t.Fatal("duplicate version")
	}
	versions, err := api.NewPathVersions("/api/", "v1")
	if err != nil {
		t.Fatal(err)
	}
	mount, _ := versions.Select("")
	for _, route := range []web.Route{{Name: "catalog:list", Path: "/outside/"}, {Name: "catalog:list", Path: "/<str:site>/items/"}, {Name: "catalog::list", Path: "/api/items/"}} {
		if _, err := mount.Route(route); err == nil {
			t.Fatal("version accepted invalid route", route.Name, route.Path)
		}
	}
	if _, err := mount.Reverse(nil, "catalog:item", web.Int64Argument("item", 1)); err == nil {
		t.Fatal("reverse accepted an absent request")
	}
}
