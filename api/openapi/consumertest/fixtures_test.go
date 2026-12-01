package consumertest_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/progresshans/godj/admin"
	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/api/bearerauth"
	apisessionauth "github.com/progresshans/godj/api/sessionauth"
	"github.com/progresshans/godj/apps"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/calendar"
	"github.com/progresshans/godj/clock"
	"github.com/progresshans/godj/db/sqlite"
	"github.com/progresshans/godj/decimal"
	"github.com/progresshans/godj/duration"
	"github.com/progresshans/godj/examples/article/apiapp"
	"github.com/progresshans/godj/examples/article/articleapp"
	articlemodels "github.com/progresshans/godj/examples/article/models"
	"github.com/progresshans/godj/examples/helpdesk"
	helpdeskmigrations "github.com/progresshans/godj/examples/helpdesk/migrationdefs"
	helpdeskmodels "github.com/progresshans/godj/examples/helpdesk/models"
	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/migrations/definition"
	"github.com/progresshans/godj/sessions"
	"github.com/progresshans/godj/settings"
	"github.com/progresshans/godj/uuid"
	"github.com/progresshans/godj/web"
	websessionauth "github.com/progresshans/godj/web/sessionauth"
)

// This private transport is written only to the child process's stdin. Session
// fields contain raw IDs for the documented session cookie, not cookie headers.
// Neither credentials nor ephemeral listener URLs belong in test diagnostics.
type consumerInput struct {
	AccountSession  accountServerInput  `json:"account_session"`
	ArticleBearer   serverInput         `json:"article_bearer"`
	ArticleSession  serverInput         `json:"article_session"`
	HelpdeskSession serverInput         `json:"helpdesk_session"`
	IdentitySession identityServerInput `json:"identity_session"`
	IdentityBearer  identityServerInput `json:"identity_bearer"`
}

type serverInput struct {
	URL                string `json:"url"`
	Token              string `json:"token,omitempty"`
	ReadOnlyToken      string `json:"read_only_token,omitempty"`
	Session            string `json:"session,omitempty"`
	ReadOnlySession    string `json:"read_only_session,omitempty"`
	CategoryID         int64  `json:"category_id,omitempty"`
	TicketID           int64  `json:"ticket_id,omitempty"`
	OtherTicketID      int64  `json:"other_ticket_id,omitempty"`
	OtherLabelID       int64  `json:"other_label_id,omitempty"`
	OtherTicketLabelID int64  `json:"other_ticket_label_id,omitempty"`
}

