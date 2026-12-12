package admin

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	pathpkg "path"
	"strings"
	"unicode/utf8"

	"github.com/a-h/templ"

	"github.com/progresshans/godj/apps"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/forms"
	authform "github.com/progresshans/godj/forms/auth"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/uploads"
	"github.com/progresshans/godj/web"
	"github.com/progresshans/godj/web/sessionauth"
)

const (
	DefaultBasePath      = "/admin"
	MaximumFormBodyBytes = 64 * 1024
	MaximumQueryBytes    = 4 * 1024
	MaximumInputValues   = 1024
	MaximumInputBytes    = 4 * 1024
	MaximumBasePathBytes = 128
)

// SiteConfig binds one immutable Registry to the static Web router and one
// explicit session-auth runtime. The runtime's login and fallback paths must
// be configured to BasePath/login/ and BasePath/ respectively.
type SiteConfig struct {
	Apps      apps.Registry
	Namespace string
	BasePath  string
	Registry  Registry
	Auth      *sessionauth.Runtime
	PageSize  int
	// MaxPageBytes bounds each HTML response. Zero selects 1 MiB.
	MaxPageBytes int
	// Title supplies plain text for the document title and default heading.
	Title string
	// Heading optionally replaces the home heading with a trusted component.
	Heading func(string) templ.Component
	// Widgets registers typed control components for explicitly named form fields.
	Widgets WidgetConfig
	// Languages selects the Admin interface language when the application has
	// not already selected one with i18n.WithFormats or Languages.FormHandler.
	// Defaults to English, Korean, French and Polish with an English fallback.
	Languages *i18n.Languages
	// LocaleFS optionally provides project <locale>/LC_MESSAGES/admin.mo
	// catalogs. The root is read once when constructing the site.
	LocaleFS fs.FS
	// ValidationMessages optionally supplies a project validation catalog.
	ValidationMessages *i18n.Catalog
	// Uploads snapshots a multipart policy. nil uses uploads.DefaultConfig.
	// Admin's text and input-count ceilings also apply; this policy may tighten
	// them. File capabilities expire when the synchronous request returns.
	Uploads *uploads.Config
	// AdditionalNextPaths explicitly declares destinations owned by other apps
	// that share this runtime. The runtime must accept exactly the Admin paths
	// plus these distinct destinations. Admission to their routes is separate.
	AdditionalNextPaths []string
	// AccessPermission optionally adds a permission gate to active staff
	// admission. Zero requires only active staff; model permissions still apply.
	AccessPermission auth.Permission
	Random           io.Reader
}

// Site is an immutable concurrent-use Admin HTTP route collection.
type Site struct {
	translations       *siteTranslations
	validationMessages *i18n.Catalog
	namespace          string
	basePath           string
	registry           Registry
	auth               *sessionauth.Runtime
	login              forms.Spec
	title              string
	heading            func(string) templ.Component
	pageLimit          int
	widgets            widgetRegistry
	routes             []web.Route
	choicePaths        map[string]bool
	pageSize           int
	uploads            uploads.Config
	access             auth.Permission
	noticeKey          [32]byte
}

