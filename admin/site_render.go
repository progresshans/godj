package admin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"

	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/internal/booleaninput"
	"github.com/progresshans/godj/internal/floatvalue"
	"github.com/progresshans/godj/validation"
)

func (site *Site) listContext(
	ctx context.Context,
	model registeredModel,
	principal auth.Principal,
	page registeredPage,
	pageNumber int,
	search string,
	query url.Values,
	invalidPage bool,
) (*listView, error) {
	canAdd, err := site.modelWriteAllowed(ctx, model, principal, model.addPermissions...)
	if err != nil {
		return nil, err
	}
	canChange, err := site.modelWriteAllowed(ctx, model, principal, model.permissions.Change)
	if err != nil {
		return nil, err
	}
	canDelete, err := site.modelWriteAllowed(ctx, model, principal, model.permissions.Delete)
	if err != nil {
		return nil, err
	}
	fields := model.listFields
	objects := make([]listRowView, len(page.objects))
	for index, object := range page.objects {
		cells := make([]string, len(model.listFields))
		for fieldIndex, field := range model.listFields {
			value, ok := object.Value(field)
			if !ok {
				return nil, &ConfigError{Path: "site.list." + field, Code: "missing_snapshot_value"}
			}
			cells[fieldIndex] = choiceDisplayValue(model.choiceLabels[field], value)
		}
		item := listRowView{
			ID:            strconv.FormatInt(object.id, 10),
			Label:         object.label,
			Cells:         cells,
			ChangeURL:     site.modelPath(model) + "change/?id=" + strconv.FormatInt(object.id, 10),
			DeleteURL:     site.modelPath(model) + "delete/?id=" + strconv.FormatInt(object.id, 10),
			HistoryURL:    site.modelPath(model) + "history/?id=" + strconv.FormatInt(object.id, 10),
			CanChange:     canChange,
			CanViewDetail: !model.readOnly && !canChange,
			CanDelete:     canDelete,
			HasHistory:    model.hasHistory,
		}
		objects[index] = item
	}
	actions := make([]actionView, 0, len(model.actions))
	for _, action := range model.actions {
		allowed, err := site.modelWriteAllowed(ctx, model, principal, action.permissions...)
		if err != nil {
			return nil, err
		}
		if !allowed {
			continue
		}
		item := actionView{
			Name:  action.name,
			Label: action.label,
			Path:  site.modelPath(model) + "action/" + action.name + "/",
		}
		actions = append(actions, item)
	}
	pageCount := listPageCount(page.total, page.limit)
	previousURL, nextURL := "", ""
	if pageNumber > 1 {
		previousURL = listPageURL(site.modelPath(model), search, pageNumber-1)
	}
	if pageNumber < int(^uint(0)>>1) && int64(page.offset)+int64(len(page.objects)) < page.total {
		nextURL = listPageURL(site.modelPath(model), search, pageNumber+1)
	}
	notice := noticeText(query.Get("notice"))
	noticeTag := query.Get("notice")
	if action, ok := model.actionNotice(noticeTag); ok {
		notice = strings.Replace(action.Text, "{count}", query.Get("count"), 1)
		noticeTag = action.Tag
	}
	collectionCommands, err := site.collectionCommandLinks(ctx, principal, model)
	if err != nil {
		return nil, err
	}
	affected := int64(0)
	if query.Get("count") != "" {
		affected, _ = strconv.ParseInt(query.Get("count"), 10, 64)
	}
	return &listView{
		ModelName:          model.model.GoName,
		ListPath:           site.modelPath(model),
		AddPath:            site.modelPath(model) + "add/",
		CanAdd:             canAdd,
		Search:             safeDisplayText(search),
		HasSearch:          len(model.searchFields) != 0,
		Fields:             fields,
		Objects:            objects,
		Actions:            actions,
		HasActions:         len(actions) > 0,
		CollectionCommands: collectionCommands,
		Page:               strconv.FormatInt(int64(pageNumber), 10),
		PageCount:          strconv.FormatInt(pageCount, 10),
		Total:              strconv.FormatInt(page.total, 10),
		PreviousURL:        previousURL,
		HasPrevious:        previousURL != "",
		NextURL:            nextURL,
		HasNext:            nextURL != "",
		Notice:             notice,
		NoticeTag:          noticeTag,
		HasNotice:          notice != "",
		Affected:           strconv.FormatInt(affected, 10),
		InvalidPage:        invalidPage,
	}, nil
}

