package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	auditmodels "github.com/progresshans/godj/account/audit/models"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/db/sqlite"
	"github.com/progresshans/godj/examples/helpdesk/models"
)

// Serve the independently installed client on this fixture's origin. Requests
// to the API still go through the application's real session and permission checks.
func browserClientHandler(app http.Handler, directory string, writeClient bool) http.Handler {
	if directory == "" {
		return app
	}
	mux := http.NewServeMux()
	flow := "read"
	if writeClient {
		flow = "write"
	}
	mux.HandleFunc("GET /_browser_client/{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		_, _ = fmt.Fprintf(w, `<!doctype html><html lang="en" data-client-flow="%s"><meta charset="utf-8"><title>Helpdesk client</title><script defer src="consumer.js"></script></html>`, flow)
	})
	mux.HandleFunc("GET /_browser_client/consumer.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		http.ServeFile(w, r, filepath.Join(directory, "consumer.js"))
	})
	mux.Handle("/", app)
	return mux
}

func writeBrowserClientEvidence(ctx context.Context, databaseURL string, actor auth.Principal, selected map[string]any) error {
	// Read through a new pool after all HTTP requests have finished.
	backend, err := sqlite.Open(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer backend.Close()
	labels, err := models.LabelObjects.Using(backend).OrderBy(models.LabelFields.ID.Asc()).All(ctx)
	if err != nil {
		return err
	}
	rows := make([]map[string]any, 0, len(labels))
	for _, label := range labels {
		history, err := browserAuditHistory(ctx, backend, actor, "helpdesk.label", label.ID, 10)
		if err != nil {
			return err
		}
		rows = append(rows, map[string]any{"id": label.ID, "category": label.CategoryID, "name": label.Name, "audit": history})
	}
	audits, err := auditmodels.EventObjects.Using(backend).Filter(auditmodels.EventFields.Model.Exact("helpdesk.label")).Count(ctx)
	if err != nil {
		return err
	}
	tickets, err := models.TicketObjects.Using(backend).All(ctx)
	if err != nil {
		return err
	}
	if len(tickets) != 1 {
		return fmt.Errorf("expected one retained browser ticket, got %d", len(tickets))
	}
	ticket := tickets[0]
	if ticket.Priority == nil || ticket.ExternalPayload == nil || ticket.ExternalPayloadDigest == nil || ticket.ExternalReference == nil {
		return fmt.Errorf("browser ticket %d has incomplete stored fields", ticket.ID)
	}
	stored := map[string]any{"id": ticket.ID, "subject": ticket.Subject, "priority": *ticket.Priority,
		"reference": ticket.ExternalReference.String(), "json": ticket.ExternalPayload.Text, "base64": ticket.ExternalPayloadDigest.Base64()}
	links, err := models.TicketLabelObjects.Using(backend).Count(ctx)
	if err != nil {
		return err
	}
	if ticket.ExpectedCost == nil || ticket.ServiceOn == nil || ticket.ServiceAt == nil || ticket.DueAt == nil {
		return fmt.Errorf("localized edit missing from reopened ticket %d", ticket.ID)
	}
	cost, err := ticket.ExpectedCost.Fixed(2)
	if err != nil {
		return err
	}
	localized := []string{cost, ticket.ServiceOn.String(), ticket.ServiceAt.String(), ticket.DueAt.UTC().Format("2006-01-02T15:04:05.000000Z")}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"selected_account": selected, "labels": rows, "localized_form": localized,
		"label_audit_count": audits, "ticket_count": len(tickets), "link_count": links, "ticket": stored})
}
