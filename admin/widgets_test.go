package admin

import (
	"context"
	"errors"
	"github.com/a-h/templ"
	"github.com/progresshans/godj/admin/internal/widgetfixture"
	"github.com/progresshans/godj/i18n"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/forms"
	formmodel "github.com/progresshans/godj/forms/model"
	"github.com/progresshans/godj/validation"
)

func textWidgetTestConfig() WidgetConfig {
	return WidgetConfig{Entries: []WidgetControl{{Name: "text_control", Widget: forms.TextInput, Render: func(f FieldView) templ.Component {
		return widgetfixture.Text(f.Name, f.ControlID, f.Value, f.ErrorID, f.ReadOnly, f.Required, f.Invalid)
	}}}}
}
func fileWidgetTestConfig() WidgetConfig {
	return WidgetConfig{Entries: []WidgetControl{{Name: "file_control", Widget: forms.ClearableFileInput, Render: func(f FieldView) templ.Component {
		return widgetfixture.File(f.Name, f.ControlID, f.ErrorID, f.ReadOnly, f.Required, f.Invalid)
	}}}}
}
func TestAdminWidgetStartupRejectsInvalidDefinitionsAndEveryUnresolvedSurface(t *testing.T) {
	base := siteTestRegistry(t, newSiteModelState())
	paths, err := SiteAllowedNextPaths(base, "/admin")
	if err != nil {
		t.Fatal(err)
	}
	runtime, _ := siteTestRuntime(t, base, paths, "/admin/login/", "/admin/", siteTestIdentities(t))
	create := func(registry Registry, widgets WidgetConfig) error {
		_, err := NewSite(SiteConfig{Apps: mustApps(t), Namespace: "godj_conformance", Registry: registry, Auth: runtime, Widgets: widgets})
		return err
	}
	for _, test := range []struct {
		name   string
		change func(*WidgetConfig)
	}{
		{"too_many", func(c *WidgetConfig) { c.Entries = make([]WidgetControl, MaximumWidgetControls+1) }},
		{"invalid_name", func(c *WidgetConfig) { c.Entries[0].Name = "../input" }},
		{"duplicate", func(c *WidgetConfig) { c.Entries = append(c.Entries, c.Entries[0]) }},
		{"unknown_kind", func(c *WidgetConfig) { c.Entries[0].Widget = forms.Widget(255) }},
		{"password", func(c *WidgetConfig) { c.Entries[0].Widget = forms.PasswordInput }},
		{"hidden", func(c *WidgetConfig) { c.Entries[0].Widget = forms.HiddenInput }},
		{"missing_renderer", func(c *WidgetConfig) { c.Entries[0].Render = nil }},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := textWidgetTestConfig()
			test.change(&config)
			if err := create(base, config); err == nil {
				t.Fatal("invalid widget published routes")
			}
		})
	}
	field, err := forms.CharField("title", forms.WithWidgetControl("text_control"))
	if err != nil {
		t.Fatal(err)
	}
	form, err := forms.NewSpec([]forms.Field{field})
	if err != nil {
		t.Fatal(err)
	}
	for _, surface := range []string{"form", "create_form", "command", "collection_command", "inline", "collection_set"} {
		t.Run(surface, func(t *testing.T) {
			registry := base
			registry.models = append([]registeredModel(nil), base.models...)
			model := &registry.models[0]
			switch surface {
			case "form":
				model.form = form
			case "create_form":
				model.createForm = form
			case "command":
				model.commands = []registeredCommand{{name: "command", form: form}}
			case "collection_command":
				model.collectionCommands = []registeredCollectionCommand{{name: "command", form: form}}
			case "inline":
				model.inlines = []Inline{{prefix: "children", fields: form.Fields()}}
			case "collection_set":
				model.collectionFormSets = []CollectionFormSet{{name: "batch", fields: form.Fields()}}
			}
			if err := create(registry, WidgetConfig{}); errorCode(err) != "missing_or_incompatible" {
				t.Fatal("unresolved widget escaped startup", err)
			}
			config := textWidgetTestConfig()
			config.Entries[0].Widget = forms.Textarea
			if err := create(registry, config); errorCode(err) != "missing_or_incompatible" {
				t.Fatal("native widget mismatch escaped startup", err)
			}
		})
	}
}

