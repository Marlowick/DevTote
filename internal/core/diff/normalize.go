// Package diff normalizes two texts before they are compared, so that two
// texts that mean the same thing compare equal: the same JSON written with
// another indent or with escaped accents, the same URL with its query in
// another order.
//
// It is the logic behind the diff tool: no window, only text in and text
// out.
package diff

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"
)

// Format says how a text is read before it is compared.
type Format int

const (
	// Plain compares the texts as they are.
	Plain Format = iota
	// JSON reads each as JSON and writes it back canonical, by JSONOptions.
	JSON
	// URL reads each as a URL and writes it back canonical: the query
	// sorted, the encoding normalized, the host lowercased.
	URL
)

// Formats returns the formats the tool offers, in the order its menu lists
// them.
func Formats() []Format { return []Format{Plain, JSON, URL} }

// String names a format as a person reads it.
func (f Format) String() string {
	switch f {
	case JSON:
		return "JSON"
	case URL:
		return "URL"
	default:
		return "Plain"
	}
}

// FormatAt returns the format at index i of that list.
func FormatAt(i int) Format {
	list := Formats()
	if i < 0 || i >= len(list) {
		return Plain
	}
	return list[i]
}

// Index returns f's place in the list.
func Index(f Format) int {
	for i, x := range Formats() {
		if x == f {
			return i
		}
	}
	return 0
}

// JSONOptions are how JSON is read before it is compared.
type JSONOptions struct {
	// SortKeys writes the keys of every object in order, so that two
	// documents written with another order compare equal. Off keeps each
	// document's own order.
	SortKeys bool
	// Indent is how many spaces a level is indented by; 0 writes the
	// document on one line.
	Indent int
	// EnsureASCII writes non-ASCII characters as \u escapes, as Python's
	// json.dumps does by default. Off, "é" stays "é".
	EnsureASCII bool
}

// DefaultJSONOptions are the options a document is read by first: keys in
// order, two spaces a level, accents written as they are — what removes the
// differences that are only formatting.
func DefaultJSONOptions() JSONOptions {
	return JSONOptions{SortKeys: true, Indent: 2, EnsureASCII: false}
}

// Normalize rewrites text in the format, so that two texts that mean the
// same thing become the same string. Text it cannot read is returned as it
// is, with an error saying why, so that the comparison still happens and the
// person sees where the text is wrong.
func (f Format) Normalize(text string, opts JSONOptions) (string, error) {
	switch f {
	case JSON:
		return normalizeJSON(text, opts)
	case URL:
		return normalizeURL(text)
	default:
		return text, nil
	}
}

// normalizeJSON writes text back as canonical JSON, by the options.
func normalizeJSON(text string, opts JSONOptions) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", nil
	}
	dec := json.NewDecoder(strings.NewReader(text))
	// Numbers keep their own text: a document that writes 1.50 is not the
	// same as one that writes 1.5, and neither is turned into the other.
	dec.UseNumber()
	v, err := decodeValue(dec)
	if err != nil {
		return text, err
	}
	if tok, err := dec.Token(); err != io.EOF {
		if err != nil {
			return text, fmt.Errorf("trailing JSON content: %w", err)
		}
		return text, fmt.Errorf("unexpected JSON token after the first value: %v", tok)
	}
	var b strings.Builder
	writeJSON(&b, v, opts, 0)
	b.WriteString("\n")
	return b.String(), nil
}

// decodeValue reads one JSON value, keeping an object's keys in the order
// the document writes them, which json.Unmarshal into a map would lose.
func decodeValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			var obj ordered
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, ok := keyTok.(string)
				if !ok {
					return nil, fmt.Errorf("a JSON object's key is a string")
				}
				val, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				obj.keys = append(obj.keys, key)
				obj.values = append(obj.values, val)
			}
			if _, err := dec.Token(); err != nil { // the closing brace
				return nil, err
			}
			return obj, nil
		case '[':
			var arr []any
			for dec.More() {
				val, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				arr = append(arr, val)
			}
			if _, err := dec.Token(); err != nil { // the closing bracket
				return nil, err
			}
			return arr, nil
		}
		return nil, fmt.Errorf("unexpected %q", t)
	}
	return tok, nil
}

