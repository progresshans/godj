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
	"github.com/progresshans/godj/systemstate"
	"github.com/progresshans/godj/timezone"
)

func verifyZonedTicketForm(t *testing.T, runtime *systemstate.Runtime, open func(context.Context) (helpdeskBackend, error), client *helpdeskClient, categoryID int64) {
	ctx := t.Context()
	row, err := models.TicketObjects.Create(ctx, runtime, models.NewTicketCreate("Local deadline", categoryID))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if _, err := deleteHelpdeskTicket(cleanup, runtime, &row); err != nil {
			t.Error(err)
		}
	})
	base, err := formmodel.NewSpecForFields((models.TicketDescriptor{}).Metadata(), []string{"due_at"})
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
	bind := func(raw string) formmodel.InstanceForm[models.Ticket] {
		t.Helper()
		form, err := formmodel.BindInstance(ctx, models.TicketObjects, spec, forms.NewData(map[string][]string{"due_at": {raw}}), &row, formmodel.PostClean{})
		if err != nil {
			t.Fatal(err)
		}
		return form
	}
	input := bind("2024-07-15 09:12:34.123456")
	prepared, err := input.Prepare()
	if err != nil {
		t.Fatal(err)
	}
	edited, err := prepared.Model()
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Atomic(ctx, func(tx db.Session) error {
		return prepared.Save(ctx, tx, &edited)
	}); err != nil {
		t.Fatal(err)
	}
	row = edited
	path := fmt.Sprintf("/api/tickets/%d/", row.ID)
	for _, raw := range []string{"2024-03-10 02:15", "2024-11-03 01:30"} {
		input := bind(raw)
		all := input.BoundForm().Form().Errors().All()
		if len(all) != 1 || all[0].Code() != "ambiguous_timezone" {
			t.Fatalf("wall time %q error: %v", raw, all)
		}
		if _, err := input.Prepare(); err == nil {
			t.Fatal("prepared a rejected deadline for storage")
		}
	}
	rejected := client.request(http.MethodPatch, path, `{"due_at":"2024-07-15 09:12:34.123456"}`, true)
	var failure struct {
		Errors []struct{ Field, Code string }
	}
	if rejected.Code != http.StatusBadRequest || json.Unmarshal(rejected.Body.Bytes(), &failure) != nil ||
		len(failure.Errors) != 1 || failure.Errors[0].Field != "due_at" {
		t.Fatalf("expected a JSON validation error on due_at, got %d %s", rejected.Code, rejected.Body)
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
	saved, found, err := models.TicketObjects.Using(check).Filter(models.TicketFields.ID.Exact(row.ID)).OrderBy(models.TicketFields.ID.Asc()).First(ctx)
	const wire = "2024-07-15T13:12:34.123456Z"
	if err != nil || !found || saved.Subject != "Local deadline" || saved.DueAt == nil || saved.DueAt.Format("2006-01-02T15:04:05.000000Z07:00") != wire {
		t.Fatalf("reopened ticket did not preserve the deadline and subject: found %v, error %v", found, err)
	}
	reply := client.request(http.MethodGet, path, "", false)
	var detail struct {
		Ticket struct {
			DueAt string `json:"due_at"`
		}
	}
	if reply.Code != http.StatusOK || json.Unmarshal(reply.Body.Bytes(), &detail) != nil || detail.Ticket.DueAt != wire {
		t.Fatalf("API deadline: %d %q", reply.Code, detail.Ticket.DueAt)
	}
	seoul, err := timezone.Parse("Asia/Seoul")
	if err != nil {
		t.Fatal(err)
	}
	other, err := base.InTimeZone(seoul)
	if err != nil {
		t.Fatal(err)
	}
	initial := forms.DateTime(*saved.DueAt)
	for _, c := range []struct {
		spec forms.Spec
		want string
	}{
		{spec, "2024-07-15T09:12:34.123456-04:00"}, {other, "2024-07-15T22:12:34.123456+09:00"}, {base, wire},
	} {
		if text, ok := c.spec.Fields()[0].DateTimeText(initial); !ok || text != c.want {
			t.Fatalf("editor deadline %q, expected %q", text, c.want)
		}
	}
}