func (site *Site) modelWriteAllowed(ctx context.Context, model registeredModel, principal auth.Principal, permissions ...auth.Permission) (bool, error) {
	if model.readOnly || len(permissions) == 0 {
		return false, nil
	}
	for _, permission := range model.additionalPermissions {
		allowed, err := site.auth.Authorized(ctx, principal, permission)
		if err != nil || !allowed {
			return false, err
		}
	}
	for _, permission := range permissions {
		allowed, err := site.auth.Authorized(ctx, principal, permission)
		if err != nil || !allowed {
			return false, err
		}
	}
	return true, nil
}

func listPageCount(total int64, limit int) int64 {
	if total <= 0 || limit < 1 {
		return 1
	}
	count := total / int64(limit)
	if total%int64(limit) != 0 {
		count++
	}
	return count
}

func (site *Site) validateNotice(model registeredModel, values url.Values) error {
	notice := values.Get("notice")
	count := values.Get("count")
	signature := values.Get("sig")
	switch notice {
	case "":
		if count != "" || signature != "" {
			return &ConfigError{Path: "request.values.count", Code: "unexpected"}
		}
		return nil
	case "added", "changed", "deleted", "existing":
		if count != "" {
			return &ConfigError{Path: "request.values.count", Code: "unexpected"}
		}
	default:
		if _, ok := model.actionNotice(notice); !ok {
			return &ConfigError{Path: "request.values.notice", Code: "invalid"}
		}
		parsed, err := strconv.Atoi(count)
		if err != nil || parsed < 0 || strconv.Itoa(parsed) != count || parsed > MaximumSelectedIDs {
			return &ConfigError{Path: "request.values.count", Code: "invalid"}
		}
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(signature)
	if err != nil || len(decoded) != sha256.Size || base64.RawURLEncoding.EncodeToString(decoded) != signature ||
		subtle.ConstantTimeCompare(decoded, site.noticeSignature(model, notice, count)) != 1 {
		return &ConfigError{Path: "request.values.sig", Code: "invalid"}
	}
	return nil
}

func (site *Site) signedNoticeLocation(model registeredModel, notice, count string) string {
	query := make(url.Values)
	query.Set("notice", notice)
	if count != "" {
		query.Set("count", count)
	}
	query.Set("sig", base64.RawURLEncoding.EncodeToString(site.noticeSignature(model, notice, count)))
	return site.modelPath(model) + "?" + query.Encode()
}

func (site *Site) noticeSignature(model registeredModel, notice, count string) []byte {
	mac := hmac.New(sha256.New, site.noticeKey[:])
	_, _ = mac.Write([]byte(model.appLabel))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(model.model.Name))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(notice))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(count))
	return mac.Sum(nil)
}

func noticeText(notice string) string {
	switch notice {
	case "added":
		return "Object added."
	case "existing":
		return "Existing object reused."
	case "changed":
		return "Object changed."
	case "deleted":
		return "Object deleted."
	default:
		return ""
	}
}

func listPageURL(base, search string, page int) string {
	query := make(url.Values)
	if search != "" {
		query.Set("q", search)
	}
	if page > 1 {
		query.Set("p", strconv.Itoa(page))
	}
	if len(query) == 0 {
		return base
	}
	return base + "?" + query.Encode()
}

