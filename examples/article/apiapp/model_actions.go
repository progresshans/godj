package apiapp

import (
	"context"
	"net/http"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/api/endpoint"
	"github.com/progresshans/godj/api/output"
	"github.com/progresshans/godj/api/viewset"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/examples/article/articleapp"
	articlemodels "github.com/progresshans/godj/examples/article/models"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/validation"
	"github.com/progresshans/godj/web"
)

func (a *Application) articleInput(permission auth.Permission) endpoint.Input[articlemodels.Article] {
	return endpoint.Resolve(endpoint.PathInt64("id"), func(request *web.Request, actor auth.Principal, id int64) (articlemodels.Article, error) {
		if id <= 0 {
			return articlemodels.Article{}, endpoint.Reject(http.StatusNotFound, api.CodeNotFound, validation.NewErrors())
		}
		article, found, err := a.getSelected(request.Context(), actor, permission, id)
		if err != nil {
			return articlemodels.Article{}, typedArticleFailure(err)
		}
		if !found {
			return articlemodels.Article{}, endpoint.Reject(http.StatusNotFound, api.CodeNotFound, validation.NewErrors())
		}
		return article, nil
	})
}

func validateArticleBody(input endpoint.Input[orm.ModelInput[articlemodels.Article]]) endpoint.Input[orm.ModelInput[articlemodels.Article]] {
	return endpoint.Resolve(input, func(_ *web.Request, _ auth.Principal, value orm.ModelInput[articlemodels.Article]) (orm.ModelInput[articlemodels.Article], error) {
		if diagnostics := articleTextDiagnostics(value); !diagnostics.Empty() {
			return orm.ModelInput[articlemodels.Article]{}, endpoint.Reject(http.StatusBadRequest, api.CodeValidationError, diagnostics)
		}
		return value, nil
	})
}

func (a *Application) createAction(input endpoint.Input[orm.ModelInput[articlemodels.Article]]) viewset.Binding {
	created := endpoint.Status{Code: http.StatusCreated, Description: "The created Article."}
	return viewset.Bind(viewset.Create, endpoint.Config[orm.ModelInput[articlemodels.Article], articlemodels.Article]{
		Summary: "Create an Article", Admission: endpoint.All(articleapp.ArticleAddPermission),
		Input: validateArticleBody(input), Output: a.response, Success: []endpoint.Status{created.WithHeader("Location", "Relative URL of the created Article.", true)},
		Errors: []endpoint.Status{
			{Code: http.StatusBadRequest, Description: "The body cannot be parsed or a field or query parameter is invalid."},
			{Code: http.StatusForbidden, Description: "The current account no longer permits this operation."},
			{Code: http.StatusRequestEntityTooLarge, Description: "The request body exceeds 4096 bytes."},
			{Code: http.StatusUnsupportedMediaType, Description: "The request Content-Type is not supported application/json."},
		},
		Handle: func(request *web.Request, actor auth.Principal, values orm.ModelInput[articlemodels.Article]) (output.Prepared[articlemodels.Article], error) {
			result, err := withArticleAccess(request.Context(), a, actor, articleapp.ArticleAddPermission, true, func(work context.Context, repository articleapp.Repository) (output.Prepared[articlemodels.Article], error) {
				return articleapp.CreateAndPrepare(work, repository, values, func(ctx context.Context, row articlemodels.Article) (output.Prepared[articlemodels.Article], error) {
					prepared, err := a.response.Prepare(ctx, http.StatusCreated, row)
					if err != nil {
						return output.Prepared[articlemodels.Article]{}, err
					}
					uri, err := request.ReverseWith(DetailRouteName, web.Int64Argument("id", row.ID))
					if err != nil {
						return output.Prepared[articlemodels.Article]{}, err
					}
					return prepared.WithHeaders(http.Header{"Content-Type": {api.JSONContentType}, "Location": {uri}})
				})
			})
			if err != nil {
				return output.Prepared[articlemodels.Article]{}, typedArticleFailure(err)
			}
			return result, nil
		},
	})
}

func (a *Application) detailConfig() endpoint.Config[articlemodels.Article, articlemodels.Article] {
	return endpoint.Config[articlemodels.Article, articlemodels.Article]{
		Summary: "Retrieve an Article", Description: "The identifier must be positive; a non-positive or missing Article returns 404.",
		Admission: endpoint.All(articleapp.ArticleViewPermission), Input: a.articleInput(articleapp.ArticleViewPermission), Output: a.response,
		Success: []endpoint.Status{{Code: http.StatusOK, Description: "The Article."}},
		Errors: []endpoint.Status{
			{Code: http.StatusForbidden, Description: "The current account no longer permits this operation."},
			{Code: http.StatusNotFound, Description: "The Article or requested page does not exist, or its identifier is invalid."},
		},
		Handle: func(request *web.Request, _ auth.Principal, row articlemodels.Article) (output.Prepared[articlemodels.Article], error) {
			return a.response.Prepare(request.Context(), http.StatusOK, row)
		},
	}
}
