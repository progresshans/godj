package helpdesk_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"maps"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/db"
	"github.com/progresshans/godj/examples/helpdesk"
	"github.com/progresshans/godj/examples/helpdesk/models"
	"github.com/progresshans/godj/examples/helpdesk/project"
	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/query"
	"github.com/progresshans/godj/systemstate"
	websessionauth "github.com/progresshans/godj/web/sessionauth"
)

func assertLabelContracts(t *testing.T, document helpdeskDocument) {
	t.Helper()
	label := document.Components.Schemas["Label"]
	if !slices.Equal(label.Required, []string{"id", "name", "category"}) || len(label.Properties) != 3 || label.Properties["name"].MaxLength != 64 || !label.Properties["category"].ReadOnly {
		t.Fatal("Label response lost its typed fields or server-assigned category")
	}
	for _, name := range []string{"LabelCreate", "LabelUpdate", "LabelPatch"} {
		input := document.Components.Schemas[name]
		if len(input.Properties) != 1 || input.AdditionalProperties || !strings.Contains(string(input.Properties["name"].Normalization), `"maxLengthAfterTrim":64`) || (name != "LabelPatch" && !slices.Equal(input.Required, []string{"name"})) || (name == "LabelPatch" && len(input.Required) != 0) {
			t.Fatal("Label input exposed ownership or lost name presence/normalization", name)
		}
	}
	page := document.Components.Schemas["LabelList"]
	if !slices.Equal(page.Required, []string{"items", "count", "limit", "offset"}) || page.Properties["items"].Items == nil || page.Properties["items"].Items.Ref != "#/components/schemas/Label" {
		t.Fatal("Label list lost pagination or model shape")
	}
	parameters := document.Paths["/api/labels/"]["get"].Parameters
	if len(parameters) != 3 || parameters[0].Name != "limit" || string(parameters[0].Schema.Minimum) != "1" || string(parameters[0].Schema.Maximum) != "100" || parameters[1].Name != "offset" || string(parameters[1].Schema.Minimum) != "0" || string(parameters[1].Schema.Maximum) != "2147483647" || parameters[2].Name != "search" {
		t.Fatal("Label pagination bounds do not match its public query schema")
	}
	if string(parameters[0].Schema.Default) != "20" || string(parameters[1].Schema.Default) != "0" || string(parameters[2].Schema.Default) != `""` || parameters[0].Schema.QueryInteger != "unsigned-digits" || parameters[1].Schema.QueryInteger != "unsigned-digits" || parameters[2].Schema.MaxBytes != 64 || parameters[2].Schema.MaxLength != 64 || !parameters[2].Schema.NoNUL || !parameters[2].AllowEmptyValue || parameters[0].Required || parameters[1].Required || parameters[2].Required {
		t.Fatal("Label parameters lost their declared defaults, lexical or byte policies")
	}
	for _, entry := range []struct{ path, method, schema, status string }{{"/api/labels/", "post", "LabelCreate", "201"}, {"/api/labels/{id}/", "put", "LabelUpdate", "200"}, {"/api/labels/{id}/", "patch", "LabelPatch", "200"}} {
		operation := document.Paths[entry.path][entry.method]
		if operation.RequestBody == nil || !operation.RequestBody.Required || operation.RequestBody.Content[api.JSONContentType].Schema.Ref != "#/components/schemas/"+entry.schema || operation.Responses[entry.status].Content[api.JSONContentType].Schema.Ref != "#/components/schemas/Label" {
			t.Fatal("Label operation does not own its request/response schema", entry)
		}
	}
	ensure := document.Paths["/api/labels/ensure/"]["post"]
	if ensure.Permission != string(helpdesk.AddLabel) || !slices.Equal(ensure.AdditionalPermissions, []string{string(helpdesk.ViewLabel)}) || ensure.RequestBody == nil || !ensure.RequestBody.Required || ensure.RequestBody.Content[api.JSONContentType].Schema.Ref != "#/components/schemas/LabelCreate" || ensure.Responses["200"].Content[api.JSONContentType].Schema.Ref != "#/components/schemas/LabelEnsureResult" || ensure.Responses["201"].Content[api.JSONContentType].Schema.Ref != "#/components/schemas/LabelEnsureResult" {
		t.Fatal("label ensure lost required permissions or distinct creation/reuse responses")
	}
	result := document.Components.Schemas["LabelEnsureResult"]
	if !slices.Equal(result.Required, []string{"label", "created"}) || len(result.Properties) != 2 || result.AdditionalProperties || result.Properties["label"].Ref != "#/components/schemas/Label" || result.Properties["created"].Type != "boolean" {
		t.Fatal("label ensure result lost its required object or creation discriminator")
	}
}

