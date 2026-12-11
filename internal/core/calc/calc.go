// Package calc evaluates one expression per line, as a scratchpad of
// numbers does: each line stands alone, its result shows at its end, and a
// line that is not an expression is left alone.
//
// It is the logic behind the Calc editor: no window, no editor, only text
// in and what each line is worth out.
package calc

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// Kind says what a line is, which decides what shows at its end.
type Kind int

const (
	// KindText is a line with no expression: prose, a blank line, a
	// comment. Nothing shows for it.
	KindText Kind = iota
	// KindValue is an expression, or a bare variable, with a value.
	KindValue
	// KindAssign defines a variable, whose value shows, or an error.
	KindAssign
	// KindError is an expression that could not be evaluated.
	KindError
)

// Line is what a line of the sheet is worth.
type Line struct {
	// Number is the line's, from 1.
	Number int
	// Text is the line as written.
	Text string
	// Kind says what it is.
	Kind Kind
	// Value is the result, formatted: "16" for "2 * 8".
	Value string
	// Subst is the line with its variables replaced by their values, for
	// a line that used them: "2 * 8" for "qty * 8" when qty is 2.
	Subst string
	// Err is what went wrong, for KindError.
	Err string
}

// Result returns what shows at the end of the line: its value, the
// substitution it came from, or its error. It is empty for a line that is
// not an expression.
func (l Line) Result() string {
	switch l.Kind {
	case KindValue, KindAssign:
		if l.Subst != "" && l.Subst != l.Text {
			return l.Subst + " = " + l.Value
		}
		return "= " + l.Value
	case KindError:
		return l.Err
	}
	return ""
}

// Sheet is the evaluation of a text, line by line.
type Sheet struct {
	lines []Line
}

// Lines returns what each line is worth, in order.
func (s *Sheet) Lines() []Line { return s.lines }

// Evaluate reads text as a sheet of expressions, one per line, where a line
// may define a variable that the lines after it use. A line that is not an
// expression is left alone, and does not stop the ones after it.
func Evaluate(text string) *Sheet {
	rows := strings.Split(text, "\n")
	scope := newScope()
	s := &Sheet{lines: make([]Line, 0, len(rows))}
	for i, raw := range rows {
		line := Line{Number: i + 1, Text: raw}
		s.lines = append(s.lines, line)
		out := &s.lines[len(s.lines)-1]
		evaluateLine(strings.TrimSpace(raw), scope, out)
	}
	return s
}

// evaluateLine fills what a line is worth, changing scope when it defines
// a variable.
func evaluateLine(text string, scope *scope, out *Line) {
	if text == "" || strings.HasPrefix(text, "#") || strings.HasPrefix(text, "//") {
		return
	}
	// A bare variable name shows its value, and a bare constant its own.
	if name, ok := bareName(text); ok {
		if c, defined := constants[name]; defined {
			out.Kind, out.Value = KindValue, format(c)
			return
		}
		out.Kind = KindValue
		v, found := scope.get(name)
		if !found {
			out.Kind, out.Err = KindError, undefined(name)
			return
		}
		out.Value = format(v)
		return
	}
	// A line that reads as a sentence stays prose, even with an "=" in it.
	if looksLikeProse(text) {
		return
	}
	// "name = expression" defines it.
	if name, rhs, ok := assignment(text); ok {
		if !isName(name) {
			out.Kind, out.Err = KindError, "a variable's name is a letter followed by letters, digits or _"
			return
		}
		v, subst, err := evaluate(rhs, scope)
		if err != nil {
			out.Kind, out.Err = KindError, err.Error()
			return
		}
		scope.set(name, v.value)
		out.Kind, out.Value, out.Subst = KindAssign, v.String(), subst
		return
	}
	// Anything else is an expression, or prose.
	if !looksLikeExpr(text) {
		return
	}
	v, subst, err := evaluate(text, scope)
	if err != nil {
		out.Kind, out.Err = KindError, err.Error()
		return
	}
	out.Kind, out.Value, out.Subst = KindValue, v.String(), subst
	if subst == text {
		out.Subst = ""
	}
}

// looksLikeExpr reports whether text reads as an expression rather than
// prose: it holds a digit or an operator, and no word long enough to be a
// sentence's.
// looksLikeExpr reports whether text reads as an expression rather than as
// prose. A digit settles it: prose with a number in it is still prose.
//
// A line with no digit is an expression only when it is a term the sheet
// can read: a call, a name, or a parenthesised expression. Anything with
// words around its operators — "hello *world*" — is writing.
func looksLikeExpr(text string) bool {
	if strings.ContainsAny(text, "0123456789") {
		return !strings.Contains(text, "  ") || !hasWords(text)
	}
	if !strings.ContainsAny(text, "+-*/^%()") {
		return isName(text) || strings.Contains(text, "()")
	}
	// Two operators in a row are writing's marks, as the "**" of emphasis,
	// not an expression: only "**" would read as one, and nothing does.
	if hasDoubleOperator(text) {
		return false
	}
	// Terms with no digits: every operand must be a name, a constant or a
	// parenthesised expression, and nothing else may be written.
	return onlyExprTokens(text)
}

