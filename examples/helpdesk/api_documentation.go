package helpdesk

import (
	"context"
	"fmt"
	"net/http"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/api/openapi/browse"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/web"
)

const (
	APIDocsPath = "/docs/api/"
	OpenAPIPath = "/api/openapi.json"
)

// DocumentationRoutes publishes the OpenAPI snapshot and its browser using
// the API's authentication and the caller's document permission. Authorize
// must use the same permission checks as the registered resource handlers.
// Each resource continues to enforce the application's selected category.
func (a *API) DocumentationRoutes(permission auth.Permission, authorize func(context.Context, auth.Principal, auth.Permission) (bool, error)) ([]web.Route, error) {
	document, err := a.OpenAPI()
	if err != nil {
		return nil, err
	}
	protect := func(handler api.AuthenticatedHandler) (web.Handler, error) {
		return a.authentication.Require(permission, handler)
	}
	page, err := browse.Routes(browse.Config{
		Name: "helpdesk:api-explorer", Path: APIDocsPath, Title: "Helpdesk API",
		Documents: []browse.Document{{Label: "Helpdesk", Path: OpenAPIPath, Contract: document}},
		Protect:   protect, Authorize: authorize,
	})
	if err != nil {
		return nil, err
	}
	raw, err := protect(func(*web.Request, auth.Principal) (web.Response, error) {
		return document.Response()
	})
	if err != nil {
		return nil, err
	}
	routes := append(page, web.Route{Name: "helpdesk:openapi", Method: http.MethodGet, Path: OpenAPIPath, Handler: raw})
	if err := web.ValidateRouteDeclarations(routes); err != nil {
		return nil, fmt.Errorf("helpdesk API documentation: %w", err)
	}
	return routes, nil
}
