// Package i18n selects a project's supported language for an HTTP representation.
package i18n

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/language"
)

// Config lists the available representations. The default must be supported.
// An empty CookieName disables reading a language preference from cookies.
type Config struct {
	Default    string
	Supported  []string
	CookieName string
}

// Languages owns a read-only copy of the supported tags in declaration order.
type Languages struct {
	fallback language.Tag
	byName   map[string]language.Tag
	regional map[string]language.Tag
	cookie   string
}

func NewLanguages(config Config) (*Languages, error) {
	p := &Languages{cookie: config.CookieName, byName: make(map[string]language.Tag), regional: make(map[string]language.Tag)}
	if p.cookie != "" && (&http.Cookie{Name: p.cookie}).Valid() != nil {
		return nil, fmt.Errorf("i18n: invalid language cookie name")
	}
	for _, name := range config.Supported {
		tag, ok := parseTag(name)
		if !ok {
			return nil, fmt.Errorf("i18n: invalid supported language %q", name)
		}
		key := strings.ToLower(tag.String())
		if _, exists := p.byName[key]; exists {
			return nil, fmt.Errorf("i18n: duplicate supported language %q", name)
		}
		p.byName[key] = tag
		if base, _, variant := strings.Cut(key, "-"); variant {
			if _, exists := p.regional[base]; !exists {
				p.regional[base] = tag
			}
		}
	}
	fallback, ok := parseTag(config.Default)
	if !ok {
		return nil, fmt.Errorf("i18n: invalid default language")
	}
	p.fallback, ok = p.byName[strings.ToLower(fallback.String())]
	if !ok {
		return nil, fmt.Errorf("i18n: default language must be supported")
	}
	return p, nil
}

const maxLanguageBytes = 500

// Supported returns the canonical tags a user can explicitly choose.
func (p *Languages) Supported() []string {
	if p == nil {
		return nil
	}
	names := make([]string, 0, len(p.byName))
	for _, tag := range p.byName {
		names = append(names, tag.String())
	}
	slices.Sort(names)
	return names
}

// SupportedTag resolves an explicit choice without substituting a parent
// language or a regional alternative as HTTP negotiation does.
func (p *Languages) SupportedTag(name string) (language.Tag, bool) {
	if p == nil {
		return language.Und, false
	}
	tag, ok := parseTag(name)
	if !ok {
		return language.Und, false
	}
	tag, ok = p.byName[strings.ToLower(tag.String())]
	return tag, ok
}

var (
	tagPattern   = regexp.MustCompile(`(?i)^[a-z]{1,8}(?:-[a-z0-9]{1,8})*$`)
	rangePattern = regexp.MustCompile(`(?i)^([a-z]{1,8}(?:-[a-z0-9]{1,8})*|\*)(?:[ \t]*;[ \t]*q=(0(?:\.[0-9]{0,3})?|1(?:\.0{0,3})?))?$`)
)

func parseTag(name string) (language.Tag, bool) {
	if len(name) > maxLanguageBytes || !tagPattern.MatchString(name) {
		return language.Und, false
	}
	tag, err := language.Parse(name)
	return tag, err == nil && tag != language.Und
}

// match tries the exact tag and its less specific subtags, then a configured
// regional variant of the same language. It never substitutes an unrelated language.
func (p *Languages) match(name string) (language.Tag, bool) {
	if len(name) > maxLanguageBytes {
		end := strings.LastIndexByte(name[:maxLanguageBytes], '-')
		if end < 1 {
			return language.Und, false
		}
		name = name[:end]
	}
	tag, ok := parseTag(name)
	if !ok {
		return language.Und, false
	}
	key := strings.ToLower(tag.String())
	if supported, ok := p.byName[key]; ok {
		return supported, true
	}
	// Django names the Chinese script catalog before a generic zh catalog
	// for these regional tags. The two scripts are distinct translations.
	script := ""
	switch key {
	case "zh-cn", "zh-my", "zh-sg":
		script = "zh-hans"
	case "zh-hk", "zh-mo", "zh-tw":
		script = "zh-hant"
	}
	if supported, ok := p.byName[script]; ok {
		return supported, true
	}
	for {
		i := strings.LastIndexByte(key, '-')
		if i < 0 {
			break
		}
		key = key[:i]
		if supported, ok := p.byName[key]; ok {
			return supported, true
		}
	}
	variant, ok := p.regional[key]
	return variant, ok
}