// onlyExprTokens reports whether text holds only what an expression of
// names may hold: names, operators, parentheses, commas and spaces.
func onlyExprTokens(text string) bool {
	for _, r := range text {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
		case r >= '0' && r <= '9':
		case strings.ContainsRune("+-*/^%(),. ", r):
		default:
			return false
		}
	}
	return true
}

// hasDoubleOperator reports whether text holds two operators in a row,
// which as "**" or "//" marks writing rather than arithmetic.
func hasDoubleOperator(text string) bool {
	var prev byte
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c == ' ' || c == '\t' {
			continue
		}
		if strings.IndexByte("+-*/^%", c) >= 0 && strings.IndexByte("+-*/^%", prev) >= 0 {
			return true
		}
		prev = c
	}
	return false
}

// hasWords reports whether text holds a run of letters not joined to a
// digit or an operator, as a sentence's words are.
func hasWords(text string) bool {
	for _, w := range strings.Fields(text) {
		if len(w) >= 3 && isAlpha(w) {
			return true
		}
	}
	return false
}

// bareName returns the variable name text is, when it is one alone.
func bareName(text string) (string, bool) {
	if !isName(text) {
		return "", false
	}
	return text, true
}

// assignment splits "name = expression", when text is one.
func assignment(text string) (name, rhs string, ok bool) {
	// Not "==", and not a comparison.
	i := strings.IndexByte(text, '=')
	if i <= 0 {
		return "", "", false
	}
	if i+1 < len(text) && text[i+1] == '=' {
		return "", "", false
	}
	if i > 0 && strings.ContainsRune("<>!=", rune(text[i-1])) {
		return "", "", false
	}
	return strings.TrimSpace(text[:i]), strings.TrimSpace(text[i+1:]), true
}

// isName reports whether s names a variable: a letter, then letters, digits
// or underscores.
func isName(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		switch {
		case r == '_':
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
			if i == 0 {
				return false
			}
		case r > 127:
			// Undefined names in other scripts are prose, not variables.
			return false
		default:
			return false
		}
	}
	return true
}

// format writes a number as a person reads it: no trailing zeros, no
// exponent for ordinary magnitudes, and enough digits to be exact.
func format(v float64) string {
	switch {
	case math.IsNaN(v):
		return "NaN"
	case math.IsInf(v, 1):
		return "∞"
	case math.IsInf(v, -1):
		return "-∞"
	}
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return strconv.FormatInt(int64(v), 10)
	}
	s := strconv.FormatFloat(v, 'g', 12, 64)
	if strings.Contains(s, "e") {
		return s
	}
	return strings.TrimRight(strings.TrimRight(s, "0"), ".")
}

// undefined is the error for a name the sheet does not define.
func undefined(name string) string { return "undefined variable: " + name }

// errDivideByZero is what a division by zero reads as.
var errDivideByZero = fmt.Errorf("division by zero")

// now is what datetime() reads when given no timestamp, so that a test can
// hold it still.
var now = time.Now

// looksLikeProse reports whether text reads as writing rather than as a
// definition: "1 + 1 = 2" states something, and "Note: a = b" is a note.
// Neither defines a variable, so neither is evaluated.
func looksLikeProse(text string) bool {
	left, right, ok := strings.Cut(text, "=")
	if !ok {
		return false
	}
	// A statement's left side is not a single name: an equation computes,
	// and a sentence has words in it.
	if hasOperator(left) && countWords(left) == 0 {
		return true
	}
	// A sentence has words of three letters or more on either side.
	return countWords(left) >= 2 || countWords(right) >= 2
}

// countWords returns how many words of three letters or more text holds.
func countWords(text string) int {
	n := 0
	for _, w := range strings.Fields(text) {
		if len(w) >= 3 && isAlpha(w) {
			n++
		}
	}
	return n
}

// hasOperator reports whether text holds an arithmetic operator.
func hasOperator(text string) bool {
	return strings.ContainsAny(text, "+-*/^%")
}

// isAlpha reports whether s is all letters.
func isAlpha(s string) bool {
	for _, r := range s {
		if r < 'a' || r > 'z' && r < 'A' || r > 'Z' {
			return false
		}
	}
	return s != ""
}
