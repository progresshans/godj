package article_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/examples/article/apiapp"
	"github.com/progresshans/godj/examples/article/articleapp"
)

func verifyArticleModelRouter(t *testing.T, fixture articleAPIAdminSessionFixture, viewer *http.Client) {
	t.Helper()
	read := func(name string, target any) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join("..", "..", "api", "viewset", "testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, target); err != nil {
			t.Fatal(err)
		}
	}
	var router struct{ Allow map[string][]string }
	read("router-drf318.json", &router)
	type diagnostic struct{ Field, Code string }
	var filters struct {
		Cases []struct {
			Name, Query string
			Status      int
			Diagnostics []diagnostic
			DetailCode  string `json:"detail_code"`
		}
	}
	read("article-filters-drf318.json", &filters)
	if len(filters.Cases) != 11 || len(router.Allow["list"]) != 4 || len(router.Allow["detail"]) != 6 {
		t.Fatal("incomplete DRF observations")
	}
	snapshot := func() articleapp.Page {
		t.Helper()
		page, err := fixture.repository.List(t.Context(), articleapp.ListOptions{Limit: api.MaximumPageResults})
		if err != nil || page.Total != int64(len(page.Articles)) {
			t.Fatalf("incomplete stored Article snapshot: %v, %d of %d", err, len(page.Articles), page.Total)
		}
		return page
	}
	before := snapshot()
	for _, slot := range []string{"list", "detail"} {
		t.Run(slot+"_options", func(t *testing.T) {
			path := apiapp.ListPath
			if slot == "detail" {
				// The previous confirmed DELETE removed this row. OPTIONS still
				// describes the registered methods without reading an object.
				path += "6/"
			}
			response := fixture.request(t, viewer, http.MethodOptions, path, "", "", "")
			var payload struct{ Methods []string }
			want := router.Allow[slot]
			if response.status != http.StatusOK || json.Unmarshal([]byte(response.body), &payload) != nil ||
				!slices.Equal(payload.Methods, want) || response.header.Get("Allow") != strings.Join(want, ", ") {
				t.Fatalf("%s OPTIONS: %d %s %v, want %v", slot, response.status, response.body, response.header, want)
			}
		})
	}
	for _, entry := range filters.Cases {
		t.Run(entry.Name, func(t *testing.T) {
			response := fixture.request(t, viewer, http.MethodGet, apiapp.ListPath+"?"+entry.Query, "", "", "")
			if response.status != entry.Status || response.header.Get("Content-Type") != api.JSONContentType {
				t.Fatalf("filter %s returned %d %s, want %d", entry.Name, response.status, response.body, entry.Status)
			}
			if entry.Status == http.StatusOK {
				var page struct{ Results []json.RawMessage }
				if err := json.Unmarshal([]byte(response.body), &page); err != nil || page.Results == nil || len(page.Results) > 2 {
					t.Fatalf("invalid Article page: %s", response.body)
				}
				return
			}
			var rejection struct {
				Code   string
				Errors []diagnostic
			}
			wantCode := entry.DetailCode
			if entry.Status == http.StatusBadRequest {
				wantCode = "validation_error"
			}
			if err := json.Unmarshal([]byte(response.body), &rejection); err != nil || rejection.Code != wantCode || !slices.Equal(rejection.Errors, entry.Diagnostics) {
				t.Fatalf("%s returned %s, want %s %v", entry.Name, response.body, wantCode, entry.Diagnostics)
			}
		})
	}
	t.Run("head_matches_get_representation", func(t *testing.T) {
		for _, path := range []string{apiapp.ListPath, apiapp.ListPath + "1/", apiapp.ListPath + "6/"} {
			get := fixture.request(t, viewer, http.MethodGet, path, "", "", "")
			head := fixture.request(t, viewer, http.MethodHead, path, "", "", "")
			if head.status != get.status || head.body != "" || head.header.Get("Content-Type") != get.header.Get("Content-Type") ||
				head.header.Get("Content-Length") != strconv.Itoa(len(get.body)) {
				t.Fatalf("HEAD %s returned %d %v, GET returned %d with %d bytes", path, head.status, head.header, get.status, len(get.body))
			}
		}
	})
	if !reflect.DeepEqual(before, snapshot()) {
		t.Fatal("router metadata or filter requests changed persistent Article rows")
	}
}
