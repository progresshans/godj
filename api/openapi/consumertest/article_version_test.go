package consumertest_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	articlemodels "github.com/progresshans/godj/examples/article/models"
	"github.com/progresshans/godj/web"
)

type versionRequest struct {
	Method     string              `json:"method"`
	Path       string              `json:"path"`
	Status     int                 `json:"status"`
	Location   string              `json:"location,omitempty"`
	RetryAfter string              `json:"retry_after,omitempty"`
	Pagination *articleVersionPage `json:"pagination,omitempty"`
}

type articleVersionPage struct {
	Number int64 `json:"page"`
	Size   int64 `json:"page_size"`
}

type articleVersionRequests struct {
	mu    sync.Mutex
	items []versionRequest
}

func (log *articleVersionRequests) observe(next web.Handler) web.Handler {
	return func(request *web.Request) (web.Response, error) {
		response, err := next(request)
		if strings.HasPrefix(request.Path(), "/api/v2/articles/") {
			header := response.Header()
			item := versionRequest{Method: request.Method(), Path: request.Path(), Status: response.Status(),
				Location: header.Get("Location"), RetryAfter: header.Get("Retry-After")}
			if item.Method == "GET" && item.Path == "/api/v2/articles/" && item.Status == 200 {
				body, bodyErr := response.Body()
				var page articleVersionPage
				if bodyErr == nil && json.Unmarshal(body, &page) == nil {
					item.Pagination = &page
				}
			}
			log.mu.Lock()
			log.items = append(log.items, item)
			log.mu.Unlock()
		}
		return response, err
	}
}

func (log *articleVersionRequests) verify(t *testing.T, document []byte, previousID int64, retained []articlemodels.Article) {
	t.Helper()
	if len(retained) != 2 {
		t.Fatalf("versioned SDK persisted %d extra Articles, want the two bulk rows", len(retained))
	}
	first, last := retained[0], retained[1]
	if first.ID <= previousID || last.ID <= first.ID || first.Title != "SDK v2 retained first" || !first.Published ||
		first.Summary == nil || *first.Summary != "kept from v2" || first.Slug != nil ||
		last.Title != "SDK v2 retained last" || last.Published || last.Summary != nil || last.Slug != nil {
		t.Fatal("versioned SDK writes differ from the reopened Article database")
	}
	log.mu.Lock()
	calls := slices.Clone(log.items)
	log.mu.Unlock()
	var spec struct {
		Paths map[string]map[string]struct {
			OperationID string `json:"operationId"`
		}
	}
	if err := json.Unmarshal(document, &spec); err != nil || len(spec.Paths) == 0 {
		t.Fatalf("read the published v2 operations: %v", err)
	}
	success := make(map[string]bool)
	var pages []articleVersionPage
	for _, call := range calls {
		if call.Status < 200 || call.Status >= 300 {
			continue
		}
		path := call.Path
		if call.Pagination != nil {
			pages = append(pages, *call.Pagination)
		}
		segment := strings.TrimSuffix(strings.TrimPrefix(path, "/api/v2/articles/"), "/")
		if id, err := strconv.ParseInt(segment, 10, 64); err == nil && id > 0 && strconv.FormatInt(id, 10) == segment {
			path = "/api/v2/articles/{id}/"
		}
		success[call.Method+" "+path] = true
	}
	if !slices.Equal(pages, []articleVersionPage{{Number: 1, Size: 2}, {Number: 2, Size: 2}}) {
		t.Error("the server did not serve both generated-client pages in order")
	}
	for path, methods := range spec.Paths {
		for method, operation := range methods {
			if operation.OperationID != "" && !success[strings.ToUpper(method)+" "+path] {
				t.Errorf("generated client did not complete published operation %s (%s %s)", operation.OperationID, method, path)
			}
		}
	}
	directory := os.Getenv("GODJ_PORTABLE_EVIDENCE_DIR")
	if directory == "" || t.Failed() {
		return
	}
	type storedRow struct {
		ID        int64   `json:"id"`
		Title     string  `json:"title"`
		Published bool    `json:"published"`
		Summary   *string `json:"summary"`
		Slug      *string `json:"slug"`
	}
	record := struct {
		Requests []versionRequest `json:"requests"`
		Retained []storedRow      `json:"retained"`
	}{Requests: calls}
	for _, row := range retained {
		record.Retained = append(record.Retained, storedRow{row.ID, row.Title, row.Published, row.Summary, row.Slug})
	}
	data, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "article-v2-sdk.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
}
