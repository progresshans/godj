package admin

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/timezone"
)

func TestAdminZonedDateTimeCommand(t *testing.T) {
	initial := time.Date(2024, 11, 3, 6, 30, 0, 0, time.UTC)
	field, err := forms.DateTimeField("at", forms.WithDefault(forms.DateTime(initial)))
	if err != nil {
		t.Fatal(err)
	}
	base, err := forms.NewSpec([]forms.Field{field})
	if err != nil {
		t.Fatal(err)
	}
	zone, err := timezone.Parse("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := base.InTimeZone(zone)
	if err != nil {
		t.Fatal(err)
	}
	var recorded []time.Time
	client, _, _ := newManagementFormSite(t, auth.PrincipalAuthorizer{}, func(c *ModelConfig[managementFormRow]) {
		c.Commands = []CommandConfig{{Name: "schedule", Label: "Schedule", Permission: "accounts.change", Form: spec,
			Run: func(_ context.Context, _ auth.Principal, m Mutation, values forms.Values) (MutationResult, error) {
				instant, ok := values.DateTime("at")
				if !ok {
					t.Fatal("missing cleaned DateTime")
				}
				recorded = append(recorded, instant)
				return MutationResult{ID: m.ID, Revision: m.Revision + 1}, nil
			}}}
	})
	client.login(t, "admin", "secret", "/admin/accounts/")
	path := "/admin/accounts/command/schedule/?id=1"
	page := client.do(http.MethodGet, path, nil)
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), `value="2024-11-03T01:30:00.000000-05:00"`) ||
		!strings.Contains(page.Body.String(), "America/New_York if no offset is provided.") {
		t.Fatalf("localized input or zone hint missing: %d %s", page.Code, page.Body)
	}
	submit := func(value, html string) url.Values {
		return url.Values{"at": {value}, "expected_revision": {managementRevision(t, html)}, "csrfmiddlewaretoken": {siteCSRFToken(t, html)}}
	}
	const repeated = "2024-11-03 01:30"
	invalid := client.do(http.MethodPost, path, submit(repeated, page.Body.String()))
	if invalid.Code != http.StatusOK || len(recorded) != 0 || !strings.Contains(invalid.Body.String(), `value="`+repeated+`"`) ||
		!strings.Contains(invalid.Body.String(), `data-error-code="ambiguous_timezone"`) ||
		!strings.Contains(invalid.Body.String(), "Enter the time with an explicit UTC offset.") {
		t.Fatalf("ambiguous local entry was not redisplayed with an actionable error: %d %s", invalid.Code, invalid.Body)
	}
	changed := client.do(http.MethodPost, path, submit("2024-07-15 09:12:34.123456", invalid.Body.String()))
	want := time.Date(2024, 7, 15, 13, 12, 34, 123456000, time.UTC)
	if changed.Code != http.StatusFound || len(recorded) != 1 || recorded[0] != want {
		t.Fatalf("command received %v instead of %s, HTTP %d", recorded, want, changed.Code)
	}
}