// newConsumerFixtures publishes only the real API routes. The returned document
// snapshots come from those exact adapters, and the final callback observes the
// databases after the generated client has completed its HTTP operations.
func newConsumerFixtures(t *testing.T) (consumerInput, map[string][]byte, func(*testing.T)) {
	t.Helper()
	var articleSources []definition.Source
	for _, name := range []string{"0001_initial.godj.json", "godj_conformance_0002_alter_article_summary.godj.json", "godj_conformance_0003_article_slug.godj.json"} {
		document, err := os.ReadFile(filepath.Join(repositoryRoot(t), "examples", "article", "migrations", name))
		if err != nil {
			t.Fatal("read current Article migration", err)
		}
		articleSources = append(articleSources, definition.Source{SourceID: "article/" + name, Document: document})
	}

	articleAll := consumerPrincipal(t, "article-client-all",
		articleapp.ArticleViewPermission, articleapp.ArticleAddPermission,
		articleapp.ArticleChangePermission, articleapp.ArticleDeletePermission,
	)
	articleView := consumerPrincipal(t, "article-client-view", articleapp.ArticleViewPermission)

	bearerBackend := newConsumerBackend(t, "article-bearer", articleSources...)
	fullToken, viewToken := consumerToken(t), consumerToken(t)
	bearer, err := bearerauth.New(bearerauth.Config{
		Verifier:   consumerTokenVerifier{fullToken: articleAll, viewToken: articleView},
		Authorizer: auth.PrincipalAuthorizer{},
	})
	if err != nil {
		t.Fatal("construct Article Bearer profile:", err)
	}
	// Both authentication transports serve the same authenticated account.
	// A fixed clock keeps the real 429 response deterministic across builds.
	quota, err := api.NewAccountThrottle(api.AccountThrottleConfig{Requests: 48, Period: time.Minute, MaxEntries: 128,
		Clock: func() time.Time { return time.Unix(10_000, 0) }})
	if err != nil {
		t.Fatal(err)
	}
	bearerURL, bearerDocument := newArticleConsumerAPI(t, bearerBackend, bearer, quota)

	sessionDBPath := filepath.Join(t.TempDir(), "article-session.sqlite3")
	sessionBackend := newConsumerBackendAt(t, sessionDBPath, articleSources...)
	versionCalls := new(articleVersionRequests)
	articleSessionAuth, articleSession, articleViewSession := newConsumerSessionAuthentication(t, articleAll, articleView, apiapp.ListPath)
	sessionURL, sessionDocument := newArticleConsumerAPI(t, sessionBackend, articleSessionAuth, quota, versionCalls.observe)

	helpdeskBackend := newConsumerBackend(t, "helpdesk-session", append(helpdeskmigrations.MigrationSources(), helpdesk.MigrationSources()...)...)
	category, err := helpdeskmodels.CategoryObjects.Create(t.Context(), helpdeskBackend, helpdeskmodels.NewCategoryCreate("Hardware & repairs"))
	if err != nil {
		t.Fatal("seed selected Helpdesk category:", err)
	}
	otherCategory, err := helpdeskmodels.CategoryObjects.Create(t.Context(), helpdeskBackend, helpdeskmodels.NewCategoryCreate("Other"))
	if err != nil {
		t.Fatal("seed other Helpdesk category:", err)
	}
	ticket, err := helpdeskmodels.TicketObjects.Create(t.Context(), helpdeskBackend, helpdeskmodels.NewTicketCreate("Existing ticket", category.ID).WithDetailsNull())
	if err != nil {
		t.Fatal("seed selected Helpdesk ticket:", err)
	}
	otherTicket, err := helpdeskmodels.TicketObjects.Create(t.Context(), helpdeskBackend, helpdeskmodels.NewTicketCreate("Other category ticket", otherCategory.ID).WithDetailsNull())
	if err != nil {
		t.Fatal("seed other Helpdesk ticket:", err)
	}
	otherLabel, err := helpdeskmodels.LabelObjects.Create(t.Context(), helpdeskBackend, helpdeskmodels.NewLabelCreate("Client shared label", otherCategory.ID))
	if err != nil {
		t.Fatal("seed other-category label:", err)
	}
	otherLink, err := helpdeskmodels.TicketLabelObjects.Create(t.Context(), helpdeskBackend, helpdeskmodels.NewTicketLabelCreate(otherTicket.ID, otherLabel.ID))
	if err != nil {
		t.Fatal("seed other link", err)
	}
	helpdeskAccounts := newHelpdeskAccountFixture(t, helpdeskBackend)
	helpdeskAll := helpdeskAccounts.actor
	helpdeskAuth := helpdeskAccounts.authentication
	helpdeskSession, helpdeskViewSession := helpdeskAccounts.actorSession.ID().Encoded(), helpdeskAccounts.viewerSession.ID().Encoded()
	helpdeskApplication, err := helpdesk.NewSelected(helpdeskBackend, helpdeskAccounts.runtime.Credentials(), auth.PrincipalAuthorizer{}, category.ID)
	if err != nil {
		t.Fatal("construct Helpdesk application:", err)
	}
	helpdeskAPI, err := helpdeskApplication.API(helpdesk.APIConfig{Authentication: helpdeskAuth})
	if err != nil {
		t.Fatal("construct Helpdesk API:", err)
	}
	helpdeskDocument, err := helpdeskAPI.OpenAPI()
	if err != nil {
		t.Fatal("describe Helpdesk API:", err)
	}
	helpdeskURL := serveConsumerAPI(t, "helpdesk_generated_client", helpdesk.InstalledApps(), helpdeskAPI.Routes(), nil)

	identitySession, identityBearer, identityDocuments, verifyIdentity := newIdentityConsumerFixtures(t)
	accountInput, accountDocument, verifyAccount := newAccountConsumerFixture(t)
	input := consumerInput{
		AccountSession:  accountInput,
		IdentitySession: identitySession, IdentityBearer: identityBearer,
		ArticleBearer:  serverInput{URL: bearerURL, Token: fullToken, ReadOnlyToken: viewToken},
		ArticleSession: serverInput{URL: sessionURL, Session: articleSession, ReadOnlySession: articleViewSession},
		HelpdeskSession: serverInput{
			URL: helpdeskURL, Session: helpdeskSession, ReadOnlySession: helpdeskViewSession,
			CategoryID: category.ID, TicketID: ticket.ID, OtherTicketID: otherTicket.ID, OtherLabelID: otherLabel.ID, OtherTicketLabelID: otherLink.ID,
		},
	}
	documents := map[string][]byte{
		"accountsession":   accountDocument,
		"articlebearer":    bearerDocument,
		"articlesession":   sessionDocument,
		"articlev2session": readVersionedArticleDocument(t, sessionURL, articleSession),
		"helpdesksession":  helpdeskDocument.Bytes(),
	}
	for name, document := range identityDocuments {
		documents[name] = document
	}
	verify := func(t *testing.T) {
		t.Helper()
		verifyIdentity(t)
		verifyAccount(t)
		helpdeskAccounts.verify(t)
		reopenedSession, err := sqlite.Open(t.Context(), sessionDBPath)
		if err != nil {
			t.Fatal("reopen the Article SDK database:", err)
		}
		defer func() {
			if err := reopenedSession.Close(); err != nil {
				t.Error("close the reopened Article database:", err)
			}
		}()
		for _, fixture := range []struct {
			name    string
			backend *sqlite.Backend
			count   int
		}{{"Article Bearer", bearerBackend, 3}, {"Article Session", reopenedSession, 5}} {
			rows, err := articlemodels.ArticleObjects.Using(fixture.backend).OrderBy(articlemodels.ArticleFields.ID.Asc()).All(t.Context())
			if err != nil || len(rows) != fixture.count || rows[0].Title != "Retained Slug Article" || rows[0].Published || rows[0].Summary != nil || rows[0].Slug == nil || *rows[0].Slug != "Client_읽기-주소" {
				t.Fatalf("%s generated slug client final DB state differs: %v", fixture.name, err)
			}
			first, second := rows[1], rows[2]
			if first.ID <= rows[0].ID || second.ID <= first.ID || first.Title != "Client bulk article first" || !first.Published || first.Summary == nil || *first.Summary != "bulk summary" || first.Slug == nil || *first.Slug != "Client_bulk" || second.Title != "Client bulk article second" || second.Published || second.Summary != nil || second.Slug != nil {
				t.Fatalf("%s generated bulk client final DB state differs", fixture.name)
			}
			if fixture.backend == reopenedSession {
				versionCalls.verify(t, documents["articlev2session"], rows[2].ID, rows[3:])
			}
		}
		tickets, err := helpdeskmodels.TicketObjects.Using(helpdeskBackend).OrderBy(helpdeskmodels.TicketFields.ID.Asc()).All(t.Context())
		if err != nil {
			t.Fatal("read Helpdesk effects:", err)
		}
		if len(tickets) != 13 {
			t.Fatalf("Helpdesk generated client left %d tickets, want two original, five single creates, two bulk creates and four priority rows", len(tickets))
		}
		bulkTickets := make(map[string]helpdeskmodels.Ticket)
		priorityTickets := make(map[string]helpdeskmodels.Ticket)
		var singleTickets []helpdeskmodels.Ticket
		for _, stored := range tickets {
			if strings.HasPrefix(stored.Subject, "Client priority ") {
				if _, duplicate := priorityTickets[stored.Subject]; duplicate {
					t.Fatal("duplicate generated priority subject")
				}
				priorityTickets[stored.Subject] = stored
			} else if strings.HasPrefix(stored.Subject, "Client bulk ") {
				if _, duplicate := bulkTickets[stored.Subject]; duplicate {
					t.Fatal("duplicate generated bulk subject")
				}
				bulkTickets[stored.Subject] = stored
			} else {
				singleTickets = append(singleTickets, stored)
			}
		}
		verifyGeneratedPriorityEffects(t, helpdeskBackend, category.ID, helpdeskAll, priorityTickets)
		bulkIDs := verifyGeneratedBulkTicketEffects(t, helpdeskBackend, category.ID, helpdeskAll, bulkTickets)
		selectedCount, createdCount := 0, 0
		var collectionOwnerID int64
		wantJSON := map[string]string{"Consumer ticket": `{"":340282366920938463463374607431768211455,"nested":[null,false,"\u003cscript\u003edata\u003c/script\u003e"]}`, "Urgent priority": "", "Low priority": "", "Zero priority": "", "Null priority": ""}
		wantPriority := map[string]*int64{
			"Consumer ticket": nil, "Null priority": nil,
			"Urgent priority": new(int64(1)), "Low priority": new(int64(-1)), "Zero priority": new(int64(0)),
		}
		wantCost := map[string]*decimal.Decimal{"Consumer ticket": new(decimal.Decimal{Coefficient: "15", Exponent: -1}), "Urgent priority": nil, "Low priority": nil, "Zero priority": nil, "Null priority": nil}
		reference, err := uuid.Parse("12345678-9abc-4def-8123-456789abcdef")
		if err != nil {
			t.Fatal(err)
		}
		wantUUID := map[string]*uuid.UUID{"Consumer ticket": &reference, "Urgent priority": nil, "Low priority": nil, "Zero priority": nil, "Null priority": nil}
		wantEffort := map[string]*float64{"Consumer ticket": new(1.5), "Urgent priority": nil, "Low priority": nil, "Zero priority": nil, "Null priority": nil}
		wantElapsed := map[string]*duration.Duration{"Consumer ticket": new(duration.Duration{Days: 1, Microseconds: 7384123456}), "Urgent priority": nil, "Low priority": nil, "Zero priority": nil, "Null priority": nil}
		wantServiceAt := map[string]*clock.Time{"Consumer ticket": new(clock.Time{Hour: 12, Minute: 34, Second: 56, Microsecond: 123456}), "Urgent priority": nil, "Low priority": nil, "Zero priority": nil, "Null priority": nil}
		wantServiceOn := map[string]*calendar.Date{"Consumer ticket": new(calendar.Date{Year: 2000, Month: 2, Day: 29}), "Urgent priority": new(calendar.Date{Year: 1, Month: 1, Day: 1}), "Low priority": new(calendar.Date{Year: 9999, Month: 12, Day: 31}), "Zero priority": nil, "Null priority": nil}
		wantReviewed := map[string]*bool{"Consumer ticket": new(false), "Urgent priority": new(true), "Low priority": new(false), "Zero priority": nil, "Null priority": nil}
		wantResolution := map[string]*string{
			"Consumer ticket": new("First line\n" + strings.Repeat("Multiline explanation. ", 80) + "\n</textarea><script>untrusted</script>"),
			"Urgent priority": new(""), "Low priority": nil, "Zero priority": nil, "Null priority": nil,
		}
		wantDueAt := map[string]*time.Time{
			"Consumer ticket": new(time.Date(2026, 9, 19, 3, 34, 56, 123456000, time.UTC)),
			"Urgent priority": new(time.Time{}), "Low priority": new(time.Date(9999, 12, 31, 23, 59, 59, 999999000, time.UTC)),
			"Zero priority": nil, "Null priority": nil,
		}
		for _, stored := range singleTickets {
			if stored.Subject == "Consumer ticket" && stored.CategoryID == category.ID {
				collectionOwnerID = stored.ID
			}
			if stored.CategoryID == category.ID {
				selectedCount++
			}
			switch stored.ID {
			case ticket.ID:
				if !sameConsumerTicket(stored, ticket) {
					t.Error("generated client changed the original selected ticket")
				}
			case otherTicket.ID:
				if !sameConsumerTicket(stored, otherTicket) {
					t.Error("generated client changed the ticket outside the selected category")
				}
			default:
				createdCount++
				if stored.CategoryID != category.ID {
					t.Error("generated client created a ticket outside the selected category")
				}
				want, known := wantPriority[stored.Subject]
				if !known || (stored.Priority == nil) != (want == nil) || (want != nil && stored.Priority != nil && *stored.Priority != *want) || stored.Closed || stored.Details != nil {
					t.Error("generated client changed an integer value, null, or default during persistence")
				}
				if stored.Subject == "Consumer ticket" {
					if stored.ExternalURL == nil || *stored.ExternalURL != "HTTPS://例え.テスト/Path?x=%zz" {
						t.Fatal("independent URL client final DB value differs")
					}
				} else if stored.ExternalURL != nil {
					t.Fatal("omitted URL client input did not remain NULL")
				}
				payload, known := wantJSON[stored.Subject]
				if !known || (payload == "") != (stored.ExternalPayload == nil) || stored.ExternalPayload != nil && stored.ExternalPayload.Text != payload {
					t.Fatal("independent client JSON final DB differs")
				}
				if stored.ExternalPayload == nil {
					if stored.ExternalPayloadDigest != nil {
						t.Fatal("independent client retained digest for SQL NULL")
					}
				} else {
					sum := sha256.Sum256([]byte(stored.ExternalPayload.Text))
					if stored.ExternalPayloadDigest == nil || stored.ExternalPayloadDigest.Data != string(sum[:]) {
						t.Fatal("independent client final stored binary digest differs")
					}
				}
				delete(wantJSON, stored.Subject)
				cost, known := wantCost[stored.Subject]
				if !known || (stored.ExpectedCost == nil) != (cost == nil) || (stored.ExpectedCost != nil && cost != nil && *stored.ExpectedCost != *cost) {
					t.Fatal("independent client Decimal final DB differs")
				}
				delete(wantCost, stored.Subject)
				reference, known := wantUUID[stored.Subject]
				if !known || (stored.ExternalReference == nil) != (reference == nil) || (stored.ExternalReference != nil && reference != nil && *stored.ExternalReference != *reference) {
					t.Fatal("independent client UUID final DB differs")
				}
				delete(wantUUID, stored.Subject)
				floatValue, known := wantEffort[stored.Subject]
				if !known || (stored.Effort == nil) != (floatValue == nil) || (stored.Effort != nil && floatValue != nil && *stored.Effort != *floatValue) {
					t.Error("generated client changed persisted float")
				}
				delete(wantEffort, stored.Subject)
				durationValue, known := wantElapsed[stored.Subject]
				if !known || (stored.Elapsed == nil) != (durationValue == nil) || (stored.Elapsed != nil && durationValue != nil && *stored.Elapsed != *durationValue) {
					t.Error("generated client changed persisted duration")
				}
				delete(wantElapsed, stored.Subject)
				clockValue, known := wantServiceAt[stored.Subject]
				if !known || (stored.ServiceAt == nil) != (clockValue == nil) || (stored.ServiceAt != nil && clockValue != nil && *stored.ServiceAt != *clockValue) {
					t.Error("generated client changed persisted clock")
				}
				delete(wantServiceAt, stored.Subject)
				date, known := wantServiceOn[stored.Subject]
				if !known || (stored.ServiceOn == nil) != (date == nil) || (stored.ServiceOn != nil && date != nil && *stored.ServiceOn != *date) {
					t.Error("generated client changed persisted calendar date")
				}
				delete(wantServiceOn, stored.Subject)
				reviewed, known := wantReviewed[stored.Subject]
				if !known || (stored.Reviewed == nil) != (reviewed == nil) || (reviewed != nil && stored.Reviewed != nil && *stored.Reviewed != *reviewed) {
					t.Error("generated client lost persisted nullable Boolean state")
				}
				delete(wantReviewed, stored.Subject)
				text, known := wantResolution[stored.Subject]
				if !known || (stored.Resolution == nil) != (text == nil) || (text != nil && stored.Resolution != nil && *stored.Resolution != *text) {
					t.Error("generated client changed Text content or null/empty presence during persistence")
				}
				due, known := wantDueAt[stored.Subject]
				if !known || (stored.DueAt == nil) != (due == nil) || (due != nil && stored.DueAt != nil && *stored.DueAt != *due) {
					t.Error("generated client changed canonical datetime or null during persistence")
				}
				delete(wantDueAt, stored.Subject)
				delete(wantPriority, stored.Subject)
				delete(wantResolution, stored.Subject)
			}
		}
		if selectedCount != 6 || createdCount != 5 || len(wantPriority) != 0 || len(wantResolution) != 0 || len(wantDueAt) != 0 || len(wantReviewed) != 0 || len(wantServiceOn) != 0 || len(wantServiceAt) != 0 || len(wantElapsed) != 0 || len(wantEffort) != 0 || len(wantCost) != 0 || len(wantUUID) != 0 || len(wantJSON) != 0 {
			t.Errorf("Helpdesk final selection contains %d selected and %d newly created tickets", selectedCount, createdCount)
		}
		reports, err := helpdeskmodels.ServiceReportObjects.Using(helpdeskBackend).All(t.Context())
		if err != nil || len(reports) != 1 || reports[0].TicketID != ticket.ID || reports[0].Summary != "Client retained report" || reports[0].Completed {
			t.Fatal("generated report save final storage differs", err)
		}
		reportHistory, err := helpdeskDomainHistory(t, helpdeskBackend, helpdeskAll, "helpdesk.service_report", reports[0].ID, 100)
		if err != nil || len(reportHistory) != 2 || reportHistory[1].Action() != admin.ActionChange || reportHistory[0].Action() != admin.ActionAdd || !slices.Equal(reportHistory[1].ChangedFields(), []string{"summary", "completed"}) || len(reportHistory[0].ChangedFields()) != 0 {
			t.Fatal("generated report save did not retain exactly its add/change audits", err)
		}
		for _, event := range reportHistory {
			if event.ActorID() != helpdeskAll.ID() {
				t.Fatal("generated report audit lost its admitted actor")
			}
		}
		labels, err := helpdeskmodels.LabelObjects.Using(helpdeskBackend).OrderBy(helpdeskmodels.LabelFields.ID.Asc()).All(t.Context())
		if err != nil || len(labels) != 2 || labels[0].ID != otherLabel.ID || labels[0].Name != otherLabel.Name || labels[0].CategoryID != otherCategory.ID || labels[1].ID <= otherLabel.ID || labels[1].Name != "Client retained label" || labels[1].CategoryID != category.ID {
			t.Errorf("generated Label CRUD/scope final state differs: %v", err)
		}
		if len(labels) == 2 {
			history, err := helpdeskDomainHistory(t, helpdeskBackend, helpdeskAll, "helpdesk.label", labels[1].ID, 100)
			if err != nil || len(history) != 1 || history[0].ActorID() != helpdeskAll.ID() || history[0].Action() != admin.ActionAdd || len(history[0].ChangedFields()) != 0 {
				t.Fatal("generated ensure did not persist exactly one original add event", err)
			}
		}
		links, err := helpdeskmodels.TicketLabelObjects.Using(helpdeskBackend).OrderBy(helpdeskmodels.TicketLabelFields.ID.Asc()).All(t.Context())
		if err != nil || len(links) != 4 || links[0] != otherLink || len(labels) != 2 || links[1].TicketID != ticket.ID || links[1].LabelID != labels[1].ID || collectionOwnerID <= 0 || links[2].TicketID != collectionOwnerID || links[2].LabelID != labels[1].ID || links[3].TicketID != bulkIDs[0] || links[3].LabelID != labels[1].ID {
			t.Fatalf("generated link lifecycle/cascade final state differs: %v", err)
		}

		categories, err := helpdeskmodels.CategoryObjects.Using(helpdeskBackend).OrderBy(helpdeskmodels.CategoryFields.ID.Asc()).All(t.Context())
		if err != nil || len(categories) != 2 || categories[0].ID != category.ID || categories[0].Name != category.Name || categories[1].ID != otherCategory.ID || categories[1].Name != otherCategory.Name {
			t.Errorf("generated client changed the original Helpdesk categories: %v", err)
		}
	}
	return input, documents, verify
}

