package apiapp

import (
	"fmt"
	"net/http"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/examples/article/articleapp"
	"github.com/progresshans/godj/web"
)

// Version prepares a canonical Article mount. An empty selection chooses v1.
// Each mount retains the same repository, account checks and creation quota.
func (a *Application) Version(name string) (*Application, error) {
	if a == nil || a.document == nil {
		return nil, fmt.Errorf("article api version: application is unprepared")
	}
	version, ok := a.versions.Select(name)
	if !ok {
		return nil, fmt.Errorf("article api: unsupported version %q", name)
	}
	mounted := *a
	mounted.version = version
	document, err := mounted.buildDocument()
	if err != nil {
		return nil, err
	}
	mounted.document = &document
	return &mounted, nil
}

func (a *Application) documentRoute() (web.Route, error) {
	handler, err := a.authentication.Require(articleapp.ArticleViewPermission, func(*web.Request, auth.Principal) (web.Response, error) {
		return a.document.Response()
	})
	if err != nil {
		return web.Route{}, err
	}
	return a.version.Route(web.Route{Name: OpenAPIRouteName, Method: http.MethodGet, Path: OpenAPIPath, Handler: handler})
}

// PublishedRoutes returns the unversioned public contract and each explicitly
// versioned API, including its permission-protected OpenAPI document.
func (a *Application) PublishedRoutes() ([]web.Route, error) {
	if a == nil || a.document == nil || a.version.Value() != "" {
		return nil, fmt.Errorf("article api: publish versions from the unversioned application")
	}
	mounts := []*Application{a}
	for _, name := range a.versions.Names() {
		mounted, err := a.Version(name)
		if err != nil {
			return nil, err
		}
		mounts = append(mounts, mounted)
	}
	var routes []web.Route
	for _, mounted := range mounts {
		doc, err := mounted.documentRoute()
		if err != nil {
			return nil, err
		}
		routes = append(routes, mounted.Routes()...)
		routes = append(routes, doc)
	}
	if err := web.ValidateRouteDeclarations(routes); err != nil {
		return nil, err
	}
	return routes, nil
}
