package admin

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/i18n"
)

func TestLocalizedAdminCommandRevalidatesTheRequestFormat(t *testing.T) {
	amount, err := forms.DecimalField("amount", 10, 2)
	if err != nil {
		t.Fatal(err)
	}
	day, err := forms.DateField("day")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := forms.NewSpec([]forms.Field{amount, day})
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	client, _, _ := newManagementFormSite(t, auth.PrincipalAuthorizer{}, func(config *ModelConfig[managementFormRow]) {
		config.Commands = []CommandConfig{{Name: "price", Label: "Price", Permission: "accounts.change", Form: spec,
			Run: func(_ context.Context, _ auth.Principal, m Mutation, values forms.Values) (MutationResult, error) {
				n, _ := values.Decimal("amount")
				d, _ := values.Date("day")
				if n.String() != "1234.5" || d.String() != "2026-12-11" {
					t.Fatalf("command rebind obtained %s, %s", n, d)
				}
				calls++
				return MutationResult{ID: m.ID, Revision: m.Revision + 1}, nil
			}}}
	})
	client.login(t, "admin", "secret", "/admin/accounts/")
	languages, err := i18n.NewLanguages(i18n.Config{Default: "fr", Supported: []string{"fr", "en"}})
	if err != nil {
		t.Fatal(err)
	}
	app := languages.FormHandler(i18n.FormatOptions{GroupThousands: true}, client.application)
	path := "/admin/accounts/command/price/?id=1"
	page := siteServeWithCookies(app, client.cookies, http.MethodGet, path, nil)
	if page.Code != 200 || page.Header().Get("Content-Language") != "fr" || !strings.Contains(page.Body.String(), "DD/MM/YYYY") {
		t.Fatal("missing localized command", page.Code)
	}
	values := url.Values{"amount": {"1234,50"}, "day": {"11/12/2026"}, "expected_revision": {managementRevision(t, page.Body.String())}, "csrfmiddlewaretoken": {siteCSRFToken(t, page.Body.String())}}
	result := siteServeWithCookies(app, client.cookies, http.MethodPost, path, values)
	if result.Code != http.StatusFound || calls != 1 {
		t.Fatalf("command HTTP %d, %d calls", result.Code, calls)
	}
}
