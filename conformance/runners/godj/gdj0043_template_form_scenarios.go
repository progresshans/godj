package godj

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/progresshans/godj/conformance/internal/protocol"
	"github.com/progresshans/godj/db/sqlite"
	"github.com/progresshans/godj/examples/article/models"
	"github.com/progresshans/godj/forms"
	formmodel "github.com/progresshans/godj/forms/model"
	"github.com/progresshans/godj/validation"
)

type templateFormScenario func(context.Context, string) (protocol.Observation, error)

var templateFormScenarioRegistry = map[string]templateFormScenario{

	"django.template_form.unbound_and_bound_empty":   templateFormUnboundAndBoundEmpty,
	"django.template_form.valid_article_clean":       templateFormValidArticleClean,
	"django.template_form.field_error_codes":         templateFormFieldErrorCodes,
	"django.template_form.cross_field_validation":    templateFormCrossFieldValidation,
	"django.template_form.model_form_write_boundary": templateFormModelFormWriteBoundary,
}

// templateFormScenarioHandler is the exact Phase D registry boundary for
// the five active form contracts FRM-001..005. The shared runner owns whether and when this
// lane is published; this file only provides fail-closed scenario dispatch.
func templateFormScenarioHandler(scenario string) (scenarioHandler, bool) {
	run, ok := templateFormScenarioRegistry[scenario]
	if !ok {
		return nil, false
	}
	return func(ctx context.Context, contract protocol.Contract) (protocol.Observation, error) {
		return run(ctx, contract.ID)
	}, true
}

func templateFormUnboundAndBoundEmpty(_ context.Context, contractID string) (protocol.Observation, error) {
	spec, err := templateFormArticleValidationSpec()
	if err != nil {
		return protocol.Observation{}, err
	}
	unbound, err := spec.Unbound(nil)
	if err != nil {
		return protocol.Observation{}, fmt.Errorf("construct unbound Article form: %w", err)
	}
	bound, err := spec.Bind(context.Background(), forms.NewData(map[string][]string{}), nil)
	if err != nil {
		return protocol.Observation{}, fmt.Errorf("bind empty Article form: %w", err)
	}
	result := protocol.Object(map[string]protocol.Value{
		"bound_empty": protocol.Object(map[string]protocol.Value{
			"errors":   templateFormErrors(bound.Errors()),
			"is_bound": protocol.Boolean(bound.Bound()),
			"valid":    protocol.Boolean(bound.Valid()),
		}),
		"unbound": protocol.Object(map[string]protocol.Value{
			"errors":         templateFormErrors(unbound.Errors()),
			"is_bound":       protocol.Boolean(unbound.Bound()),
			"valid_property": protocol.Boolean(unbound.Valid()),
		}),
	})
	metrics := protocol.Object(map[string]protocol.Value{
		"forms_bound":       protocol.Integer(strconv.Itoa(boolInteger(bound.Bound()))),
		"forms_constructed": protocol.Integer("2"),
	})
	return templateFormObservation(contractID, protocol.PhaseEvaluation, result, metrics), nil
}

func templateFormValidArticleClean(_ context.Context, contractID string) (protocol.Observation, error) {
	spec, err := templateFormArticleValidationSpec()
	if err != nil {
		return protocol.Observation{}, err
	}
	form, err := spec.Bind(context.Background(), forms.NewData(map[string][]string{
		"title":     {"  Clean title  "},
		"published": {""},
		"summary":   {""},
	}), nil)
	if err != nil {
		return protocol.Observation{}, fmt.Errorf("bind valid Article form: %w", err)
	}
	if !form.Valid() {
		return protocol.Observation{}, fmt.Errorf("valid Article fixture returned errors: %v", templateFormErrorSummary(form.Errors()))
	}
	cleaned, order, err := templateFormCleanedValue(form.Cleaned())
	if err != nil {
		return protocol.Observation{}, err
	}
	result := protocol.Object(map[string]protocol.Value{
		"cleaned":       cleaned,
		"cleaned_order": stringListValue(order),
		"valid":         protocol.Boolean(form.Valid()),
	})
	metrics := protocol.Object(map[string]protocol.Value{
		"cleaned_fields":    protocol.Integer(strconv.Itoa(len(order))),
		"validation_errors": protocol.Integer(strconv.Itoa(form.Errors().Len())),
	})
	return templateFormObservation(contractID, protocol.PhaseEvaluation, result, metrics), nil
}

