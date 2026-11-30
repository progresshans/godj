// Package migrationsql owns the portable syntax and typed parameters of authored migration SQL.
package migrationsql

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/progresshans/godj/internal/identifiers"
	"github.com/progresshans/godj/internal/irresource"
	"github.com/progresshans/godj/schema/ir"
)

// Statement is one SQL command. Outside SQL quotes, %s binds the next
// parameter and {{schema}} expands to the configured, quoted SQL namespace.
// A nil parameter is SQL NULL. The project owns the SQL text.
type Statement struct {
	SQL    string       `json:"sql"`
	Params []*ir.Scalar `json:"params"`
}

const (
	MaxItems = 2048
	MaxBytes = 1 << 20
)

func Clone(list []Statement) []Statement {
	out := slices.Clone(list)
	for i, s := range out {
		out[i].Params = slices.Clone(s.Params)
		for j, arg := range s.Params {
			if arg != nil {
				value := *arg
				out[i].Params[j] = &value
			}
		}
	}
	return out
}

// Resources bounds caller-owned input before cloning or escaping it. Count
// even inactive scalar fields, which will be rejected by scalar validation.
func Resources(list []Statement) (nodes, size int, err error) {
	if len(list) > MaxItems {
		return 0, 0, errors.New("too many migration SQL statements")
	}
	nodes = len(list)
	add := func(s string) bool {
		if len(s) > MaxBytes-size {
			return false
		}
		size += len(s)
		return true
	}
	for _, s := range list {
		if len(s.Params) > MaxItems || nodes+len(s.Params) > 65536 || !add(s.SQL) {
			return 0, 0, errors.New("migration SQL exceeds its statement or parameter limit")
		}
		nodes += len(s.Params)
		for _, p := range s.Params {
			if p == nil {
				continue
			}
			for _, v := range [...]string{string(p.Kind), p.String, p.Binary, p.JSON, p.UUID, p.FloatBits, p.Decimal, p.Duration, p.Date, p.Time, p.DateTime} {
				if !add(v) {
					return 0, 0, errors.New("migration SQL parameter bytes exceed the definition limit")
				}
			}
		}
	}
	return nodes, size, nil
}

func Validate(list []Statement) error {
	if _, _, err := Resources(list); err != nil {
		return err
	}
	for i, s := range list {
		if _, err := Expand(s, "main", func(int, *ir.Scalar) (string, error) { return "%s", nil }); err != nil {
			return fmt.Errorf("SQL statement %d: %w", i, err)
		}
	}
	return nil
}

func Charge(b *irresource.Budget, path string, list []Statement) error {
	nodes, size, err := Resources(list)
	if err != nil {
		return err
	}
	if err := b.ConsumeNodes(path, nodes); err != nil {
		return err
	}
	return b.ConsumeStringBytes(path, size)
}

// Expand substitutes only unquoted template tokens. The callback receives the one-based bind position.
func Expand(s Statement, namespace string, parameter func(int, *ir.Scalar) (string, error)) (string, error) {
	text := strings.TrimSpace(s.SQL)

	if !identifiers.SQL(namespace) || text == "" || !utf8.ValidString(text) ||
		strings.IndexFunc(text, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' && r != '\r' }) >= 0 {
		return "", errors.New("expected one transactional SQL statement")
	}
	var out strings.Builder
	count := 0
	started, ended := false, false
	for i := 0; i < len(text); {
		ch := text[i]
		switch {
		case strings.HasPrefix(text[i:], "--"):
			end := strings.IndexAny(text[i:], "\r\n")
			if end < 0 {
				i = len(text)
			} else {
				i += end + 1
			}
			if started {
				out.WriteByte(' ')
			}
		case strings.HasPrefix(text[i:], "/*"):
			rest := text[i+2:]
			end := strings.Index(rest, "*/")
			if end < 0 || strings.Contains(rest[:end], "/*") {
				return "", errors.New("invalid or nested migration SQL comment")
			}
			if started {
				out.WriteByte(' ')
			}
			i += end + 4
		case (!started || ended) && (ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n'):
			i++
		case ended:
			return "", errors.New("each migration SQL entry must contain exactly one statement")
		case ch == ';' && started:
			ended = true
			i++
		case isWordStart(ch):
			end := i + 1
			for end < len(text) && (isWordStart(text[end]) || text[end] >= '0' && text[end] <= '9') {
				end++
			}
			word := text[i:end]
			if !started {
				switch strings.ToUpper(word) {
				case "INSERT", "UPDATE", "DELETE", "SELECT", "WITH", "CREATE", "ALTER", "DROP":
				default:
					return "", errors.New("statement is outside the migration transaction contract")
				}
				started = true
			}
			if protectedName(word) {
				return "", errors.New("migration SQL refers to reserved migration storage")
			}
			out.WriteString(word)
			i = end
		case !started:
			return "", errors.New("missing SQL command")
		case ch == '\'' || ch == '"':
			end := i + 1
			for {
				if end >= len(text) || text[end] == '\\' || text[end] == '\r' || text[end] == '\t' || text[end] == ';' {
					return "", errors.New("invalid SQL quote; use a bound parameter for data")
				}
				if text[end] == ch {
					end++
					if end == len(text) || text[end] != ch {
						break
					}
				}
				end++
			}
			if protectedName(text[i+1 : end-1]) {
				return "", errors.New("migration SQL refers to reserved migration storage")
			}
			out.WriteString(text[i:end])
			i = end
		case strings.HasPrefix(text[i:], "{{schema}}"):
			out.WriteString(`"` + namespace + `"`)
			i += len("{{schema}}")
		case strings.HasPrefix(text[i:], "%%"):
			out.WriteByte('%')
			i += 2
		case strings.HasPrefix(text[i:], "%s"):
			if (i > 0 && wordByte(text[i-1])) || (i+2 < len(text) && wordByte(text[i+2])) {
				return "", errors.New("SQL parameter must be a separate token")
			}
			if count >= len(s.Params) {
				return "", errors.New("SQL placeholder has no parameter")
			}
			p := s.Params[count]
			if p != nil {
				if err := p.Validate(); err != nil {
					return "", err
				}
			}
			count++
			token, err := parameter(count, p)
			if err != nil {
				return "", err
			}
			out.WriteString(token)
			i += 2
		case strings.HasPrefix(text[i:], "::"):
			out.WriteString("::")
			i += 2
		case ch == '\t' || ch == '\r':
			out.WriteByte(' ')
			i++
		case strings.ContainsRune("?`[]$:@{}\\", rune(ch)):
			return "", errors.New("use standard SQL quoting, %s parameters and individual statements")
		default:
			out.WriteByte(ch)
			i++
		}
	}
	if !started {
		return "", errors.New("missing SQL command")
	}
	if count != len(s.Params) {
		return "", errors.New("unused migration SQL parameter")
	}
	return strings.TrimSpace(out.String()), nil
}

func wordByte(b byte) bool { return isWordStart(b) || b >= '0' && b <= '9' || b >= utf8.RuneSelf }

func isWordStart(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b == '_'
}

func protectedName(word string) bool {
	return strings.EqualFold(word, "godj_migrations") || strings.EqualFold(word, "godj_migration_revision")
}
