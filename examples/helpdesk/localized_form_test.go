package helpdesk_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/progresshans/godj/db"
	"github.com/progresshans/godj/examples/helpdesk/models"
	"github.com/progresshans/godj/forms"
	formmodel "github.com/progresshans/godj/forms/model"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/systemstate"
	"github.com/progresshans/godj/timezone"
	"golang.org/x/text/language"
)

func verifyLocalizedTicketForm(t *testing.T, runtime *systemstate.Runtime, open func(context.Context) (helpdeskBackend, error), client *helpdeskClient, category int64) {
	ctx := t.Context()
	ticket, err := models.TicketObjects.Create(ctx, runtime, models.NewTicketCreate("Localized visit", category))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if _, err := deleteHelpdeskTicket(cleanup, runtime, &ticket); err != nil {
			t.Error(err)
		}
	})
	base, err := formmodel.NewSpecForFields((models.TicketDescriptor{}).Metadata(), []string{"expected_cost", "service_on", "service_at", "due_at"})
	if err != nil {
		t.Fatal(err)
	}
	localized := func(tag language.Tag, area string) forms.Spec {
		t.Helper()
		zone, err := timezone.Parse(area)
		if err != nil {
			t.Fatal(err)
		}
		s, err := base.WithFormats(i18n.FormatsFor(tag, i18n.FormatOptions{GroupThousands: true})).InTimeZone(zone)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	fr := localized(language.French, "America/New_York")
	ko := localized(language.Korean, "Asia/Seoul")
	inputs := map[string][]string{"expected_cost": {"1\u00a0234,50"}, "service_on": {"11/12/2026"}, "service_at": {"15:04:05.123456"}, "due_at": {"11/12/2026 15:04:05.123456"}}
	bind := func(spec forms.Spec, data map[string][]string, row *models.Ticket) formmodel.InstanceForm[models.Ticket] {
		t.Helper()
		result, err := formmodel.BindInstance(ctx, models.TicketObjects, spec, forms.NewData(data), row, formmodel.PostClean{})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	prepared, err := bind(fr, inputs, &ticket).Prepare()
	if err != nil {
		t.Fatal(err)
	}
	updated, err := prepared.Model()
	if err != nil {
		t.Fatal(err)
	}
	if err = runtime.Atomic(ctx, func(tx db.Session) error { return prepared.Save(ctx, tx, &updated) }); err != nil {
		t.Fatal(err)
	}
	ticket = updated
	inputs["expected_cost"] = []string{"1\u202f234,50"}
	rejected := bind(fr, inputs, &ticket)
	bad := rejected.BoundForm().Form().Errors().All()
	if len(bad) != 1 || bad[0].Field() != "expected_cost" || bad[0].Code() != "invalid" {
		t.Fatal("invalid localized amount", bad)
	}
	if _, err = rejected.Prepare(); err == nil {
		t.Fatal("invalid localized ticket prepared for storage")
	}
	check, err := open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := check.Close(); err != nil {
			t.Error(err)
		}
	}()
	saved, found, err := models.TicketObjects.Using(check).Filter(models.TicketFields.ID.Exact(ticket.ID)).OrderBy(models.TicketFields.ID.Asc()).First(ctx)
	if err != nil || !found || saved.ServiceOn == nil || saved.ServiceAt == nil || saved.DueAt == nil || saved.ExpectedCost == nil {
		t.Fatalf("reopened row %v: %v", found, err)
	}
	cost, err := saved.ExpectedCost.Fixed(2)
	const wantUTC = "2026-12-11T20:04:05.123456Z"
	if err != nil || cost != "1234.50" || saved.ServiceOn.String() != "2026-12-11" || saved.ServiceAt.String() != "15:04:05.123456" || saved.DueAt.Format("2006-01-02T15:04:05.000000Z") != wantUTC {
		t.Fatalf("reopened model differs: cost %s, date %v, clock %v, instant %v", cost, saved.ServiceOn, saved.ServiceAt, saved.DueAt)
	}
	for _, v := range []struct {
		spec                 forms.Spec
		amount, day, instant string
	}{{fr, "1\u00a0234,50", "11/12/2026", "11/12/2026 15:04:05.123456"}, {ko, "1,234.50", "2026-12-11", "2026-12-12 05:04:05.123456"}} {
		initial := map[string]forms.Value{"expected_cost": forms.Decimal(*saved.ExpectedCost), "service_on": forms.Date(*saved.ServiceOn), "service_at": forms.Time(*saved.ServiceAt), "due_at": forms.DateTime(*saved.DueAt)}
		wants := map[string]string{"expected_cost": v.amount, "service_on": v.day, "service_at": "15:04:05.123456", "due_at": v.instant}
		repost := map[string][]string{}
		for _, field := range v.spec.Fields() {
			text, ok := field.InputText(initial[field.Name()])
			if !ok || text != wants[field.Name()] {
				t.Fatalf("%s input %q, expected %q", field.Name(), text, wants[field.Name()])
			}
			repost[field.Name()] = []string{text}
		}
		form := bind(v.spec, repost, &saved).BoundForm().Form()
		if !form.Valid() || len(form.Changed()) != 0 {
			t.Fatalf("unchanged repost: %v %v", form.Errors(), form.Changed())
		}
	}
	path := fmt.Sprintf("/api/tickets/%d/", saved.ID)
	reply := client.request(http.MethodGet, path, "", false)
	var detail struct {
		Ticket struct {
			Cost  string `json:"expected_cost"`
			Day   string `json:"service_on"`
			Clock string `json:"service_at"`
			Due   string `json:"due_at"`
		}
	}
	if err = json.Unmarshal(reply.Body.Bytes(), &detail); reply.Code != http.StatusOK || err != nil || detail.Ticket.Cost != "1234.50" || detail.Ticket.Day != "2026-12-11" || detail.Ticket.Clock != "15:04:05.123456" || detail.Ticket.Due != wantUTC {
		t.Fatalf("canonical API: status %d, fields %+v, error %v", reply.Code, detail, err)
	}
}
