package admin

import (
	"net/url"
	"strconv"

	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/validation"
)

func inlineContext(submission InlineSubmission) []inlineGroupView {
	groups := make([]inlineGroupView, 0, len(submission.entries))
	for _, entry := range submission.entries {
		rows := make([]inlineRowView, 0, entry.set.TotalForms())
		for _, row := range entry.set.Forms() {
			value := inlineRowContext(entry, row, entry.identities[row.Index()], entry.revisions[row.Index()])
			rows = append(rows, value)
		}
		failures := validation.Join(entry.set.NonFormErrors(), entry.set.Management().Errors())
		errors := violationValues(failures)
		var empty []inlineRowView
		if entry.empty != nil {
			prototype := inlineRowContext(entry, *entry.empty, forms.Null(), 0)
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

func inlineRowContext(entry inlineBound, row forms.SetForm, identityValue forms.Value, revisionValue int64) inlineRowView {
	return formSetRowContext(row, entry.definition.primary, identityValue, entry.definition.revision != "", revisionValue, entry.access.Add && (row.Index() < 0 || row.Index() >= entry.set.InitialForms()), entry.choiceViews[row.Index()])
}

func formSetRowContext(row forms.SetForm, primary string, identityValue forms.Value, hasRevision bool, revisionValue int64, canRemove bool, views ...map[string]choiceFieldView) inlineRowView {
	index, number := "__prefix__", "__prefix__"
	if row.Index() >= 0 {
		index = strconv.Itoa(row.Index())
		number = strconv.Itoa(row.Index() + 1)
	}
	var fields []forms.Field
	canOrder, canDelete := false, false
	for _, field := range row.Fields() {
		switch field.Name() {
		case "ORDER":
			canOrder = true
		case "DELETE":
			canDelete = true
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
	values := formFieldContext(fields, row.Form(), submitted, row.Prefix()+"-", false, views...)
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
	failures := validation.Join(row.Form().Errors().ByField(validation.NonField), row.Form().Errors().ByField("ORDER"), row.Form().Errors().ByField("DELETE"))
	errors := violationValues(failures)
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
		CanOrder:     canOrder,
		Order:        order,
		CanDelete:    canDelete,
		Deleted:      row.DeletionRequested(),
	}
	return value
}

func (context *formSections) addInlines(submission InlineSubmission) {
	context.Inlines = inlineContext(submission)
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
