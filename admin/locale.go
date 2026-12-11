package admin

import (
	"context"
	"embed"
	"io/fs"
	"strings"
	"sync"

	"github.com/a-h/templ"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/web"
	"golang.org/x/text/language"
)

//go:embed locale/*/LC_MESSAGES/admin.mo
var interfaceFiles embed.FS

type siteTranslations struct {
	languages *i18n.Languages
	catalog   *i18n.Catalog
}

var defaultLanguages = sync.OnceValues(func() (*i18n.Languages, error) {
	return i18n.NewLanguages(i18n.Config{Default: "en", Supported: []string{"en", "ko", "fr", "pl"}, CookieName: "godj_language"})
})

var defaultSiteTranslations = sync.OnceValues(func() (*siteTranslations, error) {
	return loadSiteTranslations(nil, nil)
})

func loadSiteTranslations(languages *i18n.Languages, project fs.FS) (*siteTranslations, error) {
	var err error
	if languages == nil {
		languages, err = defaultLanguages()
		if err != nil {
			return nil, err
		}
	}
	files, err := fs.Sub(interfaceFiles, "locale")
	if err != nil {
		return nil, err
	}
	var catalog *i18n.Catalog
	if project == nil {
		catalog, err = languages.LoadCatalog(context.Background(), files, "admin")
	} else {
		catalog, err = languages.LoadCatalog(context.Background(), project, "admin", files)
	}
	if err != nil {
		return nil, err
	}
	return &siteTranslations{languages: languages, catalog: catalog}, nil
}

type pageLocale struct {
	messages   i18n.Messages
	validation i18n.Messages
	tag        language.Tag
	selection  i18n.Selection
}

type pageLocaleKey struct{}

func (site *Site) locale(request *web.Request) pageLocale {
	formats := i18n.FormatsFromContext(request.Context())
	tag := formats.Language()
	var selection i18n.Selection
	if !formats.Enabled() {
		selection = site.translations.languages.Select(request.HTTP())
		tag = selection.Tag()
	}
	return pageLocale{messages: site.translations.catalog.For(tag), validation: site.validationMessages.For(tag), tag: tag, selection: selection}
}

func (site *Site) presentationContext(request *web.Request) context.Context {
	return context.WithValue(request.Context(), pageLocaleKey{}, site.locale(request))
}

func localeFrom(ctx context.Context) pageLocale {
	locale, _ := ctx.Value(pageLocaleKey{}).(pageLocale)
	return locale
}

func (p pageLocale) htmlLanguage() string {
	if tag := p.messages.Language(); tag != language.Und {
		return tag.String()
	}
	return "en"
}

func (p pageLocale) title(configured string) string {
	if configured != "" {
		return configured
	}
	return i18n.Gettext(p.messages, "GoDj administration")
}

func loginFieldLabel(m i18n.Messages, configured string) string {
	switch configured {
	case "Username":
		return i18n.Gettext(m, "Username")
	case "Email":
		return i18n.Gettext(m, "Email")
	case "Email address":
		return i18n.Gettext(m, "Email address")
	}
	return configured
}

// replaceText assembles a translated sentence before templ escapes it. A
// substituted model name, label or actor is never scanned for another token.
func replaceText(pattern string, pairs ...string) string {
	return strings.NewReplacer(pairs...).Replace(pattern)
}

func auditActionLabel(m i18n.Messages, action string) string {
	switch Action(action) {
	case ActionAdd:
		return i18n.Pgettext(m, "audit operation", "add")
	case ActionChange:
		return i18n.Pgettext(m, "audit operation", "change")
	case ActionDelete:
		return i18n.Pgettext(m, "audit operation", "delete")
	case ActionPublish:
		return i18n.Pgettext(m, "audit operation", "publish")
	}
	return action
}

// All choice widgets on a page share one localized set of live announcements.
func choiceMessages(m i18n.Messages, enabled bool) templ.Attributes {
	if !enabled {
		return nil
	}
	return templ.Attributes{
		"data-choice-summary":       i18n.Gettext(m, "Page {page}. Choices shown: {choices}. Selected: {selected}."),
		"data-choice-summary-more":  i18n.Gettext(m, "Page {page}. Choices shown: {choices}. Selected: {selected}. More choices available."),
		"data-choice-loading":       i18n.Gettext(m, "Loading choices…"),
		"data-choice-waiting":       i18n.Gettext(m, "Waiting to search…"),
		"data-choice-invalid-query": i18n.Gettext(m, "Search text is too long or contains an unsupported character."),
		"data-choice-error":         i18n.Gettext(m, "Could not load choices. Your selection is unchanged. Try Search again."),
	}
}

// InterfaceMessages returns the Admin message domain for a rendered component,
// including project overrides. Components rendered outside an Admin response
// get the zero Messages value and can still display their source text.
func InterfaceMessages(ctx context.Context) i18n.Messages { return localeFrom(ctx).messages }
