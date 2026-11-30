package article_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/examples/article/apiapp"
	"github.com/progresshans/godj/examples/article/articleapp"
	articlemodels "github.com/progresshans/godj/examples/article/models"
)

type versionLink struct {
	Path  string
	Query map[string]string
}

func (wanted versionLink) verify(t *testing.T, actual string) {
	t.Helper()
	u, err := url.ParseRequestURI(actual)
	if err != nil || u.IsAbs() || u.Host != "" || u.Path != wanted.Path {
		t.Fatalf("relative link %q, want path %q", actual, wanted.Path)
	}
	values, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(values) != len(wanted.Query) {
		t.Fatalf("invalid link query %q", actual)
	}
	for name, want := range wanted.Query {
		if !slices.Equal(values[name], []string{want}) {
			t.Fatalf("link query %s = %v, want %q", name, values[name], want)
		}
	}
}

type versionPage struct {
	Count          int64
	Next, Previous *string
	Results        []struct{ Title string }
	Page           *int64
	PageSize       *int64 `json:"page_size"`
}

func verifyVersionedArticles(t *testing.T, backend articleapp.Backend) {
	t.Helper()
	var ref struct {
		Titles []string
		Pages  []struct {
			Name, URL        string
			Status           int
			Count            int64
			Fields, Titles   []string
			Next             versionLink
			PreviousOnSecond versionLink `json:"previous_on_second"`
			SecondTitles     []string    `json:"second_titles"`
			FirstPage        *int64      `json:"first_page"`
			SecondPage       *int64      `json:"second_page"`
			Size             *int64
		}
		Unknown []struct {
			Version, Code string
			Status        int
		}
		Writes []struct {
			Version, Location, Title string
			ID                       int64
			Status                   int
			OtherStatus              int `json:"other_status"`
		}
	}
	raw, err := os.ReadFile("apiapp/testdata/path-versions-drf318.json")
	if err != nil || json.Unmarshal(raw, &ref) != nil || len(ref.Pages) != 3 || len(ref.Writes) != 2 || len(ref.Unknown) != 2 {
		t.Fatal("invalid DRF version observations", err)
	}
	var at atomic.Int64
	quota, err := api.NewAccountThrottle(api.AccountThrottleConfig{Requests: 2, Period: time.Minute, MaxEntries: 10, Clock: func() time.Time { return time.Unix(at.Load(), 0) }})
	if err != nil {
		t.Fatal(err)
	}
	fixture := newArticleAPIAdminSessionFixture(t, backend, apiapp.WithCreationThrottle(quota))
	var seed []articlemodels.Article
	for _, title := range ref.Titles {
		seed = append(seed, articlemodels.Article{Title: title})
	}
	for _, input := range fullArticleInputs(t, seed) {
		if _, err := fixture.repository.Create(t.Context(), input); err != nil {
			t.Fatal(err)
		}
	}
	editor := fixture.writer(t, articleAdminUsername, articleAdminPassword)
	get := func(t *testing.T, path string) articleAPIHTTPResult {
		t.Helper()
		return fixture.request(t, editor.client, http.MethodGet, path, "", "", "")
	}
	readPage := func(t *testing.T, path string) (versionPage, []string) {
		t.Helper()
		result := get(t, path)
		var fields map[string]json.RawMessage
		var page versionPage
		if result.status != 200 || json.Unmarshal([]byte(result.body), &page) != nil || json.Unmarshal([]byte(result.body), &fields) != nil {
			t.Fatalf("invalid version page at %q: %d", path, result.status)
		}
		keys := make([]string, 0, len(fields))
		for key := range fields {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		return page, keys
	}
	titles := func(p versionPage) []string {
		var out []string
		for _, row := range p.Results {
			out = append(out, row.Title)
		}
		return out
	}
	for _, obs := range ref.Pages {
		t.Run(obs.Name+"_pages", func(t *testing.T) {
			first, keys := readPage(t, obs.URL+"?search=version-sample")
			if obs.Status != 200 || first.Count != obs.Count || !slices.Equal(titles(first), obs.Titles) || !slices.Equal(keys, obs.Fields) ||
				!reflect.DeepEqual(first.Page, obs.FirstPage) || !reflect.DeepEqual(first.PageSize, obs.Size) || first.Next == nil || first.Previous != nil {
				t.Fatal("first page differs", first, keys)
			}
			obs.Next.verify(t, *first.Next)
			second, keys := readPage(t, *first.Next)
			if !slices.Equal(keys, obs.Fields) || !slices.Equal(titles(second), obs.SecondTitles) || !reflect.DeepEqual(second.Page, obs.SecondPage) ||
				!reflect.DeepEqual(second.PageSize, obs.Size) || second.Next != nil || second.Previous == nil {
				t.Fatal("second page differs", second, keys)
			}
			obs.PreviousOnSecond.verify(t, *second.Previous)
			back, _ := readPage(t, *second.Previous)
			if !reflect.DeepEqual(first, back) {
				t.Fatal("the previous link returned another representation")
			}
		})
		t.Run(obs.Name+"_document", func(t *testing.T) {
			root := strings.TrimSuffix(obs.URL, "articles/")
			path := root + "openapi.json"
			anon := fixture.request(t, fixture.newClient(t), http.MethodGet, path, "", "", "")
			anon.requireJSON(t, 403, `{"code":"not_authenticated","errors":[]}`)
			doc := get(t, path)
			var contract struct {
				Info       struct{ Version string }
				Paths      map[string]map[string]struct{ OperationID string }
				Components struct {
					Schemas map[string]struct{ Required []string }
				}
			}
			if doc.status != 200 || json.Unmarshal([]byte(doc.body), &contract) != nil || len(contract.Paths) != 3 {
				t.Fatalf("invalid document at %q: %d", path, doc.status)
			}
			version := obs.Name
			if version == "legacy" {
				version = "development"
			}
			required := contract.Components.Schemas["ArticlePage"].Required
			sort.Strings(required)
			if contract.Info.Version != version || !slices.Equal(required, obs.Fields) || contract.Paths[obs.URL]["get"].OperationID == "" ||
				contract.Paths[obs.URL+"{id}/"]["delete"].OperationID == "" || contract.Paths[obs.URL+"bulk/"]["post"].OperationID == "" {
				t.Fatal("wrong schema, registered paths or model operations", version, required)
			}
		})
	}
	t.Run("unsupported_versions", func(t *testing.T) {
		for _, obs := range ref.Unknown {
			if obs.Code != "not_found" || obs.Status != 404 {
				t.Fatal("unsupported reference case")
			}
			get(t, "/api/"+obs.Version+"/articles/").requireJSON(t, 404, `{"code":"not_found","errors":[]}`)
			get(t, "/api/"+obs.Version+"/openapi.json").requireJSON(t, 404, `{"code":"not_found","errors":[]}`)
		}
	})
	for i, obs := range ref.Writes {
		// Both successful requests establish the shared two-request window.
		addr := "/api/" + obs.Version + "/articles/"
		result := editor.post(t, addr, obs.Title)
		t.Run(obs.Version+"_created_location", func(t *testing.T) {
			var row struct {
				ID    int64
				Title string
			}
			if result.status != obs.Status || json.Unmarshal([]byte(result.body), &row) != nil || row.ID <= 0 || row.Title != obs.Title {
				t.Fatal("versioned insert", result.status)
			}
			oldID := strconv.FormatInt(obs.ID, 10) + "/"
			tail := strconv.FormatInt(row.ID, 10) + "/"
			want := strings.TrimSuffix(obs.Location, oldID) + tail
			if obs.Location != addr+oldID || result.header.Get("Location") != want {
				t.Fatal("versioned creation Location", result.header.Get("Location"), want)
			}
			other := ref.Writes[1-i].Version
			for _, location := range []string{want, "/api/" + other + "/articles/" + tail} {
				response := get(t, location)
				var reread struct {
					ID    int64
					Title string
				}
				if response.status != obs.OtherStatus || json.Unmarshal([]byte(response.body), &reread) != nil || reread != row {
					t.Fatalf("could not read the same row at %q", location)
				}
			}
		})
	}
	t.Run("shared_creation_quota", func(t *testing.T) {
		before := articleAPIArticleCount(t, fixture.repository)
		for _, path := range []string{apiapp.ListPath, "/api/v1/articles/bulk/", "/api/v2/articles/"} {
			got := editor.post(t, path, "over quota")
			got.requireJSON(t, 429, `{"code":"throttled","errors":[]}`)
			if got.header.Get("Retry-After") != "60" {
				t.Fatal("wrong retry at", path)
			}
		}
		at.Store(60)
		if got := editor.post(t, apiapp.ListPath, "first in next window"); got.status != 201 {
			t.Fatal("expired quota", got.status)
		}
		editor.verifyLastCreationSlot(t, 8, "/api/v1/articles/", "/api/v2/articles/bulk/")
		if articleAPIArticleCount(t, fixture.repository) != before+2 {
			t.Fatal("versioned requests changed the wrong number of rows")
		}
	})
}
