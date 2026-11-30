package article_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/examples/article/apiapp"
	"github.com/progresshans/godj/examples/article/articleapp"
	articlemodels "github.com/progresshans/godj/examples/article/models"
	websession "github.com/progresshans/godj/web/sessionauth"
)

const quotaEditorUsername = "other-editor"
const quotaEditorPassword = "other editor fixture password"

type articleAPIWriter struct {
	fixture articleAPIAdminSessionFixture
	client  *http.Client
	csrf    string
}

func (fixture articleAPIAdminSessionFixture) writer(t *testing.T, username, password string) articleAPIWriter {
	t.Helper()
	client := fixture.newClient(t)
	fixture.login(t, client, username, password)
	page := fixture.request(t, client, http.MethodGet, apiapp.ListPath, "", "", "")
	token := page.header.Get(websession.DefaultCSRFHeader)
	if page.status != http.StatusOK || token == "" {
		t.Fatal("authenticated Article read did not supply CSRF")
	}
	return articleAPIWriter{fixture: fixture, client: client, csrf: token}
}

func (writer articleAPIWriter) tryPost(ctx context.Context, path, title string) (articleAPIHTTPResult, error) {
	value, err := json.Marshal(map[string]string{"title": title})
	if err != nil {
		return articleAPIHTTPResult{}, err
	}
	body := string(value)
	if strings.HasSuffix(path, "/bulk/") {
		body = "[" + body + "]"
	}
	return writer.fixture.doRequest(ctx, writer.client, http.MethodPost, path, api.JSONContentType, body, writer.csrf)
}

func (writer articleAPIWriter) post(t *testing.T, path, title string) articleAPIHTTPResult {
	t.Helper()
	result, err := writer.tryPost(t.Context(), path, title)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// Exactly one admission remains in the test's current one-minute window.
func (writer articleAPIWriter) verifyLastCreationSlot(t *testing.T, requests int, singlePath, bulkPath string) {
	t.Helper()
	type outcome struct {
		response articleAPIHTTPResult
		err      error
	}
	start := make(chan struct{})
	done := make(chan outcome, requests)
	ctx := t.Context()
	var group sync.WaitGroup
	for i := range requests {
		group.Go(func() {
			<-start
			path := singlePath
			if i%2 != 0 {
				path = bulkPath
			}
			response, err := writer.tryPost(ctx, path, fmt.Sprintf("burst-%d", i))
			done <- outcome{response, err}
		})
	}
	close(start)
	group.Wait()
	close(done)
	created, denied := 0, 0
	for result := range done {
		if result.err != nil {
			t.Fatal(result.err)
		}
		switch result.response.status {
		case http.StatusCreated:
			created++
		case http.StatusTooManyRequests:
			result.response.requireJSON(t, http.StatusTooManyRequests, `{"code":"throttled","errors":[]}`)
			if result.response.header.Get("Retry-After") != "60" || result.response.header.Get("Cache-Control") != "no-store" {
				t.Fatal("concurrent quota response headers")
			}
			denied++
		default:
			t.Fatal("unexpected concurrent status", result.response.status)
		}
	}
	if created != 1 || denied != requests-1 {
		t.Fatalf("concurrent writes admitted %d, rejected %d", created, denied)
	}
}

func verifyArticleCreationThrottle(t *testing.T, backend articleapp.Backend) {
	t.Helper()
	var reference struct {
		Requests int
		Period   int `json:"period_seconds"`
		Cases    []struct {
			Case, Actor, Path, Title, Code string
			AtMS                           int64 `json:"at_ms"`
			Status                         int
			RetryAfter                     string `json:"retry_after"`
			Rows                           []string
		}
	}
	raw, err := os.ReadFile("apiapp/testdata/creation-throttle-drf318.json")
	if err != nil || json.Unmarshal(raw, &reference) != nil || reference.Requests != 2 || reference.Period != 60 || len(reference.Cases) != 10 {
		t.Fatal("invalid DRF request throttle observations", err)
	}
	var clock atomic.Int64
	quota, err := api.NewAccountThrottle(api.AccountThrottleConfig{Requests: reference.Requests, Period: time.Duration(reference.Period) * time.Second,
		MaxEntries: 16, Clock: func() time.Time { return time.UnixMilli(clock.Load()) }})
	if err != nil {
		t.Fatal(err)
	}
	fixture := newArticleAPIAdminSessionFixture(t, backend, apiapp.WithCreationThrottle(quota))
	editor := fixture.writer(t, articleAdminUsername, articleAdminPassword)
	actors := map[string]articleAPIWriter{
		"editor": editor,
		"other":  fixture.writer(t, quotaEditorUsername, quotaEditorPassword),
		"denied": fixture.writer(t, articleAPIViewerUsername, articleAPIViewerPassword),
	}
	snapshot := func() []articlemodels.Article {
		t.Helper()
		page, err := fixture.repository.List(t.Context(), articleapp.ListOptions{Limit: api.MaximumPageResults})
		if err != nil || page.Total != int64(len(page.Articles)) {
			t.Fatal("incomplete Article database snapshot", err)
		}
		sort.Slice(page.Articles, func(i, j int) bool { return page.Articles[i].ID < page.Articles[j].ID })
		return page.Articles
	}
	initial := snapshot()
	createdTitles := func() []string {
		t.Helper()
		all := snapshot()
		if len(all) < len(initial) || len(initial) > 0 && !reflect.DeepEqual(all[:len(initial)], initial) {
			t.Fatal("existing Article rows changed during the throttle scenario")
		}
		var titles []string
		for _, row := range all[len(initial):] {
			titles = append(titles, row.Title)
		}
		return titles
	}
	t.Run("csrf_before_quota", func(t *testing.T) {
		withoutCSRF := editor
		withoutCSRF.csrf = ""
		r := withoutCSRF.post(t, apiapp.ListPath, "rejected")
		r.requireJSON(t, 403, `{"code":"csrf_rejected","errors":[]}`)
		if r.header.Get("Retry-After") != "" || len(createdTitles()) != 0 {
			t.Fatal("CSRF rejection touched the quota response or rows")
		}
	})
	for _, row := range reference.Cases {
		// Execute the whole time sequence even when go test selects one observation.
		clock.Store(row.AtMS)
		response := actors[row.Actor].post(t, row.Path, row.Title)
		titles := createdTitles()
		t.Run(row.Case, func(t *testing.T) {
			if response.status != row.Status || response.header.Get("Retry-After") != row.RetryAfter {
				t.Fatalf("response %d with retry %q, want %d and %q", response.status, response.header.Get("Retry-After"), row.Status, row.RetryAfter)
			}
			if row.Status == http.StatusTooManyRequests {
				response.requireJSON(t, 429, `{"code":"throttled","errors":[]}`)
				if row.Code != "throttled" || response.header.Get("Cache-Control") != "no-store" {
					t.Fatal("throttle response metadata differs")
				}
			}
			if !slices.Equal(titles, row.Rows) {
				t.Fatalf("stored titles %v, want %v", titles, row.Rows)
			}
		})
	}
	t.Run("concurrent_single_and_bulk", func(t *testing.T) {
		clock.Store(200_000)
		before := len(createdTitles())
		if got := editor.post(t, apiapp.ListPath, "burst-first"); got.status != 201 {
			t.Fatal("initial charge", got.status)
		}
		editor.verifyLastCreationSlot(t, 12, apiapp.ListPath, apiapp.BulkCreatePath)
		if len(createdTitles()) != before+2 {
			t.Fatal("unexpected stored Articles after the burst")
		}
	})
}