func templateFormFieldErrorCodes(_ context.Context, contractID string) (protocol.Observation, error) {
	spec, err := templateFormArticleValidationSpec()
	if err != nil {
		return protocol.Observation{}, err
	}
	tests := []struct {
		name  string
		title string
	}{
		{name: "required", title: ""},
		{name: "max_length", title: strings.Repeat("x", 201)},
		{name: "nul", title: "ok\x00bad"},
	}
	cases := make([]protocol.Value, 0, len(tests))
	validCases := 0
	for _, test := range tests {
		form, err := spec.Bind(context.Background(), forms.NewData(map[string][]string{
			"title":     {test.title},
			"published": {""},
			"summary":   {""},
		}), nil)
		if err != nil {
			return protocol.Observation{}, fmt.Errorf("bind %s Article form: %w", test.name, err)
		}
		if form.Valid() {
			validCases++
		}
		cases = append(cases, protocol.Object(map[string]protocol.Value{
			"case":   protocol.String(test.name),
			"errors": templateFormErrors(form.Errors()),
			"valid":  protocol.Boolean(form.Valid()),
		}))
	}
	result := protocol.Object(map[string]protocol.Value{"cases": protocol.List(cases...)})
	metrics := protocol.Object(map[string]protocol.Value{
		"cases":       protocol.Integer(strconv.Itoa(len(cases))),
		"valid_cases": protocol.Integer(strconv.Itoa(validCases)),
	})
	return templateFormObservation(contractID, protocol.PhaseEvaluation, result, metrics), nil
}

func templateFormCrossFieldValidation(_ context.Context, contractID string) (protocol.Observation, error) {
	spec, err := templateFormArticleValidationSpec()
	if err != nil {
		return protocol.Observation{}, err
	}
	form, err := spec.Bind(context.Background(), forms.NewData(map[string][]string{
		"title":     {strings.Repeat("x", 201)},
		"published": {"on"},
		"summary":   {""},
	}), nil)
	if err != nil {
		return protocol.Observation{}, fmt.Errorf("bind cross-field Article form: %w", err)
	}
	cleanedFields := templateFormValueNames(form.Cleaned())
	_, titlePresent := form.Cleaned().Get("title")
	result := protocol.Object(map[string]protocol.Value{
		"changed_fields":         stringListValue(form.Changed()),
		"cleaned_fields":         stringListValue(cleanedFields),
		"errors":                 templateFormErrors(form.Errors()),
		"invalid_title_excluded": protocol.Boolean(!titlePresent),
		"valid":                  protocol.Boolean(form.Valid()),
	})
	metrics := protocol.Object(map[string]protocol.Value{
		"cross_field_validators": protocol.Integer("1"),
		"validation_errors":      protocol.Integer(strconv.Itoa(form.Errors().Len())),
	})
	return templateFormObservation(contractID, protocol.PhaseEvaluation, result, metrics), nil
}

