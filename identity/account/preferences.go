package identityaccount

import (
	"context"
	"errors"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/i18n"
	accountmodel "github.com/progresshans/godj/identity/model"
	"github.com/progresshans/godj/timezone"
	"github.com/progresshans/godj/validation"
	"github.com/progresshans/godj/web"
	"golang.org/x/text/language/display"
)

type preferenceKey struct{}

type preferenceRequest struct {
	owner     *Application
	settings  accountmodel.LocaleSettings
	selection i18n.Selection
}

func (a *Application) addPreferences(store accountmodel.LocalePreferences) error {
	path := a.basePath + "/preferences/"
	if store.Languages() == nil || !a.auth.UsesSessions(store.Sessions()) || !a.auth.CookiesApplyTo(path) || !a.auth.AllowsNext(path) || strings.HasPrefix(path, a.apiBasePath+"/") {
		return invalidConfig("preferences")
	}
	languageField, err := forms.CharField("language", forms.WithRequired(false), forms.WithTrimWhitespace(false), forms.WithMaxLength(MaximumInputBytes))
	if err != nil {
		return err
	}
	zoneField, err := forms.CharField("timezone", forms.WithRequired(false), forms.WithTrimWhitespace(false), forms.WithMaxLength(timezone.MaximumNameBytes))
	if err != nil {
		return err
	}
	revision, err := forms.IntegerField("expected_revision")
	if err != nil {
		return err
	}
	a.preferenceForm, err = forms.NewSpec([]forms.Field{languageField, zoneField, revision})
	if err != nil {
		return err
	}
	a.preferences = store
	a.routes = append(a.routes,
		web.Route{Name: a.namespace + ":account-preferences", Path: path, Method: http.MethodGet, Handler: a.preferencePage},
		web.Route{Name: a.namespace + ":account-preferences-save", Path: path, Method: http.MethodPost, Handler: a.preferencePage})
	return nil
}

func (a *Application) readPreferences(r *http.Request) (preferenceRequest, error) {
	var saved accountmodel.LocaleSettings
	if id, ok := a.auth.PresentedSession(r); ok {
		value, found, err := a.preferences.Read(r.Context(), id)
		if err != nil {
			return preferenceRequest{}, err
		}
		if found {
			saved = value
		}
	}
	return preferenceRequest{a, saved, a.preferences.Languages().SelectForUser(r, saved.Language)}, nil
}

// Localize applies the logged-in account's preferences to the mounted HTML
// routes. Install the account middleware as usual. Other routes can use their
// own representation policy. An unconfigured application simply serves next.
func (a *Application) Localize(next http.Handler) http.Handler {
	if a.preferences == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if prior, ok := r.Context().Value(preferenceKey{}).(preferenceRequest); ok && prior.owner == a {
			next.ServeHTTP(w, r)
			return
		}
		selected, err := a.readPreferences(r)
		ctx := r.Context()
		if err == nil {
			formats := i18n.FormatsFromContext(ctx)
			if selected.settings.Language == "" && formats.Enabled() {
				selected.selection = a.preferences.Languages().SelectForUser(r, formats.Language().String())
			}
			var zone timezone.Zone
			if name := selected.settings.TimeZone; name != "" {
				zone, err = timezone.Parse(name)
				if err == nil {
					ctx, err = forms.WithTimeZone(ctx, zone)
				} else if errors.Is(err, timezone.ErrInvalid) && r.URL.Path == a.basePath+"/preferences/" {
					// The installed zone list may have changed since the selection.
					// Keep the saved value editable on the settings page.
					err = nil
				}
			}
			if err == nil {
				ctx = selected.selection.WithUserFormats(ctx, w.Header(), zone)
			}
		}
		if err != nil {
			w.Header().Set("Cache-Control", "no-store")
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(ctx, preferenceKey{}, selected)))
	})
}

// LocalizeHTML mounts a dedicated personalized HTML handler, including a
// standard handler that writes or flushes its response directly. Formats
// follow site options when the account has no corresponding preference.
func (a *Application) LocalizeHTML(options i18n.FormatOptions, next http.Handler) http.Handler {
	if a.preferences == nil {
		return next
	}
	return a.preferences.Languages().FormHandler(options, a.Localize(next))
}

func (a *Application) localeHeaders(next web.Handler) web.Handler {
	return func(r *web.Request) (web.Response, error) {
		selected, _ := r.Context().Value(preferenceKey{}).(preferenceRequest)
		response, err := next(r)
		if err != nil || selected.owner != a {
			return response, err
		}
		header := response.Header()
		contentType, _, _ := mime.ParseMediaType(header.Get("Content-Type"))
		if contentType != "text/html" {
			return response, nil
		}
		if formats := i18n.FormatsFromContext(r.Context()); formats.Enabled() && header.Get("Content-Language") == "" {
			header.Set("Content-Language", formats.Language().String())
		}
		return response.WithHeaders(selected.selection.Headers(header))
	}
}

func (a *Application) pageLanguage(r *http.Request) i18n.Selection {
	if formats := i18n.FormatsFromContext(r.Context()); formats.Enabled() {
		return a.catalogs.languages.SelectForUser(r, formats.Language().String())
	}
	return a.catalogs.languages.Select(r)
}