func (site *Site) formContext(
	model registeredModel,
	title, action, submit string,
	form forms.Form,
	submitted url.Values,
) *formView {
	fieldValues := formFieldContext(model.form.Fields(), form, submitted, "", true, model.choiceViews)
	nonField := violationValues(form.Errors().ByField(validation.NonField))
	return &formView{
		Title:          title,
		Action:         action,
		SubmitLabel:    submit,
		ListPath:       site.modelPath(model),
		Fields:         fieldValues,
		NonFieldErrors: nonField,
		Bound:          form.Bound(),
		formSections:   formSections{Multipart: model.form.IsMultipart()},
	}
}

func formFieldContext(fields []forms.Field, form forms.Form, submitted url.Values, prefix string, require bool, views ...map[string]choiceFieldView) []FieldView {
	fieldValues := make([]FieldView, len(fields))
	for index, field := range fields {
		value, checked := renderedFieldValue(field, form, submitted)
		fileName, fileInitial, clearChecked, reselect := "", false, false, false
		if field.AcceptsUpload() {
			if initial, present := form.Initial().File(field.Name()); present && initial.Name() != "" && !initial.Clear() {
				fileName, fileInitial = safeDisplayText(initial.Name()), true
			}
			if form.Bound() && !form.ReadOnly() {
				files, _ := form.Submitted().Files(field.Name())
				reselect = len(files) != 0
				if raw, _ := form.Submitted().Get(field.Name() + "-clear"); len(raw) == 1 {
					switch strings.ToLower(strings.TrimSpace(raw[0])) {
					case "1", "true", "on", "yes":
						clearChecked = true
					}
				}
			}
		}
		selected := []string{value}
		if field.Widget() == forms.SelectMultiple {
			selected = nil
			if form.Bound() && !form.ReadOnly() {
				for _, raw := range submitted[field.Name()] {
					selected = append(selected, safeDisplayText(raw))
				}
			} else if initial, present := form.Initial().Get(field.Name()); present {
				keys, _ := initial.AsIntegers()
				for _, key := range keys {
					selected = append(selected, strconv.FormatInt(key, 10))
				}
			}
		}
		view, searchable := choiceFieldView{}, false
		if len(views) > 0 {
			view, searchable = views[0][field.Name()]
		}
		searchable = searchable && (field.Widget() == forms.Select || field.Widget() == forms.SelectMultiple)
		// A later writer can reject a key after the initial Resolve succeeded.
		// That first snapshot is no longer label authority for this field.
		// Keep raw keys/errors without re-running validators or target I/O.
		discardLabels := false
		if field.ModelChoice() {
			for _, failure := range form.Errors().ByField(validation.Field(field.Name())).All() {
				if failure.Code() == "invalid_choice" {
					discardLabels = true
					break
				}
			}
		}
		if discardLabels {
			view.Items, view.More, view.Offset = nil, false, 0
		}
		var options []FieldOption
		if searchable || discardLabels {
			options = searchedChoiceOptionValues(field, view, selected, discardLabels)
		} else {
			options = choiceOptionValues(field, selected...)
		}
		errors := violationValues(form.Errors().ByField(validation.Field(field.Name())))
		item := FieldView{
			Name:            prefix + field.Name(),
			WidgetControl:   field.WidgetControl(),
			WidgetKind:      field.Widget(),
			ControlID:       prefix + field.Name() + "-control",
			ErrorID:         prefix + field.Name() + "-errors",
			Invalid:         len(errors) != 0,
			ReadOnly:        form.ReadOnly(),
			Label:           field.Label(),
			Char:            (field.Kind() == forms.FieldChar || field.Kind() == forms.FieldEmail || field.Kind() == forms.FieldURL || field.Kind() == forms.FieldSlug || field.Kind() == forms.FieldBinary || field.Kind() == forms.FieldUUID || field.Kind() == forms.FieldJSON) && field.Widget() == forms.TextInput,
			Password:        field.Widget() == forms.PasswordInput,
			File:            field.AcceptsUpload(),
			Image:           field.Kind() == forms.FieldImage,
			FileInitial:     fileInitial && field.Widget() == forms.ClearableFileInput,
			FileName:        fileName,
			FileClear:       fileInitial && field.Widget() == forms.ClearableFileInput && !field.Required() && !form.ReadOnly(),
			ClearName:       prefix + field.Name() + "-clear",
			ClearChecked:    clearChecked,
			FileReselect:    reselect,
			Hidden:          field.Widget() == forms.HiddenInput,
			Email:           field.Widget() == forms.EmailInput,
			URL:             field.Widget() == forms.URLInput,
			Textarea:        field.Widget() == forms.Textarea,
			Integer:         field.Kind() == forms.FieldInteger && field.Widget() != forms.Select && field.Widget() != forms.HiddenInput,
			Select:          field.Widget() == forms.Select || field.Widget() == forms.NullBooleanSelect || field.Widget() == forms.SelectMultiple,
			Options:         options,
			Multiple:        field.Widget() == forms.SelectMultiple,
			ChoiceSearch:    searchable,
			ChoiceURL:       view.URL,
			ChoiceOffset:    strconv.FormatInt(int64(view.Offset), 10),
			ChoiceLimit:     strconv.FormatInt(int64(view.Limit), 10),
			ChoiceMore:      view.More,
			ChoiceDisabled:  view.Disabled || form.ReadOnly(),
			DateTime:        field.Kind() == forms.FieldDateTime,
			DateTimeZone:    field.DateTimeZoneName(),
			Time:            field.Kind() == forms.FieldTime,
			Duration:        field.Kind() == forms.FieldDuration,
			Number:          (field.Kind() == forms.FieldFloat || field.Kind() == forms.FieldDecimal) && field.Widget() == forms.NumberInput,
			NumberStep:      field.NumberStep(),
			NumberText:      (field.Kind() == forms.FieldFloat || field.Kind() == forms.FieldDecimal) && field.Widget() == forms.TextInput,
			Date:            field.Kind() == forms.FieldDate,
			Boolean:         field.Widget() == forms.Checkbox,
			Required:        require && field.Required() && field.Widget() != forms.NullBooleanSelect && !fileInitial,
			BinaryMaxLength: renderedBinaryMaxLength(field),
			Value:           value,
			Checked:         checked,
			Errors:          errors,
		}
		fieldValues[index] = item
	}
	return fieldValues
}