func templateFormModelFormWriteBoundary(ctx context.Context, contractID string) (protocol.Observation, error) {
	return withArticleDatabase(ctx, contractID, func(ctx context.Context, backend *sqlite.Backend) (protocol.Observation, error) {
		before, err := templateFormArticleRows(ctx, backend)
		if err != nil {
			return protocol.Observation{}, err
		}
		spec, err := formmodel.NewSpecForFields((models.ArticleDescriptor{}).Metadata(), []string{"title", "published", "summary"})
		if err != nil {
			return protocol.Observation{}, fmt.Errorf("project Article model form: %w", err)
		}
		recorder := &statementRecorder{}

		invalid, err := spec.Bind(ctx, forms.NewData(map[string][]string{
			"title":     {""},
			"published": {"on"},
			"summary":   {"invalid"},
		}), nil)
		if err != nil {
			return protocol.Observation{}, fmt.Errorf("bind invalid Article model form: %w", err)
		}
		invalidBefore := len(recorder.snapshot())
		if invalid.Valid() {
			return protocol.Observation{}, errors.New("invalid Article model form unexpectedly valid")
		}
		// Invalid forms do not cross the explicit typed persistence adapter.
		invalidWrites := len(recorder.snapshot()) - invalidBefore

		createdForm, err := spec.Bind(ctx, forms.NewData(map[string][]string{
			"title":     {"Created"},
			"published": {"on"},
			"summary":   {"Summary"},
		}), nil)
		if err != nil {
			return protocol.Observation{}, fmt.Errorf("bind create Article model form: %w", err)
		}
		if !createdForm.Valid() {
			return protocol.Observation{}, fmt.Errorf("create Article model form errors: %v", templateFormErrorSummary(createdForm.Errors()))
		}
		createInput, err := templateFormArticleCreate(createdForm.Cleaned())
		if err != nil {
			return protocol.Observation{}, err
		}
		createBefore := len(recorder.snapshot())
		created, err := models.ArticleObjects.Create(ctx, observedMutator(backend, recorder), createInput)
		if err != nil {
			return protocol.Observation{}, fmt.Errorf("persist create Article model form: %w", err)
		}
		createWrites := len(recorder.snapshot()) - createBefore

		current, err := loadArticle(ctx, backend, 1)
		if err != nil {
			return protocol.Observation{}, err
		}
		updatedForm, err := spec.Bind(ctx, forms.NewData(map[string][]string{
			"title":     {"Updated"},
			"published": {""},
			"summary":   {"Changed"},
		}), templateFormArticleInitial(current))
		if err != nil {
			return protocol.Observation{}, fmt.Errorf("bind update Article model form: %w", err)
		}
		if !updatedForm.Valid() {
			return protocol.Observation{}, fmt.Errorf("update Article model form errors: %v", templateFormErrorSummary(updatedForm.Errors()))
		}
		patch, err := templateFormArticlePatch(updatedForm.Cleaned())
		if err != nil {
			return protocol.Observation{}, err
		}
		updateBefore := len(recorder.snapshot())
		updated, err := models.ArticleObjects.Patch(ctx, observedMutator(backend, recorder), current, patch)
		if err != nil {
			return protocol.Observation{}, fmt.Errorf("persist update Article model form: %w", err)
		}
		updateWrites := len(recorder.snapshot()) - updateBefore

		after, err := templateFormArticleRows(ctx, backend)
		if err != nil {
			return protocol.Observation{}, err
		}
		result := protocol.Object(map[string]protocol.Value{
			"create": protocol.Object(map[string]protocol.Value{
				"changed_fields": stringListValue(createdForm.Changed()),
				"primary_key":    primaryKeyValue(created.ID),
			}),
			"invalid": protocol.Object(map[string]protocol.Value{
				"errors": templateFormErrors(invalid.Errors()),
				"writes": protocol.Integer(strconv.Itoa(invalidWrites)),
			}),
			"update": protocol.Object(map[string]protocol.Value{
				"changed_fields": stringListValue(updatedForm.Changed()),
				"primary_key":    primaryKeyValue(updated.ID),
			}),
		})
		state := protocol.Object(map[string]protocol.Value{
			"after":  articleList(after),
			"before": articleList(before),
		})
		metrics := protocol.Object(map[string]protocol.Value{
			"create_writes":  protocol.Integer(strconv.Itoa(createWrites)),
			"invalid_writes": protocol.Integer(strconv.Itoa(invalidWrites)),
			"update_writes":  protocol.Integer(strconv.Itoa(updateWrites)),
		})
		return protocol.Observation{
			ID:      contractID,
			Status:  protocol.StatusObserved,
			Phase:   protocol.PhaseCommit,
			Result:  valuePointer(result),
			DBState: valuePointer(state),
			Metrics: valuePointer(metrics),
		}, nil
	})
}

func templateFormObservation(contractID string, phase protocol.Phase, result, metrics protocol.Value) protocol.Observation {
	return protocol.Observation{
		ID:      contractID,
		Status:  protocol.StatusObserved,
		Phase:   phase,
		Result:  valuePointer(result),
		Metrics: valuePointer(metrics),
	}
}

func templateFormArticleValidationSpec() (forms.Spec, error) {
	// Match the explicit fields of the independent Django _ArticleForm.
	projected, err := formmodel.NewSpecForFields((models.ArticleDescriptor{}).Metadata(), []string{"title", "published", "summary"})
	if err != nil {
		return forms.Spec{}, fmt.Errorf("project Article validation form: %w", err)
	}
	validator := forms.CrossValidatorFunc(func(values forms.Values) validation.Errors {
		published, _ := values.Boolean("published")
		summary, summaryPresent := values.String("summary")
		if published && (!summaryPresent || summary == "") {
			return validation.NewErrors(validation.New(validation.NonField, "summary_required_when_published"))
		}
		return validation.NewErrors()
	})
	spec, err := forms.NewSpec(projected.Fields(), validator)
	if err != nil {
		return forms.Spec{}, fmt.Errorf("construct Article validation form: %w", err)
	}
	return spec, nil
}

func templateFormErrors(errs validation.Errors) protocol.Value {
	items := errs.All()
	values := make([]protocol.Value, len(items))
	for index, item := range items {
		field := string(item.Field())
		if item.Field() == validation.NonField {
			field = "non_field"
		}
		values[index] = protocol.Object(map[string]protocol.Value{
			"code":  protocol.String(string(item.Code())),
			"field": protocol.String(field),
		})
	}
	return protocol.List(values...)
}