func newConsumerBackend(t *testing.T, name string, sources ...definition.Source) *sqlite.Backend {
	t.Helper()
	return newConsumerBackendAt(t, filepath.Join(t.TempDir(), name+".sqlite3"), sources...)
}

func newConsumerBackendAt(t *testing.T, path string, sources ...definition.Source) *sqlite.Backend {
	t.Helper()
	backend, err := sqlite.Open(t.Context(), path)
	if err != nil {
		t.Fatal("open isolated consumer database:", err)
	}
	t.Cleanup(func() {
		if err := backend.Close(); err != nil {
			t.Error("close consumer database:", err)
		}
	})
	loaded, _, err := definition.Load(sources...)
	if err != nil {
		t.Fatal("load fixed consumer migration:", err)
	}
	if _, err := (migrations.Executor{Backend: backend}).Migrate(t.Context(), loaded, migrations.LatestLifecycleRequest()); err != nil {
		t.Fatal("migrate isolated consumer database:", err)
	}
	return backend
}

func newArticleConsumerAPI(t *testing.T, backend *sqlite.Backend, authentication api.Authentication, quota api.AccountThrottle, observers ...web.Middleware) (string, []byte) {
	t.Helper()
	adapter, err := apiapp.New(backend, authentication, apiapp.WithCreationThrottle(quota))
	if err != nil {
		t.Fatal("construct Article API:", err)
	}
	document, err := adapter.OpenAPI()
	if err != nil {
		t.Fatal("describe Article API:", err)
	}
	routes, err := adapter.PublishedRoutes()
	if err != nil {
		t.Fatal("publish Article routes:", err)
	}
	url := serveConsumerAPI(t, "article_generated_client", []apps.Config{{Name: "github.com/progresshans/godj/examples/article/articleapp", Label: apiapp.Namespace}}, routes, append(observers, adapter.Middleware()...))
	return url, document.Bytes()
}

