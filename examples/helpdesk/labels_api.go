package helpdesk

import (
	"fmt"
	"net/http"

	"github.com/progresshans/godj/admin"
	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/api/endpoint"
	"github.com/progresshans/godj/api/output"
	"github.com/progresshans/godj/api/viewset"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/examples/helpdesk/models"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/validation"
	"github.com/progresshans/godj/web"
)

const labelWritePolicy = "Authentication, permission and CSRF precede parsing. Name is trimmed, required and at most 64 Unicode code points after trim. Category is assigned by the server and cannot be supplied, as cannot id. Names are unique only within that category using the database's exact equality. Category membership and the complete (category, name) candidate are checked in the write transaction. A confirmed conflict rolls back the write; execution failures and uncertain outcomes remain errors. PUT requires name; PATCH preserves omitted name and an empty object returns the existing scoped label."

func (a *Application) labelListAction() viewset.Binding {
	return viewset.Bind(viewset.List, endpoint.Config[admin.ListRequest, admin.Page[models.Label]]{
		Summary:     "List category labels",
		Description: fmt.Sprintf("Returns labels in ID order within the assigned category. Count is the matching total before pagination. Search is a literal case-insensitive name substring; empty means no filter. Unknown/duplicate parameters, invalid encoding, NUL and query strings over %d bytes return 400. Authentication and permission precede query parsing. %s", a.queries.labels.MaxBytes(), a.pageConsistencyDescription()),
		Admission:   endpoint.All(ViewLabel), Input: endpoint.Query(a.queries.labels.WithNonFieldErrors()), Output: a.responses.labelList,
		Success: []endpoint.Status{{Code: http.StatusOK, Description: "The scoped page."}},
		Errors: []endpoint.Status{
			{Code: http.StatusBadRequest, Description: "Invalid list search, pagination or query parameters."},
			{Code: http.StatusForbidden, Description: "The current account no longer permits this operation."},
		},
		Handle: func(request *web.Request, actor auth.Principal, options admin.ListRequest) (output.Prepared[admin.Page[models.Label]], error) {
			page, err := a.listLabels(request.Context(), actor, options)
			if err != nil {
				return output.Prepared[admin.Page[models.Label]]{}, typedEndpointFailure(err)
			}
			return a.responses.labelList.Prepare(request.Context(), http.StatusOK, page)
		},
	})
}

func (a *Application) labelCreateAction(input endpoint.Input[orm.ModelInput[models.Label]]) viewset.Binding {
	return viewset.Bind(viewset.Create, endpoint.Config[orm.ModelInput[models.Label], models.Label]{
		Summary: "Create a category label", Description: labelWritePolicy,
		Admission: endpoint.All(AddLabel), Input: input, Output: a.responses.label,
		Success: []endpoint.Status{{Code: http.StatusCreated, Description: "The saved label."}},
		Errors: []endpoint.Status{
			{Code: http.StatusBadRequest, Description: "Invalid input or duplicate name in this category. Preflight duplicates use __all__/unique_together; a concurrent native conflict uses __all__/unique."},
			{Code: http.StatusForbidden, Description: "The current account no longer permits this operation."},
			{Code: http.StatusNotFound, Description: "The label or assigned category does not exist in the selected scope."},
			{Code: http.StatusRequestEntityTooLarge, Description: "The JSON body exceeds 4096 bytes."},
			{Code: http.StatusUnsupportedMediaType, Description: "The body is not application/json."},
		},
		Handle: func(request *web.Request, actor auth.Principal, value orm.ModelInput[models.Label]) (output.Prepared[models.Label], error) {
			result, err := a.createLabel(request.Context(), actor, value)
			if err != nil {
				return output.Prepared[models.Label]{}, typedEndpointFailure(err)
			}
			return result.response, nil
		},
	})
}

func labelIDInput() endpoint.Input[int64] {
	return endpoint.Resolve(endpoint.PathInt64("id"), func(_ *web.Request, _ auth.Principal, id int64) (int64, error) {
		if id <= 0 {
			return 0, endpoint.Reject(http.StatusNotFound, api.CodeNotFound, validation.NewErrors())
		}
		return id, nil
	})
}

func (a *Application) labelDetailAction() viewset.Binding {
	return viewset.Bind(viewset.Retrieve, endpoint.Config[int64, models.Label]{
		Summary: "Read a category label", Admission: endpoint.All(ViewLabel),
		Input: labelIDInput(), Output: a.responses.label,
		Success: []endpoint.Status{{Code: http.StatusOK, Description: "The label."}},
		Errors: []endpoint.Status{
			{Code: http.StatusForbidden, Description: "The current account no longer permits this operation."},
			{Code: http.StatusNotFound, Description: "The label or assigned category does not exist in the selected scope."},
		},
		Handle: func(request *web.Request, actor auth.Principal, id int64) (output.Prepared[models.Label], error) {
			value, found, err := a.getLabel(request.Context(), actor, id)
			if err != nil {
				return output.Prepared[models.Label]{}, typedEndpointFailure(err)
			}
			if !found {
				return output.Prepared[models.Label]{}, endpoint.Reject(http.StatusNotFound, api.CodeNotFound, validation.NewErrors())
			}
			return a.responses.label.Prepare(request.Context(), http.StatusOK, value)
		},
	})
}
