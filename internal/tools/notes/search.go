package notes

import (
	"regexp"
	"sort"
	"strings"

	"github.com/Marlowick/DevTote/internal/core/pinyin"
)

// Field is where a query found a note, from the text of it to its tags: a
// tag match ranks above a title, and a title above the note's text.
type Field int

const (
	FieldBody Field = iota
	FieldTitle
	FieldTag
)

// Match is a note the palette offers, with where the query was found.
type Match struct {
	Note
	// Detail is the palette's second line: the tag or the line the query
	// matched, or the note's first line of prose.
	Detail string
	// Field is the strongest field the query matched.
	Field Field
}

// Search returns the notes matching query, tags first, then titles, then
// text, the recently changed above the rest.
//
// A query is words separated by spaces, all of which must match: "a b"
// finds the notes holding both. A word may be quoted to keep its spaces,
// prefixed with tag:, title: or body: to search one field, and prefixed
// with - to be left out. A word between slashes is a regular expression,
// case-insensitive since a search is: /^Status/ finds a line starting so.
// An empty query returns every note: opening the palette for notes shows
// what there is to choose from.
func (ix *Index) Search(query string) []Match {
	q := parseQuery(query)
	out := make([]Match, 0, len(ix.notes))
	for _, note := range ix.notes {
		if m, ok := q.match(note); ok {
			out = append(out, m)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Field != out[j].Field {
			return out[i].Field > out[j].Field
		}
		if !out[i].Modified.Equal(out[j].Modified) {
			return out[i].Modified.After(out[j].Modified)
		}
		if out[i].Title != out[j].Title {
			return out[i].Title < out[j].Title
		}
		return out[i].Path < out[j].Path
	})
	return out
}

// query is what a search text asks for: its terms, which all match.
type query struct{ terms []term }

// term is one word of a query: its text or its expression, the field it
// looks in, whether it is to be left out, and its pinyin, computed once so
// that a folder of notes is not read again for every word of every search.
type term struct {
	field   string
	literal string
	re      *regexp.Regexp
	neg     bool
	// reading and initials are the literal as pinyin, empty when the term is
	// not letters a reading could match.
	reading, initials string
}

// parseQuery reads the words of a search text. A malformed expression is
// read as its literal text, so that typing one does not empty the list
// before it is finished.
func parseQuery(text string) query {
	var q query
	for i := 0; i < len(text); {
		for i < len(text) && isSpace(text[i]) {
			i++
		}
		if i >= len(text) {
			break
		}
		t := term{}
		if text[i] == '-' && i+1 < len(text) && !isSpace(text[i+1]) {
			t.neg = true
			i++
		}
		// A field prefix, when it is one the notes know.
		if j := fieldPrefix(text[i:]); j > 0 {
			t.field = strings.ToLower(text[i : i+j-1])
			if t.field == "tags" {
				t.field = "tag"
			}
			i += j
		}
		switch {
		case i < len(text) && text[i] == '"':
			value, next, _ := quoted(text, i+1, '"')
			t.literal = value
			i = next
		case i < len(text) && text[i] == '/':
			value, next, closed := quoted(text, i+1, '/')
			switch {
			case !closed:
				// Still being typed: the word is what it says so far.
				t.literal = "/" + value
			default:
				if re, err := regexp.Compile("(?i)" + value); err == nil {
					t.re = re
				} else {
					// Not an expression at all: the word stays the
					// literal text it was typed as.
					t.literal = "/" + value + "/"
				}
			}
			i = next
		default:
			start := i
			for i < len(text) && !isSpace(text[i]) {
				i++
			}
			t.literal = text[start:i]
		}
		if t.literal == "" && t.re == nil {
			continue
		}
		t.literal = strings.ToLower(t.literal)
		if t.literal != "" {
			// The words a search is typed as change little and are matched
			// against every note: what they read as is worked out once.
			readings := strings.ToLower(pinyin.Readings(t.literal))
			t.reading = readings
			t.initials = strings.ToLower(pinyin.Initials(t.literal))
		}
		q.terms = append(q.terms, t)
	}
	return q
}