func readVersionedArticleDocument(t *testing.T, server, session string) []byte {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server+"/api/v2/openapi.json", nil)
	if err != nil {
		t.Fatal("construct versioned document request")
	}
	request.AddCookie(&http.Cookie{Name: websessionauth.DefaultSessionCookieName, Value: session})
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	if err != nil {
		t.Fatal("read the protected Article v2 document")
	}
	defer response.Body.Close()
	const maximum = 1 << 20
	body, err := io.ReadAll(io.LimitReader(response.Body, maximum+1))
	if err != nil || response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != api.JSONContentType || len(body) > maximum {
		t.Fatal("versioned Article document was unavailable or incomplete", response.StatusCode)
	}
	return body
}

func serveConsumerAPI(t *testing.T, name string, installed []apps.Config, routes []web.Route, middleware []web.Middleware) string {
	t.Helper()
	configured, err := settings.New(settings.Definition{ProjectName: name, InstalledApps: installed})
	if err != nil {
		t.Fatal("configure consumer HTTP fixture:", err)
	}
	application, err := web.NewApplication(web.Config{Settings: configured, Routes: routes, Middleware: middleware})
	if err != nil {
		t.Fatal("construct consumer HTTP fixture:", err)
	}
	server := httptest.NewServer(application)
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	return server.URL
}

