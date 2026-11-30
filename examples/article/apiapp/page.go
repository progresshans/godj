package apiapp

import (
	"context"
	"math"
	"net/http"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/api/endpoint"
	"github.com/progresshans/godj/api/output"
	"github.com/progresshans/godj/api/parameters"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/examples/article/articleapp"
	articlemodels "github.com/progresshans/godj/examples/article/models"
	"github.com/progresshans/godj/serializers"
	"github.com/progresshans/godj/validation"
	"github.com/progresshans/godj/web"
)

type articlePage struct {
	rows           articleapp.Page
	next, previous api.Link
	number         int64
}

func linkText(link api.Link) *string {
	value, present := link.Value()
	if !present {
		return nil
	}
	return &value
}

func newPageOutput(article output.Shape[articlemodels.Article], includePageNumbers bool) (output.Output[articlePage], error) {
	link := output.Nullable(output.String())
	fields := []output.Property[articlePage]{
		output.Field("count", output.Int64Range(0, math.MaxInt64), func(p articlePage) int64 { return p.rows.Total }),
		output.Field("next", link, func(p articlePage) *string { return linkText(p.next) }),
		output.Field("previous", link, func(p articlePage) *string { return linkText(p.previous) }),
		output.Field("results", output.Array(article, 0, pageSize), func(p articlePage) []articlemodels.Article { return p.rows.Articles }),
	}
	if includePageNumbers {
		fields = append(fields,
			output.Field("page", output.Int64Range(1, math.MaxInt64), func(p articlePage) int64 { return p.number }),
			output.Field("page_size", output.Int64Range(pageSize, pageSize), func(articlePage) int64 { return pageSize }),
		)
	}
	return output.New(output.Named("ArticlePage", output.Object(fields...)), serializers.Limits{})
}

func (a *Application) listConfig(filters parameters.Query[listQuery], response output.Output[articlePage]) endpoint.Config[listQuery, articlePage] {
	query := endpoint.Resolve(endpoint.Query(filters), func(_ *web.Request, _ auth.Principal, value listQuery) (listQuery, error) {
		if value.page < 1 {
			return listQuery{}, endpoint.Reject(http.StatusNotFound, api.CodeNotFound, validation.NewErrors())
		}
		return value, nil
	})
	return endpoint.Config[listQuery, articlePage]{
		Summary: "List Articles", Description: "Returns two Articles per page. Search matches titles only. Unknown or duplicate query parameters are rejected. The raw query is limited to 4096 bytes.",
		Admission: endpoint.All(articleapp.ArticleViewPermission), Input: query, Output: response,
		Success: []endpoint.Status{{Code: http.StatusOK, Description: "A page of Articles, with relative next and previous links or null."}},
		Errors: []endpoint.Status{
			{Code: http.StatusBadRequest, Description: "The body cannot be parsed or a field or query parameter is invalid."},
			{Code: http.StatusForbidden, Description: "The current account no longer permits this operation."},
			{Code: http.StatusNotFound, Description: "The Article or requested page does not exist, or its identifier is invalid."},
		},
		Handle: func(request *web.Request, actor auth.Principal, query listQuery) (output.Prepared[articlePage], error) {
			rows, err := withArticleAccess(request.Context(), a, actor, articleapp.ArticleViewPermission, false, func(work context.Context, repository articleapp.Repository) (articleapp.Page, error) {
				return repository.List(work, query.options())
			})
			if err != nil {
				return output.Prepared[articlePage]{}, typedArticleFailure(err)
			}
			if query.page > 1 && int64(rows.Offset) >= rows.Total {
				return output.Prepared[articlePage]{}, endpoint.Reject(http.StatusNotFound, api.CodeNotFound, validation.NewErrors())
			}
			path, err := a.version.Reverse(request, ListRouteName)
			if err != nil {
				return output.Prepared[articlePage]{}, err
			}
			page := articlePage{rows: rows, number: int64(query.page)}
			if int64(rows.Offset)+int64(len(rows.Articles)) < rows.Total {
				page.next, err = api.RelativeLink(query.relativeURI(path, query.page+1))
				if err != nil {
					return output.Prepared[articlePage]{}, err
				}
			}
			if query.page > 1 {
				page.previous, err = api.RelativeLink(query.relativeURI(path, query.page-1))
				if err != nil {
					return output.Prepared[articlePage]{}, err
				}
			}
			return response.Prepare(request.Context(), http.StatusOK, page)
		},
	}
}
