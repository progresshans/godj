package gettextcatalog

import (
	"errors"
	"fmt"
	"go/constant"
	"go/token"
	"regexp"
	"strconv"
	"strings"
)

// A gettext rule is an integer expression over n. Compile the constrained
// grammar once at load time. go/constant preserves exact large intermediate
// values, including arithmetic beyond int64 before selecting a small form.
type expression func(constant.Value) constant.Value

type pluralRule struct {
	forms    int
	evaluate expression
}

var (
	ruleHeader = regexp.MustCompile(`^\s*nplurals\s*=\s*([0-9]+)\s*;\s*plural\s*=\s*([^;]+?)\s*;?\s*$`)
	ruleToken  = regexp.MustCompile(`[0-9]+|[A-Za-z_]+|&&|\|\||!=|==|>=|<=|\s+|.`)
	zero       = constant.MakeInt64(0)
	one        = constant.MakeInt64(1)
)

func compileRule(header string) (pluralRule, error) {
	if len(header) > 1000 {
		return pluralRule{}, errors.New("plural formula exceeds 1000 bytes")
	}
	fields := ruleHeader.FindStringSubmatch(header)
	if fields == nil {
		return pluralRule{}, errors.New("invalid Plural-Forms header")
	}
	size, err := strconv.Atoi(fields[1])
	if err != nil || size < 1 || size > 64 {
		return pluralRule{}, errors.New("catalog must use 1 to 64 plural forms")
	}
	var parser ruleParser
	for _, t := range ruleToken.FindAllString(fields[2], -1) {
		if strings.TrimSpace(t) != "" {
			parser.tokens = append(parser.tokens, t)
		}
	}
	expr, err := parser.conditional()
	if err != nil {
		return pluralRule{}, err
	}
	if parser.peek() != "" {
		return pluralRule{}, fmt.Errorf("unexpected plural token %q", parser.peek())
	}
	return pluralRule{size, expr}, nil
}

func (r pluralRule) index(n int64) (int, bool) {
	v := r.evaluate(constant.MakeInt64(n))
	if v.Kind() != constant.Int {
		return 0, false
	}
	idx, exact := constant.Int64Val(v)
	if !exact || idx < 0 || idx >= int64(r.forms) {
		return 0, false
	}
	return int(idx), true
}

type ruleParser struct{ tokens []string }

func (p *ruleParser) peek() string {
	if len(p.tokens) == 0 {
		return ""
	}
	return p.tokens[0]
}
func (p *ruleParser) take(text string) bool {
	if p.peek() != text {
		return false
	}
	p.tokens = p.tokens[1:]
	return true
}

func (p *ruleParser) conditional() (expression, error) {
	cond, err := p.binary(1)
	if err != nil || !p.take("?") {
		return cond, err
	}
	yes, err := p.conditional()
	if err != nil {
		return nil, err
	}
	if !p.take(":") {
		return nil, errors.New("plural conditional requires ':'")
	}
	no, err := p.conditional()
	if err != nil {
		return nil, err
	}
	return func(n constant.Value) constant.Value {
		v := cond(n)
		if v.Kind() == constant.Unknown {
			return v
		}
		if constant.Sign(v) != 0 {
			return yes(n)
		}
		return no(n)
	}, nil
}

type op struct {
	kind       token.Token
	precedence int
}

var operators = map[string]op{
	"||": {token.LOR, 1}, "&&": {token.LAND, 2}, "==": {token.EQL, 3}, "!=": {token.NEQ, 3},
	"<": {token.LSS, 4}, "<=": {token.LEQ, 4}, ">": {token.GTR, 4}, ">=": {token.GEQ, 4},
	"+": {token.ADD, 5}, "-": {token.SUB, 5}, "*": {token.MUL, 6}, "/": {token.QUO, 6}, "%": {token.REM, 6},
}

func (p *ruleParser) binary(minimum int) (expression, error) {
	left, err := p.primary()
	if err != nil {
		return nil, err
	}
	for {
		text := p.peek()
		operator, ok := operators[text]
		if !ok || operator.precedence < minimum {
			break
		}
		p.take(text)
		right, err := p.binary(operator.precedence + 1)
		if err != nil {
			return nil, err
		}
		left = combine(operator.kind, left, right)
	}
	return left, nil
}

func (p *ruleParser) primary() (expression, error) {
	switch {
	case p.take("!"):
		e, err := p.primary()
		if err != nil {
			return nil, err
		}
		return func(n constant.Value) constant.Value {
			v := e(n)
			if v.Kind() == constant.Unknown {
				return v
			}
			return truth(constant.Sign(v) == 0)
		}, nil
	case p.take("("):
		e, err := p.conditional()
		if err != nil {
			return nil, err
		}
		if !p.take(")") {
			return nil, errors.New("unclosed plural expression")
		}
		return e, nil
	case p.take("n"):
		return func(n constant.Value) constant.Value { return n }, nil
	}
	text := p.peek()
	if text == "" || text[0] < '0' || text[0] > '9' {
		return nil, fmt.Errorf("expected an integer, n or '(' in plural rule, got %q", text)
	}
	p.take(text)
	digits := strings.TrimLeft(text, "0")
	v := zero
	if digits != "" {
		v = constant.MakeFromLiteral(digits, token.INT, 0)
	}
	return func(constant.Value) constant.Value { return v }, nil
}
func truth(b bool) constant.Value {
	if b {
		return one
	}
	return zero
}
func combine(operator token.Token, left, right expression) expression {
	return func(n constant.Value) constant.Value {
		x := left(n)
		if x.Kind() == constant.Unknown {
			return x
		}
		if operator == token.LAND && constant.Sign(x) == 0 || operator == token.LOR && constant.Sign(x) != 0 {
			return x
		}
		y := right(n)
		if y.Kind() == constant.Unknown {
			return y
		}
		switch operator {
		case token.LAND, token.LOR:
			return y
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return truth(constant.Compare(x, operator, y))
		case token.QUO, token.REM:
			if constant.Sign(y) == 0 {
				return constant.MakeUnknown()
			}
			// CPython gettext evaluates / as floor division. Modulo has the sign of
			// the divisor, including when the caller supplies a negative quantity.
			rem := constant.BinaryOp(x, token.REM, y)
			roundDown := constant.Sign(rem) != 0 && constant.Sign(rem) != constant.Sign(y)
			if operator == token.REM {
				if roundDown {
					return constant.BinaryOp(rem, token.ADD, y)
				}
				return rem
			}
			q := constant.BinaryOp(x, token.QUO_ASSIGN, y)
			if roundDown {
				return constant.BinaryOp(q, token.SUB, one)
			}
			return q
		default:
			return constant.BinaryOp(x, operator, y)
		}
	}
}
