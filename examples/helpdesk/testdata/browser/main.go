// Command browser exercises the real Helpdesk Admin and ticket editor against
// its own SQLite selected-account domain, session and audit stores. It never uses a deployed
// service. The sole fixture login is operator / demo-password.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"reflect"
	"syscall"
	"time"

	"github.com/progresshans/godj/admin"
	apisessionauth "github.com/progresshans/godj/api/sessionauth"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/db"
	"github.com/progresshans/godj/db/sqlite"
	"github.com/progresshans/godj/decimal"
	"github.com/progresshans/godj/duration"
	"github.com/progresshans/godj/examples/helpdesk"
	"github.com/progresshans/godj/examples/helpdesk/migrationdefs"
	"github.com/progresshans/godj/examples/helpdesk/models"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/migrations/definition"
	"github.com/progresshans/godj/settings"
	"github.com/progresshans/godj/web"
	"github.com/progresshans/godj/web/sessionauth"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	directory, err := os.MkdirTemp("", "godj-helpdesk-browser-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	databaseURL := "file:" + filepath.Join(directory, "fixture.sqlite3") + "?_busy_timeout=5000"
	writeClient := os.Getenv("GODJ_BROWSER_CLIENT_WRITES") == "1"
	if writeClient && (os.Getenv("GODJ_BROWSER_SUMMARY") == "1" || os.Getenv("GODJ_BROWSER_CLIENT_DIR") == "") {
		return errors.New("the browser client write fixture requires its own database and client assets")
	}
	backend, err := sqlite.Open(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer backend.Close()
	sources := append(migrationdefs.MigrationSources(), helpdesk.MigrationSources()...)
	graph, _, err := definition.Load(sources...)
	if err != nil {
		return err
	}
	if _, err = (migrations.Executor{Backend: backend}).Migrate(ctx, graph, migrations.LatestLifecycleRequest()); err != nil {
		return err
	}
	hasher, err := auth.NewDefaultPBKDF2()
	if err != nil {
		return err
	}
	runtime, actor, err := provisionBrowserAccounts(ctx, backend, hasher)
	if err != nil {
		return err
	}
	category, err := models.CategoryObjects.Create(ctx, backend, models.NewCategoryCreate("Browser category"))
	if err != nil {
		return err
	}
	for _, name := range []string{"Desk & <one>", "Spare __prefix__"} {
		if _, err = models.LabelObjects.Create(ctx, backend, models.NewLabelCreate(name, category.ID)); err != nil {
			return err
		}
	}
	if _, err = models.TicketObjects.Create(ctx, backend, models.NewTicketCreate("Existing browser ticket", category.ID)); err != nil {
		return err
	}
	if os.Getenv("GODJ_BROWSER_SUMMARY") == "1" {
		for _, closed := range []bool{false, true} {
			cost, effort, microseconds := "0.1", 1.5, int64(1)
			dueAt := time.Date(2024, 2, 28, 23, 59, 59, 999999000, time.UTC)
			if closed {
				cost, effort, microseconds = "0.2", 2.5, 2
				dueAt = time.Date(2024, 2, 29, 0, 0, 0, 1000, time.UTC)
			}
			amount, err := decimal.Parse(cost)
			if err != nil {
				return err
			}
			if _, err = models.TicketObjects.Create(ctx, backend, models.NewTicketCreate("Unset summary", category.ID).WithClosed(closed).WithExpectedCost(amount).WithEffort(effort).WithElapsed(duration.FromMicroseconds(microseconds)).WithDueAt(dueAt)); err != nil {
				return err
			}
		}
		for _, priority := range []int64{-1, 0, 1, math.MinInt64, math.MaxInt64} {
			if _, err = models.TicketObjects.Create(ctx, backend, models.NewTicketCreate("Summary priority", category.ID).WithPriority(priority).WithClosed(priority == 0)); err != nil {
				return err
			}
		}
		if _, err = models.TicketObjects.Create(ctx, backend, models.NewTicketCreate("Closed low", category.ID).WithPriority(-1).WithClosed(true)); err != nil {
			return err
		}
		for priority := int64(10); priority <= 30; priority++ {
			ticket := models.NewTicketCreate("Legacy summary", category.ID).WithPriority(priority)
			if priority == 30 {
				ticket = ticket.WithEffort(0).WithElapsed(duration.Duration{})
			}
			if _, err = models.TicketObjects.Create(ctx, backend, ticket); err != nil {
				return err
			}
		}
	}
	var summaryBefore []models.Ticket
	var reportsBefore []models.ServiceReport
	var usageBefore labelUsageSnapshot
	if os.Getenv("GODJ_BROWSER_SUMMARY") == "1" {
		if err = backend.Atomic(ctx, func(session db.Session) error {
			return seedServicePreview(ctx, session)
		}); err != nil {
			return err
		}
		summaryBefore, err = models.TicketObjects.Using(backend).OrderBy(models.TicketFields.ID.Asc()).All(ctx)
		if err != nil {
			return err
		}
		for index, ticket := range summaryBefore {
			completed := ticket.Closed
			if index < 25 {
				completed = !completed
			}
			report, err := models.ServiceReportObjects.Create(ctx, backend, models.NewServiceReportCreate(ticket.ID, fmt.Sprintf("Report <script>& #%d", index+1)).WithCompleted(completed))
			if err != nil {
				return err
			}
			reportsBefore = append(reportsBefore, report)
		}
	}
	if summaryBefore != nil {
		usageBefore, err = seedLabelUsage(ctx, backend, category, summaryBefore)
		if err != nil {
			return err
		}
	}
	application, err := helpdesk.NewSelected(backend, runtime.Credentials(), auth.PrincipalAuthorizer{}, category.ID)
	if err != nil {
		return err
	}
	registry, err := application.AdminRegistry(helpdesk.AdminConfig{})
	if err != nil {
		return err
	}
	configured, err := settings.New(settings.Definition{ProjectName: "helpdesk_browser", InstalledApps: helpdesk.InstalledApps()})
	if err != nil {
		return err
	}
	manager := runtime.Sessions()
	allowed, err := admin.SiteAllowedNextPaths(registry, "/admin")
	if err != nil {
		return err
	}
	nextPaths := []string{helpdesk.TicketEditorPath, helpdesk.TicketSummaryPath, helpdesk.ServiceReportStatusPath, helpdesk.LabelUsagePath, helpdesk.CostPreviewPath, helpdesk.DeadlinePreviewPath, helpdesk.DeadlineCalendarPath, helpdesk.ServicePreviewPath, helpdesk.APIDocsPath}
	allowed = append(allowed, nextPaths...)
	persistence := runtime.LoginPersistence()
	authentication, err := sessionauth.New(sessionauth.Config{Sessions: manager, Authenticator: runtime.Authenticator(), LoginPersistence: persistence, Authorizer: auth.PrincipalAuthorizer{}, SessionCookie: sessionauth.CookieConfig{Path: "/", AllowInsecure: true}, CSRFCookie: sessionauth.CookieConfig{Path: "/", AllowInsecure: true}, LoginPath: "/admin/login/", FallbackPath: "/admin/", AllowedNextPaths: allowed})
	if err != nil {
		return err
	}
	site, err := admin.NewSite(admin.SiteConfig{Apps: configured.Apps(), Namespace: "helpdesk", Registry: registry, Auth: authentication, AdditionalNextPaths: nextPaths, MaxPageBytes: helpdesk.AdminMaxPageBytes})
	if err != nil {
		return err
	}
	apiAuth, err := apisessionauth.New(authentication)
	if err != nil {
		return err
	}
	api, err := application.API(helpdesk.APIConfig{Authentication: apiAuth})
	if err != nil {
		return err
	}
	editor, err := application.TicketEditor(helpdesk.TicketEditorConfig{Auth: authentication})
	if err != nil {
		return err
	}
	routes := append(site.Routes(), api.Routes()...)
	documentation, err := api.DocumentationRoutes(helpdesk.ViewLabel, authentication.Authorized)
	if err != nil {
		return err
	}
	routes = append(routes, documentation...)
	routes = append(routes, editor.Routes()...)
	summary, err := application.TicketSummary(authentication)
	if err != nil {
		return err
	}
	routes = append(routes, summary.Routes()...)
	reportStatus, err := application.ServiceReportStatus(authentication)
	if err != nil {
		return err
	}
	routes = append(routes, reportStatus.Routes()...)
	labelUsage, err := application.LabelUsage(authentication)
	if err != nil {
		return err
	}
	routes = append(routes, labelUsage.Routes()...)
	costPreview, err := application.CostPreview(authentication)
	if err != nil {
		return err
	}
	routes = append(routes, costPreview.Routes()...)
	deadlinePreview, err := application.DeadlinePreview(authentication)
	if err != nil {
		return err
	}
	routes = append(routes, deadlinePreview.Routes()...)
	deadlineCalendar, err := application.DeadlineCalendar(authentication)
	if err != nil {
		return err
	}
	routes = append(routes, deadlineCalendar.Routes()...)
	servicePreview, err := application.ServicePreview(authentication)
	if err != nil {
		return err
	}
	routes = append(routes, servicePreview.Routes()...)

	app, err := web.NewApplication(web.Config{Settings: configured, Routes: routes, MaxResponseBytes: helpdesk.TicketEditorMaxResponseBytes})
	if err != nil {
		return err
	}
	languages, err := i18n.NewLanguages(i18n.Config{Default: "en", Supported: []string{"en", "fr", "fr-CA", "de", "ko"}})
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.Handle("/admin/", languages.FormHandler(i18n.FormatOptions{GroupThousands: true}, app))
	mux.Handle("/", app)
	handler := browserClientHandler(mux, os.Getenv("GODJ_BROWSER_CLIENT_DIR"), writeClient)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	finished := make(chan error, 1)
	go func() { finished <- server.Serve(listener) }()
	fmt.Printf("http://%s/admin/tickets/\n", listener.Addr())
	fmt.Printf("fixture_pid=%d\n", os.Getpid())
	if usageBefore.outsideLabelID != 0 {
		// The test driver gets both model keys from the native fixture. No
		// application route reveals the out-of-category label to the user.
		fmt.Printf("explorer_labels=%d,%d\n", usageBefore.labels[0].ID, usageBefore.outsideLabelID)
	}
	select {
	case err := <-finished:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err = server.Shutdown(shutdown); err != nil {
			return err
		}
		if err = <-finished; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		if writeClient {
			selected, err := browserAccountEvidence(shutdown, runtime, actor)
			if err != nil {
				return err
			}
			return writeBrowserClientEvidence(shutdown, databaseURL, actor, selected)
		}
		// Reopen the database after the HTTP server has stopped. The original
		// runtime still owns the selected account and its session store.
		persisted, err := sqlite.Open(shutdown, databaseURL)
		if err != nil {
			return err
		}
		defer persisted.Close()
		rows, err := models.TicketObjects.Using(persisted).OrderBy(models.TicketFields.ID.Asc()).All(shutdown)
		if err != nil {
			return err
		}
		if summaryBefore != nil && !reflect.DeepEqual(summaryBefore, rows) {
			return errors.New("summary browser changed stored ticket data")
		}
		evidence := make([]map[string]any, len(rows))
		for index, row := range rows {
			history, err := browserAuditHistory(shutdown, persisted, actor, "helpdesk.ticket", row.ID, 10)
			if err != nil {
				return err
			}
			if summaryBefore != nil && len(history) != 0 {
				return errors.New("summary browser appended a ticket audit event")
			}
			evidence[index] = map[string]any{"id": row.ID, "subject": row.Subject, "category": row.CategoryID, "closed": row.Closed, "priority": row.Priority, "audit": history}
			evidence[index]["expected_cost"] = nil
			if row.ExpectedCost != nil {
				evidence[index]["expected_cost"] = row.ExpectedCost.String()
			}
			evidence[index]["due_at"] = nil
			if row.DueAt != nil {
				evidence[index]["due_at"] = row.DueAt.UTC().Format("2006-01-02T15:04:05.000000Z")
			}
			evidence[index]["service_on"], evidence[index]["service_at"], evidence[index]["elapsed"] = nil, nil, nil
			if row.ServiceOn != nil {
				evidence[index]["service_on"] = row.ServiceOn.String()
			}
			if row.ServiceAt != nil {
				evidence[index]["service_at"] = row.ServiceAt.String()
			}
			if row.Elapsed != nil {
				evidence[index]["elapsed"] = row.Elapsed.String()
			}
		}
		links, err := models.TicketLabelObjects.Using(persisted).OrderBy(models.TicketLabelFields.ID.Asc()).All(shutdown)
		if err != nil {
			return err
		}
		var labelEvidence []map[string]any
		if summaryBefore != nil {
			labelEvidence, err = usageBefore.verify(shutdown, persisted, actor, links)
			if err != nil {
				return err
			}
		}
		reports, err := models.ServiceReportObjects.Using(persisted).OrderBy(models.ServiceReportFields.ID.Asc()).All(shutdown)
		if err != nil {
			return err
		}
		if reportsBefore != nil && !reflect.DeepEqual(reportsBefore, reports) {
			return errors.New("status browser changed stored report data")
		}
		reportEvidence := make([]map[string]any, len(reports))
		for index, report := range reports {
			history, err := browserAuditHistory(shutdown, persisted, actor, "helpdesk.service_report", report.ID, 10)
			if err != nil {
				return err
			}
			if reportsBefore != nil && len(history) != 0 {
				return errors.New("status browser appended report audit")
			}
			reportEvidence[index] = map[string]any{"id": report.ID, "ticket": report.TicketID, "completed": report.Completed, "summary": report.Summary, "audit": history}
		}
		selected, err := browserAccountEvidence(shutdown, runtime, actor)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"selected_account": selected, "committed_tickets": evidence, "committed_links": links,
			"service_preview_read_only_unchanged":   summaryBefore != nil,
			"deadline_calendar_read_only_unchanged": summaryBefore != nil,
			"deadline_preview_read_only_unchanged":  summaryBefore != nil,
			"cost_preview_read_only_unchanged":      summaryBefore != nil,
			"summary_read_only_unchanged":           summaryBefore != nil, "initial_summary_tickets": len(summaryBefore),
			"report_status_read_only_unchanged": reportsBefore != nil, "initial_status_reports": len(reportsBefore), "committed_reports": reportEvidence,
			"label_usage_read_only_unchanged": usageBefore.labels != nil, "initial_usage_labels": len(usageBefore.labels), "committed_labels": labelEvidence, "initial_usage_links": len(usageBefore.links)})
	}
}
