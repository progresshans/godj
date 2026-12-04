package admin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/internal/booleaninput"
	"github.com/progresshans/godj/internal/floatvalue"
	"github.com/progresshans/godj/internal/temporal"
	"github.com/progresshans/godj/templates"
	"github.com/progresshans/godj/validation"
	"github.com/progresshans/godj/web"
)

type fixedCSRFToken string

func (token fixedCSRFToken) Token(context.Context) (string, error) { return string(token), nil }

func (site *Site) render(request *web.Request, name string, values map[string]templates.Value) (web.Response, error) {
	token, err := site.auth.CSRFToken(request)
	if err != nil {
		return web.Response{}, err
	}
	// Site handlers transfer a fresh context map. NewContext snapshots it once
	// after these shared navigation values have been added.
	values["inline_script_url"] = templates.String(site.inlineScriptPath())
	values["choice_script_url"] = templates.String(site.choiceScriptPath())
	values["has_choice_search"] = templates.Bool(site.hasChoiceSearch())
	values["index_path"] = templates.String(site.basePath + "/")
	values["login_path"] = templates.String(site.basePath + "/login/")
	values["logout_path"] = templates.String(site.basePath + "/logout/")
	if err := site.widgets.apply(request.Context(), values); err != nil {
		return web.Response{}, err
	}
	contextValues, err := templates.NewContext(values)
	if err != nil {
		return web.Response{}, &ConfigError{Path: "site.context", Code: "invalid", Cause: err}
	}
	body, err := site.templates.Render(request.Context(), name, contextValues, templates.Capabilities{
		CSRF: fixedCSRFToken(token.Value()),
	})
	if err != nil {
		return web.Response{}, err
	}
	header := make(http.Header)
	header.Set("Cache-Control", "no-store")
	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Referrer-Policy", "same-origin")
	header.Set("X-Content-Type-Options", "nosniff")
	setSiteFramingHeaders(header)
	response, err := web.NewResponse(http.StatusOK, header, body)
	if err != nil {
		return web.Response{}, err
	}
	return token.Apply(response)
}

func (site *Site) indexContext(ctx context.Context, principal auth.Principal) (map[string]templates.Value, error) {
	models := make([]templates.Value, 0, len(site.registry.models))
	for _, model := range site.registry.models {
		allowed, err := site.modelReadAllowed(ctx, principal, model)
		if err != nil {
			return nil, err
		}
		if !allowed {
			continue
		}
		item, err := templateObject(map[string]templates.Value{
			"name": templates.String(model.model.GoName),
			"path": templates.String(site.modelPath(model)),
		})
		if err != nil {
			return nil, err
		}
		models = append(models, item)
	}
	return map[string]templates.Value{
		"principal_id": templates.String(principal.ID()),
		"models":       templates.List(models...),
	}, nil
}

func (site *Site) loginContext(username, next string, invalid bool) (map[string]templates.Value, error) {
	fields := site.login.Fields()
	if len(fields) != 2 {
		return nil, &ConfigError{Path: "site.auth.login_input", Code: "invalid"}
	}
	return map[string]templates.Value{
		"login_label":      templates.String(fields[0].Label()),
		"login_max_length": templates.Integer(int64(fields[0].MaxLength())),
		"username":         templates.String(safeDisplayText(username)),
		"next":             templates.String(next),
		"invalid":          templates.Bool(invalid),
	}, nil
}