func (a *Application) preferencePage(r *web.Request) (web.Response, error) {
	if !noQuery(r) {
		return textResponse(http.StatusBadRequest)
	}
	selected, _ := r.Context().Value(preferenceKey{}).(preferenceRequest)
	if selected.owner != a {
		var err error
		selected, err = a.readPreferences(r.HTTP())
		if err != nil {
			return formFailure(err)
		}
	}
	path := a.basePath + "/preferences/"
	login := a.basePath + "/login/?next=" + url.QueryEscape(path)
	if selected.settings.Revision == 0 {
		return redirect(login)
	}
	if r.Method() == http.MethodGet {
		return a.renderPreferences(r, http.StatusOK, selected.settings, validation.Errors{})
	}
	data, status, err := parseForm(r, a.preferenceForm, false)
	if err != nil {
		return web.Response{}, err
	}
	if status != 0 {
		return textResponse(status)
	}
	if err := a.auth.VerifyCSRF(r, data["csrfmiddlewaretoken"]); err != nil {
		return csrfFailure(err)
	}
	for _, name := range []string{"language", "timezone", "expected_revision"} {
		if len(data[name]) != 1 {
			return textResponse(http.StatusBadRequest)
		}
	}
	bound, err := bind(r.Context(), a.preferenceForm, data)
	if err != nil {
		return web.Response{}, err
	}
	revision, valid := bound.Cleaned().Integer("expected_revision")
	if !valid || revision < 1 {
		return textResponse(http.StatusBadRequest)
	}
	value := accountmodel.LocaleSettings{Language: data.Get("language"), TimeZone: data.Get("timezone"), Revision: revision}
	if !bound.Valid() {
		return a.renderPreferences(r, http.StatusOK, value, bound.Errors())
	}
	id, _ := a.auth.PresentedSession(r.HTTP())
	err = a.preferences.Save(r.Context(), id, value)
	if err == nil {
		return redirect(path)
	}
	if unknownOutcome(err) {
		return formFailure(err)
	}
	classified, _ := err.(*accountmodel.Error)
	if classified != nil && classified.Code == accountmodel.CodePermission && errors.Unwrap(classified) == nil {
		return redirect(login)
	}
	if classified != nil && classified.Code == accountmodel.CodeConflict && errors.Unwrap(classified) == nil {
		current, err := a.readPreferences(r.HTTP())
		if err != nil {
			return formFailure(err)
		}
		if current.settings.Revision == 0 {
			return redirect(login)
		}
		return a.renderPreferences(r, http.StatusConflict, current.settings, validation.NewErrors(validation.New(validation.NonField, "revision_conflict")))
	}
	if failures, ok := validation.Rejected(err); ok && errors.Unwrap(err) == nil {
		return a.renderPreferences(r, http.StatusOK, value, failures)
	}
	return formFailure(err)
}

type localeOption struct{ value, label string }

func preferenceError(errors []accountError, name string) templ.Attributes {
	for _, e := range errors {
		if e.Field == name {
			return templ.Attributes{"aria-invalid": "true", "aria-describedby": "error_" + name}
		}
	}
	return nil
}

type preferencesView struct {
	title, languageLabel, zoneLabel, useBrowser, useDefault, save, clock, account string
	lang, action, passwordPath, token, revision, language, zone                   string
	languages                                                                     []localeOption
	zones                                                                         []string
	instant                                                                       i18n.InstantDisplay
	errors                                                                        []accountError
}

func (a *Application) renderPreferences(r *web.Request, status int, value accountmodel.LocaleSettings, failures validation.Errors) (web.Response, error) {
	token, err := a.auth.CSRFToken(r)
	if err != nil {
		return web.Response{}, err
	}
	locale := a.pageLanguage(r.HTTP())
	text := a.catalogs.text(locale.Tag())
	p := preferencesView{title: text("Language and time zone"), languageLabel: text("Language"), zoneLabel: text("Time zone"),
		useBrowser: text("Use browser language"), useDefault: text("Use site time zone"), save: text("Save"), clock: text("Current local time"),
		account: text("Change password"), lang: locale.Tag().String(), action: a.basePath + "/preferences/", passwordPath: a.basePath + "/password/",
		token: token.Value(), revision: strconv.FormatInt(value.Revision, 10), language: value.Language, zone: value.TimeZone,
		errors: errorValues(failures, text)}
	p.zones, err = timezone.Names()
	if err != nil {
		return web.Response{}, err
	}
	for _, name := range a.preferences.Languages().Supported() {
		tag, _ := a.preferences.Languages().SupportedTag(name)
		p.languages = append(p.languages, localeOption{name, display.Self.Name(tag)})
	}
	if _, ok := a.preferences.Languages().SupportedTag(value.Language); value.Language != "" && !ok {
		p.languages = append(p.languages, localeOption{value.Language, value.Language})
	}
	formats := i18n.FormatsFromContext(r.Context())
	if !formats.Enabled() {
		formats = i18n.FormatsFor(locale.Tag(), i18n.FormatOptions{})
	}
	p.instant, err = formats.DisplayDateTime(time.Now(), i18n.LongDateTime)
	if err != nil {
		return web.Response{}, err
	}
	response, err := r.RenderHTML(status, preferencesPage(p).Render)
	if err != nil {
		return web.Response{}, err
	}
	header := locale.Headers(securityHeaders())
	header.Set("Content-Type", "text/html; charset=utf-8")
	response, err = response.WithHeaders(header)
	if err != nil {
		return web.Response{}, err
	}
	return token.Apply(response)
}