func templateFormErrorSummary(errs validation.Errors) string {
	items := errs.All()
	values := make([]string, len(items))
	for index, item := range items {
		values[index] = fmt.Sprintf("%s:%s", item.Field(), item.Code())
	}
	return strings.Join(values, ",")
}

func templateFormCleanedValue(values forms.Values) (protocol.Value, []string, error) {
	entries := values.All()
	fields := make(map[string]protocol.Value, len(entries))
	order := make([]string, len(entries))
	for index, entry := range entries {
		value, err := templateFormValue(entry.Value())
		if err != nil {
			return protocol.Value{}, nil, fmt.Errorf("cleaned field %q: %w", entry.Name(), err)
		}
		fields[entry.Name()] = value
		order[index] = entry.Name()
	}
	return protocol.Object(fields), order, nil
}

func templateFormValue(value forms.Value) (protocol.Value, error) {
	switch value.Kind() {
	case forms.ValueNull:
		return protocol.Null(), nil
	case forms.ValueString:
		text, ok := value.AsString()
		if !ok {
			return protocol.Value{}, errors.New("string form value has no string payload")
		}
		return protocol.String(text), nil
	case forms.ValueBoolean:
		boolean, ok := value.AsBoolean()
		if !ok {
			return protocol.Value{}, errors.New("boolean form value has no boolean payload")
		}
		return protocol.Boolean(boolean), nil
	default:
		return protocol.Value{}, fmt.Errorf("unsupported form value kind %d", value.Kind())
	}
}

func templateFormValueNames(values forms.Values) []string {
	entries := values.All()
	names := make([]string, len(entries))
	for index, entry := range entries {
		names[index] = entry.Name()
	}
	return names
}

func stringListValue(values []string) protocol.Value {
	items := make([]protocol.Value, len(values))
	for index, value := range values {
		items[index] = protocol.String(value)
	}
	return protocol.List(items...)
}

func boolInteger(value bool) int {
	if value {
		return 1
	}
	return 0
}

func templateFormArticleCreate(values forms.Values) (models.ArticleCreate, error) {
	title, titlePresent := values.String("title")
	if !titlePresent {
		return models.ArticleCreate{}, errors.New("cleaned create title is absent")
	}
	published, publishedPresent := values.Boolean("published")
	if !publishedPresent {
		return models.ArticleCreate{}, errors.New("cleaned create published is absent")
	}
	input := models.NewArticleCreate(title).WithPublished(published)
	summary, summaryPresent := values.Get("summary")
	if !summaryPresent {
		return models.ArticleCreate{}, errors.New("cleaned create summary is absent")
	}
	if summary.IsNull() {
		return input.WithSummaryNull(), nil
	}
	text, ok := summary.AsString()
	if !ok {
		return models.ArticleCreate{}, errors.New("cleaned create summary is not a string or null")
	}
	return input.WithSummary(text), nil
}

func templateFormArticlePatch(values forms.Values) (models.ArticlePatch, error) {
	title, titlePresent := values.String("title")
	if !titlePresent {
		return models.ArticlePatch{}, errors.New("cleaned update title is absent")
	}
	published, publishedPresent := values.Boolean("published")
	if !publishedPresent {
		return models.ArticlePatch{}, errors.New("cleaned update published is absent")
	}
	patch := (models.ArticlePatch{}).WithTitle(title).WithPublished(published)
	summary, summaryPresent := values.Get("summary")
	if !summaryPresent {
		return models.ArticlePatch{}, errors.New("cleaned update summary is absent")
	}
	if summary.IsNull() {
		return patch.WithSummaryNull(), nil
	}
	text, ok := summary.AsString()
	if !ok {
		return models.ArticlePatch{}, errors.New("cleaned update summary is not a string or null")
	}
	return patch.WithSummary(text), nil
}

func templateFormArticleInitial(article models.Article) map[string]forms.Value {
	summary := forms.Null()
	if article.Summary != nil {
		summary = forms.String(*article.Summary)
	}
	return map[string]forms.Value{
		"title":     forms.String(article.Title),
		"published": forms.Boolean(article.Published),
		"summary":   summary,
	}
}

func templateFormArticleRows(ctx context.Context, backend *sqlite.Backend) ([]models.Article, error) {
	articles, err := models.ArticleObjects.Using(backend).
		OrderBy(models.ArticleFields.ID.Asc()).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read Article model form rows: %w", err)
	}
	return articles, nil
}
