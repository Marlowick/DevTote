package calc

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// scope holds the variables a sheet defines, in the order the lines define
// them.
type scope struct {
	values map[string]float64
	order  []string
}

func newScope() *scope { return &scope{values: make(map[string]float64)} }

func (s *scope) get(name string) (float64, bool) {
	v, ok := s.values[name]
	return v, ok
}

func (s *scope) set(name string, v float64) {
	if _, ok := s.values[name]; !ok {
		s.order = append(s.order, name)
	}
	s.values[name] = v
}

// answer is what an expression is worth: a number, and the text to show
// for it when the number is a date's timestamp and the person wants the
// date.
type answer struct {
	value float64
	text  string
}

// String returns what a person reads for the answer.
func (a answer) String() string {
	if a.text != "" {
		return a.text
	}
	return format(a.value)
}

// evaluate parses and evaluates expr, returning its answer and the
// expression with its variables replaced, which is the same text when it
// has none.
func evaluate(expr string, sc *scope) (answer, string, error) {
	toks, err := lex(expr)
	if err != nil {
		return answer{}, "", err
	}
	if len(toks) == 0 {
		return answer{}, "", fmt.Errorf("empty expression")
	}
	p := &parser{toks: toks, sc: sc}
	a, err := p.parseExpr()
	if err != nil {
		return answer{}, "", err
	}
	if p.pos < len(p.toks) {
		return answer{}, "", fmt.Errorf("unexpected %q", p.toks[p.pos].text)
	}
	return a, p.subst(), nil
}

// tokenKind says what a token is.
type tokenKind int

const (
	tokNumber tokenKind = iota
	tokName
	tokOp
	tokLParen
	tokRParen
	tokComma
)

// token is one piece of an expression.
type token struct {
	kind tokenKind
	text string
	num  float64
}

// lex splits expr into tokens.
func lex(expr string) ([]token, error) {
	var out []token
	i := 0
	for i < len(expr) {
		c := expr[i]
		switch {
		case c == ' ' || c == '\t':
			i++
		case c >= '0' && c <= '9' || c == '.':
			start := i
			seenDot := false
			for i < len(expr) {
				ch := expr[i]
				if ch >= '0' && ch <= '9' {
					i++
					continue
				}
				if ch == '.' && !seenDot {
					seenDot = true
					i++
					continue
				}
				break
			}
			text := expr[start:i]
			n, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return nil, fmt.Errorf("bad number %q", text)
			}
			out = append(out, token{kind: tokNumber, text: text, num: n})
		case isNameStart(c):
			start := i
			for i < len(expr) && isNamePart(expr[i]) {
				i++
			}
			out = append(out, token{kind: tokName, text: expr[start:i]})
		case c == '(':
			out = append(out, token{kind: tokLParen, text: "("})
			i++
		case c == ')':
			out = append(out, token{kind: tokRParen, text: ")"})
			i++
		case c == ',':
			out = append(out, token{kind: tokComma, text: ","})
			i++
		case strings.IndexByte("+-*/^%", c) >= 0:
			out = append(out, token{kind: tokOp, text: string(c)})
			i++
		default:
			return nil, fmt.Errorf("unexpected %q", string(c))
		}
	}
	return out, nil
}

func isNameStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
}

func isNamePart(c byte) bool {
	return isNameStart(c) || c >= '0' && c <= '9'
}

// replaced reports whether a name was replaced by its value while reading:
// a line that only rewrote spacing shows its value alone.
//
// parser evaluates tokens as it reads them, with the usual precedence:
// + and - lowest, then * / %, then ^, then unary -, then a call or a name.
type parser struct {
	toks []token
	pos  int
	sc   *scope
	// parts is the expression rewritten: numbers as their own text, names
	// replaced by their value, which is what a line shows before its "=".
	parts []string
	// replaced reports whether a variable was replaced, which is what makes
	// the rewritten text worth showing: spacing alone is not.
	replaced bool
}

func (p *parser) peek() (token, bool) {
	if p.pos >= len(p.toks) {
		return token{}, false
	}
	return p.toks[p.pos], true
}

func (p *parser) next() (token, bool) {
	t, ok := p.peek()
	if ok {
		p.pos++
	}
	return t, ok
}

func (p *parser) parseExpr() (answer, error) {
	v, err := p.parseTerm()
	if err != nil {
		return answer{}, err
	}
	for {
		t, ok := p.peek()
		if !ok || t.kind != tokOp || (t.text != "+" && t.text != "-") {
			return v, nil
		}
		p.parts = append(p.parts, t.text)
		p.next()
		r, err := p.parseTerm()
		if err != nil {
			return answer{}, err
		}
		if t.text == "+" {
			v = answer{value: v.value + r.value}
		} else {
			v = answer{value: v.value - r.value}
		}
	}
}