func verifyHistoricalLabelLifecycle(t *testing.T, ctx context.Context, backend helpdeskBackend, open func(context.Context) (helpdeskBackend, error), loaded migrations.LoadedDefinitionSet, ticketID, categoryID int64) {
	t.Helper()
	baseline := readPreURLTicketStorage(t, ctx, backend, ticketID)
	created, err := models.LabelObjects.Create(ctx, backend, models.NewLabelCreate("Historical label", categoryID))
	if err != nil {
		t.Fatal(err)
	}
	// Isolate Label's PROTECT edge from the Category's existing Ticket edge.
	parent, err := models.CategoryObjects.Create(ctx, backend, models.NewCategoryCreate("Label-only parent"))
	if err != nil {
		t.Fatal(err)
	}
	child, err := models.LabelObjects.Create(ctx, backend, models.NewLabelCreate("Protected child", parent.ID))
	if err != nil {
		t.Fatal(err)
	}
	deleters, err := project.BindRelationDeleters()
	if err != nil {
		t.Fatal(err)
	}
	originalParent := parent
	if count, err := deleters.ModelsCategory.Delete(ctx, backend, &parent); count != 0 || !errors.Is(err, &query.Error{Code: query.CodeProtectedForeignKey}) || parent != originalParent {
		t.Fatal("Label failed to protect its category", count, err)
	}
	if _, err := models.LabelObjects.Delete(ctx, backend, &child); err != nil {
		t.Fatal(err)
	}
	if count, err := deleters.ModelsCategory.Delete(ctx, backend, &parent); err != nil || count != 1 {
		t.Fatal("removed Label still protected category", count, err)
	}
	if _, err := models.LabelObjects.Create(ctx, backend, models.NewLabelCreate(created.Name, categoryID)); !errors.Is(err, &query.Error{Category: query.CategoryIntegrity, Code: query.CodeUniqueConstraint}) {
		t.Fatal("actual generated migration omitted tuple uniqueness", err)
	}
	reopened, err := open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	stored, found, readErr := models.LabelObjects.Using(reopened).Filter(models.LabelFields.ID.Exact(created.ID)).OrderBy(models.LabelFields.ID.Asc()).First(ctx)
	closeErr := reopened.Close()
	if readErr != nil || closeErr != nil || !found || !reflect.DeepEqual(stored, created) {
		t.Fatal("Label was not durable", stored, readErr, closeErr)
	}
	executor := migrations.Executor{Backend: backend}
	state, err := executor.Migrate(ctx, loaded, migrations.TargetedLifecycleRequest(migrations.NamedTarget(migrations.MigrationKey{App: "helpdesk", Name: "0017_service_report"})))
	if err != nil {
		t.Fatal(err)
	}
	if _, found := state.Model("helpdesk", "label"); found {
		t.Fatal("reverse retained Label model")
	}
	if !reflect.DeepEqual(baseline, readPreURLTicketStorage(t, ctx, backend, ticketID)) {
		t.Fatal("Label reversal changed existing ticket")
	}
	state, err = executor.Migrate(ctx, loaded, migrations.LatestLifecycleRequest())
	if err != nil {
		t.Fatal(err)
	}
	model, found := state.Model("helpdesk", "label")
	if !found || len(model.UniqueConstraints) != 1 || !slices.Equal(model.UniqueConstraints[0].Fields, []string{"category", "name"}) {
		t.Fatal("reapplied history lost ordered constraint")
	}
	if count, err := models.LabelObjects.Using(backend).Count(ctx); err != nil || count != 0 {
		t.Fatal("reapplied Label rows", count, err)
	}
	if !reflect.DeepEqual(baseline, readPreURLTicketStorage(t, ctx, backend, ticketID)) {
		t.Fatal("Label reapply changed existing ticket")
	}
}

type labelConsumerValue struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Category int64  `json:"category"`
}

func labelInput(name string) string {
	value, _ := json.Marshal(map[string]string{"name": name})
	return string(value)
}