// ordered is a JSON object whose keys keep the order the document wrote
// them in.
type ordered struct {
	keys   []string
	values []any
}

// writeJSON writes v by the options, indented by level.
func writeJSON(b *strings.Builder, v any, opts JSONOptions, level int) {
	switch t := v.(type) {
	case ordered:
		if len(t.keys) == 0 {
			b.WriteString("{}")
			return
		}
		keys, values := t.keys, t.values
		if opts.SortKeys {
			order := make([]int, len(keys))
			for i := range order {
				order[i] = i
			}
			sortIndexes(keys, order)
			sortedKeys := make([]string, len(keys))
			sortedValues := make([]any, len(keys))
			for i, at := range order {
				sortedKeys[i], sortedValues[i] = keys[at], values[at]
			}
			keys, values = sortedKeys, sortedValues
		}
		b.WriteString("{")
		for i, key := range keys {
			if i > 0 {
				b.WriteString(",")
			}
			newline(b, opts, level+1)
			writeJSONString(b, key, opts)
			b.WriteString(":")
			if opts.Indent > 0 {
				b.WriteString(" ")
			}
			writeJSON(b, values[i], opts, level+1)
		}
		newline(b, opts, level)
		b.WriteString("}")
	case []any:
		if len(t) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteString("[")
		for i, item := range t {
			if i > 0 {
				b.WriteString(",")
			}
			newline(b, opts, level+1)
			writeJSON(b, item, opts, level+1)
		}
		newline(b, opts, level)
		b.WriteString("]")
	case string:
		writeJSONString(b, t, opts)
	case json.Number:
		b.WriteString(t.String())
	case bool:
		if t {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case nil:
		b.WriteString("null")
	default:
		fmt.Fprint(b, t)
	}
}

// newline starts a line at level, when the document is indented.
func newline(b *strings.Builder, opts JSONOptions, level int) {
	if opts.Indent <= 0 {
		return
	}
	b.WriteString("\n")
	b.WriteString(strings.Repeat(" ", opts.Indent*level))
}

// writeJSONString writes s as JSON, escaping non-ASCII characters when the
// options ask for it.
func writeJSONString(b *strings.Builder, s string, opts JSONOptions) {
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			switch {
			case r < 0x20:
				fmt.Fprintf(b, `\u%04x`, r)
			case opts.EnsureASCII && r > 0x7f:
				writeEscapedRune(b, r)
			default:
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
}

// writeEscapedRune writes r as the \u escapes that spell it, as Python's
// ensure_ascii does: one for a character of the basic plane, two for the
// rest.
func writeEscapedRune(b *strings.Builder, r rune) {
	if r > 0xffff {
		r -= 0x10000
		high := 0xd800 + (r >> 10)
		low := 0xdc00 + (r & 0x3ff)
		fmt.Fprintf(b, `\u%04x\u%04x`, high, low)
		return
	}
	fmt.Fprintf(b, `\u%04x`, r)
}

// sortIndexes orders indexes by their keys, keeping equal keys in the order
// they came.
func sortIndexes(keys []string, order []int) {
	for i := 1; i < len(order); i++ {
		for j := i; j > 0 && keys[order[j]] < keys[order[j-1]]; j-- {
			order[j], order[j-1] = order[j-1], order[j]
		}
	}
}

// normalizeURL writes text back as canonical URLs, one per line: the query
// keys sorted, the encoding as url.Values writes it, the host lowercased.
func normalizeURL(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", nil
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		u, err := url.Parse(line)
		if err != nil {
			return text, err
		}
		if u.Scheme == "" && u.Host == "" && u.Path == "" {
			return text, fmt.Errorf("%q is not a URL", line)
		}
		// The query sorted by key, then by value: the same parameters in
		// another order compare equal.
		if u.RawQuery != "" {
			values, err := url.ParseQuery(u.RawQuery)
			if err != nil {
				return text, err
			}
			u.RawQuery = values.Encode()
		}
		// The host is case-insensitive; the path is not.
		u.Host = strings.ToLower(u.Host)
		out = append(out, u.String())
	}
	if len(out) == 0 {
		return "", nil
	}
	return strings.Join(out, "\n") + "\n", nil
}
