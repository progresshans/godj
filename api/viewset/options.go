package viewset

import (
	"context"
	"net/http"
	"strings"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/api/endpoint"
	"github.com/progresshans/godj/api/output"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/serializers"
	"github.com/progresshans/godj/web"
)

// OptionsConfig selects the collection, detail or custom action path whose
// methods may be disclosed under Admission. Name is its reverse-name suffix.
type OptionsConfig struct {
	Name, Path           string
	Detail               bool
	Summary, Description string
	Admission            endpoint.Admission
}

// Options publishes the methods registered at this path in the Allow header,
// JSON and OpenAPI. It never looks up an object or invokes another action.
func Options(config OptionsConfig) Binding {
	action, err := (Custom{Name: config.Name, Path: config.Path, Detail: config.Detail, Method: http.MethodOptions}).mapping()
	if err != nil {
		return Binding{err: err}
	}
	return Binding{action: action, build: func(authentication api.Authentication, route web.Route, methods []string) (endpoint.Endpoint, error) {
		shape := output.Object(output.Field("methods", output.Array(output.StringChoices(methods...), len(methods), len(methods)), func(value []string) []string { return value }))
		representation, err := output.New(shape, serializers.Limits{})
		if err != nil {
			return endpoint.Endpoint{}, err
		}
		response, err := representation.Prepare(context.Background(), http.StatusOK, methods)
		if err != nil {
			return endpoint.Endpoint{}, err
		}
		allow := strings.Join(methods, ", ")
		response, err = response.WithHeaders(http.Header{"Content-Type": {api.JSONContentType}, "Allow": {allow}})
		if err != nil {
			return endpoint.Endpoint{}, err
		}
		status := endpoint.Status{Code: http.StatusOK, Description: "The methods registered at this URL."}
		return endpoint.New(authentication, endpoint.Config[struct{}, []string]{
			Route: route, Summary: config.Summary, Description: config.Description, Admission: config.Admission,
			Input: endpoint.NoInput(), Output: representation,
			Success: []endpoint.Status{status.WithHeader("Allow", allow, true)},
			Handle:  func(*web.Request, auth.Principal, struct{}) (output.Prepared[[]string], error) { return response, nil },
		})
	}}
}
