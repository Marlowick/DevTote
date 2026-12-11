package editor

import (
	"strconv"
	"strings"

	uieditor "github.com/egoist/mygo/ui/editor"
)

// Unescape turns the escapes written in the text into the characters they
// stand for: a "\n" typed as two characters becomes a line break, a "\t" a
// tab, a "\"" a quote, and a "\\" a single backslash.
//
// It is what a person needs when a string arrives escaped — copied from a
// JSON document, from a log line, from a message on the wire — and is to be
// read as the text it holds. In JSON mode, where the escapes are the
// document's own, it does nothing: a JSON string must keep them.
//
// Selecting the escaped text first says which backslashes are escapes: a
// whole text may hold a path as well, and no rule tells them apart.
func (t *Tab) Unescape() {
	if t.mode == JSON {
		return
	}
	text := t.buf.String()
	sels := t.state.Selections()
	if len(sels) != 1 {
		return
	}
	out := unescapeSelection(text, sels[0].Start(), sels[0].End())
	if out == text {
		return
	}
	// The replacement is one edit, so that undo takes it back whole.
	line := t.state.CursorPos().Line
	t.buf.Set(out)
	at := caretOnLine(t.buf, line)
	t.state.SetSelections(uieditor.Selection{Anchor: at, Head: at})
}

// Escape writes the characters that text holds as the escapes that stand
// for them, the other way round: a line break becomes "\n", which is what a
// person needs to put a text into a JSON string.
func (t *Tab) Escape() {
	if t.mode == JSON {
		return
	}
	text := t.buf.String()
	out := escape(text)
	if out == text {
		return
	}
	line := t.state.CursorPos().Line
	t.buf.Set(out)
	at := caretOnLine(t.buf, line)
	t.state.SetSelections(uieditor.Selection{Anchor: at, Head: at})
}

// unescape replaces each escape with the character it names.
//
// A backslash is also a path and a regular expression, so the escapes are
// read only where they are certainly escapes: in the text the selection
// covers, and when nothing is selected, in the text as a whole. What the
// selection says is the person's answer to "which backslash is an escape",
// which no rule can guess.
func unescapeSelection(text string, start, end int) string {
	if start == end {
		return unescape(text)
	}
	return text[:start] + unescape(text[start:end]) + text[end:]
}

// unescape replaces each escape with the character it names.
//
// The escapes read are "\n", "\r", "\\", "\"" and "\uXXXX": the ones a
// text is written with when it is carried in a string. "\t" is left alone
// on purpose — in a path as "C:\temp" it is a backslash and a t, and the
// tab it would become is not seen until the path is used.
func unescape(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c != '\\' || i+1 >= len(text) {
			b.WriteByte(c)
			continue
		}
		next := text[i+1]
		switch next {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 'f':
			b.WriteByte('\f')
		case 'b':
			b.WriteByte('\b')
		case 'v':
			b.WriteByte('\v')
		case '0':
			b.WriteByte(0)
		case '\\':
			b.WriteByte('\\')
		case '"':
			b.WriteByte('"')
		case '\'':
			b.WriteByte('\'')
		case '/':
			b.WriteByte('/')
		case 'u':
			// A JSON style escape, \u00e9: read when the four digits are
			// there and spell a character.
			if r, size := unicodeEscape(text[i+2:]); size > 0 {
				b.WriteRune(r)
				i += 2 + size - 1
				continue
			}
			b.WriteByte(c)
			continue
		default:
			// Not an escape: the backslash is part of the text.
			b.WriteByte(c)
			continue
		}
		i++
	}
	return b.String()
}

// unicodeEscape reads the four hex digits of \uXXXX at the start of s, and
// returns the character and how many bytes it took, or 0 when they are not
// four digits.
func unicodeEscape(s string) (rune, int) {
	if len(s) < 4 {
		return 0, 0
	}
	n, err := strconv.ParseUint(s[:4], 16, 16)
	if err != nil {
		return 0, 0
	}
	return rune(n), 4
}

// escape writes the characters that name a control or a quote as the
// escapes that stand for them.
func escape(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	for _, r := range text {
		switch r {
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\r':
			b.WriteString(`\r`)
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
