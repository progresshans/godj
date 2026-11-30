package apiapp

import (
	"fmt"

	"github.com/progresshans/godj/api/endpoint"
	"github.com/progresshans/godj/api/openapi"
	"github.com/progresshans/godj/api/viewset"
	"github.com/progresshans/godj/examples/article/articleapp"
	articlemodels "github.com/progresshans/godj/examples/article/models"
	"github.com/progresshans/godj/serializers"
)

// OpenAPI returns the immutable startup document for the mounted model router.
func (a *Application) OpenAPI() (openapi.Document, error) {
	if a == nil || a.document == nil {
		return openapi.Document{}, fmt.Errorf("article api OpenAPI: application is unprepared")
	}
	return *a.document, nil
}

func (a *Application) buildDocument() (openapi.Document, error) {
	const bodyLimits = "The body is a JSON object, limited to 4096 bytes and depth 16. Individual JSON strings are limited to 1024 bytes. Duplicate JSON members and trailing data are rejected. Text is trimmed and non-text control characters are rejected. Slugs accept Unicode letters or numbers, underscore and hyphen, with at most 50 characters. No slug is generated from the title. Non-null slugs are unique across Articles; SQL nulls are distinct. Omitted slugs preserve the current value in PUT and PATCH; explicit null clears it. Confirmed duplicate input returns slug/unique, and a concurrent storage conflict returns __all__/unique after rollback."
	const updateOrder = "Authentication, CSRF when required, and permission checks precede the Article lookup. A missing Article returns 404 before the update body is parsed."
	filters, err := prepareListFilters()
	if err != nil {
		return openapi.Document{}, err
	}
	page, err := newPageOutput(a.articleShape, a.version.Value() == "v2")
	if err != nil {
		return openapi.Document{}, err
	}
	list := a.listConfig(filters, page)
	listHead := list
	listHead.Summary, listHead.Description = "Read Article list headers", "Runs the same query and validation as the list operation, without a response body."
	createInput := endpoint.JSONBody("ArticleCreate", a.body, serializers.ModeFull, bodyLimits+" Title is required; omitted published defaults to false and omitted summary becomes null. The generated id cannot be supplied.")
	detail := a.detailConfig()
	head := detail
	head.Summary, head.Description = "Read Article headers", "Performs the same lookup as retrieval, without a response body."
	articles, err := viewset.Model(articlemodels.ArticleObjects, viewset.Config{Namespace: Namespace, Prefix: ListPath, Version: a.version},
		viewset.Bind(viewset.List, list),
		viewset.HeadOf(viewset.List, listHead),
		viewset.Options(viewset.OptionsConfig{Name: "list-options", Summary: "Describe Article collection methods", Admission: endpoint.All(articleapp.ArticleViewPermission)}),
		a.createAction(createInput), viewset.Bind(viewset.Retrieve, detail),
		viewset.HeadOf(viewset.Retrieve, head),
		viewset.Options(viewset.OptionsConfig{Name: "detail-options", Detail: true, Summary: "Describe Article detail methods", Description: "No Article lookup is performed.", Admission: endpoint.All(articleapp.ArticleViewPermission)}),
		a.updateAction(serializers.ModeFull, bodyLimits+" Title is required. Omitted published defaults to false. Omitted summary preserves its current value; explicit null clears it.", updateOrder),
		a.updateAction(serializers.ModePartial, bodyLimits+" Only supplied fields change. An empty object is accepted. Explicit null clears summary; an empty string remains distinct from null.", updateOrder),
		a.bulkCreateAction(createInput), a.deleteAction(),
	)
	if err != nil {
		return openapi.Document{}, err
	}
	router, err := viewset.New(a.authentication, articles)
	if err != nil {
		return openapi.Document{}, err
	}
	version := a.version.Value()
	if version == "" {
		version = "development"
	}
	return router.OpenAPI("Article API", version, a.jsonPolicy)
}
