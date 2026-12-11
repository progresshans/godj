package identityaccount

import (
	"context"
	"embed"
	"io/fs"
	"sync"

	"github.com/progresshans/godj/i18n"
	"golang.org/x/text/language"
)

//go:generate python3 ../../scripts/compile_catalog.py locale/ko/LC_MESSAGES/account.po

//go:embed locale/ko/LC_MESSAGES/account.mo
var accountLocales embed.FS

type accountCatalogs struct {
	languages *i18n.Languages
	messages  *i18n.Catalog
}

var loadAccountCatalogs = sync.OnceValues(func() (*accountCatalogs, error) {
	langs, err := i18n.NewLanguages(i18n.Config{Default: "en", Supported: []string{"en", "ko"}, CookieName: "godj_language"})
	if err != nil {
		return nil, err
	}
	files, err := fs.Sub(accountLocales, "locale")
	if err != nil {
		return nil, err
	}
	messages, err := langs.LoadCatalog(context.Background(), files, "account")
	if err != nil {
		return nil, err
	}
	return &accountCatalogs{languages: langs, messages: messages}, nil
})

func (c *accountCatalogs) text(tag language.Tag) func(string) string {
	messages := c.messages.For(tag)
	return func(source string) string { return i18n.Gettext(messages, source) }
}
