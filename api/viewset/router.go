// Package viewset binds typed endpoints to model collection and detail routes.
// The application's admission, transaction, input and output declarations stay
// on each endpoint. Register only the actions the model should expose.
package viewset

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/api/endpoint"
	"github.com/progresshans/godj/api/openapi"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/schema/ir"
	"github.com/progresshans/godj/web"
)

// Config assigns an explicit URL and installed namespace. BaseName defaults to
// the Schema IR model name. The detail converter uses the model's primary key.
type Config struct {
	Namespace string
	Prefix    string
	BaseName  string
	Version   api.PathVersion
}

// Action accepts a standard model operation or a custom mapping by value.
type Action interface {
	Standard | Custom
	mapping() (Custom, error)
}

type Standard uint8

const (
	List Standard = iota + 1
	Create
	Retrieve
	Update
	PartialUpdate
	Destroy
)

func (action Standard) mapping() (Custom, error) {
	switch action {
	case List:
		return Custom{Name: "list", Method: http.MethodGet}, nil
	case Create:
		return Custom{Name: "create", Method: http.MethodPost}, nil
	case Retrieve:
		return Custom{Name: "detail", Method: http.MethodGet, Detail: true}, nil
	case Update:
		return Custom{Name: "update", Method: http.MethodPut, Detail: true}, nil
	case PartialUpdate:
		return Custom{Name: "patch", Method: http.MethodPatch, Detail: true}, nil
	case Destroy:
		return Custom{Name: "delete", Method: http.MethodDelete, Detail: true}, nil
	default:
		return Custom{}, errors.New("viewset: unknown standard action")
	}
}

// Named keeps the standard method and collection/detail scope while choosing
// the published operation suffix, for example "partial-update".
func (action Standard) Named(name string) Custom {
	mapping, _ := action.mapping()
	mapping.Name = name
	return mapping
}

// Custom adds a method on the collection or on one object. Path is an optional
// static suffix without leading or trailing slashes. Name is the operation suffix.
type Custom struct {
	Name   string
	Method string
	Path   string
	Detail bool
}

func (action Custom) mapping() (Custom, error) {
	if action.Name == "" || strings.Contains(action.Name, ":") || action.Method == "" {
		return Custom{}, errors.New("viewset: custom action requires a local name and HTTP method")
	}
	if action.Path != "" {
		desc, err := web.DescribeRoutePath("/" + action.Path + "/")
		if err != nil || len(desc.Parameters) != 0 {
			return Custom{}, fmt.Errorf("viewset: invalid static action path %q", action.Path)
		}
	}
	return action, nil
}

// Binding retains the input/output types until the endpoint is prepared.
type Binding struct {
	action Custom
	err    error
	build  prepareAction
}

type prepareAction func(api.Authentication, web.Route, []string) (endpoint.Endpoint, error)

func Bind[I, O any, A Action](action A, config endpoint.Config[I, O]) Binding {
	mapping, err := action.mapping()
	if err != nil {
		return Binding{err: err}
	}
	if config.Route.Handler != nil || config.Route.Name != "" || config.Route.Path != "" || config.Route.Method != "" {
		return Binding{err: errors.New("viewset: the model action supplies the endpoint route")}
	}
	config.Success = slices.Clone(config.Success)
	config.Errors = slices.Clone(config.Errors)
	return Binding{action: mapping, build: func(authentication api.Authentication, route web.Route, _ []string) (endpoint.Endpoint, error) {
		bound := config
		bound.Route = route
		return endpoint.New(authentication, bound)
	}}
}

// HeadOf registers HEAD at the GET action's path, with its name suffixed by
// "-head". Reuse the GET configuration to perform the same checks and lookup.
// The web transport sends its response headers and omits the representation.
func HeadOf[I, O any, A Action](action A, config endpoint.Config[I, O]) Binding {
	mapping, err := action.mapping()
	if err != nil {
		return Binding{err: err}
	}
	if mapping.Method != http.MethodGet {
		return Binding{err: errors.New("viewset: HEAD requires a GET action")}
	}
	mapping.Name += "-head"
	mapping.Method = http.MethodHead
	return Bind(mapping, config)
}

type modelAction struct {
	route       web.Route
	methodGroup string
	build       prepareAction
}

type Registration struct {
	name    string
	actions []modelAction
}