func TestAdminWidgetHTTPPreservesRawInputComposedValidationAndStoredPolicy(t *testing.T) {
	config := validRegistryConfig(t)
	config.CreateForm = &FormConfig{Definition: formmodel.Definition{Fields: []string{"title", "published", "summary"}, Overrides: []formmodel.Override{
		formmodel.OverrideField("title", formmodel.WithWidgetControl("text_control"), formmodel.WithStringNormalizer(strings.ToUpper), formmodel.WithValidators(forms.FieldValidatorFunc(func(value forms.Value) validation.Errors {
			text, _ := value.AsString()
			if strings.Contains(text, "REJECT") {
				return validation.NewErrors(validation.New("title", "field_rejected"))
			}
			return validation.Errors{}
		}))),
	}, Validators: []forms.CrossValidator{forms.CrossValidatorFunc(func(values forms.Values) validation.Errors {
		if summary, _ := values.String("summary"); summary == "cross" {
			return validation.NewErrors(validation.New(validation.NonField, "cross_rejected"))
		}
		return validation.Errors{}
	})}, PostClean: formmodel.PostClean{Clean: func(values forms.Values) (forms.Values, validation.Errors) {
		if summary, _ := values.String("summary"); summary == "model" {
			return forms.Values{}, validation.NewErrors(validation.New("summary", "model_rejected"))
		}
		return forms.Values{}, validation.Errors{}
	}}}}
	calls := 0
	config.Create = func(_ context.Context, _ auth.Principal, bound formmodel.BoundForm, _ InlineSubmission) (MutationResult, error) {
		calls++
		values, err := bound.Input()
		if err != nil {
			return MutationResult{}, err
		}
		text, _ := values.String("title")
		if text != "SAVED" {
			t.Fatal("widget changed the writer's native cleaned input", text)
		}
		return MutationResult{ID: 4}, nil
	}
	client, _, _ := uploadTestSite(t, config, uploadTestPolicy(t), auth.PrincipalAuthorizer{}, textWidgetTestConfig())
	client.login(t, "admin", "secret", "/admin/")
	page := client.do(http.MethodGet, "/admin/articles/add/", nil)
	if page.Code != 200 || !strings.Contains(page.Body.String(), `data-custom-text`) {
		t.Fatal("custom control absent", page.Code, page.Body.String())
	}
	token := siteCSRFToken(t, page.Body.String())
	for _, scenario := range []struct {
		name, title, summary string
		codes                []string
	}{
		{"field_and_cross", `  reject <img src=x>  `, "cross", []string{"field_rejected", "cross_rejected"}},
		{"field_and_model", `reject <script>`, "model", []string{"field_rejected", "model_rejected"}},
		{"model", `  valid <img src=x>  `, "model", []string{"model_rejected"}},
		{"required", "", "", []string{"required"}},
		{"ir_length", strings.Repeat("x", 201), "", []string{"max_length"}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			response := client.do(http.MethodPost, "/admin/articles/add/", url.Values{"csrfmiddlewaretoken": {token}, "title": {scenario.title}, "summary": {scenario.summary}})
			if response.Code != 200 || calls != 0 {
				t.Fatal("invalid extension input reached the writer", response.Code, calls, response.Body.String())
			}
			body := response.Body.String()
			for _, code := range scenario.codes {
				if !strings.Contains(body, `data-error-code="`+code+`"`) {
					t.Fatal("composed diagnostic missing", code, body)
				}
			}
			if strings.Contains(body, "<img") || strings.Contains(body, "<script>") || !strings.Contains(body, `data-custom-text`) {
				t.Fatal("raw HTML or missing custom redisplay", body)
			}
			if strings.Contains(scenario.title, "reject") && (!strings.Contains(body, `aria-invalid="true" aria-describedby="title-errors"`) || !strings.Contains(body, `id="title-errors"`) || !strings.Contains(body, "reject &lt;")) {
				t.Fatal("widget lost raw spelling, spacing or accessible diagnostics", body)
			}
		})
	}
	response := client.do(http.MethodPost, "/admin/articles/add/", url.Values{"csrfmiddlewaretoken": {token}, "title": {"  saved  "}, "summary": {""}})
	if response.Code != 302 || calls != 1 {
		t.Fatal("valid native input did not reach explicit writer", response.Code, calls, response.Body.String())
	}
	t.Run("response_limit", func(t *testing.T) {
		oversized := textWidgetTestConfig()
		oversized.Entries[0].Render = func(f FieldView) templ.Component {
			return widgetfixture.Text(f.Name, f.ControlID, strings.Repeat("z", 1<<20), f.ErrorID, f.ReadOnly, f.Required, f.Invalid)
		}
		limited, _, _ := uploadTestSite(t, config, uploadTestPolicy(t), auth.PrincipalAuthorizer{}, oversized)
		limited.login(t, "admin", "secret", "/admin/")
		res := limited.do(http.MethodGet, "/admin/articles/add/", nil)
		if res.Code != http.StatusInternalServerError || strings.Contains(res.Body.String(), "data-custom-text") {
			t.Fatalf("oversized control published %d, %d bytes", res.Code, res.Body.Len())
		}
	})
}