func (site *Site) listContext(
	ctx context.Context,
	model registeredModel,
	principal auth.Principal,
	page registeredPage,
	pageNumber int,
	search string,
	query url.Values,
	invalidPage bool,
) (map[string]templates.Value, error) {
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
	fields := make([]templates.Value, len(model.listFields))
	for index, name := range model.listFields {
		fields[index] = templates.String(name)
	}
	objects := make([]templates.Value, len(page.objects))
	for index, object := range page.objects {
		cells := make([]templates.Value, len(model.listFields))
		for fieldIndex, field := range model.listFields {
			value, ok := object.Value(field)
			if !ok {
				return nil, &ConfigError{Path: "site.list." + field, Code: "missing_snapshot_value"}
			}
			cells[fieldIndex] = choiceDisplayValue(model.choiceLabels[field], value)
		}
		item, err := templateObject(map[string]templates.Value{
			"id":              templates.Integer(object.id),
			"label":           templates.String(object.label),
			"cells":           templates.List(cells...),
			"change_url":      templates.String(site.modelPath(model) + "change/?id=" + strconv.FormatInt(object.id, 10)),
			"delete_url":      templates.String(site.modelPath(model) + "delete/?id=" + strconv.FormatInt(object.id, 10)),
			"history_url":     templates.String(site.modelPath(model) + "history/?id=" + strconv.FormatInt(object.id, 10)),
			"can_change":      templates.Bool(canChange),
			"can_view_detail": templates.Bool(!model.readOnly && !canChange),
			"can_delete":      templates.Bool(canDelete),
			"has_history":     templates.Bool(model.hasHistory),
		})
		if err != nil {
			return nil, err
		}
		objects[index] = item
	}
	actions := make([]templates.Value, 0, len(model.actions))
	for _, action := range model.actions {
		allowed, err := site.modelWriteAllowed(ctx, model, principal, action.permissions...)
		if err != nil {
			return nil, err
		}
		if !allowed {
			continue
		}
		item, err := templateObject(map[string]templates.Value{
			"name":  templates.String(action.name),
			"label": templates.String(action.label),
			"path":  templates.String(site.modelPath(model) + "action/" + action.name + "/"),
		})
		if err != nil {
			return nil, err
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
	return map[string]templates.Value{
		"model_name":          templates.String(model.model.GoName),
		"list_path":           templates.String(site.modelPath(model)),
		"add_path":            templates.String(site.modelPath(model) + "add/"),
		"can_add":             templates.Bool(canAdd),
		"search":              templates.String(safeDisplayText(search)),
		"has_search":          templates.Bool(len(model.searchFields) != 0),
		"fields":              templates.List(fields...),
		"objects":             templates.List(objects...),
		"actions":             templates.List(actions...),
		"has_actions":         templates.Bool(len(actions) > 0),
		"collection_commands": collectionCommands,
		"page":                templates.Integer(int64(pageNumber)),
		"page_count":          templates.Integer(pageCount),
		"total":               templates.Integer(page.total),
		"previous_url":        templates.String(previousURL),
		"has_previous":        templates.Bool(previousURL != ""),
		"next_url":            templates.String(nextURL),
		"has_next":            templates.Bool(nextURL != ""),
		"notice":              templates.String(notice),
		"notice_tag":          templates.String(noticeTag),
		"has_notice":          templates.Bool(notice != ""),
		"affected":            templates.Integer(affected),
		"invalid_page":        templates.Bool(invalidPage),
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
) (map[string]templates.Value, error) {
	fieldValues, err := formFieldContext(model.form.Fields(), form, submitted, "", true, model.choiceViews)
	if err != nil {
		return nil, err
	}
	nonField, err := violationValues(form.Errors().ByField(validation.NonField))
	if err != nil {
		return nil, err
	}
	return map[string]templates.Value{
		"title":            templates.String(title),
		"has_revision":     templates.Bool(false),
		"commands":         templates.List(),
		"readonly_fields":  templates.List(),
		"inlines":          templates.List(),
		"revision":         templates.Integer(0),
		"action":           templates.String(action),
		"submit_label":     templates.String(submit),
		"list_path":        templates.String(site.modelPath(model)),
		"fields":           templates.List(fieldValues...),
		"non_field_errors": templates.List(nonField...),
		"bound":            templates.Bool(form.Bound()),
		"multipart":        templates.Bool(model.form.IsMultipart()),
	}, nil
}

func formFieldContext(fields []forms.Field, form forms.Form, submitted url.Values, prefix string, require bool, views ...map[string]choiceFieldView) ([]templates.Value, error) {
	fieldValues := make([]templates.Value, len(fields))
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
		options, err := choiceOptionValues(field, selected...)
		if searchable || discardLabels {
			options, err = searchedChoiceOptionValues(field, view, selected, discardLabels)
		}
		if err != nil {
			return nil, err
		}
		errors, err := violationValues(form.Errors().ByField(validation.Field(field.Name())))
		if err != nil {
			return nil, err
		}
		item, err := templateObject(map[string]templates.Value{
			"name":              templates.String(prefix + field.Name()),
			"widget_template":   templates.String(field.WidgetTemplate()),
			"widget_kind":       templates.Integer(int64(field.Widget())),
			"control_id":        templates.String(prefix + field.Name() + "-control"),
			"error_id":          templates.String(prefix + field.Name() + "-errors"),
			"invalid":           templates.Bool(len(errors) != 0),
			"readonly":          templates.Bool(form.ReadOnly()),
			"label":             templates.String(field.Label()),
			"char":              templates.Bool((field.Kind() == forms.FieldChar || field.Kind() == forms.FieldEmail || field.Kind() == forms.FieldURL || field.Kind() == forms.FieldSlug || field.Kind() == forms.FieldBinary || field.Kind() == forms.FieldUUID || field.Kind() == forms.FieldJSON) && field.Widget() == forms.TextInput),
			"password":          templates.Bool(field.Widget() == forms.PasswordInput),
			"file":              templates.Bool(field.AcceptsUpload()),
			"image":             templates.Bool(field.Kind() == forms.FieldImage),
			"file_initial":      templates.Bool(fileInitial && field.Widget() == forms.ClearableFileInput),
			"file_name":         templates.String(fileName),
			"file_clear":        templates.Bool(fileInitial && field.Widget() == forms.ClearableFileInput && !field.Required() && !form.ReadOnly()),
			"clear_name":        templates.String(prefix + field.Name() + "-clear"),
			"clear_checked":     templates.Bool(clearChecked),
			"file_reselect":     templates.Bool(reselect),
			"hidden":            templates.Bool(field.Widget() == forms.HiddenInput),
			"email":             templates.Bool(field.Widget() == forms.EmailInput),
			"url":               templates.Bool(field.Widget() == forms.URLInput),
			"textarea":          templates.Bool(field.Widget() == forms.Textarea),
			"integer":           templates.Bool(field.Kind() == forms.FieldInteger && field.Widget() != forms.Select && field.Widget() != forms.HiddenInput),
			"select":            templates.Bool(field.Widget() == forms.Select || field.Widget() == forms.NullBooleanSelect || field.Widget() == forms.SelectMultiple),
			"options":           templates.List(options...),
			"multiple":          templates.Bool(field.Widget() == forms.SelectMultiple),
			"choice_search":     templates.Bool(searchable),
			"choice_url":        templates.String(view.URL),
			"choice_offset":     templates.Integer(int64(view.Offset)),
			"choice_limit":      templates.Integer(int64(view.Limit)),
			"choice_more":       templates.Bool(view.More),
			"choice_disabled":   templates.Bool(view.Disabled || form.ReadOnly()),
			"datetime":          templates.Bool(field.Kind() == forms.FieldDateTime),
			"time":              templates.Bool(field.Kind() == forms.FieldTime),
			"duration":          templates.Bool(field.Kind() == forms.FieldDuration),
			"number":            templates.Bool((field.Kind() == forms.FieldFloat || field.Kind() == forms.FieldDecimal) && field.Widget() == forms.NumberInput),
			"number_step":       templates.String(field.NumberStep()),
			"number_text":       templates.Bool((field.Kind() == forms.FieldFloat || field.Kind() == forms.FieldDecimal) && field.Widget() == forms.TextInput),
			"date":              templates.Bool(field.Kind() == forms.FieldDate),
			"boolean":           templates.Bool(field.Widget() == forms.Checkbox),
			"required":          templates.Bool(require && field.Required() && field.Widget() != forms.NullBooleanSelect && !fileInitial),
			"binary_max_length": templates.Integer(int64(renderedBinaryMaxLength(field))),
			"value":             templates.String(value),
			"checked":           templates.Bool(checked),
			"errors":            templates.List(errors...),
		})
		if err != nil {
			return nil, err
		}
		fieldValues[index] = item
	}
	return fieldValues, nil
}

// searchedChoiceOptionValues combines only the current selection and one search
// page for display. The bound field keeps its Resolve-only validation choices.
func searchedChoiceOptionValues(field forms.Field, view choiceFieldView, selected []string, discardLabels bool) ([]templates.Value, error) {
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
	result := make([]templates.Value, 0, len(selected)+len(view.Items)+1)
	seen := make(map[string]bool)
	appendOption := func(value, label string) error {
		if seen[value] {
			return nil
		}
		seen[value] = true
		option, err := templateObject(map[string]templates.Value{
			"value": templates.String(value), "label": templates.String(label),
			"selected": templates.Bool(chosen[value]), "page": templates.Bool(page[value]),
		})
		if err == nil {
			result = append(result, option)
		}
		return err
	}
	if field.Widget() == forms.Select {
		if err := appendOption("", "---------"); err != nil {
			return nil, err
		}
	}
	for _, value := range selected {
		if value == "" {
			continue
		}
		label, present := labels[value]
		if !present {
			label = value
		}
		if err := appendOption(value, label); err != nil {
			return nil, err
		}
	}
	for _, choice := range view.Items {
		if err := appendOption(choice.InputValue(), choice.Label); err != nil {
			return nil, err
		}
	}
	return result, nil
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
		value, _ := initial.AsDateTime()
		return temporal.Format(value), false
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

func violationValues(errors validation.Errors) ([]templates.Value, error) {
	violations := errors.All()
	result := make([]templates.Value, len(violations))
	for index, violation := range violations {
		message := string(violation.Code())
		switch violation.Code() {
		case "unsupported_image":
			message = "Choose a JPEG or a static PNG image."
		case "invalid_image":
			message = "Select an undamaged static PNG, JPEG or WebP image, or a GIF."
		case "invalid_extension":
			message = "Use a .png, .jpg, .jpeg, .jpe, .gif or .webp filename."
		case "image_bytes":
			message = "The image file is too large."
		case "image_pixels":
			message = "The image dimensions or total pixels exceed the allowed limit."
		case "image_frames":
			message = "The image has too many frames."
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
		item, err := templates.Object(map[string]templates.Value{
			"code":    templates.String(string(violation.Code())),
			"message": templates.String(message),
		})
		if err != nil {
			return nil, &ConfigError{Path: "site.context.errors", Code: "invalid", Cause: err}
		}
		result[index] = item
	}
	return result, nil
}

// detailContext projects only the configured form fields from the authorized
// object snapshot. It does not load selectable catalogs for a view-only actor.
// Relation keys are displayed as stored identifiers, without inventing labels
// or granting access to unselected target objects.
func (site *Site) detailContext(model registeredModel, object Object) (map[string]templates.Value, error) {
	fields := make([]templates.Value, 0, len(model.form.Fields()))
	for _, field := range model.form.Fields() {
		if field.Widget() == forms.PasswordInput {
			continue
		}
		value, ok := object.Value(field.Name())
		if !ok {
			return nil, &ConfigError{Path: "site.detail." + field.Name(), Code: "missing_snapshot_value"}
		}
		if items, list := value.Items(); list {
			parts := make([]string, len(items))
			for i, item := range items {
				number, ok := item.AsInteger()
				if !ok {
					return nil, &ConfigError{Path: "site.detail." + field.Name(), Code: "invalid_relation_key"}
				}
				parts[i] = strconv.FormatInt(number, 10)
			}
			value = templates.String(strings.Join(parts, ", "))
		}
		entry, err := templateObject(map[string]templates.Value{"name": templates.String(field.Name()), "label": templates.String(field.Label()), "value": choiceDisplayValue(model.choiceLabels[field.Name()], value)})
		if err != nil {
			return nil, err
		}
		fields = append(fields, entry)
	}
	readOnly, _ := object.readOnlyValues.Items()
	fields = append(fields, readOnly...)
	return map[string]templates.Value{
		"inlines": templates.List(), "title": templates.String("View " + object.label), "fields": templates.List(fields...), "list_path": templates.String(site.modelPath(model))}, nil
}

func (site *Site) deleteContext(model registeredModel, object Object) (map[string]templates.Value, error) {
	revision, err := model.revision(object)
	if err != nil {
		return nil, err
	}
	return map[string]templates.Value{
		"has_revision": templates.Bool(revision != 0),
		"revision":     templates.Integer(revision),
		"model_name":   templates.String(model.model.GoName),
		"protected":    templates.Bool(false),
		"label":        templates.String(object.label),
		"action":       templates.String(site.modelPath(model) + "delete/?id=" + strconv.FormatInt(object.id, 10)),
		"list_path":    templates.String(site.modelPath(model)),
	}, nil
}

func (site *Site) historyContext(model registeredModel, id int64, entries []AuditEntry) (map[string]templates.Value, error) {
	items := make([]templates.Value, len(entries))
	for index, entry := range entries {
		changed := make([]templates.Value, len(entry.ChangedFields))
		for fieldIndex, field := range entry.ChangedFields {
			changed[fieldIndex] = templates.String(field)
		}
		item, err := templateObject(map[string]templates.Value{
			"sequence": templates.Integer(int64(entry.Sequence)),
			"actor":    templates.String(entry.ActorID),
			"action":   templates.String(string(entry.Action)),
			"label":    templates.String(entry.DisplayLabel),
			"changed":  templates.List(changed...),
		})
		if err != nil {
			return nil, err
		}
		items[index] = item
	}
	return map[string]templates.Value{
		"model_name": templates.String(model.model.GoName),
		"object_id":  templates.Integer(id),
		"entries":    templates.List(items...),
		"list_path":  templates.String(site.modelPath(model)),
	}, nil
}

func templateObject(values map[string]templates.Value) (templates.Value, error) {
	value, err := templates.Object(values)
	if err != nil {
		return templates.Value{}, &ConfigError{Path: "site.context.object", Code: "invalid", Cause: err}
	}
	return value, nil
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