func Model[M any](manager orm.Manager[M], config Config, actions ...Binding) (Registration, error) {
	metadata, err := manager.Metadata()
	if err != nil {
		return Registration{}, fmt.Errorf("viewset: model metadata: %w", err)
	}
	if config.BaseName == "" {
		config.BaseName = metadata.Name
	}
	if config.Namespace == "" || strings.Contains(config.Namespace, ":") || strings.Contains(config.BaseName, ":") || len(actions) == 0 {
		return Registration{}, errors.New("viewset: model requires a namespace, local basename and at least one action")
	}
	prefix, err := web.DescribeRoutePath(config.Prefix)
	if err != nil || len(prefix.Parameters) != 0 {
		return Registration{}, fmt.Errorf("viewset: expected a static collection prefix: %q", config.Prefix)
	}
	key := ""
	for _, field := range metadata.Fields {
		if field.PrimaryKey && field.Kind == ir.FieldAuto {
			key = field.Name
		}
	}
	mounted, err := config.Version.Route(web.Route{Name: config.Namespace + ":" + config.BaseName, Path: config.Prefix})
	if err != nil {
		return Registration{}, err
	}
	result := Registration{name: mounted.Name}
	base := strings.TrimSuffix(mounted.Path, "/")
	trailing := strings.TrimPrefix(mounted.Path, base)
	for _, binding := range actions {
		if binding.err != nil {
			return Registration{}, binding.err
		}
		if binding.build == nil {
			return Registration{}, errors.New("viewset: invalid action binding")
		}
		action := binding.action
		path := base
		if action.Detail {
			if key == "" {
				return Registration{}, errors.New("viewset: an AutoField primary key is required for detail actions")
			}
			path += "/<int64:" + key + ">"
		}
		if action.Path != "" {
			path += "/" + action.Path
		}
		path += trailing
		group := path
		if action.Detail {
			// The same int64 route can use different parameter names for reversal.
			group = strings.Replace(path, "<int64:"+key+">", "<int64>", 1)
		}
		result.actions = append(result.actions, modelAction{
			route: web.Route{Name: result.name + "-" + action.Name, Method: action.Method, Path: path}, methodGroup: group, build: binding.build,
		})
	}
	return result, nil
}

// Router owns the prepared endpoints. OpenAPI and the web application consume
// the same authenticated handlers and route declarations.
type Router struct {
	authentication api.Authentication
	endpoints      []endpoint.Endpoint
	routes         []web.Route
}

func New(authentication api.Authentication, models ...Registration) (Router, error) {
	if len(models) == 0 {
		return Router{}, errors.New("viewset: register at least one model")
	}
	result := Router{authentication: authentication}
	names := make(map[string]bool, len(models))
	methods := make(map[string][]string)
	for _, model := range models {
		if model.name == "" || names[model.name] {
			return Router{}, fmt.Errorf("viewset: empty or duplicate model registration %q", model.name)
		}
		names[model.name] = true
		for _, action := range model.actions {
			methods[action.methodGroup] = append(methods[action.methodGroup], action.route.Method)
		}
	}
	for path, values := range methods {
		slices.Sort(values)
		methods[path] = slices.Compact(values)
	}
	for _, model := range models {
		for _, action := range model.actions {
			item, err := action.build(authentication, action.route, methods[action.methodGroup])
			if err != nil {
				return Router{}, fmt.Errorf("viewset: %s: %w", action.route.Name, err)
			}
			operation, err := item.Operation()
			if err != nil {
				return Router{}, err
			}
			result.routes = append(result.routes, operation.Route)
			result.endpoints = append(result.endpoints, item)
		}
	}
	if err := web.ValidateRouteDeclarations(result.routes); err != nil {
		return Router{}, fmt.Errorf("viewset: %w", err)
	}
	return result, nil
}

func (r Router) Routes() []web.Route { return slices.Clone(r.routes) }

// Endpoints permits an application to collect schema components together with
// endpoints mounted outside a model collection.
func (r Router) Endpoints() []endpoint.Endpoint { return slices.Clone(r.endpoints) }

// OpenAPI snapshots the mounted operations. Pass the JSON negotiation policy
// installed in the web application, or its zero value for no negotiation.
func (r Router) OpenAPI(title, version string, policy api.JSONPolicy) (openapi.Document, error) {
	if len(r.endpoints) == 0 {
		return openapi.Document{}, errors.New("viewset: router has no endpoints")
	}
	operations, schemas, err := endpoint.Collect(r.endpoints)
	if err != nil {
		return openapi.Document{}, err
	}
	return openapi.New(openapi.Config{Title: title, Version: version, Authentication: r.authentication, Operations: operations, Schemas: schemas, JSONPolicy: policy})
}
