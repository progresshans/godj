package main

import (
	"context"
	"net/http"

	ab "example.com/godj-openapi-client/articlebearer"
	as "example.com/godj-openapi-client/articlesession"
	v2 "example.com/godj-openapi-client/articlev2session"
)

func checkArticleCreationThrottle(ctx context.Context, bearer, session endpoint) error {
	bHTTP, bTransport := newHTTPClient()
	defer bTransport.base.CloseIdleConnections()
	writer, err := ab.NewClient(bearer.URL, bearerSource{token: bearer.Token}, ab.WithClient(bHTTP))
	if err != nil {
		return fail("Article quota Bearer client setup")
	}
	// Prior CRUD operations have consumed some of this account's 48 requests.
	// An invalid title charges an admission but cannot insert an Article.
	limited := false
	for i := 0; i <= 48 && !limited; i++ {
		result, err := writer.GodjConformanceArticleCreate(ctx, &ab.ArticleCreate{Title: ""})
		if err != nil {
			return fail("Article quota typed create request")
		}
		switch response := result.(type) {
		case *ab.GodjConformanceArticleCreateBadRequest:
			if bTransport.lastStatus() != http.StatusBadRequest || response.Response.Code != "validation_error" {
				return fail("Article quota counted an unexpected response")
			}
		case *ab.GodjConformanceArticleCreateTooManyRequestsHeaders:
			limited = bTransport.lastStatus() == http.StatusTooManyRequests && response.RetryAfter == 60 &&
				response.CacheControl == "no-store" && response.Response.Code == "throttled" && len(response.Response.Errors) == 0
			if !limited {
				return fail("Article quota Bearer response headers or body")
			}
		default:
			return fail("Article quota failed to reject the invalid title")
		}
	}
	if !limited {
		return fail("Article Bearer quota not enforced")
	}
	sHTTP, sTransport, state, err := newSessionClient(session, session.Session, "/api/articles/")
	if err != nil {
		return err
	}
	defer sTransport.base.CloseIdleConnections()
	sClient, err := as.NewClient(session.URL, articleSessionSource{state}, as.WithClient(sHTTP))
	if err != nil {
		return fail("Article quota Session client setup")
	}
	before, err := sessionArticleList(ctx, sClient, sTransport, state)
	if err != nil {
		return err
	}
	result, err := sClient.GodjConformanceArticleBulkCreate(ctx, []as.ArticleCreate{{Title: "over quota"}})
	response, ok := result.(*as.GodjConformanceArticleCreateTooManyRequestsHeaders)
	if err != nil || !ok || sTransport.lastStatus() != http.StatusTooManyRequests || response.RetryAfter != 60 ||
		response.CacheControl != "no-store" || response.Response.Code != "throttled" || len(response.Response.Errors) != 0 {
		return fail("Article quota not shared with the authenticated Session bulk route")
	}
	versioned, err := v2.NewClient(session.URL, versionSession{state}, v2.WithClient(sHTTP))
	if err != nil {
		return fail("v2 Article quota client setup")
	}
	checkLimited := func(result any, requestErr error) bool {
		limit, ok := result.(*v2.GodjConformanceVersionV2ArticleCreateTooManyRequestsHeaders)
		return requestErr == nil && ok && sTransport.lastStatus() == http.StatusTooManyRequests &&
			limit.RetryAfter == 60 && limit.CacheControl == "no-store" && limit.Response.Code == "throttled" && len(limit.Response.Errors) == 0
	}
	if !checkLimited(versioned.GodjConformanceVersionV2ArticleCreate(ctx, &v2.ArticleCreate{Title: "v2 over quota"})) {
		return fail("v2 single creation did not report the shared quota")
	}
	if !checkLimited(versioned.GodjConformanceVersionV2ArticleBulkCreate(ctx, []v2.ArticleCreate{{Title: "v2 over quota"}})) {
		return fail("v2 bulk creation did not report the shared quota")
	}
	after, err := sessionArticleList(ctx, sClient, sTransport, state)
	if err != nil || before.Count != after.Count {
		return fail("Article throttled bulk request changed storage")
	}
	return nil
}
