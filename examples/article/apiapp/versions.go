package apiapp

import (
	"fmt"
	"net/http"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/api/openapi"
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

// ProtectDocument is shared by the raw OpenAPI document and its HTML explorer.
func (a *Application) ProtectDocument(handler api.AuthenticatedHandler) (web.Handler, error) {
	if a == nil || a.document == nil {
		return nil, fmt.Errorf("article api document: application is unprepared")
	}
	return a.authentication.Require(articleapp.ArticleViewPermission, handler)
}

func (a *Application) documentRoute() (web.Route, error) {
	handler, err := a.ProtectDocument(func(*web.Request, auth.Principal) (web.Response, error) {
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
	publication, err := a.Publish()
	return publication.Routes, err
}

// PublishedDocument describes the exact document served by one mounted route.
type PublishedDocument struct {
	Version, Path string
	Contract      openapi.Document
}

type Publication struct {
	Routes    []web.Route
	Documents []PublishedDocument
}

// Publish binds routes and documents from the same startup preparations. The
// document list starts with the default version and ends with the unversioned API.
func (a *Application) Publish() (Publication, error) {
	if a == nil || a.document == nil || a.version.Value() != "" {
		return Publication{}, fmt.Errorf("article api: publish versions from the unversioned application")
	}
	mounts := []*Application{a}
	for _, name := range a.versions.Names() {
		mounted, err := a.Version(name)
		if err != nil {
			return Publication{}, err
		}
		mounts = append(mounts, mounted)
	}
	var publication Publication
	var legacy PublishedDocument
	for _, mounted := range mounts {
		doc, err := mounted.documentRoute()
		if err != nil {
			return Publication{}, err
		}
		publication.Routes = append(publication.Routes, mounted.Routes()...)
		publication.Routes = append(publication.Routes, doc)
		source := PublishedDocument{Version: mounted.version.Value(), Path: doc.Path, Contract: *mounted.document}
		if mounted == a {
			legacy = source
		} else {
			publication.Documents = append(publication.Documents, source)
		}
	}
	if err := web.ValidateRouteDeclarations(publication.Routes); err != nil {
		return Publication{}, err
	}
	publication.Documents = append(publication.Documents, legacy)
	return publication, nil
}