// isSpace reports whether b is a space between terms.
func isSpace(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' }

// fieldPrefix returns the length of the field prefix and colon at the start
// of s, 0 when s does not begin with one the notes know.
func fieldPrefix(s string) int {
	for _, name := range []string{"tags:", "tag:", "title:", "body:"} {
		if len(s) >= len(name) && strings.EqualFold(s[:len(name)], name) {
			return len(name)
		}
	}
	return 0
}

// quoted reads text up to close, a backslash keeping the closing byte as
// it is, and returns it with the place after the closing byte. Other
// backslashes stay, as a regular expression needs them. A text that ends
// before the closing byte is taken as it is, and closed reports that it
// was not closed.
func quoted(text string, from int, close byte) (value string, next int, closed bool) {
	var b strings.Builder
	for i := from; i < len(text); i++ {
		switch text[i] {
		case '\\':
			if i+1 < len(text) {
				i++
				if text[i] != close {
					b.WriteByte('\\')
				}
				b.WriteByte(text[i])
				continue
			}
			b.WriteByte(text[i])
		case close:
			return b.String(), i + 1, true
		default:
			b.WriteByte(text[i])
		}
	}
	return b.String(), len(text), false
}

// match reports whether note takes every term of q, and where the query was
// found: the strongest positive term's field, and the line or tag it found.
func (q query) match(note Note) (Match, bool) {
	m := Match{Note: note, Field: FieldBody}
	if len(q.terms) == 0 {
		m.Detail = note.Snippet()
		return m, true
	}
	title := strings.ToLower(note.Title)
	body := strings.ToLower(note.Body())
	bodyText := note.Body()
	matchedBody := false
	for _, t := range q.terms {
		tagHit := ""
		tag := false
		for _, candidate := range note.Tags {
			if t.matches(strings.ToLower(candidate), true) {
				tagHit, tag = candidate, true
				break
			}
		}
		titleHit := t.matches(title, false)
		bodyHit := t.matches(body, false)
		hit := false
		switch t.field {
		case "tag":
			hit = tag
		case "title":
			hit = titleHit
			tag, bodyHit = false, false
		case "body":
			hit = bodyHit
			tag, titleHit = false, false
		default:
			hit = tag || titleHit || bodyHit
		}
		if t.neg {
			if hit {
				return Match{}, false
			}
			continue
		}
		if !hit {
			return Match{}, false
		}
		switch {
		case tag:
			if FieldTag > m.Field {
				m.Field = FieldTag
				m.Detail = "#" + tagHit
			}
		case titleHit:
			if m.Field < FieldTitle {
				m.Field = FieldTitle
			}
		case bodyHit:
			if !matchedBody && m.Detail == "" {
				m.Detail = lineWithTerm(bodyText, t)
			}
			matchedBody = true
		}
	}
	if m.Detail == "" {
		// Nothing outside the title matched, or the title matched first:
		// the note's own prose says what it is.
		m.Detail = note.Snippet()
	}
	return m, true
}

// matches reports whether value holds the term. A tag is compared whole
// when the term names the tag field, and as a part of it otherwise.
//
// A term typed in letters also finds a word written in hanzi, by its reading:
// "biji" finds 笔记, and "bj" finds it by its initials. The comparison runs
// over both panes of every character whose reading is known, so that a query
// never has to know which language the text is in.
func (t term) matches(value string, tag bool) bool {
	if t.re == nil {
		if tag && t.field == "tag" {
			return strings.EqualFold(value, t.literal)
		}
		if strings.Contains(value, t.literal) {
			return true
		}
		return pinyinMatch(value, t.literal)
	}
	return t.re.MatchString(value) || pinyinRegex(value, t.re)
}

// pinyinMatch reports whether letter, typed in letters, is part of value's
// reading or of its initials.
func pinyinMatch(value, letter string) bool {
	if letter == "" || !hasHanzi(letter) && !hasHanzi(value) {
		return false
	}
	return strings.Contains(pinyin.Readings(value), letter) ||
		strings.Contains(pinyin.Initials(value), letter)
}

// pinyinRegex reports whether a regular expression written in letters finds
// value's reading or initials, as the pattern it would be on that text.
func pinyinRegex(value string, re *regexp.Regexp) bool {
	return re.MatchString(pinyin.Readings(value)) || re.MatchString(pinyin.Initials(value))
}

// hasHanzi reports whether s holds a character above ASCII, which a reading
// may be known for.
func hasHanzi(s string) bool {
	for _, r := range s {
		if r > 127 {
			return true
		}
	}
	return false
}

// lineWithTerm returns the first line of text holding the term, trimmed and
// cut to fit the palette.
func lineWithTerm(text string, t term) string {
	var i int
	if t.re == nil {
		i = strings.Index(strings.ToLower(text), t.literal)
		if i < 0 {
			return FirstLine(text)
		}
	} else if loc := t.re.FindStringIndex(text); loc != nil {
		i = loc[0]
	} else {
		return FirstLine(text)
	}
	start := strings.LastIndexByte(text[:i], '\n') + 1
	end := strings.IndexByte(text[i:], '\n')
	if end < 0 {
		end = len(text) - i
	}
	return Cut(strings.TrimSpace(text[start:i+end]), 120)
}

// FirstLine returns the first line of text that is not blank, cut to fit
// the palette.
func FirstLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return Cut(line, 120)
		}
	}
	return ""
}

// Cut shortens s to at most n bytes, at a rune boundary, with an ellipsis.
func Cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && !utf8Start(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

// utf8Start reports whether b begins a UTF-8 sequence rather than
// continuing one.
func utf8Start(b byte) bool { return b&0xC0 != 0x80 }

// Snippet returns the text a note shows when the palette lists it: its
// first line of prose, after its front matter and the headings that name
// it.
func (n Note) Snippet() string {
	lines := strings.Split(n.Body(), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		switch {
		case line == "", line == "---", strings.HasPrefix(line, "#"), strings.HasPrefix(line, "tags:"):
			continue
		}
		return Cut(line, 120)
	}
	return ""
}
