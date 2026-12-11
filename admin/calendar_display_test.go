package admin

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/internal/temporal"
	"github.com/progresshans/godj/schema/ir"
	"github.com/progresshans/godj/timezone"
)

func TestAdminReaderProjectsAuthorizedListAndDetail(t *testing.T) {
	instant := time.Date(2026, 12, 12, 4, 30, 5, 123456000, time.UTC)
	client, state, _ := newManagementFormSite(t, auth.PrincipalAuthorizer{}, func(c *ModelConfig[managementFormRow]) {
		c.Model.Fields = append(c.Model.Fields,
			ir.Field{Name: "due", GoName: "Due", Column: "due", Kind: ir.FieldDateTime},
			ir.Field{Name: "reviewed_on", GoName: "ReviewedOn", Column: "reviewed_on", Kind: ir.FieldDate, Nullable: true, Blank: true})
		c.FormFields = append(c.FormFields, "due", "reviewed_on")
		c.ListFields = append(c.ListFields, "due", "reviewed_on")
		c.Snapshot = func(row managementFormRow) (Object, error) {
			return NewObject(row.id, row.username, map[string]forms.Value{
				"id": forms.Integer(row.id), "username": forms.String(row.username), "active": forms.Boolean(row.active),
				"revision": forms.Integer(row.revision), "due": forms.String(temporal.Format(instant)), "reviewed_on": forms.Null(),
			})
		}
		c.Initial = func(row managementFormRow) (map[string]forms.Value, error) {
			return map[string]forms.Value{"username": forms.String(row.username), "active": forms.Boolean(row.active),
				"due": forms.DateTime(instant), "reviewed_on": forms.Null()}, nil
		}
	})
	client.login(t, "viewer", "secret", "/admin/accounts/")
	zone, err := timezone.Parse("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	langs, err := i18n.NewLanguages(i18n.Config{Default: "fr-CA", Supported: []string{"fr-CA"}})
	if err != nil {
		t.Fatal(err)
	}
	site := langs.FormHandler(i18n.FormatOptions{DisplayZone: zone}, client.application)
	const detail = "/admin/accounts/change/?id=1"
	const utc = "2026-12-12T04:30:05.123456Z"
	for _, url := range []string{"/admin/accounts/", detail} {
		response := siteServeWithCookies(site, client.cookies, http.MethodGet, url, nil)
		page := response.Body.String()
		if response.Code != 200 || response.Header().Get("Content-Language") != "fr-CA" ||
			!strings.Contains(page, `lang="fr-ca" datetime="2026-12-12T04:30:05.123Z" data-value="`+utc+`"`) ||
			!strings.Contains(page, `data-time-zone="America/New_York" data-utc-offset="-05:00">11 décembre 2026, 23 h 30</time>`) ||
			!strings.Contains(page, "America/New_York (-05:00)") || strings.Count(page, "<time ") != 1 {
			t.Fatalf("%s returned %d: %s", url, response.Code, page)
		}
		if url == detail && (!strings.Contains(page, `data-field-name="reviewed_on"></dd>`) || strings.Contains(page, ` name="due"`) || strings.Contains(page, `name="password1"`)) {
			t.Fatal("view-only detail exposed an input or invented a date for NULL")
		}
	}
	plain := client.do(http.MethodGet, detail, nil)
	if plain.Code != 200 || !strings.Contains(plain.Body.String(), utc) || strings.Contains(plain.Body.String(), "<time ") {
		t.Fatal("default detail changed")
	}
	instant = time.Time{}
	edge := siteServeWithCookies(site, client.cookies, http.MethodGet, detail, nil)
	if edge.Code != 200 || !strings.Contains(edge.Body.String(), `data-time-zone="UTC" data-utc-offset="+00:00">0001-01-01T00:00:00.000000Z</time>`) || state.writes != 0 {
		t.Fatalf("view-only detail lost the boundary instant: %d %s", edge.Code, edge.Body)
	}
}