// searchedChoiceOptionValues combines only the current selection and one search
// page for display. The bound field keeps its Resolve-only validation choices.
func searchedChoiceOptionValues(field forms.Field, view choiceFieldView, selected []string, discardLabels bool) []FieldOption {
	chosen := make(map[string]bool, len(selected))
	for _, value := range selected {
		chosen[value] = true
	}
	labels := make(map[string]string)
	if !discardLabels {
		for _, choice := range field.Choices() {
			labels[choice.InputValue()] = choice.Label
		}
	}
	page := make(map[string]bool, len(view.Items))
	for _, choice := range view.Items {
		value := choice.InputValue()
		labels[value], page[value] = choice.Label, true
	}
	result := make([]FieldOption, 0, len(selected)+len(view.Items)+1)
	seen := make(map[string]bool)
	appendOption := func(value, label string) {
		if seen[value] {
			return
		}
		seen[value] = true
		result = append(result, FieldOption{
			Value:    value,
			Label:    label,
			Selected: chosen[value],
			Page:     page[value],
		})
	}
	if field.Widget() == forms.Select {
		appendOption("", "---------")
	}
	for _, value := range selected {
		if value == "" {
			continue
		}
		label, present := labels[value]
		if !present {
			label = value
		}
		appendOption(value, label)
	}
	for _, choice := range view.Items {
		appendOption(choice.InputValue(), choice.Label)
	}
	return result
}

