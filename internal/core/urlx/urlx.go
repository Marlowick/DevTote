// Package urlx splits a URL into what it is made of, and puts it back
// together: the halves of the URL Parse panel, and the reason it can edit a
// URL rather than only read it.
//
// It is the logic behind the panel: no window, only a URL in, its parts
// out, and a URL again.
package urlx

import (
	"net/url"
	"sort"
	"strings"
)

// Parts is a URL as a person reads it: each piece of it, and the query's
// parameters one by one.
type Parts struct {
	// Scheme is "https", without its colon.
	Scheme string
	// User and Password are the credentials in the authority, when the URL
	// carries them.
	User, Password string
	// Host is the host name, and Port its port when it names one: the
	// authority as written, split.
	Host string
	Port string
	// Path is the path, one segment per element of Paths: "/foo/bar" is
	// ["foo", "bar"], and a path ending in a slash keeps its empty last
	// segment.
	Path  string
	Paths []string
	// Query are the parameters in the order written, each with the name
	// and the value as they are decoded.
	Query []Param
	// Fragment is what follows "#", decoded.
	Fragment string
	// Raw is the URL as it was given.
	Raw string
	// Err says what did not read, when the text is not a URL.
	Err error
}

// Param is one query parameter: its name and its value, decoded.
type Param struct {
	Name  string
	Value string
}

// IsZero reports whether the parameter is empty, which a row being added is.
func (p Param) IsZero() bool { return p.Name == "" && p.Value == "" }

// Parse reads a URL into its parts.
//
// A text that does not read as a URL is reported as it is: a person pasting
// a line of log and half a URL sees where it is wrong rather than a form
// that says nothing.
func Parse(text string) Parts {
	text = strings.TrimSpace(text)
	p := Parts{Raw: text}
	if text == "" {
		return p
	}
	// A URL written without a scheme — "example.com/a?b=c" — is read as
	// one: what a person pastes is often a bare address, and refusing it
	// would be pedantry.
	toParse := text
	if !hasScheme(toParse) {
		toParse = "https://" + toParse
	}
	u, err := url.Parse(toParse)
	if err != nil {
		p.Err = err
		return p
	}
	p.Scheme = u.Scheme
	if u.User != nil {
		p.User = u.User.Username()
		p.Password, _ = u.User.Password()
	}
	p.Host = u.Hostname()
	p.Port = u.Port()
	p.Path = u.EscapedPath()
	p.Paths = splitPath(u.EscapedPath())
	p.Fragment = u.EscapedFragment()
	p.Query = parseQuery(u.RawQuery)
	return p
}

// hasScheme reports whether text starts with "scheme:", as "https:" or
// "file:" do.
func hasScheme(text string) bool {
	i := strings.IndexByte(text, ':')
	if i <= 0 {
		return false
	}
	for j := 0; j < i; j++ {
		c := text[j]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9', c == '+', c == '-', c == '.':
			if j == 0 {
				return false
			}
		default:
			return false
		}
	}
	// "example.com:8080/a" is a host and a port, not a scheme: a scheme is
	// followed by "//" here, or by no digits.
	rest := text[i+1:]
	if strings.HasPrefix(rest, "//") {
		return true
	}
	return rest == "" || rest[0] < '0' || rest[0] > '9'
}

// splitPath splits an escaped path into its segments, keeping an empty last
// one for a trailing slash.
func splitPath(p string) []string {
	p = strings.TrimPrefix(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

// parseQuery splits a raw query into parameters, keeping the order written:
// url.Values sorts its keys, which loses the order a person wrote, and the
// panel shows the query as it is.
func parseQuery(raw string) []Param {
	if raw == "" {
		return nil
	}
	out := make([]Param, 0, strings.Count(raw, "&")+1)
	for _, pair := range strings.Split(raw, "&") {
		if pair == "" {
			continue
		}
		name, value, _ := strings.Cut(pair, "=")
		out = append(out, Param{
			Name:  decode(name),
			Value: decode(value),
		})
	}
	return out
}

// decode decodes a query piece, and returns it as written when it does not
// decode: a parameter a person typed half of is shown, not dropped.
func decode(s string) string {
	out, err := url.QueryUnescape(s)
	if err != nil {
		return s
	}
	return out
}

// String puts the parts back into a URL, encoding each piece as a URL
// carries it: the parameters in the order they stand, with the spaces and
// the punctuation that need it escaped.
func (p Parts) String() string {
	var b strings.Builder
	scheme := p.Scheme
	if scheme == "" {
		scheme = "https"
	}
	b.WriteString(scheme)
	b.WriteString("://")
	if p.User != "" {
		b.WriteString(url.UserPassword(p.User, p.Password).String())
		b.WriteString("@")
	}
	b.WriteString(p.Host)
	if p.Port != "" {
		b.WriteString(":")
		b.WriteString(p.Port)
	}
	b.WriteString(joinPaths(p.Paths))
	if q := encodeQuery(p.Query); q != "" {
		b.WriteString("?")
		b.WriteString(q)
	}
	if p.Fragment != "" {
		b.WriteString("#")
		b.WriteString(encode(p.Fragment, false))
	}
	return b.String()
}

// joinPaths writes the path's segments as a path: each escaped, and a
// leading slash when there is one.
func joinPaths(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	out := make([]string, len(paths))
	for i, seg := range paths {
		out[i] = encode(seg, true)
	}
	return "/" + strings.Join(out, "/")
}

// encodeQuery writes the parameters as a query, in their order.
func encodeQuery(params []Param) string {
	parts := make([]string, 0, len(params))
	for _, param := range params {
		if param.Name == "" {
			continue
		}
		parts = append(parts, encode(param.Name, true)+"="+encode(param.Value, true))
	}
	return strings.Join(parts, "&")
}

// encode escapes a piece of a URL the way it is written there: a space as
// "%20" rather than "+", which is what a URL pasted from a browser or a log
// holds, so that a URL read and written back reads the same.
func encode(s string, inQuery bool) string {
	if inQuery {
		return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
	}
	return url.PathEscape(s)
}

// Decoded returns the value of a parameter decoded as JSON when it holds
// JSON, so that a query carrying {"val": "key"} reads as the object it is.
func (p Param) LooksJSON() bool {
	v := strings.TrimSpace(p.Value)
	return strings.HasPrefix(v, "{") || strings.HasPrefix(v, "[")
}

// Sorted returns the parameters sorted by name, which a person reading a
// long query uses to find one.
func Sorted(params []Param) []Param {
	out := append([]Param(nil), params...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
