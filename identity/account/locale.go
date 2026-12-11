package identityaccount

import (
	_ "embed"
	"errors"
	"sync"

	"github.com/leonelquinteros/gotext"
	"github.com/progresshans/godj/i18n"
	"golang.org/x/text/language"
)

//go:generate python3 ../../scripts/compile_catalog.py locale/ko/LC_MESSAGES/account.po

// Only the GNU-compiled, repository-owned catalog is parsed. Compiled servers
// need neither a translation directory nor a tool on the user's PATH.
//
//go:embed locale/ko/LC_MESSAGES/account.mo
var koreanMessages []byte

type accountCatalogs struct {
	languages *i18n.Languages
	korean    map[string]*gotext.Translation
}

var loadAccountCatalogs = sync.OnceValues(func() (*accountCatalogs, error) {
	languages, err := i18n.NewLanguages(i18n.Config{Default: "en", Supported: []string{"en", "ko"}, CookieName: "godj_language"})
	if err != nil {
		return nil, err
	}
	c := gotext.NewMo()
	c.Parse(koreanMessages)
	if c.Language != "ko" {
		return nil, errors.New("identity/account: invalid embedded Korean catalog")
	}
	entries := c.GetDomain().GetTranslations()
	delete(entries, "") // gettext reserves the empty identifier for metadata.
	return &accountCatalogs{languages: languages, korean: entries}, nil
})

func (c *accountCatalogs) text(tag language.Tag) func(string) string {
	return func(source string) string {
		if tag == language.Korean {
			if message := c.korean[source]; message != nil {
				return message.Get()
			}
		}
		return source
	}
}