func renderedFieldValue(field forms.Field, form forms.Form, submitted url.Values) (string, bool) {
	if parent, fixed := field.InlineParent(); fixed {
		if key, present := parent.AsInteger(); present {
			return strconv.FormatInt(key, 10), false
		}
		return "", false
	}
	// Never put a raw password into a render context, even after a confirmed
	// validation rejection or when a caller supplied an initial value.
	if field.Widget() == forms.PasswordInput || field.AcceptsUpload() {
		return "", false
	}
	if field.Widget() == forms.NullBooleanSelect {
		if form.Bound() && !form.ReadOnly() {
			if value, known := booleaninput.NullableSelect(submitted.Get(field.Name())); known {
				return strconv.FormatBool(value), false
			}
		} else if initial, exists := form.Initial().Get(field.Name()); exists {
			if value, known := initial.AsBoolean(); known {
				return strconv.FormatBool(value), false
			}
		}
		return "unknown", false
	}
	if form.Bound() && !form.ReadOnly() {
		if raw, ok := submitted[field.Name()]; ok {
			first := ""
			if len(raw) > 0 {
				first = raw[0]
			}
			if field.Kind() == forms.FieldBoolean {
				switch strings.ToLower(strings.TrimSpace(first)) {
				case "1", "true", "on", "yes":
					return "", true
				default:
					return "", false
				}
			}
			return safeDisplayText(first), false
		}
		if field.Kind() == forms.FieldBoolean {
			return "", false
		}
		if field.Widget() == forms.Select {
			return "", false
		}
	}
	initial, ok := form.Initial().Get(field.Name())
	if !ok || initial.IsNull() {
		if ok && field.Kind() == forms.FieldJSON {
			return "null", false
		}
		return "", false
	}
	if field.Kind() == forms.FieldBoolean {
		checked, _ := initial.AsBoolean()
		return "", checked
	}
	if field.Kind() == forms.FieldJSON {
		value, _ := initial.AsJSON()
		return value.Text, false
	}
	if field.Kind() == forms.FieldBinary {
		value, _ := initial.AsBinary()
		return value.Base64(), false
	}
	if field.Kind() == forms.FieldUUID {
		value, _ := initial.AsUUID()
		return value.String(), false
	}
	if field.Kind() == forms.FieldDecimal {
		value, _ := initial.AsDecimal()
		_, places, _ := field.DecimalPrecision()
		text, err := value.Fixed(places)
		if err != nil {
			// A displayed initial may have more fractional digits than the
			// current input allows. Never erase it or round it into a new value.
			text = value.String()
		}
		return text, false
	}
	if field.Kind() == forms.FieldFloat {
		value, _ := initial.AsFloat()
		text, _ := floatvalue.JSON(value)
		return text, false
	}
	if field.Kind() == forms.FieldDuration {
		value, _ := initial.AsDuration()
		return value.String(), false
	}
	if field.Kind() == forms.FieldTime {
		value, _ := initial.AsTime()
		return value.String(), false
	}
	if field.Kind() == forms.FieldDate {
		value, _ := initial.AsDate()
		return value.String(), false
	}
	if field.Kind() == forms.FieldDateTime {
		text, _ := field.DateTimeText(initial)
		return text, false
	}
	if field.Kind() == forms.FieldInteger {
		value, _ := initial.AsInteger()
		return strconv.FormatInt(value, 10), false
	}
	if field.IsFile() {
		value, _ := initial.AsFile()
		return safeDisplayText(value.Name()), false
	}
	value, _ := initial.AsString()
	return safeDisplayText(value), false
}

