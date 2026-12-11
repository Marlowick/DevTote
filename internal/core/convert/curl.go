package convert

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
)

// Request is a curl command read into what it asks for: the method, the URL,
// the headers and the body, which a person reads before running it.
type Request struct {
	Method  string
	URL     string
	Headers []Header
	Body    string
	// Raw repeats the command as it was given, for the tab that shows what
	// was asked.
	Raw string
}

// Header is one header of a request, kept in the order written.
type Header struct {
	Name, Value string
}

// ParseCurl reads a curl command into the request it makes.
//
// It reads the flags a person writes by hand — the method, headers, a body,
// credentials, a user agent — and keeps the command's own order for the
// headers, since a signature depends on it. What it does not know is
// reported rather than dropped: -o writes a file, -x goes through a proxy,
// and a request made here without them would be another request.
func ParseCurl(command string) (Request, error) {
	words, err := splitCommand(command)
	if err != nil {
		return Request{}, err
	}
	if len(words) == 0 {
		return Request{}, fmt.Errorf("no command")
	}
	if words[0] != "curl" && !strings.HasSuffix(words[0], "/curl") {
		return Request{}, fmt.Errorf("%q is not curl", words[0])
	}
	req := Request{Method: "GET", Raw: command}
	// explicit says the command named its method, which a body does not
	// change: curl sends a GET with a body when it is told to.
	explicit := false
	// The body's parts, joined at the end: -d given twice is one body of
	// parts joined by "&", as curl sends it.
	var body []string
	var hasBody bool

	for i := 1; i < len(words); i++ {
		w := words[i]
		if w == "" || w == "\\" {
			continue // a line continuation, which a pasted command keeps
		}
		// A flag and its value, in one word or two.
		take := func() (string, bool) {
			if i+1 < len(words) {
				i++
				return words[i], true
			}
			return "", false
		}
		switch {
		case w == "-X" || w == "--request":
			v, ok := take()
			if !ok {
				return Request{}, fmt.Errorf("%s needs a method", w)
			}
			req.Method = strings.ToUpper(v)
			explicit = true
		case strings.HasPrefix(w, "--request="):
			req.Method = strings.ToUpper(strings.TrimPrefix(w, "--request="))
			explicit = true
		case w == "-H" || w == "--header":
			v, ok := take()
			if !ok {
				return Request{}, fmt.Errorf("%s needs a header", w)
			}
			name, value, found := strings.Cut(v, ":")
			if !found {
				return Request{}, fmt.Errorf("%q is not a header: give Name: value", v)
			}
			req.Headers = append(req.Headers, Header{
				Name:  strings.TrimSpace(name),
				Value: strings.TrimSpace(value),
			})
		case w == "-d" || w == "--data" || w == "--data-raw" || w == "--data-binary" || w == "--data-urlencode":
			v, ok := take()
			if !ok {
				return Request{}, fmt.Errorf("%s needs a body", w)
			}
			body = append(body, v)
			hasBody = true
			if req.Method == "GET" && !explicit {
				req.Method = "POST"
			}
		case strings.HasPrefix(w, "--data="):
			body = append(body, strings.TrimPrefix(w, "--data="))
			hasBody = true
			if req.Method == "GET" && !explicit {
				req.Method = "POST"
			}
		case w == "-u" || w == "--user":
			v, ok := take()
			if !ok {
				return Request{}, fmt.Errorf("%s needs a user and a password", w)
			}
			name, pass, _ := strings.Cut(v, ":")
			req.Headers = append(req.Headers, Header{
				Name:  "Authorization",
				Value: "Basic " + Base64(name+":"+pass, false),
			})
		case w == "-A" || w == "--user-agent":
			v, ok := take()
			if !ok {
				return Request{}, fmt.Errorf("%s needs a value", w)
			}
			req.Headers = append(req.Headers, Header{Name: "User-Agent", Value: v})
		case w == "-e" || w == "--referer":
			v, ok := take()
			if !ok {
				return Request{}, fmt.Errorf("%s needs a value", w)
			}
			req.Headers = append(req.Headers, Header{Name: "Referer", Value: v})
		case w == "-b" || w == "--cookie":
			v, ok := take()
			if !ok {
				return Request{}, fmt.Errorf("%s needs a value", w)
			}
			req.Headers = append(req.Headers, Header{Name: "Cookie", Value: v})
		case w == "-F" || w == "--form":
			return Request{}, fmt.Errorf("%s sends a form: this tool does not build one", w)
		case w == "-o" || w == "--output" || w == "-x" || w == "--proxy" ||
			w == "--cacert" || w == "-E" || w == "--cert" || w == "-T" || w == "--upload-file":
			return Request{}, fmt.Errorf("%s is not read: run the command itself", w)
		case w == "--url" || strings.HasPrefix(w, "--url="):
			// The URL written as a flag, which browsers and tools emit
			// when a command is copied from a developer console.
			v := strings.TrimPrefix(w, "--url=")
			if w == "--url" {
				var ok bool
				if v, ok = take(); !ok {
					return Request{}, fmt.Errorf("%s needs a URL", w)
				}
			}
			req.URL = v
		case w == "-s" || w == "--silent" || w == "-k" || w == "--insecure" ||
			w == "-L" || w == "--location" || w == "-i" || w == "--include" ||
			w == "-v" || w == "--verbose" || w == "-f" || w == "--fail" ||
			w == "--compressed" || w == "-G" || w == "--get" ||
			// What a copied command carries that changes nothing this tool
			// shows: the protocol a browser used, an HTTP version, the
			// compression it accepts.
			w == "--http1.1" || w == "--http2" || w == "--http2-prior-knowledge" ||
			w == "--globoff" || w == "-g" || w == "--tlsv1.2" || w == "--tlsv1.3" ||
			w == "--no-buffer" || w == "-N" || w == "--show-error" || w == "-S":
			// Noise for what this tool does, or a behaviour it has by
			// itself: -k is the tool's own choice, which it does not
			// take from a command it cannot see the reason of.
		case strings.HasPrefix(w, "-"):
			return Request{}, fmt.Errorf("%s is not read: run the command itself", w)
		default:
			req.URL = w
		}
	}
	if hasBody {
		req.Body = strings.Join(body, "&")
	}
	if req.URL == "" {
		return Request{}, fmt.Errorf("no URL: curl needs one")
	}
	return req, nil
}