// NewSite validates and compiles the complete bounded Admin route and
// template surface before publishing any handler.
func NewSite(config SiteConfig) (*Site, error) {
	if _, ok := config.Apps.Lookup(config.Namespace); !ok {
		return nil, &ConfigError{Path: "site.namespace", Code: "not_installed"}
	}
	basePath, err := normalizeBasePath(config.BasePath)
	if err != nil {
		return nil, err
	}
	if config.Auth == nil {
		return nil, &ConfigError{Path: "site.auth", Code: "missing"}
	}
	loginInput, err := config.Auth.LoginInput()
	if err != nil {
		return nil, &ConfigError{Path: "site.auth.login_input", Code: "invalid", Cause: err}
	}
	login, err := authform.NewLoginSpec(loginInput, MaximumInputBytes)
	if err != nil {
		return nil, &ConfigError{Path: "site.auth.login_input", Code: "invalid", Cause: err}
	}
	pageSize := config.PageSize
	if pageSize == 0 {
		pageSize = DefaultListLimit
	}
	if pageSize < 1 || pageSize > MaximumListLimit {
		return nil, &ConfigError{Path: "site.page_size", Code: "invalid"}
	}
	uploadPolicy := uploads.DefaultConfig()
	if config.Uploads != nil {
		uploadPolicy = *config.Uploads
	}
	if err := uploadPolicy.Validate(); err != nil {
		return nil, &ConfigError{Path: "site.uploads", Code: "invalid", Cause: err}
	}
	uploadPolicy.MaxValueBytes = min(uploadPolicy.MaxValueBytes, MaximumInputBytes)
	uploadPolicy.MaxValueTotalBytes = min(uploadPolicy.MaxValueTotalBytes, MaximumFormBodyBytes)
	uploadPolicy.MaxParts = min(uploadPolicy.MaxParts, MaximumInputValues)
	uploadPolicy.MaxFiles = min(uploadPolicy.MaxFiles, uploadPolicy.MaxParts)
	access := config.AccessPermission
	validatedAccess, err := auth.NewPermission(string(access))
	if access != "" && (err != nil || validatedAccess != access) {
		return nil, &ConfigError{Path: "site.access_permission", Code: "invalid", Cause: err}
	}
	random := config.Random
	if random == nil {
		random = rand.Reader
	}
	var noticeKey [32]byte
	if _, err := io.ReadFull(random, noticeKey[:]); err != nil {
		return nil, &ConfigError{Path: "site.random", Code: "entropy_failure", Cause: err}
	}
	if len(config.Registry.models) == 0 || len(config.Registry.byIdentity) != len(config.Registry.models) ||
		len(config.Registry.bySlug) != len(config.Registry.models) {
		return nil, &ConfigError{Path: "site.registry", Code: "invalid"}
	}
	widgets, err := prepareWidgets(config.Widgets, config.Registry)
	if err != nil {
		return nil, err
	}
	if config.Heading == nil {
		config.Heading = DefaultHeading
	}
	pageLimit := config.MaxPageBytes
	if pageLimit < 0 {
		return nil, &ConfigError{Path: "site.max_page_bytes", Code: "invalid"}
	}
	if pageLimit == 0 {
		pageLimit = 1 << 20
	}
	var translations *siteTranslations
	if config.Languages == nil && config.LocaleFS == nil {
		translations, err = defaultSiteTranslations()
	} else {
		translations, err = loadSiteTranslations(config.Languages, config.LocaleFS)
	}
	if err != nil {
		return nil, &ConfigError{Path: "site.locale", Code: "invalid", Cause: err}
	}
	catalog := config.ValidationMessages
	if catalog == nil {
		catalog, err = forms.LoadErrorCatalog(context.Background(), nil, nil)
		if err != nil {
			return nil, &ConfigError{Path: "site.validation_messages", Code: "invalid", Cause: err}
		}
	}
	site := &Site{translations: translations, validationMessages: catalog, title: config.Title, heading: config.Heading, pageLimit: pageLimit,
		namespace: config.Namespace,
		basePath:  basePath,
		registry:  config.Registry,
		auth:      config.Auth,
		login:     login,
		widgets:   widgets,
		pageSize:  pageSize,
		uploads:   uploadPolicy,
		access:    access,
		noticeKey: noticeKey,
	}
	if site.auth.LoginPath() != basePath+"/login/" || site.auth.FallbackPath() != basePath+"/" {
		return nil, &ConfigError{Path: "site.auth.redirect_paths", Code: "mismatch"}
	}
	if !site.auth.CookiesApplyTo(basePath + "/") {
		return nil, &ConfigError{Path: "site.auth.cookie_paths", Code: "mismatch"}
	}
	expectedNext, err := SiteAllowedNextPaths(site.registry, basePath)
	if err != nil {
		return nil, err
	}
	actualNext := site.auth.AllowedNextPaths()
	if len(config.AdditionalNextPaths) > len(actualNext) {
		return nil, &ConfigError{Path: "site.auth.allowed_next_paths", Code: "mismatch"}
	}
	expectedNext = append(expectedNext, config.AdditionalNextPaths...)
	if len(actualNext) != len(expectedNext) {
		return nil, &ConfigError{Path: "site.auth.allowed_next_paths", Code: "mismatch"}
	}
	seenNext := make(map[string]bool, len(expectedNext))
	for _, expected := range expectedNext {
		if seenNext[expected] || !site.auth.AllowsNext(expected) {
			return nil, &ConfigError{Path: "site.auth.allowed_next_paths", Code: "mismatch"}
		}
		seenNext[expected] = true
	}
	if err := site.buildRoutes(); err != nil {
		return nil, err
	}
	if err := site.validateRoutesAndNextPaths(); err != nil {
		return nil, err
	}
	return site, nil
}

