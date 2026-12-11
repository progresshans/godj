package i18n

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"sort"

	"github.com/progresshans/godj/internal/gettextcatalog"
	"golang.org/x/text/language"
)

// Catalog holds a read-only snapshot of one project's message domain.
type Catalog struct {
	byLanguage map[language.Tag]Messages
	languages  Languages
}

// Messages is the lookup chain for one request. Its zero value uses source text.
type Messages struct{ catalogs []*gettextcatalog.Catalog }

// LoadCatalog eagerly loads available language, parent and project-default
// catalogs from a filesystem rooted at locale/. Missing files allow fallback;
// an unreadable or malformed file prevents publishing a partial snapshot.
func (p *Languages) LoadCatalog(ctx context.Context, locales fs.FS, domain string) (*Catalog, error) {
	if p == nil || p.fallback == language.Und || ctx == nil || locales == nil {
		return nil, errors.New("i18n: configured languages, context and locale filesystem are required")
	}
	var names []string
	for name := range p.byName {
		names = append(names, name)
	}
	sort.Strings(names)
	loaded := make(map[language.Tag]*gettextcatalog.Catalog)
	result := &Catalog{byLanguage: make(map[language.Tag]Messages, len(names)), languages: *p}
	for _, name := range names {
		tag := p.byName[name]
		var chain Messages
		var tried []language.Tag
		for _, start := range []language.Tag{tag, p.fallback} {
			for parent := start; parent != language.Und; parent = parent.Parent() {
				if slices.Contains(tried, parent) {
					break
				}
				tried = append(tried, parent)
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				c, known := loaded[parent]
				if !known {
					path, err := gettextcatalog.Path(parent, domain)
					if err != nil {
						return nil, err
					}
					c, err = readCatalog(locales, path, parent)
					if err != nil {
						return nil, fmt.Errorf("i18n: %s: %w", path, err)
					}
					loaded[parent] = c
				}
				if c != nil {
					chain.catalogs = append(chain.catalogs, c)
				}
			}
		}
		result.byLanguage[tag] = chain
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func readCatalog(locales fs.FS, path string, tag language.Tag) (*gettextcatalog.Catalog, error) {
	f, err := locales.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	data, readErr := io.ReadAll(io.LimitReader(f, gettextcatalog.MaxBytes+1))
	if err := errors.Join(readErr, f.Close()); err != nil {
		return nil, err
	}
	return gettextcatalog.Parse(data, tag)
}

// For accepts a selected tag or a regional variant of a supported language.
// Unmatched tags use the project default. No request-time I/O is involved.
func (c *Catalog) For(tag language.Tag) Messages {
	if c == nil {
		return Messages{}
	}
	if m, ok := c.byLanguage[tag]; ok {
		return m
	}
	if matched, ok := c.languages.match(tag.String()); ok {
		return c.byLanguage[matched]
	}
	return c.byLanguage[c.languages.fallback]
}

// Gettext translates a singular message without interpreting formatting verbs.
func Gettext(m Messages, id string) string { return Pgettext(m, "", id) }

// Pgettext translates a singular message in the given context.
func Pgettext(m Messages, context, id string) string {
	for _, c := range m.catalogs {
		if text, ok := c.Lookup(context, id, false, 1); ok {
			return text
		}
	}
	return id
}

// Ngettext selects a translated plural form using the catalog's integer rule.
func Ngettext(m Messages, one, many string, n int64) string { return Npgettext(m, "", one, many, n) }

// Npgettext tries contextual plural translations, then unqualified plurals as
// in Django. The final source-language rule uses the singular only for one.
func Npgettext(m Messages, context, one, many string, n int64) string {
	for {
		for _, c := range m.catalogs {
			if text, ok := c.Lookup(context, one, true, n); ok {
				return text
			}
		}
		if context == "" {
			break
		}
		context = ""
	}
	if n == 1 {
		return one
	}
	return many
}