// Selection is a value for one request. Requests share no active-language state.
type Selection struct {
	tag          language.Tag
	varyCookie   bool
	personalized bool
}

func (s Selection) Tag() language.Tag { return s.tag }

// Select negotiates a public representation using the configured cookie,
// Accept-Language, and the project default. Only supported tags escape.
func (p *Languages) Select(r *http.Request) Selection {
	return p.selectLanguage(r, "", false)
}

// SelectForUser first checks a preference supplied by the application.
// Use this for every response on a personalized route, including guests and
// users without a preference. A shared cache must not serve a guest's default
// response before the application has a chance to resolve the next user.
func (p *Languages) SelectForUser(r *http.Request, preferred string) Selection {
	return p.selectLanguage(r, preferred, true)
}

func (p *Languages) selectLanguage(r *http.Request, preferred string, personalized bool) Selection {
	if p == nil || p.fallback == language.Und {
		return Selection{personalized: personalized}
	}
	s := Selection{tag: p.fallback, varyCookie: p.cookie != "", personalized: personalized}
	if preferred != "" {
		if tag, ok := p.match(preferred); ok {
			s.tag = tag
			return s
		}
	}
	if r == nil {
		return s
	}
	if p.cookie != "" {
		if c, err := r.Cookie(p.cookie); err == nil {
			if tag, ok := p.match(c.Value); ok {
				s.tag = tag
				return s
			}
		}
	}
	s.tag = p.fromHeader(r.Header.Values("Accept-Language"))
	return s
}

// Django bounds negotiation at 500 bytes and keeps only whole ranges before
// that limit. Apply the same bound across multiple HTTP field lines.
func boundedHeader(lines []string) string {
	var b strings.Builder
	for i, line := range lines {
		if i != 0 {
			b.WriteByte(',')
		}
		n := min(len(line), maxLanguageBytes+1-b.Len())
		b.WriteString(line[:n])
		if b.Len() > maxLanguageBytes {
			s := b.String()[:maxLanguageBytes]
			if end := strings.LastIndexByte(s, ','); end >= 0 {
				return s[:end]
			}
			return ""
		}
	}
	return b.String()
}

func (p *Languages) fromHeader(lines []string) language.Tag {
	// Django 6.1 ranks zero-weight ranges last and can select one if no
	// higher-ranked supported range matched.
	selected, best := p.fallback, -1.0
	for part := range strings.SplitSeq(boundedHeader(lines), ",") {
		match := rangePattern.FindStringSubmatch(strings.Trim(part, " \t"))
		if match == nil {
			return p.fallback
		}
		weight := 1.0
		if match[2] != "" {
			weight, _ = strconv.ParseFloat(match[2], 64) // the grammar already bounded and validated it
		}
		if weight <= best {
			continue
		}
		if match[1] == "*" {
			selected, best = p.fallback, weight
		} else if tag, ok := p.match(match[1]); ok {
			selected, best = tag, weight
		}
	}
	return selected
}

// Headers returns a detached response header. Existing Content-Language and
// Vary fields survive. Authenticated preferences can depend on state outside
// the request headers, so such responses must not enter a shared cache.
func (s Selection) Headers(existing http.Header) http.Header {
	h := make(http.Header, len(existing)+2)
	for key, values := range existing {
		key = http.CanonicalHeaderKey(key)
		h[key] = append(h[key], values...)
	}
	if s.personalized && !strings.EqualFold(h.Get("Cache-Control"), "no-store") {
		h.Add("Cache-Control", "no-store")
	}
	if s.tag == language.Und {
		return h
	}
	if h.Get("Content-Language") == "" {
		h.Set("Content-Language", s.tag.String())
	}
	if !hasToken(h.Values("Vary"), "*") {
		if !hasToken(h.Values("Vary"), "Accept-Language") {
			h.Add("Vary", "Accept-Language")
		}
		if s.varyCookie && !hasToken(h.Values("Vary"), "Cookie") {
			h.Add("Vary", "Cookie")
		}
	}
	return h
}

func hasToken(values []string, want string) bool {
	for _, line := range values {
		for token := range strings.SplitSeq(line, ",") {
			if strings.EqualFold(strings.TrimSpace(token), want) {
				return true
			}
		}
	}
	return false
}