func (p *parser) parseTerm() (answer, error) {
	v, err := p.parsePower()
	if err != nil {
		return answer{}, err
	}
	for {
		t, ok := p.peek()
		if !ok || t.kind != tokOp {
			return v, nil
		}
		switch t.text {
		case "*", "/", "%":
		default:
			return v, nil
		}
		p.parts = append(p.parts, t.text)
		p.next()
		r, err := p.parsePower()
		if err != nil {
			return answer{}, err
		}
		switch t.text {
		case "*":
			v = answer{value: v.value * r.value}
		case "/":
			if r.value == 0 {
				return answer{}, errDivideByZero
			}
			v = answer{value: v.value / r.value}
		case "%":
			if r.value == 0 {
				return answer{}, errDivideByZero
			}
			v = answer{value: math.Mod(v.value, r.value)}
		}
	}
}

func (p *parser) parsePower() (answer, error) {
	base, err := p.parseUnary()
	if err != nil {
		return answer{}, err
	}
	if t, ok := p.peek(); ok && t.kind == tokOp && t.text == "^" {
		p.parts = append(p.parts, "^")
		p.next()
		exp, err := p.parsePower()
		if err != nil {
			return answer{}, err
		}
		return answer{value: math.Pow(base.value, exp.value)}, nil
	}
	return base, nil
}

func (p *parser) parseUnary() (answer, error) {
	if t, ok := p.peek(); ok && t.kind == tokOp && (t.text == "-" || t.text == "+") {
		p.parts = append(p.parts, t.text)
		p.next()
		v, err := p.parseUnary()
		if err != nil {
			return answer{}, err
		}
		if t.text == "-" {
			return answer{value: -v.value}, nil
		}
		return answer{value: v.value}, nil
	}
	return p.parseAtom()
}

func (p *parser) parseAtom() (answer, error) {
	t, ok := p.next()
	if !ok {
		return answer{}, fmt.Errorf("expression ends where a value should be")
	}
	switch t.kind {
	case tokNumber:
		p.parts = append(p.parts, t.text)
		return answer{value: t.num}, nil
	case tokLParen:
		p.parts = append(p.parts, "(")
		v, err := p.parseExpr()
		if err != nil {
			return answer{}, err
		}
		if nt, ok := p.next(); !ok || nt.kind != tokRParen {
			return answer{}, fmt.Errorf("missing )")
		}
		p.parts = append(p.parts, ")")
		return answer{value: v.value}, nil
	case tokName:
		return p.callOrName(t.text)
	}
	return answer{}, fmt.Errorf("unexpected %q", t.text)
}

// callOrName evaluates a name: a function call when a "(" follows it, a
// constant or a variable's value otherwise.
func (p *parser) callOrName(name string) (answer, error) {
	if t, ok := p.peek(); ok && t.kind == tokLParen {
		p.next()
		args, texts, err := p.parseArgs()
		if err != nil {
			return answer{}, err
		}
		a, err := call(name, args)
		if err != nil {
			return answer{}, err
		}
		p.parts = append(p.parts, name+"("+strings.Join(texts, ", ")+")")
		return a, nil
	}
	if v, ok := constants[name]; ok {
		p.parts = append(p.parts, name)
		return answer{value: v}, nil
	}
	if v, ok := p.sc.get(name); ok {
		p.parts = append(p.parts, format(v))
		p.replaced = true
		return answer{value: v}, nil
	}
	return answer{}, fmt.Errorf("%s", undefined(name))
}

// parseArgs reads a call's arguments, and the text each was rewritten to.
func (p *parser) parseArgs() ([]float64, []string, error) {
	var (
		args  []float64
		texts []string
	)
	if t, ok := p.peek(); ok && t.kind == tokRParen {
		p.next()
		return args, texts, nil
	}
	for {
		// Each argument is rewritten on its own, so that the substitution
		// shows the variable's value in place of its name.
		start := len(p.parts)
		a, err := p.parseExpr()
		if err != nil {
			return nil, nil, err
		}
		texts = append(texts, strings.Join(p.parts[start:], " "))
		p.parts = p.parts[:start]
		args = append(args, a.value)
		t, ok := p.next()
		if !ok {
			return nil, nil, fmt.Errorf("missing )")
		}
		if t.kind == tokRParen {
			return args, texts, nil
		}
		if t.kind != tokComma {
			return nil, nil, fmt.Errorf("expected , or ), got %q", t.text)
		}
	}
}

// subst joins the rewritten parts into the expression as it reads with the
// variables replaced, and is empty when none was.
func (p *parser) subst() string {
	if !p.replaced {
		return ""
	}
	return strings.Join(p.parts, " ")
}

// constants are the names a sheet knows without defining them.
var constants = map[string]float64{
	"pi":  math.Pi,
	"e":   math.E,
	"tau": 2 * math.Pi,
}