// Routes returns a detached route declaration slice. Handler closures retain
// only the immutable Site snapshot and registered callbacks.
func (site *Site) Routes() []web.Route {
	if site == nil {
		return nil
	}
	return append([]web.Route(nil), site.routes...)
}

func (site *Site) buildRoutes() error {
	if site == nil || site.auth == nil {
		return &ConfigError{Path: "site", Code: "invalid"}
	}
	name := func(suffix string) string { return site.namespace + ":admin-" + suffix }
	loginPath := site.basePath + "/login/"
	logoutPath := site.basePath + "/logout/"
	indexPath := site.basePath + "/"
	routes := []web.Route{
		{Name: name("login-get"), Method: http.MethodGet, Path: loginPath, Handler: site.auth.Optional(site.loginGet)},
		{Name: name("login-post"), Method: http.MethodPost, Path: loginPath, Handler: site.loginPost},
		{Name: name("logout-post"), Method: http.MethodPost, Path: logoutPath, Handler: site.logoutPost},
		{Name: name("index"), Method: http.MethodGet, Path: indexPath, Handler: site.adminRequire("", site.indexGet)},
	}
	if site.hasInlines() {
		routes = append(routes, web.Route{Name: name("inline-script"), Method: http.MethodGet, Path: site.inlineScriptPath(), Handler: site.inlineScript})
	}
	if site.hasChoiceSearch() {
		routes = append(routes, web.Route{Name: name("choice-script"), Method: http.MethodGet, Path: site.choiceScriptPath(), Handler: site.choiceScript})
	}
	site.choicePaths = make(map[string]bool)
	addChoiceRoute := func(name, path string, permission auth.Permission, handler sessionauth.AuthenticatedHandler) {
		site.choicePaths[path] = true
		routes = append(routes, web.Route{Name: name, Method: http.MethodGet, Path: path, Handler: site.adminRequire(permission, handler)})
	}
	for index := range site.registry.models {
		model := site.registry.models[index]
		prefix := site.basePath + "/" + model.slug
		modelName := func(suffix string) string { return name(model.slug + "-" + suffix) }
		routes = append(routes,
			web.Route{Name: modelName("list"), Method: http.MethodGet, Path: prefix + "/", Handler: site.adminRequireRead(model, site.modelList(model))},
		)
		if model.hasHistory {
			routes = append(routes, web.Route{Name: modelName("history"), Method: http.MethodGet, Path: prefix + "/history/", Handler: site.adminRequireRead(model, site.modelHistory(model))})
		}
		if model.readOnly {
			continue
		}
		routes = append(routes,
			web.Route{Name: modelName("add-get"), Method: http.MethodGet, Path: prefix + "/add/", Handler: site.adminRequire(model.permissions.Add, site.modelAddGet(model))},
			web.Route{Name: modelName("add-post"), Method: http.MethodPost, Path: prefix + "/add/", Handler: site.modelAddPost(model)},
			web.Route{Name: modelName("change-get"), Method: http.MethodGet, Path: prefix + "/change/", Handler: site.adminRequireRead(model, site.modelChangeGet(model))},
			web.Route{Name: modelName("change-post"), Method: http.MethodPost, Path: prefix + "/change/", Handler: site.modelChangePost(model)},
			web.Route{Name: modelName("delete-get"), Method: http.MethodGet, Path: prefix + "/delete/", Handler: site.adminRequire(model.permissions.Delete, site.modelDeleteGet(model))},
			web.Route{Name: modelName("delete-post"), Method: http.MethodPost, Path: prefix + "/delete/", Handler: site.modelDeletePost(model)},
		)

		for _, source := range model.createChoiceSources {
			addChoiceRoute(modelName("add-choice-"+source.choiceField()), prefix+"/add/choices/"+source.choiceField()+"/", model.permissions.Add, site.modelChoiceSearch(model.forCreate(), source, ChoiceAdd))
		}
		for _, source := range model.choiceSources {
			addChoiceRoute(modelName("change-choice-"+source.choiceField()), prefix+"/change/choices/"+source.choiceField()+"/", model.permissions.Change, site.modelChoiceSearch(model, source, ChoiceChange))
		}
		for _, inline := range model.inlines {
			for _, source := range inline.choiceSources {
				addChoiceRoute(modelName("add-inline-"+inline.prefix+"-choice-"+source.choiceField()), prefix+"/add/inline/"+inline.prefix+"/choices/"+source.choiceField()+"/", model.permissions.Add, site.inlineChoiceSearch(model, inline, source, false))
				addChoiceRoute(modelName("change-inline-"+inline.prefix+"-choice-"+source.choiceField()), prefix+"/change/inline/"+inline.prefix+"/choices/"+source.choiceField()+"/", model.permissions.Change, site.inlineChoiceSearch(model, inline, source, true))
			}
		}
		for actionIndex := range model.actions {
			action := model.actions[actionIndex]
			routes = append(routes, web.Route{
				Name:    modelName("action-" + action.name),
				Method:  http.MethodPost,
				Path:    prefix + "/action/" + action.name + "/",
				Handler: site.modelAction(model, action),
			})
		}
		for _, command := range model.commands {
			path := prefix + "/command/" + command.name + "/"
			routes = append(routes,
				web.Route{Name: modelName("command-" + command.name + "-get"), Method: http.MethodGet, Path: path, Handler: site.adminRequire(command.permissions[0], site.modelCommandGet(model, command))},
				web.Route{Name: modelName("command-" + command.name + "-post"), Method: http.MethodPost, Path: path, Handler: site.modelCommandPost(model, command)},
			)
		}
		for _, command := range model.collectionCommands {
			path := site.collectionCommandPath(model, command)
			for _, source := range command.choiceSources {
				addChoiceRoute(modelName("collection-"+command.name+"-choice-"+source.choiceField()), path+"choices/"+source.choiceField()+"/", command.permissions[0], site.commandChoiceSearch(model, command, source))
			}
			routes = append(routes,
				web.Route{Name: modelName("collection-" + command.name + "-get"), Method: http.MethodGet, Path: path, Handler: site.adminRequire(command.permissions[0], site.collectionCommandGet(model, command))},
				web.Route{Name: modelName("collection-" + command.name + "-post"), Method: http.MethodPost, Path: path, Handler: site.collectionCommandPost(model, command)},
			)
		}
		for _, definition := range model.collectionFormSets {
			path := site.collectionFormSetPath(model, definition)
			for _, source := range definition.choiceSources {
				addChoiceRoute(modelName("collection-set-"+definition.name+"-choice-"+source.choiceField()), path+"choices/"+source.choiceField()+"/", "", site.collectionSetChoiceSearch(model, definition, source))
			}
			routes = append(routes,
				web.Route{Name: modelName("collection-set-" + definition.name + "-get"), Method: http.MethodGet, Path: path, Handler: site.adminRequire("", site.collectionFormSetGet(model, definition))},
				web.Route{Name: modelName("collection-set-" + definition.name + "-post"), Method: http.MethodPost, Path: path, Handler: site.collectionFormSetPost(model, definition)},
			)
		}
	}
	site.routes = append([]web.Route(nil), routes...)
	return nil
}

