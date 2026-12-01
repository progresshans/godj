package main

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	as "example.com/godj-openapi-client/articlesession"
	v2 "example.com/godj-openapi-client/articlev2session"
)

type versionSession struct{ *sessionState }

func (s versionSession) SessionAuth(context.Context, v2.OperationName) (v2.SessionAuth, error) {
	return v2.SessionAuth{APIKey: s.cookie(sessionCookieName)}, nil
}

func (s versionSession) CsrfCookie(context.Context, v2.OperationName) (v2.CsrfCookie, error) {
	return v2.CsrfCookie{APIKey: s.cookie(csrfCookieName)}, nil
}

func (s versionSession) CsrfHeader(context.Context, v2.OperationName) (v2.CsrfHeader, error) {
	return v2.CsrfHeader{APIKey: s.header()}, nil
}

func checkArticleVersionedClient(ctx context.Context, target endpoint) error {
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
	if err := checkVersionedMethods(ctx, client, transport, state, first.Results[0].ID); err != nil {
		return err
	}
	return checkVersionedWrites(ctx, client, legacy, transport, state)
}

func methodNames[T ~string](methods []T) string {
	names := make([]string, len(methods))
	for i, method := range methods {
		names[i] = string(method)
	}
	return strings.Join(names, ", ")
}

func checkVersionedMethods(ctx context.Context, client *v2.Client, transport *observedTransport, state *sessionState, id int64) error {
	listHead, err := client.GodjConformanceVersionV2ArticleListHead(ctx, v2.GodjConformanceVersionV2ArticleListHeadParams{})
	headList, ok := listHead.(*v2.GodjConformanceVersionV2ArticleListHeadOK)
	if err != nil || !ok || transport.lastStatus() != http.StatusOK || !headList.XGodjCsrftoken.Set || !state.ready(headList.XGodjCsrftoken.Value) {
		return fail("v2 collection HEAD status or session header")
	}
	detailHead, err := client.GodjConformanceVersionV2ArticleDetailHead(ctx, v2.GodjConformanceVersionV2ArticleDetailHeadParams{ID: id})
	headRow, ok := detailHead.(*v2.GodjConformanceVersionV2ArticleDetailHeadOK)
	if err != nil || !ok || transport.lastStatus() != http.StatusOK || !headRow.XGodjCsrftoken.Set || !state.ready(headRow.XGodjCsrftoken.Value) {
		return fail("v2 detail HEAD status or session header")
	}
	listOptions, err := client.GodjConformanceVersionV2ArticleListOptions(ctx)
	list, ok := listOptions.(*v2.GodjConformanceVersionV2ArticleListOptionsOKHeaders)
	if err != nil || !ok || transport.lastStatus() != http.StatusOK || list.Allow != "GET, HEAD, OPTIONS, POST" || methodNames(list.Response.Methods) != list.Allow ||
		!list.XGodjCsrftoken.Set || !state.ready(list.XGodjCsrftoken.Value) {
		return fail("v2 collection OPTIONS body or Allow header")
	}
	detailOptions, err := client.GodjConformanceVersionV2ArticleDetailOptions(ctx, v2.GodjConformanceVersionV2ArticleDetailOptionsParams{ID: id})
	row, ok := detailOptions.(*v2.GodjConformanceVersionV2ArticleDetailOptionsOKHeaders)
	if err != nil || !ok || transport.lastStatus() != http.StatusOK || row.Allow != "DELETE, GET, HEAD, OPTIONS, PATCH, PUT" || methodNames(row.Response.Methods) != row.Allow ||
		!row.XGodjCsrftoken.Set || !state.ready(row.XGodjCsrftoken.Value) {
		return fail("v2 detail OPTIONS body or Allow header")
	}
	return nil
}

