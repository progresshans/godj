package siteapp

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/progresshans/godj/api"
	websession "github.com/progresshans/godj/web/sessionauth"
)

func TestArticleVersionsShareAuthorizationAndQuotaAcrossSiteRuntimes(t *testing.T) {
	ring, err := websession.NewCSRFKeyRing(bytes.Repeat([]byte{0x45}, 32))
	if err != nil {
		t.Fatal(err)
	}
	quota, err := api.NewAccountThrottle(api.AccountThrottleConfig{Requests: 1, Period: time.Minute, MaxEntries: 8, Clock: func() time.Time { return time.Unix(100, 0) }})
	if err != nil {
		t.Fatal(err)
	}
	fixture := newSiteAppCSRFFixture(t, ring, func(config Config) Config { return config.WithArticleCreationThrottle(quota) })
	denied := fixture.request(t, http.MethodGet, fixture.secondURL+"/api/v2/openapi.json", "", "", "")
	if denied.status != http.StatusForbidden {
		t.Fatal("unprotected version document", denied.status)
	}
	fixture.login(t)
	token := fixture.apiToken(t, fixture.firstURL)
	created := fixture.request(t, http.MethodPost, fixture.firstURL+"/api/v1/articles/", api.JSONContentType, `{"title":"Versioned site Article"}`, token)
	var row struct {
		ID    int64
		Title string
	}
	if created.status != http.StatusCreated || json.Unmarshal([]byte(created.body), &row) != nil || row.ID <= 0 {
		t.Fatal("versioned Article creation", created.status)
	}
	tail := strconv.FormatInt(row.ID, 10) + "/"
	if created.header.Get("Location") != "/api/v1/articles/"+tail {
		t.Fatal("versioned site Location", created.header.Get("Location"))
	}
	retrieved := fixture.request(t, http.MethodGet, fixture.secondURL+"/api/v2/articles/"+tail, "", "", "")
	var other struct {
		ID    int64
		Title string
	}
	if retrieved.status != http.StatusOK || json.Unmarshal([]byte(retrieved.body), &other) != nil || other != row {
		t.Fatal("second runtime failed to read the v1 row through v2")
	}
	limited := fixture.request(t, http.MethodPost, fixture.secondURL+"/api/v2/articles/bulk/", api.JSONContentType, `[{"title":"Excess"}]`, token)
	if limited.status != 429 || limited.header.Get("Retry-After") != "60" || limited.body != `{"code":"throttled","errors":[]}` {
		t.Fatal("configuration did not share the quota", limited.status)
	}
	document := fixture.request(t, http.MethodGet, fixture.secondURL+"/api/v2/openapi.json", "", "", "")
	var spec struct {
		Info  struct{ Version string }
		Paths map[string]json.RawMessage
	}
	if document.status != http.StatusOK || json.Unmarshal([]byte(document.body), &spec) != nil || spec.Info.Version != "v2" || spec.Paths["/api/v2/articles/"] == nil {
		t.Fatal("wrong published Article version document")
	}
	if directory := os.Getenv("GODJ_PORTABLE_EVIDENCE_DIR"); directory != "" {
		// Keep only the public operation data. Session and CSRF credentials stay
		// with the HTTP fixture and are never part of either receipt.
		receipt := struct {
			AnonymousStatus int             `json:"anonymous_status"`
			CreateStatus    int             `json:"create_status"`
			Created         json.RawMessage `json:"created"`
			Location        string          `json:"location"`
			ReadStatus      int             `json:"read_status"`
			Retrieved       json.RawMessage `json:"retrieved"`
			LimitedStatus   int             `json:"limited_status"`
			Limited         json.RawMessage `json:"limited"`
			RetryAfter      string          `json:"retry_after"`
			DocumentStatus  int             `json:"document_status"`
		}{
			AnonymousStatus: denied.status,
			CreateStatus:    created.status,
			Created:         json.RawMessage(created.body),
			Location:        created.header.Get("Location"),
			ReadStatus:      retrieved.status,
			Retrieved:       json.RawMessage(retrieved.body),
			LimitedStatus:   limited.status,
			Limited:         json.RawMessage(limited.body),
			RetryAfter:      limited.header.Get("Retry-After"),
			DocumentStatus:  document.status,
		}
		data, err := json.Marshal(receipt)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(directory, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(directory, "article-site-v2-openapi.json"), []byte(document.body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(directory, "article-site-versions.json"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
