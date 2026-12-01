// Package apiapp publishes the bounded authentication-profile-protected Article JSON API.
// It owns explicit Article conversion and route composition while persistence,
// generic JSON primitives, and authentication policy remain in lower packages.
package apiapp

import (
	"fmt"
	"reflect"
	"time"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/api/endpoint"
	bodyinput "github.com/progresshans/godj/api/input"
	"github.com/progresshans/godj/api/openapi"
	"github.com/progresshans/godj/api/output"
	"github.com/progresshans/godj/examples/article/articleapp"
	articlemodels "github.com/progresshans/godj/examples/article/models"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/serializers"
	"github.com/progresshans/godj/web"
)

const (
	Namespace = "godj_conformance"

	ListPath       = "/api/articles/"
	DetailPath     = "/api/articles/<int64:id>/"
	BulkCreatePath = "/api/articles/bulk/"

	ListRouteName    = Namespace + ":article-list"
	DetailRouteName  = Namespace + ":article-detail"
	OpenAPIPath      = "/api/openapi.json"
	OpenAPIRouteName = Namespace + ":article-openapi"

	pageSize              = 2
	maximumSearchBytes    = 64
	maximumQueryBytes     = 4096
	maximumJSONBodyBytes  = 4096
	maximumJSONDepth      = 16
	maximumJSONStringByte = 1024
)

// Application is an immutable Article API adapter. Routes returns detached
// route declarations whose handlers share this read-only configuration.
type Application struct {
	repository     articleapp.Repository
	selected       *selectedAccess
	body           bodyinput.Body[orm.ModelInput[articlemodels.Article]]
	response       output.Output[articlemodels.Article]
	bulkResponse   output.Output[[]articlemodels.Article]
	articleShape   output.Shape[articlemodels.Article]
	authentication api.Authentication
	versions       api.PathVersions
	version        api.PathVersion
	document       *openapi.Document
	jsonPolicy     api.JSONPolicy
	creation       endpoint.Admission
}

// Option configures an Article API at startup.
type Option struct{ creationQuota api.AccountThrottle }

// WithCreationThrottle shares one quota for single and bulk Article creation.
// Pass the same quota when serving multiple versions or authentication profiles.
func WithCreationThrottle(quota api.AccountThrottle) Option { return Option{creationQuota: quota} }

// New validates every construction dependency before publishing any route.
// By default this instance admits 60 creation requests per account per minute.
func New(backend articleapp.Backend, authentication api.Authentication, options ...Option) (*Application, error) {
	repository, err := articleapp.NewRepository(backend)
	if err != nil {
		return nil, fmt.Errorf("article api repository: %w", err)
	}
	if nilAuthentication(authentication) {
		return nil, fmt.Errorf("article api authentication: adapter is nil")
	}
	var creationQuota api.AccountThrottle
	switch {
	case len(options) == 0:
		creationQuota, err = api.NewAccountThrottle(api.AccountThrottleConfig{Requests: 60, Period: time.Minute, MaxEntries: 8192})
		if err != nil {
			return nil, err
		}
	case len(options) == 1 && options[0].creationQuota != nil:
		creationQuota = options[0].creationQuota
	default:
		return nil, fmt.Errorf("article api: expected one non-nil Article creation quota")
	}
	jsonPolicy, err := api.NewJSONPolicy("/api/")
	if err != nil {
		return nil, fmt.Errorf("article api JSON policy: %w", err)
	}
	parserConfig := api.ParserConfig{
		MaxBodyBytes: maximumJSONBodyBytes,
		JSONLimits: serializers.Limits{
			MaxDocumentBytes: maximumJSONBodyBytes,
			MaxDepth:         maximumJSONDepth,
			MaxStringBytes:   maximumJSONStringByte,
		},
	}
	spec, err := articleSpec()
	if err != nil {
		return nil, fmt.Errorf("article api serializer: %w", err)
	}
	descriptor := articlemodels.ArticleDescriptor{}
	encoder, err := serializers.NewModelEncoder(spec, descriptor.Metadata(), descriptor.WriteFieldValue)
	if err != nil {
		return nil, fmt.Errorf("article api encoder: %w", err)
	}
	body, err := prepareArticleInput(repository.ModelResource(), spec, parserConfig)
	if err != nil {
		return nil, fmt.Errorf("article api typed input: %w", err)
	}
	shape := output.Named("Article", output.Model(encoder))
	response, err := output.New(shape, serializers.Limits{})
	if err != nil {
		return nil, fmt.Errorf("article api typed output: %w", err)
	}
	bulkResponse, err := output.New(output.Array(shape, 1, articleapp.BulkCreateMaximum), serializers.Limits{MaxValues: 1 << 16})
	if err != nil {
		return nil, fmt.Errorf("article api typed bulk output: %w", err)
	}
	versions, err := api.NewPathVersions("/api/", "v1", "v2")
	if err != nil {
		return nil, err
	}
	application := &Application{
		repository: repository,
		body:       body, response: response, bulkResponse: bulkResponse,
		articleShape:   shape,
		authentication: authentication,
		versions:       versions,
		jsonPolicy:     jsonPolicy,
		creation:       endpoint.All(articleapp.ArticleAddPermission).Throttled(creationQuota),
	}
	document, err := application.buildDocument()
	if err != nil {
		return nil, err
	}
	application.document = &document
	return application, nil
}

// Routes returns a detached declaration set. Every method has a unique name
// because the lower router treats names as reverse identities, not resources.
func (a *Application) Routes() []web.Route {
	if a == nil || a.document == nil {
		return nil
	}
	return a.document.Routes()
}

func nilAuthentication(authentication api.Authentication) bool {
	if authentication == nil {
		return true
	}
	value := reflect.ValueOf(authentication)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

// Middleware returns the same JSON policy described by OpenAPI, in Web order.
func (a *Application) Middleware() []web.Middleware {
	if a == nil {
		return nil
	}
	return a.jsonPolicy.Middleware()
}
