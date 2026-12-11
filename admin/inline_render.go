package admin

import (
	"net/url"
	"strconv"

	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/validation"
)

func inlineContext(messages i18n.Messages, submission InlineSubmission) []inlineGroupView {
	groups := make([]inlineGroupView, 0, len(submission.entries))
	for _, entry := range submission.entries {
		rows := make([]inlineRowView, 0, entry.set.TotalForms())
		for _, row := range entry.set.Forms() {
			value := inlineRowContext(messages, entry, row, entry.identities[row.Index()], entry.revisions[row.Index()])
			rows = append(rows, value)
		}
		failures := validation.Join(entry.set.NonFormErrors(), entry.set.Management().Errors())
		errors := violationValues(messages, forms.Field{}, failures)
		var empty []inlineRowView
		if entry.empty != nil {
			prototype := inlineRowContext(messages, entry, *entry.empty, forms.Null(), 0)
			empty = []inlineRowView{prototype}
		}
		value := inlineGroupView{
			Prefix:  entry.definition.prefix,
			Label:   entry.definition.label,
			Total:   strconv.FormatInt(int64(entry.set.TotalForms()), 10),
			Initial: strconv.FormatInt(int64(entry.set.InitialForms()), 10),
			Rows:    rows,
			Errors:  errors,
			CanAdd:  entry.empty != nil,
			Empty:   empty,
			Minimum: strconv.FormatInt(int64(entry.policy.MinForms), 10),
			Maximum: strconv.FormatInt(int64(min(entry.policy.MaxForms, entry.policy.AbsoluteMax)), 10),
		}
		groups = append(groups, value)
	}
	return groups
}

func inlineRowContext(messages i18n.Messages, entry inlineBound, row forms.SetForm, identityValue forms.Value, revisionValue int64) inlineRowView {
	return formSetRowContext(messages, row, entry.definition.primary, identityValue, entry.definition.revision != "", revisionValue, entry.access.Add && (row.Index() < 0 || row.Index() >= entry.set.InitialForms()), entry.choiceViews[row.Index()])
}

func formSetRowContext(messages i18n.Messages, row forms.SetForm, primary string, identityValue forms.Value, hasRevision bool, revisionValue int64, canRemove bool, views ...map[string]choiceFieldView) inlineRowView {
	index, number := "__prefix__", "__prefix__"
	if row.Index() >= 0 {
		index = strconv.Itoa(row.Index())
		number = strconv.Itoa(row.Index() + 1)
	}
	var fields []forms.Field
	var orderField, deleteField forms.Field
	for _, field := range row.Fields() {
		switch field.Name() {
		case "ORDER":
			orderField = field
		case "DELETE":
			deleteField = field
		default:
			fields = append(fields, field)
		}
	}
	submitted := url.Values{}
	for _, field := range fields {
		if values, present := row.Form().Submitted().Get(field.Name()); present {
			submitted[field.Name()] = values
		}
	}
	values := formFieldContext(messages, fields, row.Form(), submitted, row.Prefix()+"-", false, views...)
	identity := ""
	if key, present := identityValue.AsInteger(); present {
		identity = strconv.FormatInt(key, 10)
	}
	revision := ""
	if revisionValue != 0 {
		revision = strconv.FormatInt(revisionValue, 10)
	}
	order := ""
	if row.Form().Bound() {
		if raw, present := row.Form().Submitted().Get("ORDER"); present && len(raw) > 0 {
			order = safeDisplayText(raw[0])
		}
	} else if number, present := row.Form().Initial().Integer("ORDER"); present {
		order = strconv.FormatInt(number, 10)
	}
	rowErrors := row.Form().Errors()
	errors := violationValues(messages, forms.Field{}, rowErrors.ByField(validation.NonField))
	errors = append(errors, violationValues(messages, orderField, rowErrors.ByField("ORDER"))...)
	errors = append(errors, violationValues(messages, deleteField, rowErrors.ByField("DELETE"))...)
	identityName := ""
	if primary != "" {
		identityName = row.Prefix() + "-" + primary
	}
	value := inlineRowView{
		Index:        index,
		Number:       number,
		Prefix:       row.Prefix(),
		IdentityName: identityName,
		Identity:     identity,
		HasRevision:  hasRevision,
		Revision:     revision,
		ReadOnly:     row.Form().ReadOnly(),
		Fields:       values,
		Errors:       errors,
		CanRemove:    canRemove,
		CanOrder:     orderField.Name() != "",
		Order:        order,
		CanDelete:    deleteField.Name() != "",
		Deleted:      row.DeletionRequested(),
	}
	return value
}

func (context *formSections) addInlines(messages i18n.Messages, submission InlineSubmission) {
	context.Inlines = inlineContext(messages, submission)
	for _, entry := range submission.entries {
		if entry.access.Add || entry.access.Change {
			for _, field := range entry.definition.fields {
				if field.AcceptsUpload() {
					context.Multipart = true
				}
			}
		}
	}
}