func consumerPrincipal(t *testing.T, id string, permissions ...auth.Permission) auth.Principal {
	t.Helper()
	principal, err := auth.NewPrincipal(auth.PrincipalConfig{ID: id, Active: true, Permissions: permissions})
	if err != nil {
		t.Fatal("construct consumer principal:", err)
	}
	return principal
}

func consumerToken(t *testing.T) string {
	t.Helper()
	var value [32]byte
	if _, err := rand.Read(value[:]); err != nil {
		t.Fatal("create ephemeral consumer credential")
	}
	return base64.RawURLEncoding.EncodeToString(value[:])
}

type consumerTokenVerifier map[string]auth.Principal

func (verifier consumerTokenVerifier) Verify(ctx context.Context, token bearerauth.Token) (auth.Principal, error) {
	if err := ctx.Err(); err != nil {
		return auth.Principal{}, err
	}
	if principal, found := verifier[token.Encoded()]; found {
		return principal, nil
	}
	return auth.Principal{}, auth.ErrInvalidCredentials
}

// The fixture explicitly seeds session records for known principals. It tests
// the real cookie/CSRF/API profile, not the separate credential login flow.
func newConsumerSessionAuthentication(t *testing.T, full, viewer auth.Principal, listPath string) (*apisessionauth.Runtime, string, string) {
	t.Helper()
	store, err := sessions.NewMemoryStore(8)
	if err != nil {
		t.Fatal("construct consumer session store:", err)
	}
	manager, err := sessions.NewManager(store, sessions.Config{})
	if err != nil {
		t.Fatal("construct consumer session manager:", err)
	}
	seed := func(principal auth.Principal) string {
		credential, err := auth.NewCredential(principal.ID(), "fixture-encoded-password", principal)
		if err != nil {
			t.Fatal(err)
		}
		record, err := manager.Create(t.Context(), map[string]string{"_godj_principal_id": principal.ID(), "_godj_credential_stamp": credential.SessionStamp()})
		if err != nil {
			t.Fatal("seed consumer session:", err)
		}
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := manager.Delete(ctx, record.ID()); err != nil {
				t.Error("delete consumer session:", err)
			}
		})
		return record.ID().Encoded()
	}
	fullSession, viewSession := seed(full), seed(viewer)
	webRuntime, err := websessionauth.New(websessionauth.Config{
		Sessions:         manager,
		Authenticator:    consumerPrincipalResolver{full.ID(): full, viewer.ID(): viewer},
		Authorizer:       auth.PrincipalAuthorizer{},
		SessionCookie:    websessionauth.CookieConfig{Path: "/", AllowInsecure: true},
		CSRFCookie:       websessionauth.CookieConfig{Path: "/", AllowInsecure: true},
		FallbackPath:     listPath,
		AllowedNextPaths: []string{listPath},
	})
	if err != nil {
		t.Fatal("construct consumer Web session profile:", err)
	}
	runtime, err := apisessionauth.New(webRuntime)
	if err != nil {
		t.Fatal("construct consumer API session profile:", err)
	}
	return runtime, fullSession, viewSession
}