func normalizeBasePath(value string) (string, error) {
	if value == "" {
		value = DefaultBasePath
	}
	if value == "/" || len(value) > MaximumBasePathBytes || !utf8.ValidString(value) || !strings.HasPrefix(value, "/") || strings.HasSuffix(value, "/") ||
		pathpkg.Clean(value) != value || strings.ContainsAny(value, "%?#\\{}:<>*") {
		return "", &ConfigError{Path: "site.base_path", Code: "invalid"}
	}
	for _, character := range value {
		if character < 0x20 || character == 0x7f {
			return "", &ConfigError{Path: "site.base_path", Code: "invalid"}
		}
	}
	return value, nil
}

// SiteAllowedNextPaths returns the Admin-owned static GET paths. A shared
// runtime additionally accepts the explicitly declared AdditionalNextPaths.
func SiteAllowedNextPaths(registry Registry, basePath string) ([]string, error) {
	basePath, err := normalizeBasePath(basePath)
	if err != nil {
		return nil, err
	}
	if len(registry.models) == 0 {
		return nil, &ConfigError{Path: "site.registry", Code: "invalid"}
	}
	paths := []string{basePath + "/"}
	for _, model := range registry.models {
		prefix := basePath + "/" + model.slug
		paths = append(paths, prefix+"/")
		if !model.readOnly {
			paths = append(paths, prefix+"/add/", prefix+"/change/", prefix+"/delete/")
			for _, command := range model.commands {
				paths = append(paths, prefix+"/command/"+command.name+"/")
			}
			for _, command := range model.collectionCommands {
				paths = append(paths, prefix+"/collection/"+command.name+"/")
			}
			for _, definition := range model.collectionFormSets {
				paths = append(paths, prefix+"/collection-set/"+definition.name+"/")
			}
		}
		if model.hasHistory {
			paths = append(paths, prefix+"/history/")
		}
	}
	return paths, nil
}

