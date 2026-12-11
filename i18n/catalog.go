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

// Language identifies the most specific loaded catalog in this lookup chain.
// A source-only domain has language.Und. Translate identifies the language
// of an individual message when it comes from a parent or a fallback.
func (m Messages) Language() language.Tag {
	if len(m.catalogs) == 0 {
		return language.Und
	}
	return m.catalogs[0].Language()
}

// LoadCatalog eagerly loads available language, parent and project-default
// catalogs from filesystems rooted at locale/. At each language the first
// root with a translation wins, before trying parent or default languages.
// Missing files allow fallback. An unreadable or malformed file prevents publishing a partial snapshot.
func (p *Languages) LoadCatalog(ctx context.Context, locales fs.FS, domain string, fallbackRoots ...fs.FS) (*Catalog, error) {
	if p == nil || p.fallback == language.Und || ctx == nil || locales == nil {
		return nil, errors.New("i18n: configured languages, context and locale filesystem are required")
	}
	roots := append([]fs.FS{locales}, fallbackRoots...)
	for _, root := range roots {
		if root == nil {
			return nil, errors.New("i18n: nil catalog filesystem")
		}
	}
	var names []string
	for name := range p.byName {
		names = append(names, name)
	}
	sort.Strings(names)
	loaded := make(map[language.Tag][]*gettextcatalog.Catalog)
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
				parts, known := loaded[parent]
				if !known {
					name, err := gettextcatalog.Path(parent, domain)
					if err != nil {
						return nil, err
					}
					for _, root := range roots {
						if err := ctx.Err(); err != nil {
							return nil, err
						}
						part, err := readCatalog(root, name, parent)
						if err != nil {
							return nil, fmt.Errorf("i18n: %s: %w", name, err)
						}
						if part != nil {
							parts = append(parts, part)
						}
					}
					loaded[parent] = parts
				}
				chain.catalogs = append(chain.catalogs, parts...)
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

// Translation carries the language of the catalog that supplied the text.
// A source-string fallback has language.Und because projects own their source language.
type Translation struct {
	Text     string
	Language language.Tag
}

// Translate resolves a plain source string and identifies its actual translation language.
func Translate(m Messages, id string) Translation { return m.singular("", id) }

// TranslatePlural selects a counted translation and identifies its language.
func TranslatePlural(m Messages, one, many string, n int64) Translation {
	return m.plural("", one, many, n)
}

// Gettext translates a singular message without interpreting formatting verbs.
func Gettext(m Messages, id string) string { return m.singular("", id).Text }

// Pgettext translates a singular message in the given context.
func Pgettext(m Messages, context, id string) string { return m.singular(context, id).Text }

func (m Messages) singular(context, id string) Translation {
	for _, c := range m.catalogs {
		if text, ok := c.Lookup(context, id, false, 1); ok {
			return Translation{Text: text, Language: c.Language()}
		}
	}
	return Translation{Text: id}
}

// Ngettext selects a translated plural form using the catalog's integer rule.
func Ngettext(m Messages, one, many string, n int64) string { return m.plural("", one, many, n).Text }

// Npgettext tries contextual plural translations, then unqualified plurals as
// in Django. The source-language rule uses the singular only for one.
func Npgettext(m Messages, context, one, many string, n int64) string {
	return m.plural(context, one, many, n).Text
}

func (m Messages) plural(context, one, many string, n int64) Translation {
	for {
		for _, c := range m.catalogs {
			if text, ok := c.Lookup(context, one, true, n); ok {
				return Translation{Text: text, Language: c.Language()}
			}
		}
		if context == "" {
			break
		}
		context = ""
	}
	if n == 1 {
		return Translation{Text: one}
	}
	return Translation{Text: many}
}
