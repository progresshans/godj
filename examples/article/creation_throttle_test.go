package article_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"slices"
	"sort"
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
	type account struct {
		client *http.Client
		csrf   string
	}
	login := func(username, password string) account {
		t.Helper()
		client := fixture.newClient(t)
		fixture.login(t, client, username, password)
		page := fixture.request(t, client, http.MethodGet, apiapp.ListPath, "", "", "")
		token := page.header.Get(websession.DefaultCSRFHeader)
		if page.status != 200 || token == "" {
			t.Fatal("authenticated Article read did not supply CSRF")
		}
		return account{client, token}
	}
	editor := login(articleAdminUsername, articleAdminPassword)
	actors := map[string]account{"editor": editor, "other": login(quotaEditorUsername, quotaEditorPassword),
		"denied": login(articleAPIViewerUsername, articleAPIViewerPassword)}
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
	post := func(t *testing.T, actor account, path, title string) articleAPIHTTPResult {
		t.Helper()
		value, err := json.Marshal(struct {
			Title string `json:"title"`
		}{title})
		if err != nil {
			t.Fatal(err)
		}
		body := string(value)
		if path == apiapp.BulkCreatePath {
			body = "[" + body + "]"
		}
		return fixture.request(t, actor.client, http.MethodPost, path, api.JSONContentType, body, actor.csrf)
	}
	t.Run("csrf_before_quota", func(t *testing.T) {
		withoutCSRF := account{client: editor.client}
		r := post(t, withoutCSRF, apiapp.ListPath, "rejected")
		r.requireJSON(t, 403, `{"code":"csrf_rejected","errors":[]}`)
		if r.header.Get("Retry-After") != "" || len(createdTitles()) != 0 {
			t.Fatal("CSRF rejection touched the quota response or rows")
		}
	})
	for _, row := range reference.Cases {
		// Execute the whole time sequence even when go test selects one observation.
		clock.Store(row.AtMS)
		response := post(t, actors[row.Actor], row.Path, row.Title)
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
		if got := post(t, editor, apiapp.ListPath, "burst-first"); got.status != 201 {
			t.Fatal("initial charge", got.status)
		}
		const requests = 12
		results := make(chan articleAPIHTTPResult, requests)
		start := make(chan struct{})
		var group sync.WaitGroup
		for i := range requests {
			group.Go(func() {
				<-start
				path := apiapp.ListPath
				if i%2 != 0 {
					path = apiapp.BulkCreatePath
				}
				results <- post(t, editor, path, fmt.Sprintf("burst-%d", i))
			})
		}
		close(start)
		group.Wait()
		close(results)
		var created, limited int
		for response := range results {
			switch response.status {
			case 201:
				created++
			case 429:
				response.requireJSON(t, 429, `{"code":"throttled","errors":[]}`)
				if response.header.Get("Retry-After") != "60" {
					t.Fatal("concurrent retry delay")
				}
				limited++
			default:
				t.Fatalf("unexpected burst status %d", response.status)
			}
		}
		if created != 1 || limited != requests-1 || len(createdTitles()) != before+2 {
			t.Fatalf("burst admitted %d, rejected %d", created, limited)
		}
	})
}