type consumerPrincipalResolver map[string]auth.Principal

func (consumerPrincipalResolver) Authenticate(context.Context, string, string) (auth.Credential, error) {
	return auth.Credential{}, auth.ErrInvalidCredentials
}

func (resolver consumerPrincipalResolver) Resolve(ctx context.Context, id string) (auth.Credential, error) {
	if err := ctx.Err(); err != nil {
		return auth.Credential{}, err
	}
	if principal, found := resolver[id]; found {
		return auth.NewCredential(principal.ID(), "fixture-encoded-password", principal)
	}
	return auth.Credential{}, auth.ErrInvalidCredentials
}

func sameConsumerTicket(left, right helpdeskmodels.Ticket) bool {
	if (left.ExternalPayloadDigest == nil) != (right.ExternalPayloadDigest == nil) || (left.ExternalPayloadDigest != nil && *left.ExternalPayloadDigest != *right.ExternalPayloadDigest) {
		return false
	}
	if (left.ExternalPayload == nil) != (right.ExternalPayload == nil) || (left.ExternalPayload != nil && *left.ExternalPayload != *right.ExternalPayload) {
		return false
	}
	if (left.ExternalReference == nil) != (right.ExternalReference == nil) || (left.ExternalReference != nil && *left.ExternalReference != *right.ExternalReference) {
		return false
	}
	if (left.ExpectedCost == nil) != (right.ExpectedCost == nil) || (left.ExpectedCost != nil && *left.ExpectedCost != *right.ExpectedCost) {
		return false
	}
	if (left.Effort == nil) != (right.Effort == nil) || (left.Effort != nil && *left.Effort != *right.Effort) {
		return false
	}
	if (left.Elapsed == nil) != (right.Elapsed == nil) || (left.Elapsed != nil && *left.Elapsed != *right.Elapsed) {
		return false
	}
	if (left.ServiceAt == nil) != (right.ServiceAt == nil) || (left.ServiceAt != nil && *left.ServiceAt != *right.ServiceAt) {
		return false
	}
	if (left.ServiceOn == nil) != (right.ServiceOn == nil) || (left.ServiceOn != nil && *left.ServiceOn != *right.ServiceOn) {
		return false
	}
	if (left.Reviewed == nil) != (right.Reviewed == nil) || (left.Reviewed != nil && *left.Reviewed != *right.Reviewed) {
		return false
	}
	if left.ID != right.ID || left.Subject != right.Subject || left.Closed != right.Closed || left.CategoryID != right.CategoryID {
		return false
	}
	if (left.Resolution == nil) != (right.Resolution == nil) || (left.Resolution != nil && *left.Resolution != *right.Resolution) {
		return false
	}
	if (left.DueAt == nil) != (right.DueAt == nil) || (left.DueAt != nil && !left.DueAt.Equal(*right.DueAt)) {
		return false
	}
	if (left.Priority == nil) != (right.Priority == nil) || (left.Priority != nil && *left.Priority != *right.Priority) {
		return false
	}
	if left.Details == nil || right.Details == nil {
		return left.Details == nil && right.Details == nil
	}
	return *left.Details == *right.Details
}