func (site *Site) validateRoutesAndNextPaths() error {
	byName := make(map[string]struct{}, len(site.routes))
	byMethodPath := make(map[string]struct{}, len(site.routes))
	for _, route := range site.routes {
		if _, duplicate := byName[route.Name]; duplicate {
			return &ConfigError{Path: "site.routes.name", Code: "duplicate"}
		}
		byName[route.Name] = struct{}{}
		key := route.Method + " " + route.Path
		if _, duplicate := byMethodPath[key]; duplicate {
			return &ConfigError{Path: "site.routes.method_path", Code: "duplicate"}
		}
		byMethodPath[key] = struct{}{}
		if site.choicePaths[route.Path] && site.auth.AllowsNext(route.Path) {
			return &ConfigError{Path: "site.auth.allowed_next_paths", Code: "json_destination"}
		}
		if route.Method == http.MethodGet && route.Path != site.basePath+"/login/" && route.Path != site.inlineScriptPath() && route.Path != site.choiceScriptPath() && !site.choicePaths[route.Path] && !site.auth.AllowsNext(route.Path) {
			return &ConfigError{Path: "site.auth.allowed_next_paths", Code: "missing", Cause: fmt.Errorf("path %q", route.Path)}
		}
	}
	return nil
}

func (site *Site) modelPath(model registeredModel) string {
	return site.basePath + "/" + model.slug + "/"
}

func (site *Site) String() string {
	if site == nil {
		return "admin.Site{nil}"
	}
	return fmt.Sprintf("admin.Site{models:%d}", len(site.registry.models))
}
