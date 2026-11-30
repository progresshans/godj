package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	auditmodels "github.com/progresshans/godj/account/audit/models"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/db/sqlite"
	"github.com/progresshans/godj/examples/helpdesk"
	"github.com/progresshans/godj/examples/helpdesk/models"
)

// Serve the independently installed client on this fixture's origin. Requests
// to the API still go through the application's real session and permission checks.
func browserClientHandler(app http.Handler, api *helpdesk.API, directory string, writeClient bool) (http.Handler, error) {
	if directory == "" {
		return app, nil
	}
	document, err := api.OpenAPI()
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(filepath.Join(directory, "openapi.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, err
	}
	_, writeErr := file.Write(document.Bytes())
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return nil, err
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
	return mux, nil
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
	tickets, err := models.TicketObjects.Using(backend).Count(ctx)
	if err != nil {
		return err
	}
	links, err := models.TicketLabelObjects.Using(backend).Count(ctx)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"selected_account": selected, "labels": rows,
		"label_audit_count": audits, "ticket_count": tickets, "link_count": links})
}