func checkVersionedWrites(ctx context.Context, client *v2.Client, legacy *as.Client, transport *observedTransport, state *sessionState) error {
	input := &v2.ArticleCreate{Title: "  SDK v2 draft  ", Published: v2.NewOptBool(true), Summary: v2.NewOptNilString("v2 summary")}
	state.setInvalid(true)
	rejection, err := client.GodjConformanceVersionV2ArticleCreate(ctx, input)
	state.setInvalid(false)
	denied, ok := rejection.(*v2.GodjConformanceVersionV2ArticleCreateForbidden)
	if err != nil || !ok || transport.lastStatus() != http.StatusForbidden || denied.Code != "csrf_rejected" {
		return fail("v2 create requires the current session CSRF header")
	}
	result, err := client.GodjConformanceVersionV2ArticleCreate(ctx, input)
	created, ok := result.(*v2.ArticleHeaders)
	if err != nil || !ok || transport.lastStatus() != http.StatusCreated {
		return fail("v2 create with the latest masked CSRF token")
	}
	if created.Response.ID <= 0 || created.Location != "/api/v2/articles/"+strconv.FormatInt(created.Response.ID, 10)+"/" ||
		created.Response.Title != "SDK v2 draft" || !created.Response.Published || created.Response.Summary.Null || created.Response.Summary.Value != "v2 summary" {
		return fail("v2 created Article fields or versioned Location")
	}
	id := created.Response.ID
	detail, err := client.GodjConformanceVersionV2ArticleDetail(ctx, v2.GodjConformanceVersionV2ArticleDetailParams{ID: id})
	row, ok := detail.(*v2.GodjConformanceVersionV2ArticleDetailOKHeaders)
	if err != nil || !ok || transport.lastStatus() != http.StatusOK || row.Response != created.Response ||
		!row.XGodjCsrftoken.Set || !state.ready(row.XGodjCsrftoken.Value) {
		return fail("v2 detail differs from the created Article")
	}
	patch := &v2.ArticlePatch{Title: v2.NewOptString("SDK v2 patched")}
	changed, err := client.GodjConformanceVersionV2ArticlePartialUpdate(ctx, patch, v2.GodjConformanceVersionV2ArticlePartialUpdateParams{ID: id})
	updated, ok := changed.(*v2.Article)
	want := created.Response
	want.Title = "SDK v2 patched"
	if err != nil || !ok || transport.lastStatus() != http.StatusOK || *updated != want {
		return fail("v2 PATCH lost an omitted field")
	}
	put, err := client.GodjConformanceVersionV2ArticleUpdate(ctx, &v2.ArticleReplace{Title: "SDK v2 replacement"}, v2.GodjConformanceVersionV2ArticleUpdateParams{ID: id})
	replaced, ok := put.(*v2.Article)
	if err != nil || !ok || transport.lastStatus() != http.StatusOK || replaced.ID != id || replaced.Title != "SDK v2 replacement" ||
		replaced.Published || replaced.Summary != created.Response.Summary || !replaced.Slug.Null {
		return fail("v2 PUT did not reset published and preserve the omitted summary")
	}
	old, err := legacy.GodjConformanceArticleDetail(ctx, as.GodjConformanceArticleDetailParams{ID: id})
	visible, ok := old.(*as.GodjConformanceArticleDetailOKHeaders)
	if err != nil || !ok || transport.lastStatus() != http.StatusOK || visible.Response.ID != id || visible.Response.Title != replaced.Title ||
		visible.Response.Published || visible.Response.Summary.Null || visible.Response.Summary.Value != "v2 summary" || !visible.Response.Slug.Null ||
		!visible.XGodjCsrftoken.Set || !state.ready(visible.XGodjCsrftoken.Value) {
		return fail("unversioned client did not observe the v2 replacement")
	}
	bulk, err := client.GodjConformanceVersionV2ArticleBulkCreate(ctx, []v2.ArticleCreate{
		{Title: "SDK v2 retained first", Published: v2.NewOptBool(true), Summary: v2.NewOptNilString("kept from v2")},
		{Title: "SDK v2 retained last"},
	})
	inserted, ok := bulk.(*v2.GodjConformanceVersionV2ArticleBulkCreateCreatedApplicationJSON)
	if err != nil || !ok || transport.lastStatus() != http.StatusCreated || len(*inserted) != 2 {
		return fail("v2 bulk did not return two created Articles")
	}
	first, last := (*inserted)[0], (*inserted)[1]
	if first.ID <= id || last.ID <= first.ID || first.Title != "SDK v2 retained first" || !first.Published || first.Summary.Null ||
		first.Summary.Value != "kept from v2" || !first.Slug.Null || last.Title != "SDK v2 retained last" || last.Published || !last.Summary.Null || !last.Slug.Null {
		return fail("v2 bulk response order, nullable values or defaults")
	}
	removed, err := client.GodjConformanceVersionV2ArticleDelete(ctx, v2.GodjConformanceVersionV2ArticleDeleteParams{ID: id})
	if _, ok := removed.(*v2.GodjConformanceVersionV2ArticleDeleteNoContent); err != nil || !ok || transport.lastStatus() != http.StatusNoContent {
		return fail("v2 DELETE did not return 204")
	}
	missing, err := client.GodjConformanceVersionV2ArticleDetail(ctx, v2.GodjConformanceVersionV2ArticleDetailParams{ID: id})
	notFound, ok := missing.(*v2.GodjConformanceVersionV2ArticleDetailNotFound)
	if err != nil || !ok || transport.lastStatus() != http.StatusNotFound || notFound.Response.Code != "not_found" {
		return fail("v2 detail did not observe the deleted Article")
	}
	return nil
}