func violationValues(errors validation.Errors) []FieldError {
	violations := errors.All()
	result := make([]FieldError, len(violations))
	for index, violation := range violations {
		message := string(violation.Code())
		switch violation.Code() {
		case "unsupported_image":
			message = "Choose a JPEG or a static PNG image."
		case "invalid_image":
			message = "Select an undamaged JPEG or static PNG image."
		case "invalid_extension":
			message = "Use a .jpg, .jpeg, .jpe or .png filename."
		case "image_bytes":
			message = "The image file is too large."
		case "image_pixels":
			message = "The image dimensions or total pixels exceed the allowed limit."
		case "image_frames":
			message = "The image has too many frames."
		case "ambiguous_timezone":
			message = "This local time is skipped or repeated. Enter the time with an explicit UTC offset."
		}
		if violation.Code() == "password_mismatch" {
			message = "The two passwords do not match."
		}
		if violation.Code() == validation.CodeUnique || violation.Code() == validation.CodeUniqueTogether {
			message = "A record with this value already exists."
			if violation.Field() == validation.NonField {
				message = "A record with these values already exists. Review the unique fields and try again."
			}
		}
		params := violation.Params()
		if len(params) > 0 {
			parts := make([]string, len(params))
			for paramIndex, param := range params {
				parts[paramIndex] = param.Key() + "=" + param.Value()
			}
			message += " (" + strings.Join(parts, ", ") + ")"
		}
		item := FieldError{
			Code:    string(violation.Code()),
			Message: message,
		}
		result[index] = item
	}
	return result
}

// detailContext projects only the configured form fields from the authorized
// object snapshot. It does not load selectable catalogs for a view-only actor.
// Relation keys are displayed as stored identifiers, without inventing labels
// or granting access to unselected target objects.
func (site *Site) detailContext(model registeredModel, object Object) (*detailView, error) {
	fields := make([]readOnlyFieldView, 0, len(model.form.Fields()))
	for _, field := range model.form.Fields() {
		if field.Widget() == forms.PasswordInput {
			continue
		}
		value, ok := object.Value(field.Name())
		if !ok {
			return nil, &ConfigError{Path: "site.detail." + field.Name(), Code: "missing_snapshot_value"}
		}
		entry := readOnlyFieldView{
			Name:  field.Name(),
			Label: field.Label(),
			Value: choiceDisplayValue(model.choiceLabels[field.Name()], value),
		}
		fields = append(fields, entry)
	}
	readOnly := object.readOnlyValues
	fields = append(fields, readOnly...)
	return &detailView{
		Title:          "View " + object.label,
		ReadOnlyFields: fields,
		ListPath:       site.modelPath(model),
	}, nil
}

func (site *Site) deleteContext(model registeredModel, object Object) (*deleteView, error) {
	revision, err := model.revision(object)
	if err != nil {
		return nil, err
	}
	return &deleteView{
		HasRevision: revision != 0,
		Revision:    strconv.FormatInt(revision, 10),
		ModelName:   model.model.GoName,
		Label:       object.label,
		Action:      site.modelPath(model) + "delete/?id=" + strconv.FormatInt(object.id, 10),
		ListPath:    site.modelPath(model),
	}, nil
}

func (site *Site) historyContext(model registeredModel, id int64, entries []AuditEntry) *historyView {
	items := make([]historyEntryView, len(entries))
	for index, entry := range entries {
		changed := strings.Join(entry.ChangedFields, ", ")
		item := historyEntryView{
			Sequence: strconv.FormatInt(int64(entry.Sequence), 10),
			Actor:    entry.ActorID,
			Action:   string(entry.Action),
			Label:    entry.DisplayLabel,
			Changed:  changed,
		}
		items[index] = item
	}
	return &historyView{
		ModelName: model.model.GoName,
		ObjectID:  strconv.FormatInt(id, 10),
		Entries:   items,
		ListPath:  site.modelPath(model),
	}
}

func safeDisplayText(value string) string {
	value = strings.ToValidUTF8(value, "\uFFFD")
	return strings.Map(func(character rune) rune {
		if character == 0 || unicode.IsControl(character) && character != '\t' && character != '\n' && character != '\r' {
			return '\uFFFD'
		}
		return character
	}, value)
}

// HTML maxlength counts base64 characters; the server checks decoded bytes.
func renderedBinaryMaxLength(field forms.Field) int {
	if field.Kind() == forms.FieldBinary && field.MaxLength() > 0 {
		return (field.MaxLength() + 2) / 3 * 4
	}
	return 0
}
