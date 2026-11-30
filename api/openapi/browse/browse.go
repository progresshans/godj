// Package browse serves a same-origin browser for published GoDj OpenAPI
// documents. The selected operation always runs through the application's HTTP
// routes, with its normal authentication, CSRF and model permissions.
package browse

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/api/openapi"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/web"
)

// Document identifies a public HTTP location on this application's origin.
// The browser retrieves its current contents using the visitor's credentials.
type Document struct {
	Label, Path string
	Contract    openapi.Document
}

type Config struct {
	// Name is a namespaced Web route name. Path must end with a slash.
	Name, Path, Title string
	// The first document is selected on arrival. Additional documents can
	// expose, for example, other versions served by this application.
	Documents []Document
	// Protect wraps the page using the document's normal admission policy.
	// The two static assets contain only generic code and styles.
	Protect func(api.AuthenticatedHandler) (web.Handler, error)
	// Authorize uses the same grant and deny checks as the HTTP adapter.
	Authorize func(context.Context, auth.Principal, auth.Permission) (bool, error)
}

type documentView struct {
	Label, Path, Forms string
	operations         []openapi.OperationAccess
}

//go:embed page.html
var pageTemplate string

//go:embed explorer.js
var script []byte

//go:embed explorer.css
var style []byte

func displayText(s string) bool {
	return s != "" && len(s) <= 256 && utf8.ValidString(s) && strings.TrimSpace(s) == s &&
		strings.IndexFunc(s, func(r rune) bool { return r < ' ' || r == 0x7f }) < 0
}

// Routes prepares the page and its content-addressed assets. Configuration is
// snapshotted at startup. A failed declaration publishes no routes.
func Routes(config Config) ([]web.Route, error) {
	if _, err := web.DescribeRoutePrefix(config.Path, config.Path); err != nil {
		return nil, fmt.Errorf("OpenAPI browser path: %w", err)
	}
	if !displayText(config.Title) || config.Protect == nil || config.Authorize == nil || len(config.Documents) == 0 {
		return nil, fmt.Errorf("OpenAPI browser needs a title, document and page admission")
	}
	scriptName := fmt.Sprintf("explorer.%x.js", sha256.Sum256(script))
	styleName := fmt.Sprintf("explorer.%x.css", sha256.Sum256(style))
	labels := make(map[string]bool)
	paths := map[string]bool{config.Path: true, config.Path + scriptName: true, config.Path + styleName: true}
	var documents []documentView
	for _, doc := range config.Documents {
		access := doc.Contract.OperationAccess()
		description, err := web.DescribeRoutePath(doc.Path)
		if err != nil || len(description.Parameters) != 0 || paths[doc.Path] || labels[doc.Label] || !displayText(doc.Label) || len(access) == 0 {
			return nil, fmt.Errorf("OpenAPI browser needs distinct document labels and static paths")
		}
		paths[doc.Path], labels[doc.Label] = true, true
		documents = append(documents, documentView{Label: doc.Label, Path: (&url.URL{Path: doc.Path}).EscapedPath(), operations: access})
	}
	page, err := template.New("explorer").Parse(pageTemplate)
	if err != nil {
		return nil, fmt.Errorf("OpenAPI browser template: %w", err)
	}
	headers := http.Header{
		"Content-Type": {"text/html; charset=utf-8"}, "Cache-Control": {"no-store"},
		"Content-Security-Policy": {"default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'"},
		"X-Content-Type-Options":  {"nosniff"}, "Referrer-Policy": {"same-origin"},
	}
	pageHandler, err := config.Protect(func(request *web.Request, principal auth.Principal) (web.Response, error) {
		ctx := request.Context()
		if err := ctx.Err(); err != nil {
			return web.Response{}, err
		}
		// A single page may include several versions with the same permissions.
		// Cache only within this request and principal, including definite denials.
		grants := make(map[auth.Permission]bool)
		allowed := func(ctx context.Context, permission auth.Permission) (bool, error) {
			if value, found := grants[permission]; found {
				return value, nil
			}
			value, err := config.Authorize(ctx, principal, permission)
			if err == nil {
				grants[permission] = value
			}
			return value, err
		}
		views := make([]documentView, len(documents))
		for i, view := range documents {
			names, err := availableForms(ctx, principal, view.operations, allowed)
			if err != nil {
				return web.Response{}, err
			}
			view.Forms = strings.Join(names, " ")
			views[i] = view
		}
		var body bytes.Buffer
		if err := page.Execute(&body, struct {
			Title, Script, Style string
			Documents            []documentView
		}{config.Title, scriptName, styleName, views}); err != nil {
			return web.Response{}, fmt.Errorf("OpenAPI browser page: %w", err)
		}
		return web.NewResponse(http.StatusOK, headers, body.Bytes())
	})
	if err != nil {
		return nil, fmt.Errorf("OpenAPI browser admission: %w", err)
	}
	routes := []web.Route{
		{Name: config.Name, Method: http.MethodGet, Path: config.Path, Handler: pageHandler},
		{Name: config.Name + "-script", Method: http.MethodGet, Path: config.Path + scriptName, Handler: asset(script, "text/javascript; charset=utf-8")},
		{Name: config.Name + "-style", Method: http.MethodGet, Path: config.Path + styleName, Handler: asset(style, "text/css; charset=utf-8")},
	}
	if err := web.ValidateRouteDeclarations(routes); err != nil {
		return nil, fmt.Errorf("OpenAPI browser routes: %w", err)
	}
	return routes, nil
}

func availableForms(ctx context.Context, principal auth.Principal, operations []openapi.OperationAccess, allowed func(context.Context, auth.Permission) (bool, error)) ([]string, error) {
	var names []string
	for _, op := range operations {
		if op.RequiresPrincipal && !principal.Authenticated() {
			continue
		}
		if op.Policy.Valid() {
			ok, err := op.Policy.Check(ctx, allowed)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
		}
		names = append(names, op.Name)
	}
	return names, ctx.Err()
}

func asset(data []byte, contentType string) web.Handler {
	return func(*web.Request) (web.Response, error) {
		return web.NewResponse(http.StatusOK, http.Header{
			"Content-Type": {contentType}, "Cache-Control": {"public, max-age=31536000, immutable"},
			"X-Content-Type-Options": {"nosniff"},
		}, data)
	}
}