type labelFaultBackend struct {
	helpdesk.Backend
	mode                                  string
	cancel                                context.CancelFunc
	stageID, moveID, moveCategory         int64
	queries, transactions, checks, writes int
}

func (b *labelFaultBackend) Query(ctx context.Context, plan query.Plan) (db.Rows, error) {
	b.queries++
	return b.Backend.Query(ctx, plan)
}
func (b *labelFaultBackend) ReadSnapshot(ctx context.Context, check func(db.Queryer) error) error {
	return b.Backend.ReadSnapshot(ctx, func(reader db.Queryer) error {
		return check(formReadFaultQueryer(func(ctx context.Context, plan query.Plan) (db.Rows, error) { return b.query(ctx, reader, plan, false) }))
	})
}
func (b *labelFaultBackend) Atomic(ctx context.Context, fn func(db.Session) error) error {
	b.transactions++
	if b.mode == "missing_callback" {
		return nil
	}
	err := b.Backend.Atomic(ctx, func(session db.Session) error {
		if b.stageID != 0 {
			row, found, err := models.TicketObjects.Using(session).Filter(models.TicketFields.ID.Exact(b.stageID)).OrderBy(models.TicketFields.ID.Asc()).First(ctx)
			if err != nil {
				return err
			}
			if !found {
				return errors.New("staged ticket missing")
			}
			if _, err := models.TicketObjects.Patch(ctx, session, row, models.TicketPatch{}.WithSubject("label write must roll back")); err != nil {
				return err
			}
		}
		if b.moveID != 0 {
			row, found, err := models.LabelObjects.Using(session).Filter(models.LabelFields.ID.Exact(b.moveID)).OrderBy(models.LabelFields.ID.Asc()).First(ctx)
			if err != nil {
				return err
			}
			if !found {
				return errors.New("staged label missing")
			}
			if _, err := models.LabelObjects.Patch(ctx, session, row, models.LabelPatch{}.WithCategoryID(b.moveCategory)); err != nil {
				return err
			}
		}
		return fn(&labelFaultSession{Session: session, owner: b})
	})
	if err != nil && (b.mode == "rollback_unknown" || b.mode == "notfound_unknown") {
		return errors.Join(err, &query.Error{Category: query.CategoryBackend, Code: query.CodeTransactionOutcomeUnknown})
	}
	if err == nil && b.mode == "commit_unknown" {
		return &query.Error{Category: query.CategoryBackend, Code: query.CodeCommitOutcomeUnknown}
	}
	if err == nil && b.mode == "post_commit_cancel" && b.cancel != nil {
		b.cancel()
	}
	return err
}

func (b *labelFaultBackend) AtomicRelation(ctx context.Context, fn func(db.RelationSession) error) error {
	b.transactions++
	err := b.Backend.AtomicRelation(ctx, fn)
	if err != nil && b.mode == "notfound_unknown" {
		return errors.Join(err, &query.Error{Category: query.CategoryBackend, Code: query.CodeTransactionOutcomeUnknown})
	}
	return err
}

type labelFaultSession struct {
	db.Session
	owner   *labelFaultBackend
	written bool
}

func (s *labelFaultSession) Query(ctx context.Context, plan query.Plan) (db.Rows, error) {
	return s.owner.query(ctx, s.Session, plan, s.written)
}
func (b *labelFaultBackend) query(ctx context.Context, reader db.Queryer, plan query.Plan, written bool) (db.Rows, error) {
	b.queries++
	if plan.Table() == "helpdesk_label" {
		if written && b.mode == "reload_error" {
			return nil, errors.New("label reload failed")
		}
		if plan.ResultShape().Kind() == query.ResultProjection {
			b.checks++
			switch b.mode {
			case "query_error":
				return nil, errors.New("label uniqueness read failed")
			case "cancel":
				return nil, context.Canceled
			case "native", "rollback_unknown":
				return uniqueEmptyRows{}, nil
			}
		}
	}
	rows, err := reader.Query(ctx, plan)
	if err == nil && plan.Table() == "helpdesk_label" && plan.ResultShape().Kind() != query.ResultProjection && (written && b.mode == "output_error" || b.mode == "no_op_output_error") {
		return ensureInvalidOutputRows{rows}, nil
	}
	return rows, err
}
func (s *labelFaultSession) Insert(ctx context.Context, plan query.InsertPlan) (int64, error) {
	s.owner.writes++
	if s.owner.mode == "driver_error" {
		return 0, errors.New("label driver failed")
	}
	key, err := s.Session.Insert(ctx, plan)
	s.written = err == nil
	return key, err
}
func (s *labelFaultSession) Update(ctx context.Context, plan query.UpdatePlan) (int64, error) {
	s.owner.writes++
	if s.owner.mode == "driver_error" {
		return 0, errors.New("label driver failed")
	}
	count, err := s.Session.Update(ctx, plan)
	s.written = err == nil
	return count, err
}

