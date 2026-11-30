package helpdesk_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/progresshans/godj/examples/helpdesk"
	"github.com/progresshans/godj/examples/helpdesk/models"
	"github.com/progresshans/godj/settings"
	"github.com/progresshans/godj/web"
	websessionauth "github.com/progresshans/godj/web/sessionauth"
)

func verifyHelpdeskDocumentationScope(t *testing.T, ctx context.Context, open func(context.Context) (helpdeskBackend, error), session *helpdeskClient, selected labelConsumerValue, outside models.Label) {
	t.Helper()
	documentation, err := session.api.DocumentationRoutes(helpdesk.ViewLabel, session.webAuth.Authorized)
	if err != nil {
		t.Fatal(err)
	}
	configured, err := settings.New(settings.Definition{ProjectName: "helpdesk", InstalledApps: helpdesk.InstalledApps()})
	if err != nil {
		t.Fatal(err)
	}
	app, err := web.NewApplication(web.Config{Settings: configured, Routes: append(session.api.Routes(), documentation...)})
	if err != nil {
		t.Fatal(err)
	}
	client := &helpdeskClient{t: t, application: app, cookies: make(map[string]*http.Cookie)}
	for _, path := range []string{helpdesk.APIDocsPath, helpdesk.OpenAPIPath} {
		if response := client.request("GET", path, "", false); response.Code != http.StatusForbidden {
			t.Fatal("anonymous documentation", path, response.Code)
		}
	}
	client.cookies = maps.Clone(session.cookies)
	page := client.request("GET", helpdesk.APIDocsPath, "", false)
	if page.Code != http.StatusOK || !strings.HasPrefix(page.Header().Get("Content-Type"), "text/html") || !strings.Contains(page.Body.String(), helpdesk.OpenAPIPath) {
		t.Fatal("missing protected Helpdesk documentation", page.Code)
	}
	raw := client.request("GET", helpdesk.OpenAPIPath, "", false)
	client.csrf = raw.Header().Get(websessionauth.DefaultCSRFHeader)
	if raw.Code != http.StatusOK || client.csrf == "" || !reflect.DeepEqual(decodeHelpdeskDocument(t, raw.Body.Bytes()), session.document) {
		t.Fatal("published document, CSRF or authenticated operation declarations differ", raw.Code)
	}
	response := client.request("GET", fmt.Sprintf("/api/labels/%d/", selected.ID), "", false)
	var got labelConsumerValue
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &got) != nil || got != selected {
		t.Fatal("selected label differs from its native row", response.Code, got)
	}
	path := fmt.Sprintf("/api/labels/%d/", outside.ID)
	for _, method := range []string{"GET", "PATCH"} {
		body := ""
		if method == "PATCH" {
			body = labelInput("Candidate name")
		}
		denied := client.request(method, path, body, method == "PATCH")
		var value struct{ Code string }
		if denied.Code != http.StatusNotFound || json.Unmarshal(denied.Body.Bytes(), &value) != nil || value.Code != "not_found" || strings.Contains(denied.Body.String(), outside.Name) {
			t.Fatal("out-of-category label response", method, denied.Code)
		}
	}
	reopened, err := open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	stored, found, err := models.LabelObjects.Using(reopened).Filter(models.LabelFields.ID.Exact(outside.ID)).OrderBy(models.LabelFields.ID.Asc()).First(ctx)
	if err != nil || !found || stored.ID != outside.ID || stored.Name != outside.Name || stored.CategoryID != outside.CategoryID {
		t.Fatal("out-of-category label changed", stored, err)
	}
}
