package main

import (
	"context"
	"net/http"
	"net/url"

	as "example.com/godj-openapi-client/articlesession"
	v2 "example.com/godj-openapi-client/articlev2session"
)

type versionSession struct{ *sessionState }

func (s versionSession) SessionAuth(context.Context, v2.OperationName) (v2.SessionAuth, error) {
	return v2.SessionAuth{APIKey: s.cookie(sessionCookieName)}, nil
}

func checkArticleVersionedPages(ctx context.Context, target endpoint) error {
	httpClient, transport, state, err := newSessionClient(target, target.Session, "/api/v2/articles/")
	if err != nil {
		return err
	}
	defer transport.base.CloseIdleConnections()
	legacy, err := as.NewClient(target.URL, articleSessionSource{state}, as.WithClient(httpClient))
	if err != nil {
		return fail("unversioned Article client setup")
	}
	existing, err := sessionArticleList(ctx, legacy, transport, state)
	if err != nil {
		return err
	}
	client, err := v2.NewClient(target.URL, versionSession{state}, v2.WithClient(httpClient))
	if err != nil {
		return fail("v2 Article client setup")
	}
	page := func(params v2.GodjConformanceVersionV2ArticleListParams) (*v2.ArticlePage, error) {
		result, err := client.GodjConformanceVersionV2ArticleList(ctx, params)
		row, ok := result.(*v2.ArticlePageHeaders)
		if err != nil || !ok || transport.lastStatus() != http.StatusOK || !row.XGodjCsrftoken.Set || !state.ready(row.XGodjCsrftoken.Value) {
			return nil, fail("v2 Article list response or session")
		}
		return &row.Response, nil
	}
	first, err := page(v2.GodjConformanceVersionV2ArticleListParams{})
	if err != nil || first.Count != existing.Count || first.Count <= 2 || first.Page != 1 || first.PageSize != 2 || first.Next.Null || !first.Previous.Null || len(first.Results) != len(existing.Results) {
		return fail("v2 first page shape or current database rows")
	}
	for i, row := range first.Results {
		if row.ID != existing.Results[i].ID || row.Title != existing.Results[i].Title {
			return fail("versions returned different Article rows")
		}
	}
	next, err := url.ParseRequestURI(first.Next.Value)
	if err != nil || next.IsAbs() || next.Host != "" || next.Path != "/api/v2/articles/" || next.Query().Get("page") != "2" {
		return fail("v2 next link")
	}
	second, err := page(v2.GodjConformanceVersionV2ArticleListParams{Page: v2.NewOptString(next.Query().Get("page"))})
	if err != nil || second.Count != first.Count || second.Page != 2 || second.PageSize != 2 || len(second.Results) == 0 || second.Previous.Null || second.Previous.Value != "/api/v2/articles/" {
		return fail("v2 second page shape or previous link")
	}
	return nil
}