func verifyHelpdeskLabels(t *testing.T, ctx context.Context, runtime *systemstate.Runtime, open func(context.Context) (helpdeskBackend, error), authenticated *helpdeskClient, categoryID, otherCategoryID, ticketID int64) {
	t.Helper()
	foreign, err := models.LabelObjects.Create(ctx, runtime, models.NewLabelCreate("Shared label", otherCategoryID))
	if err != nil {
		t.Fatal(err)
	}
	backend := &labelFaultBackend{Backend: runtime}
	application, err := helpdesk.New(backend, categoryID)
	if err != nil {
		t.Fatal(err)
	}
	client := helpdeskHTTP(t, application, runtime, auth.PrincipalAuthorizer{})
	client.cookies, client.csrf = maps.Clone(authenticated.cookies), authenticated.csrf
	if response := client.request("GET", "/admin/labels/add/", "", false); response.Code != 200 || strings.Contains(response.Body.String(), `name="category"`) || !strings.Contains(response.Body.String(), `name="name"`) {
		t.Fatal("Label form exposes category or omits name", response.Code)
	}
	read := func(id int64) models.Label {
		t.Helper()
		value, found, err := models.LabelObjects.Using(runtime).Filter(models.LabelFields.ID.Exact(id)).OrderBy(models.LabelFields.ID.Asc()).First(ctx)
		if err != nil || !found {
			t.Fatal("label missing", id, err)
		}
		return value
	}
	count := func() int64 {
		t.Helper()
		n, err := models.LabelObjects.Using(runtime).Count(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	defer func() {
		rows, err := models.LabelObjects.Using(runtime).OrderBy(models.LabelFields.ID.Asc()).All(ctx)
		if err != nil {
			t.Error(err)
			return
		}
		for _, value := range rows {
			if _, err := models.LabelObjects.Delete(ctx, runtime, &value); err != nil {
				t.Error(err)
			}
		}
	}()
	decode := func(responseCode int, data []byte) labelConsumerValue {
		t.Helper()
		var value labelConsumerValue
		if responseCode != 200 && responseCode != 201 || json.Unmarshal(data, &value) != nil || value.ID <= 0 || value.Category != categoryID {
			t.Fatal("Label response scope", responseCode, string(data))
		}
		return value
	}
	nonFieldError := func(code int, data []byte, expected string) {
		t.Helper()
		var response struct {
			Code   string
			Errors []struct {
				Field, Code string
				Params      []any
			}
		}
		if code != 400 || json.Unmarshal(data, &response) != nil || response.Code != "validation_error" || len(response.Errors) != 1 || response.Errors[0].Field != "__all__" || response.Errors[0].Code != expected || len(response.Errors[0].Params) != 0 || strings.Contains(string(data), "Shared label") {
			t.Fatal("Label duplicate leaked values or blamed hidden category", code, string(data))
		}
	}
	response := client.request("POST", "/api/labels/", labelInput("  Shared label  "), true)
	first := decode(response.Code, response.Body.Bytes())
	if first.Name != foreign.Name || read(first.ID).CategoryID != categoryID {
		t.Fatal("different category name was not allowed/trimmed")
	}
	t.Run("documentation_scope", func(t *testing.T) {
		verifyHelpdeskDocumentationScope(t, ctx, open, authenticated, first, foreign)
	})
	response = client.request("POST", "/api/labels/", labelInput("Second label"), true)
	second := decode(response.Code, response.Body.Bytes())
	path := fmt.Sprintf("/api/labels/%d/", second.ID)
	t.Run("typed_update_precedence", func(t *testing.T) {
		for _, method := range []string{"PUT", "PATCH"} {
			for _, probe := range []struct {
				name, target string
				status       int
				reads        bool
			}{
				{"existing malformed", path, 400, true},
				{"missing malformed", "/api/labels/9223372036854775807/", 400, true},
				{"zero id", "/api/labels/0/", 404, false},
				{"missing csrf", path, 403, false},
			} {
				t.Run(method+"/"+probe.name, func(t *testing.T) {
					beforeQueries, beforeTx := backend.queries, backend.transactions
					body := &labelObservedBody{Reader: strings.NewReader(`{`)}
					request := httptest.NewRequest(method, "http://helpdesk.test"+probe.target, nil)
					request.Body, request.ContentLength = body, -1
					for _, cookie := range client.cookies {
						request.AddCookie(cookie)
					}
					request.Header.Set("Content-Type", "application/json")
					if probe.name != "missing csrf" {
						request.Header.Set(websessionauth.DefaultCSRFHeader, client.csrf)
					}
					response := httptest.NewRecorder()
					client.application.ServeHTTP(response, request)
					if response.Code != probe.status || (body.reads > 0) != probe.reads || backend.queries != beforeQueries || backend.transactions != beforeTx {
						t.Fatal("Label path/body order changed", response.Code, body.reads, backend.queries-beforeQueries, backend.transactions-beforeTx)
					}
				})
			}
		}
	})
	for _, method := range []string{"POST", "PUT", "PATCH"} {
		target := path
		if method == "POST" {
			target = "/api/labels/"
		}
		writes := backend.writes
		response = client.request(method, target, labelInput(first.Name), true)
		nonFieldError(response.Code, response.Body.Bytes(), "unique_together")
		if backend.writes != writes || read(second.ID).Name != second.Name {
			t.Fatal("confirmed duplicate reached a write")
		}
	}
	for _, body := range []string{`{}`, labelInput(second.Name)} {
		writes := backend.writes
		response = client.request("PATCH", path, body, true)
		if value := decode(response.Code, response.Body.Bytes()); value != second || backend.writes != writes {
			t.Fatal("self/no-op patch changed label")
		}
	}
	for _, body := range []string{`{}`, `{"name":null}`, `{"name":" "}`, `{"category":1,"name":"bad"}`, `{"id":1,"name":"bad"}`, `{"name":"a","name":"b"}`, `{"name":"ok"} {}`, `[]`, labelInput(strings.Repeat("라", 65))} {
		beforeQueries, beforeTx := backend.queries, backend.transactions
		response = client.request("POST", "/api/labels/", body, true)
		if response.Code != 400 || backend.queries != beforeQueries || backend.transactions != beforeTx {
			t.Fatal("invalid Label input reached storage", body, response.Code)
		}
	}
	response = client.request("POST", "/api/labels/", labelInput(strings.Repeat("라", 64)), true)
	long := decode(response.Code, response.Body.Bytes())
	if response = client.request("DELETE", fmt.Sprintf("/api/labels/%d/", long.ID), "", true); response.Code != 204 {
		t.Fatal("Unicode label delete", response.Code)
	}
	response = client.request("GET", "/api/labels/?search=label&limit=1&offset=1", "", false)
	var page struct {
		Items                []labelConsumerValue
		Count, Limit, Offset int64
	}
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &page) != nil || page.Count != 2 || page.Limit != 1 || page.Offset != 1 || len(page.Items) != 1 || page.Items[0] != second {
		t.Fatal("scoped search/pagination", response.Code, response.Body)
	}
	response = client.request("GET", "/api/labels/?search=label&limit=0001&offset=0001", "", false)
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &page) != nil || page.Count != 2 || page.Limit != 1 || page.Offset != 1 || len(page.Items) != 1 || page.Items[0] != second {
		t.Fatal("Label digits grammar changed", response.Code, response.Body)
	}
	response = client.request("GET", "/api/labels/?limit=100&offset=2147483647", "", false)
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &page) != nil || page.Count != 2 || page.Limit != 100 || page.Offset != 2147483647 || len(page.Items) != 0 {
		t.Fatal("published pagination boundary failed", response.Code, response.Body)
	}
	for _, raw := range []string{"limit=0", "limit=101", "limit=-1", "limit=1&limit=2", "offset=-1", "offset=2147483648", "offset=", "limit=1.0", "limit=%2B1", "category=1", "search=%00", "search=%ff", "search=%zz", "search=" + strings.Repeat("a", 65), "search=" + url.QueryEscape(strings.Repeat("한", 22)), strings.Repeat("x", 2049)} {
		before := backend.queries
		response = client.request("GET", "/api/labels/?"+raw, "", false)
		nonFieldError(response.Code, response.Body.Bytes(), "invalid")
		if backend.queries != before {
			t.Fatal("invalid list query reached data", raw, response.Code)
		}
	}
	for _, method := range []string{"GET", "PUT", "PATCH", "DELETE"} {
		response = client.request(method, fmt.Sprintf("/api/labels/%d/", foreign.ID), labelInput("hidden"), method != "GET")
		if response.Code != 404 || read(foreign.ID).Name != foreign.Name {
			t.Fatal("cross-category Label access", method, response.Code)
		}
	}
	change := fmt.Sprintf("/admin/labels/change/?id=%d", second.ID)
	form := url.Values{"name": {" <script>shared</script> "}, "csrfmiddlewaretoken": {client.csrf}}
	response = client.request("PUT", fmt.Sprintf("/api/labels/%d/", first.ID), labelInput("<script>shared</script>"), true)
	first = decode(response.Code, response.Body.Bytes())
	for _, target := range []string{"/admin/labels/add/", change} {
		transactions := backend.transactions
		response = client.request("POST", target, form.Encode(), false)
		if response.Code != 200 || !strings.Contains(response.Body.String(), `data-error-field="__all__"`) || !strings.Contains(response.Body.String(), `data-error-code="unique_together"`) || !strings.Contains(response.Body.String(), html.EscapeString(form.Get("name"))) || strings.Contains(response.Body.String(), "<script>") || backend.transactions != transactions {
			t.Fatal("Admin tuple diagnostic/raw-input escaping", response.Code, response.Body)
		}
	}
	baseline := readUniqueTicket(t, ctx, runtime, ticketID)
	backend.stageID = ticketID
	for _, method := range []string{"POST", "PUT", "PATCH"} {
		for _, mode := range []string{"native", "query_error", "cancel", "driver_error", "reload_error", "output_error", "rollback_unknown"} {
			t.Run("typed_label_write/"+method+"/"+mode, func(t *testing.T) {
				backend.mode = mode
				name := first.Name
				if mode == "driver_error" || mode == "reload_error" || mode == "output_error" {
					name = "failed " + mode
				}
				before := count()
				target := path
				if method == "POST" {
					target = "/api/labels/"
				}
				response = client.request(method, target, labelInput(name), true)
				if mode == "native" {
					nonFieldError(response.Code, response.Body.Bytes(), "unique")
				} else if response.Code != 500 {
					t.Fatal("execution failure became a diagnostic", mode, response.Code, response.Body)
				}
				if count() != before || read(second.ID).Name != second.Name || !reflect.DeepEqual(baseline, readUniqueTicket(t, ctx, runtime, ticketID)) {
					t.Fatal("Label failure committed a prior write", method, mode)
				}
			})
		}
	}
	backend.stageID, backend.mode = 0, ""
	t.Run("typed_update_completion", func(t *testing.T) {
		for _, mode := range []string{"no_op_output_error", "missing_callback", "notfound_unknown", "commit_unknown", "post_commit_cancel"} {
			t.Run(mode, func(t *testing.T) {
				backend.mode = mode
				requestCtx, cancel := context.WithCancel(ctx)
				defer cancel()
				backend.cancel = cancel
				body, target, status := labelInput("Prepared label "+mode), path, 500
				if mode == "no_op_output_error" {
					body = `{}`
				}
				if mode == "notfound_unknown" {
					target = "/api/labels/9223372036854775807/"
				}
				if mode == "post_commit_cancel" {
					status = 200
				}
				before, writes, transactions := read(second.ID), backend.writes, backend.transactions
				response := client.requestContext(requestCtx, "PATCH", target, body, true)
				if response.Code != status {
					t.Fatal("Label completion outcome", response.Code, response.Body)
				}
				after := read(second.ID)
				if mode == "commit_unknown" || mode == "post_commit_cancel" {
					if after.Name != "Prepared label "+mode || backend.writes != writes+1 || backend.transactions != transactions+1 {
						t.Fatal("confirmed or unknown commit was retried/lost", after.Name)
					}
					if mode == "post_commit_cancel" && (requestCtx.Err() == nil || !strings.Contains(response.Body.String(), after.Name)) {
						t.Fatal("confirmed response was not preserved")
					}
					backend.mode = ""
					if restored := client.request("PATCH", path, labelInput(second.Name), true); restored.Code != 200 {
						t.Fatal("restore completion fixture", restored.Code)
					}
				} else if after.Name != before.Name || backend.writes != writes {
					t.Fatal("failed/no-op completion changed Label")
				}
				backend.mode, backend.cancel = "", nil
			})
		}
	})
	backend.moveID, backend.moveCategory = second.ID, otherCategoryID
	response = client.request("POST", change, url.Values{"name": {"moved during write"}, "csrfmiddlewaretoken": {client.csrf}}.Encode(), false)
	if response.Code != 404 || read(second.ID).CategoryID != categoryID || read(second.ID).Name != second.Name {
		t.Fatal("Admin trusted scope before its transaction", response.Code)
	}
	backend.moveID = 0
	backend.mode = "notfound_unknown"
	if response = client.request("DELETE", "/api/labels/9223372036854775807/", "", true); response.Code != 500 {
		t.Fatal("uncertain rollback hidden as 404", response.Code)
	}
	backend.mode = "commit_unknown"
	before, transactions, writes := count(), backend.transactions, backend.writes
	response = client.request("POST", "/api/labels/", labelInput("uncertain commit"), true)
	if response.Code != 500 || count() != before+1 || backend.transactions != transactions+1 || backend.writes != writes+1 {
		t.Fatal("unknown commit was retried, called rollback or returned success", response.Code)
	}
	backend.mode = ""
	changeOnly := helpdeskHTTP(t, application, runtime, helpdeskDeniedPermissions{helpdesk.ViewLabel})
	changeOnly.cookies, changeOnly.csrf = maps.Clone(client.cookies), client.csrf
	if response := changeOnly.request("GET", "/admin/labels/", "", false); response.Code != 200 {
		t.Fatal("current change authority did not admit the Admin label list", response.Code)
	}
	for _, entry := range []struct {
		method, path string
		permission   auth.Permission
	}{{"GET", "/api/labels/?limit=bad", helpdesk.ViewLabel}, {"POST", "/api/labels/", helpdesk.AddLabel}, {"PUT", path, helpdesk.ChangeLabel}, {"PATCH", path, helpdesk.ChangeLabel}, {"DELETE", path, helpdesk.DeleteLabel}, {"GET", "/admin/labels/", helpdesk.ViewLabel}, {"GET", "/admin/labels/add/", helpdesk.AddLabel}, {"GET", change, helpdesk.ChangeLabel}, {"GET", fmt.Sprintf("/admin/labels/delete/?id=%d", second.ID), helpdesk.DeleteLabel}} {
		blocked := helpdeskDeniedPermissions{entry.permission}
		if entry.path == "/admin/labels/" {
			blocked = append(blocked, helpdesk.ChangeLabel)
		}
		denied := helpdeskHTTP(t, application, runtime, blocked)
		denied.cookies, denied.csrf = maps.Clone(client.cookies), client.csrf
		if response := denied.request("GET", "/admin/", "", false); response.Code != 200 {
			t.Fatal("initialize denied Label session", response.Code)
		}
		beforeQueries, beforeTx := backend.queries, backend.transactions
		beforeWrites := backend.writes
		response = denied.request(entry.method, entry.path, "invalid", entry.method != "GET")
		if entry.method == "GET" && entry.path == change {
			if response.Code != 200 || !strings.Contains(response.Body.String(), `data-admin-view="detail"`) || strings.Contains(response.Body.String(), ` name="name"`) || backend.writes != beforeWrites {
				t.Fatal("view-only Label detail exposed an edit or wrote", response.Code)
			}
			beforeQueries, beforeTx = backend.queries, backend.transactions
			response = denied.request("POST", change, url.Values{"csrfmiddlewaretoken": {denied.csrf}, "name": {"Denied edit"}}.Encode(), false)
		}
		if response.Code != 403 || backend.queries != beforeQueries || backend.transactions != beforeTx {
			t.Fatal("Label permission ran data I/O", entry, response.Code)
		}
	}
	csrf := client.csrf
	client.csrf = "invalid"
	beforeTx := backend.transactions
	for _, method := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		target := path
		if method == "POST" {
			target = "/api/labels/"
		}
		response = client.request(method, target, labelInput("denied"), true)
		if response.Code != 403 || backend.transactions != beforeTx {
			t.Fatal("Label CSRF reached transaction", method, response.Code)
		}
	}
	client.csrf = csrf
	anonymous := helpdeskHTTP(t, application, runtime, auth.PrincipalAuthorizer{})
	beforeQueries, beforeTx := backend.queries, backend.transactions
	for _, method := range []string{"GET", "POST"} {
		response = anonymous.request(method, "/api/labels/", "invalid", method == "POST")
		if response.Code != 403 || backend.queries != beforeQueries || backend.transactions != beforeTx {
			t.Fatal("anonymous Label request reached storage", method, response.Code)
		}
	}
	missingApplication, err := helpdesk.New(backend, 9223372036854775807)
	if err != nil {
		t.Fatal(err)
	}
	missing := helpdeskHTTP(t, missingApplication, runtime, auth.PrincipalAuthorizer{})
	missing.cookies, missing.csrf = maps.Clone(client.cookies), client.csrf
	if response = missing.request("GET", "/admin/", "", false); response.Code != 200 {
		t.Fatal("initialize missing-scope session")
	}
	checks, missingWrites := backend.checks, backend.writes
	response = missing.request("POST", "/api/labels/", labelInput("missing category"), true)
	if response.Code != 404 || backend.checks != checks || backend.writes != missingWrites {
		t.Fatal("missing Category reached label uniqueness or insert", response.Code)
	}
	form = url.Values{"name": {"Admin created label"}, "category": {fmt.Sprint(otherCategoryID)}, "csrfmiddlewaretoken": {client.csrf}}
	beforeTx = backend.transactions
	response = client.request("POST", "/admin/labels/add/", form.Encode(), false)
	if response.Code != 400 || backend.transactions != beforeTx {
		t.Fatal("Admin accepted undeclared ownership field", response.Code)
	}
	form.Del("category")
	response = client.request("POST", "/admin/labels/add/", form.Encode(), false)
	if response.Code != 302 {
		t.Fatal("Admin Label create", response.Code, response.Body)
	}
	rows, err := models.LabelObjects.Using(runtime).Filter(models.LabelFields.Name.Exact("Admin created label")).OrderBy(models.LabelFields.ID.Asc()).All(ctx)
	if err != nil || len(rows) != 1 || rows[0].CategoryID != categoryID {
		t.Fatal("Admin accepted client category", rows, err)
	}
	form.Set("name", "Admin renamed label")
	response = client.request("POST", fmt.Sprintf("/admin/labels/change/?id=%d", rows[0].ID), form.Encode(), false)
	if response.Code != 302 {
		t.Fatal("Admin Label update", response.Code, response.Body)
	}
	reopened, err := open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	durable, found, readErr := models.LabelObjects.Using(reopened).Filter(models.LabelFields.ID.Exact(rows[0].ID)).OrderBy(models.LabelFields.ID.Asc()).First(ctx)
	closeErr := reopened.Close()
	if readErr != nil || closeErr != nil || !found || durable.Name != "Admin renamed label" || durable.CategoryID != categoryID {
		t.Fatal("Label edit not durable", durable, readErr, closeErr)
	}
	response = client.request("POST", fmt.Sprintf("/admin/labels/delete/?id=%d", rows[0].ID), url.Values{"confirm": {"yes"}, "csrfmiddlewaretoken": {client.csrf}}.Encode(), false)
	if response.Code != 302 {
		t.Fatal("Admin Label delete", response.Code)
	}
	response = client.request("DELETE", path, "", true)
	if response.Code != 204 {
		t.Fatal("API Label delete", response.Code)
	}
	assertHelpdeskResponseDocumented(t, client.document, "DELETE", "/api/labels/{id}/", response)
	if response = client.request("GET", path, "", false); response.Code != 404 {
		t.Fatal("deleted Label still visible")
	}
	if backend.checks == 0 || backend.writes == 0 || !reflect.DeepEqual(baseline, readUniqueTicket(t, ctx, runtime, ticketID)) || read(foreign.ID).Name != foreign.Name {
		t.Fatal("Label operations missed native paths or changed related data")
	}
}

type labelObservedBody struct {
	io.Reader
	reads int
}

func (body *labelObservedBody) Read(data []byte) (int, error) {
	body.reads++
	return body.Reader.Read(data)
}
func (*labelObservedBody) Close() error { return nil }
