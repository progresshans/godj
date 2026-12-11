// Package gettextcatalog owns GoDj's compiled UTF-8 gettext catalog contract.
package gettextcatalog

import (
	"encoding/binary"
	"errors"
	"fmt"
	"mime"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/chai2010/gettext-go/mo"
	"golang.org/x/text/language"
)

const MaxBytes = 16 << 20

var domainName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)

// Path is relative to a project's locale directory. GNU uses underscores for
// territory and script subtags; callers select a canonical BCP 47 language.
func Path(tag language.Tag, domain string) (string, error) {
	if tag == language.Und || !domainName.MatchString(domain) {
		return "", fmt.Errorf("invalid catalog language or domain: %q / %q", tag, domain)
	}
	return path.Join(strings.ReplaceAll(tag.String(), "-", "_"), "LC_MESSAGES", domain+".mo"), nil
}

type key struct{ context, id string }
type entry struct {
	text  string
	forms []string
}
type Catalog struct {
	entries map[key]entry
	tag     language.Tag
	rule    pluralRule
}

func Parse(data []byte, tag language.Tag) (*Catalog, error) {
	if err := checkTables(data); err != nil {
		return nil, err
	}
	file, err := mo.Load(data)
	if err != nil {
		return nil, err
	}
	h := file.MimeHeader
	actual, err := language.Parse(strings.ReplaceAll(h.Language, "_", "-"))
	if err != nil || actual != tag {
		return nil, fmt.Errorf("catalog language %q does not match %s", h.Language, tag)
	}
	media, params, err := mime.ParseMediaType(h.ContentType)
	if err != nil || media != "text/plain" || !strings.EqualFold(params["charset"], "utf-8") {
		return nil, fmt.Errorf("expected a UTF-8 text catalog, got %q", h.ContentType)
	}
	ruleText := h.PluralForms
	if ruleText == "" {
		ruleText = "nplurals=2; plural=(n != 1);"
	}
	rule, err := compileRule(ruleText)
	if err != nil {
		return nil, fmt.Errorf("plural rule: %w", err)
	}
	c := &Catalog{entries: make(map[key]entry, len(file.Messages)), rule: rule, tag: tag}
	for _, m := range file.Messages {
		k := key{m.MsgContext, m.MsgId}
		if _, exists := c.entries[k]; exists || m.MsgId == "" {
			return nil, fmt.Errorf("duplicate or empty catalog message %q", m.MsgId)
		}
		if m.MsgIdPlural != "" && len(m.MsgStrPlural) != rule.forms {
			return nil, fmt.Errorf("message %q has %d plural forms; expected %d", m.MsgId, len(m.MsgStrPlural), rule.forms)
		}
		c.entries[k] = entry{text: m.MsgStr, forms: m.MsgStrPlural}
	}
	return c, nil
}

// The decoder allocates according to the lengths in each directory. Bound them
// against the actual file before decoding, including the cost of repeated ranges.
func checkTables(b []byte) error {
	if len(b) < 28 || len(b) > MaxBytes {
		return errors.New("invalid compiled catalog size")
	}
	var order binary.ByteOrder
	switch binary.LittleEndian.Uint32(b) {
	case mo.MoMagicLittleEndian:
		order = binary.LittleEndian
	case mo.MoMagicBigEndian:
		order = binary.BigEndian
	default:
		return errors.New("invalid GNU MO signature")
	}
	if order.Uint32(b[4:]) != 0 {
		return errors.New("unsupported GNU MO revision")
	}
	size := uint64(len(b))
	count := uint64(order.Uint32(b[8:]))
	if count == 0 || count > 65536 {
		return errors.New("invalid catalog message count")
	}
	var total uint64
	for _, field := range []int{12, 16} {
		base := uint64(order.Uint32(b[field:]))
		if base+count*8 > size {
			return errors.New("incomplete GNU MO directory")
		}
		for i := uint64(0); i < count; i++ {
			pair := b[base+i*8:]
			n := uint64(order.Uint32(pair))
			start := uint64(order.Uint32(pair[4:]))
			end := start + n
			total += n
			if end >= size || b[end] != 0 || total > MaxBytes || !utf8.Valid(b[start:end]) {
				return errors.New("invalid UTF-8 catalog string or length")
			}
		}
	}
	return nil
}

// Language returns the validated language of this MO.
func (c *Catalog) Language() language.Tag { return c.tag }

// Lookup uses this catalog's own rule. Missing slots fall through to the next
// catalog, even when another catalog uses a different plural rule.
func (c *Catalog) Lookup(context, id string, plural bool, n int64) (string, bool) {
	e, ok := c.entries[key{context, id}]
	if !ok {
		return "", false
	}
	if len(e.forms) == 0 {
		return e.text, !plural && e.text != ""
	}
	if !plural {
		n = 1
	}
	index, valid := c.rule.index(n)
	if !valid || index >= len(e.forms) || e.forms[index] == "" {
		return "", false
	}
	return e.forms[index], true
}
