package viewset_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/api/bearerauth"
	"github.com/progresshans/godj/api/endpoint"
	"github.com/progresshans/godj/api/output"
	"github.com/progresshans/godj/api/viewset"
	"github.com/progresshans/godj/apps"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/examples/article/models"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/serializers"
	"github.com/progresshans/godj/settings"
	"github.com/progresshans/godj/web"
)

type tokenVerifier struct{ principal auth.Principal }

func (v tokenVerifier) Verify(context.Context, bearerauth.Token) (auth.Principal, error) {
	return v.principal, nil
}

func authentication(t *testing.T) *bearerauth.Runtime {
	t.Helper()
	actor, err := auth.NewPrincipal(auth.PrincipalConfig{ID: "router-user", Active: true, Permissions: []auth.Permission{"articles.view"}})
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := bearerauth.New(bearerauth.Config{Verifier: tokenVerifier{actor}, Authorizer: auth.PrincipalAuthorizer{}})
	if err != nil {
		t.Fatal(err)
	}
	return runtime
}

func marker[I any](t *testing.T, input endpoint.Input[I], value string, permission auth.Permission, status int) endpoint.Config[I, string] {
	t.Helper()
	result, err := output.New(output.String(), serializers.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	return endpoint.Config[I, string]{Summary: value, Admission: endpoint.All(permission), Input: input, Output: result,
		Success: []endpoint.Status{{Code: status, Description: value}},
		Handle: func(request *web.Request, _ auth.Principal, _ I) (output.Prepared[string], error) {
			return result.Prepare(request.Context(), status, value)
		}}
}

func TestModelRouterDispatchesTheDocumentedActions(t *testing.T) {
	raw, err := os.ReadFile("testdata/router-drf318.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Allow  map[string][]string
		Routes map[string]struct {
			URL     string
			Actions map[string]string
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil || len(reference.Routes) != 5 || len(reference.Allow) != 4 {
		t.Fatalf("invalid DRF route evidence: %v", err)
	}
	const granted = "articles.view"
	empty := output.NoContent()
	var removedID int64
	remove := endpoint.Config[int64, struct{}]{Summary: "destroy", Admission: endpoint.All(granted), Input: endpoint.PathInt64("id"),
		Output: empty, Success: []endpoint.Status{{Code: http.StatusNoContent, Description: "deleted"}},
		Handle: func(request *web.Request, _ auth.Principal, id int64) (output.Prepared[struct{}], error) {
			removedID = id
			return empty.Prepare(request.Context(), http.StatusNoContent, struct{}{})
		}}
	list := marker(t, endpoint.NoInput(), "list", granted, http.StatusOK)
	retrieve := marker(t, endpoint.PathInt64("id"), "retrieve", granted, http.StatusOK)
	published := viewset.Custom{Name: "published", Path: "published", Method: http.MethodGet}
	publishedConfig := marker(t, endpoint.NoInput(), "published", granted, http.StatusOK)
	model, err := viewset.Model(models.ArticleObjects, viewset.Config{Namespace: "articles", Prefix: "/api/articles/"},
		viewset.Bind(viewset.List, list), viewset.HeadOf(viewset.List, list),
		viewset.Options(viewset.OptionsConfig{Name: "list-options", Admission: endpoint.All(granted)}),
		viewset.Bind(viewset.Create, marker(t, endpoint.NoInput(), "create", granted, http.StatusCreated)),
		viewset.Bind(viewset.Retrieve, retrieve), viewset.HeadOf(viewset.Retrieve, retrieve),
		viewset.Options(viewset.OptionsConfig{Name: "detail-options", Detail: true, Admission: endpoint.All(granted)}),
		viewset.Bind(viewset.Update, marker(t, endpoint.PathInt64("id"), "update", granted, http.StatusOK)),
		viewset.Bind(viewset.PartialUpdate, marker(t, endpoint.PathInt64("id"), "partial_update", granted, http.StatusOK)),
		viewset.Bind(viewset.Destroy, remove),
		viewset.Bind(published, publishedConfig), viewset.HeadOf(published, publishedConfig),
		viewset.Options(viewset.OptionsConfig{Name: "published-options", Path: "published", Admission: endpoint.All(granted)}),
		viewset.Bind(viewset.Custom{Name: "publish", Path: "publish", Method: http.MethodPost, Detail: true}, marker(t, endpoint.PathInt64("id"), "publish", granted, http.StatusOK)),
		viewset.Options(viewset.OptionsConfig{Name: "publish-options", Path: "publish", Detail: true, Admission: endpoint.All(granted)}),
		viewset.Bind(viewset.Custom{Name: "staff", Path: "staff", Method: http.MethodGet}, marker(t, endpoint.NoInput(), "staff", "articles.staff", http.StatusOK)),
		viewset.Options(viewset.OptionsConfig{Name: "staff-options", Path: "staff", Admission: endpoint.All("articles.staff")}),
	)
	if err != nil {
		t.Fatal(err)
	}
	router, err := viewset.New(authentication(t), model)
	if err != nil {
		t.Fatal(err)
	}
	document, err := router.OpenAPI("Articles", "test", api.JSONPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	config, err := settings.New(settings.Definition{ProjectName: "router", InstalledApps: []apps.Config{{Name: "example.test/articles", Label: "articles"}}})
	if err != nil {
		t.Fatal(err)
	}
	app, err := web.NewApplication(web.Config{Settings: config, Routes: router.Routes()})
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]struct {
			OperationID string
			Responses   map[string]struct {
				Headers map[string]struct {
					Required    bool
					Description string
				}
				Content map[string]struct {
					Schema struct {
						Properties map[string]struct {
							Items struct{ Enum []string }
						}
					}
				}
			}
		}
	}
	if err := json.Unmarshal(document.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	for slot, route := range reference.Routes {
		for method, action := range route.Actions {
			request := httptest.NewRequest(strings.ToUpper(method), route.URL, nil)
			request.Header.Set("Authorization", "Bearer fixture")
			response := httptest.NewRecorder()
			app.ServeHTTP(response, request)
			if slot == "staff" {
				if response.Code != 403 {
					t.Fatal("custom action lost its permission", response.Code)
				}
			} else if action == "destroy" {
				if removedID != 1 || response.Code != http.StatusNoContent || response.Body.Len() != 0 {
					t.Fatal("detail deletion", removedID, response.Code, response.Body.String())
				}
			} else {
				status := http.StatusOK
				if action == "create" {
					status = http.StatusCreated
				}
				var value string
				if response.Code != status || json.Unmarshal(response.Body.Bytes(), &value) != nil || value != action {
					t.Fatalf("%s %s selected %d %q, want %s", method, route.URL, response.Code, response.Body.String(), action)
				}
			}
			template := strings.ReplaceAll(route.URL, "/1/", "/{id}/")
			operation := spec.Paths[template][method].OperationID
			var arguments []web.ReverseArgument
			if template != route.URL {
				arguments = []web.ReverseArgument{web.Int64Argument("id", 1)}
			}
			uri, err := app.ReverseWith(operation, arguments...)
			if err != nil || uri != route.URL {
				t.Fatalf("reverse %q = %q, %v; want %s", operation, uri, err, route.URL)
			}
		}
	}
	routes := router.Routes()
	for slot, want := range reference.Allow {
		request := httptest.NewRequest(http.MethodOptions, reference.Routes[slot].URL, nil)
		request.Header.Set("Authorization", "Bearer fixture")
		response := httptest.NewRecorder()
		app.ServeHTTP(response, request)
		var advertised struct{ Methods []string }
		if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &advertised) != nil || !slices.Equal(advertised.Methods, want) || response.Header().Get("Allow") != strings.Join(want, ", ") {
			t.Fatalf("OPTIONS for %s = %d %s, %q; want %v", slot, response.Code, response.Body, response.Header().Get("Allow"), want)
		}
		template := strings.ReplaceAll(reference.Routes[slot].URL, "/1/", "/{id}/")
		declared := spec.Paths[template]["options"].Responses["200"]
		header := declared.Headers["Allow"]
		choices := declared.Content[api.JSONContentType].Schema.Properties["methods"].Items.Enum
		if !header.Required || header.Description != strings.Join(want, ", ") || !slices.Equal(choices, advertised.Methods) {
			t.Fatalf("OPTIONS schema for %s differs from its HTTP methods: %v, %v", slot, header, choices)
		}
		if slices.Contains(want, http.MethodHead) {
			request = httptest.NewRequest(http.MethodHead, reference.Routes[slot].URL, nil)
			request.Header.Set("Authorization", "Bearer fixture")
			response = httptest.NewRecorder()
			app.ServeHTTP(response, request)
			if response.Code != http.StatusOK || response.Body.Len() != 0 || response.Header().Get("Content-Type") != api.JSONContentType {
				t.Fatalf("HEAD for %s = %d %s", slot, response.Code, response.Body)
			}
		}
	}
	staff := httptest.NewRequest(http.MethodOptions, reference.Routes["staff"].URL, nil)
	staff.Header.Set("Authorization", "Bearer fixture")
	denied := httptest.NewRecorder()
	app.ServeHTTP(denied, staff)
	if denied.Code != http.StatusForbidden || denied.Header().Get("Allow") != "" {
		t.Fatalf("private OPTIONS returned %d %v", denied.Code, denied.Header())
	}
	routes[0].Name = "changed"
	if document.Routes()[0].Name != router.Routes()[0].Name || router.Routes()[0].Name == "changed" {
		t.Fatal("caller changed the published route set")
	}
	invalid := httptest.NewRecorder()
	app.ServeHTTP(invalid, httptest.NewRequest(http.MethodDelete, reference.Routes["list"].URL, nil))
	if invalid.Code != 405 || !slices.Contains(strings.Split(invalid.Header().Get("Allow"), ", "), http.MethodPost) {
		t.Fatal("collection method routing", invalid.Code, invalid.Header())
	}
}

func TestModelRouterRejectsDuplicateAndInvalidRegistrations(t *testing.T) {
	cfg := viewset.Config{Namespace: "articles", Prefix: "/api/articles/"}
	handler := marker(t, endpoint.NoInput(), "list", "articles.view", http.StatusOK)
	action := viewset.Bind(viewset.List, handler)
	model, err := viewset.Model(models.ArticleObjects, cfg, action)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := viewset.New(authentication(t), model, model); err == nil {
		t.Fatal("accepted duplicate model basename")
	}
	collision, err := viewset.Model(models.ArticleObjects, cfg, action, viewset.Bind(viewset.Custom{Name: "again", Method: http.MethodGet}, handler))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := viewset.New(authentication(t), collision); err == nil {
		t.Fatal("accepted two operations at one method and URL")
	}
	if _, err := viewset.Model(orm.Manager[models.Article]{}, cfg, action); err == nil {
		t.Fatal("accepted an unbound model manager")
	}
	handler.Route = web.Route{Name: "legacy:list"}
	for _, bad := range []viewset.Binding{{}, viewset.Bind(viewset.Standard(0), handler), viewset.HeadOf(viewset.Destroy, handler),
		viewset.Bind(viewset.Custom{Name: "nested", Path: "<int64:id>", Method: http.MethodGet}, handler), viewset.Bind(viewset.List, handler)} {
		if _, err := viewset.Model(models.ArticleObjects, cfg, bad); err == nil {
			t.Fatal("accepted invalid or independently routed action")
		}
	}
}