func TestAdminWidgetSnapshotsAndContextsRetainReadOnlyAndBoundedRendering(t *testing.T) {
	config := textWidgetTestConfig()
	registry, err := prepareWidgets(config, Registry{})
	if err != nil {
		t.Fatal(err)
	}
	config.Entries[0].Render = func(FieldView) templ.Component {
		return widgetfixture.Text("caller-mutated", "", "", "", false, false, false)
	}
	field, err := forms.CharField("title", forms.WithWidgetControl("text_control"))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := forms.NewSpec([]forms.Field{field})
	if err != nil {
		t.Fatal(err)
	}
	policy := forms.DefaultSetConfig()
	policy.Prefix, policy.ReadOnlyInitial = "rows", true
	setSpec, err := forms.NewSetSpec(spec, policy)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := setSpec.Bind(t.Context(), forms.NewData(map[string][]string{"rows-TOTAL_FORMS": {"2"}, "rows-INITIAL_FORMS": {"1"}, "rows-0-title": {"forged-secret"}, "rows-1-title": {"raw <new>"}}), []map[string]forms.Value{{"title": forms.String("stored <title>")}})
	if err != nil {
		t.Fatal(err)
	}
	for index, row := range rows.Forms() {
		value := formSetRowContext(i18n.Messages{}, row, "id", forms.Integer(11), true, 3, false)
		var output strings.Builder
		if err := adminField(value.Fields[0], registry).Render(t.Context(), &output); err != nil {
			t.Fatal(err)
		}
		html := output.String()
		if !strings.Contains(html, `data-custom-text`) || strings.Contains(html, "forged-secret") || strings.Contains(html, "caller-mutated") || strings.Contains(html, "private principal") {
			t.Fatal("widget context leaked or retained caller state", html)
		}
		if index == 0 && (!strings.Contains(html, ` disabled`) || !strings.Contains(html, "stored &lt;title&gt;")) {
			t.Fatal("readonly context used submitted input", html)
		}
		if index == 1 && (strings.Contains(html, ` disabled`) || !strings.Contains(html, "raw &lt;new&gt;")) {
			t.Fatal("new row did not retain its input", html)
		}
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	var output strings.Builder
	if err := adminField(FieldView{}, registry).Render(cancelled, &output); !errors.Is(err, context.Canceled) || output.Len() != 0 {
		t.Fatalf("cancelled control published %d bytes: %v", output.Len(), err)
	}
	if err := registry.control(FieldView{WidgetControl: "text_control", WidgetKind: forms.PasswordInput}).Render(t.Context(), &output); err == nil || output.Len() != 0 {
		t.Fatal("unexpected widget kind published content")
	}
}
