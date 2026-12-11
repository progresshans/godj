package godj

import (
	"context"
	"testing"

	"github.com/progresshans/godj/conformance/internal/protocol"
)

func TestTemplateFormScenarioHandlerObservesPhaseDContracts(t *testing.T) {
	tests := []struct {
		id       string
		scenario string
		phase    protocol.Phase
		dbState  bool
		metrics  map[string]string
	}{

		{id: "FRM-001", scenario: "django.template_form.unbound_and_bound_empty", phase: protocol.PhaseEvaluation, metrics: map[string]string{"forms_bound": "1", "forms_constructed": "2"}},
		{id: "FRM-002", scenario: "django.template_form.valid_article_clean", phase: protocol.PhaseEvaluation, metrics: map[string]string{"cleaned_fields": "3", "validation_errors": "0"}},
		{id: "FRM-003", scenario: "django.template_form.field_error_codes", phase: protocol.PhaseEvaluation, metrics: map[string]string{"cases": "3", "valid_cases": "0"}},
		{id: "FRM-004", scenario: "django.template_form.cross_field_validation", phase: protocol.PhaseEvaluation, metrics: map[string]string{"cross_field_validators": "1", "validation_errors": "2"}},
		{id: "FRM-005", scenario: "django.template_form.model_form_write_boundary", phase: protocol.PhaseCommit, dbState: true, metrics: map[string]string{"create_writes": "1", "invalid_writes": "0", "update_writes": "1"}},
	}

	for _, test := range tests {
		t.Run(test.id, func(t *testing.T) {
			handler, ok := templateFormScenarioHandler(test.scenario)
			if !ok || handler == nil {
				t.Fatalf("templateFormScenarioHandler(%q) = %#v, %v", test.scenario, handler, ok)
			}
			observation, err := handler(context.Background(), protocol.Contract{
				ID:       test.id,
				Scenario: test.scenario,
				Phase:    test.phase,
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := observation.Validate(); err != nil {
				t.Fatalf("observation validation: %v", err)
			}
			if observation.ID != test.id || observation.Status != protocol.StatusObserved || observation.Phase != test.phase {
				t.Fatalf("observation identity = %#v", observation)
			}
			if observation.Result == nil || observation.Error != nil || observation.Metrics == nil {
				t.Fatalf("observation dimensions = result %v error %v metrics %v", observation.Result != nil, observation.Error != nil, observation.Metrics != nil)
			}
			if got := observation.DBState != nil; got != test.dbState {
				t.Fatalf("db_state present = %v, want %v", got, test.dbState)
			}
			for name, want := range test.metrics {
				metric := testObjectField(t, *observation.Metrics, name)
				if metric.Type != protocol.ValueInt || metric.Text == nil || *metric.Text != want {
					t.Fatalf("metric %q = %#v, want int %q", name, metric, want)
				}
			}
		})
	}
}

func TestTemplateFormScenarioHandlerRejectsUnknownScenario(t *testing.T) {
	if handler, ok := templateFormScenarioHandler("django.template_form.scalar_and_missing.extra"); ok || handler != nil {
		t.Fatalf("near-miss handler = %#v, %v", handler, ok)
	}
}

func TestTemplateFormModelFormWriteBoundaryObservesExactRows(t *testing.T) {
	handler, ok := templateFormScenarioHandler("django.template_form.model_form_write_boundary")
	if !ok {
		t.Fatal("model form write scenario is not registered")
	}
	observation, err := handler(context.Background(), protocol.Contract{ID: "FRM-005"})
	if err != nil {
		t.Fatal(err)
	}
	before := testObjectField(t, *observation.DBState, "before")
	after := testObjectField(t, *observation.DBState, "after")
	if before.Type != protocol.ValueList || len(before.Items) != 4 {
		t.Fatalf("before rows = %#v, want 4", before)
	}
	if after.Type != protocol.ValueList || len(after.Items) != 5 {
		t.Fatalf("after rows = %#v, want 5", after)
	}
	updated := after.Items[0]
	if got := testObjectField(t, updated, "title"); got.Type != protocol.ValueString || got.Text == nil || *got.Text != "Updated" {
		t.Fatalf("updated title = %#v", got)
	}
	created := after.Items[4]
	if got := testObjectField(t, created, "title"); got.Type != protocol.ValueString || got.Text == nil || *got.Text != "Created" {
		t.Fatalf("created title = %#v", got)
	}
}