// splitCommand splits a command line into its words, as a shell does: a
// quoted run is one word, and a backslash escapes the character after it.
//
// It is a splitter, not a shell: nothing is expanded, and nothing runs.
func splitCommand(s string) ([]string, error) {
	// A backslash at the end of a line is the command going on: it is
	// taken out first, so that the newline after it separates words as a
	// space does rather than joining them.
	s = strings.ReplaceAll(s, "\\\r\n", " ")
	s = strings.ReplaceAll(s, "\\\n", " ")
	var (
		words   []string
		cur     strings.Builder
		inWord  bool
		quote   byte
		escaped bool
	)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case escaped:
			cur.WriteByte(c)
			escaped = false
		case c == '\\' && quote != '\'':
			// Inside single quotes a backslash is itself, as a shell has it.
			escaped = true
			inWord = true
		case quote != 0:
			if c == quote {
				quote = 0
				continue
			}
			cur.WriteByte(c)
		case c == '\'' || c == '"':
			quote = c
			inWord = true
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			if inWord {
				words = append(words, cur.String())
				cur.Reset()
				inWord = false
			}
		default:
			cur.WriteByte(c)
			inWord = true
		}
	}
	if escaped {
		cur.WriteByte('\\')
	}
	if quote != 0 {
		return nil, fmt.Errorf("a quote is not closed")
	}
	if inWord {
		words = append(words, cur.String())
	}
	return words, nil
}

// Parts writes the request as the parts a person reads: the method and the
// URL, the headers one to a line, and the body under them.
//
// It is what the curl panel shows, in an editor that finds: a request is
// read to see what it sends, and a header is looked for in it.
func (r Request) Parts() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n", r.Method, r.URL)
	if len(r.Headers) > 0 {
		b.WriteString("\n")
		for _, h := range r.Headers {
			fmt.Fprintf(&b, "%s: %s\n", h.Name, h.Value)
		}
	}
	if r.Body != "" {
		b.WriteString("\n")
		b.WriteString(r.Body)
		b.WriteString("\n")
	}
	return b.String()
}

// GoCode writes the request as the Go that makes it, with net/http: what a
// person pasting a curl into their program needs.
func (r Request) GoCode() string {
	var b strings.Builder
	b.WriteString("req, err := http.NewRequest(")
	fmt.Fprintf(&b, "%q, %q", r.Method, r.URL)
	if r.Body != "" {
		fmt.Fprintf(&b, ", strings.NewReader(%q)", r.Body)
	} else {
		b.WriteString(", nil")
	}
	b.WriteString(")\nif err != nil {\n\treturn err\n}\n")
	for _, h := range r.Headers {
		fmt.Fprintf(&b, "req.Header.Set(%q, %q)\n", h.Name, h.Value)
	}
	b.WriteString("\nresp, err := http.DefaultClient.Do(req)\nif err != nil {\n\treturn err\n}\ndefer resp.Body.Close()\n")
	return b.String()
}

// Structured returns the body read as JSON, indented, which is what a person
// looks at when a request answers with JSON.
func Structured(body string) (string, error) {
	if strings.TrimSpace(body) == "" {
		return "", nil
	}
	var v any
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		return "", err
	}
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out) + "\n", nil
}

// Headers returns the headers sorted by name, which is how a person reads a
// response's headers.
func Headers(h http.Header) []Header {
	out := make([]Header, 0, len(h))
	names := make([]string, 0, len(h))
	for name := range h {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		for _, value := range h[name] {
			out = append(out, Header{Name: name, Value: value})
		}
	}
	return out
}
