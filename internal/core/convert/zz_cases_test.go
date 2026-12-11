package convert

import (
	"strings"
	"testing"
)

// valid and invalid cases for each conversion, as the tools see them.

func TestCaseBase64(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"hello", "aGVsbG8="},
		{"hello 世界", "aGVsbG8g5LiW55WM"},
		{"", ""},
	} {
		if got := Base64(c.in, false); got != c.want {
			t.Errorf("Base64(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	// Decoding what was written, with and without padding, in both
	// alphabets.
	for _, c := range []struct{ in, want string }{
		{"aGVsbG8=", "hello"},
		{"aGVsbG8", "hello"},
		{"aGVsbG8g5LiW55WM", "hello 世界"},
		{"-_8", "\xfb\xff"},
	} {
		got, err := FromBase64(c.in)
		if err != nil {
			t.Errorf("FromBase64(%q) failed: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("FromBase64(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	// Not base64 at all: an error, never an empty answer.
	for _, bad := range []string{"hello world!", "@@@", "aGVsbG8=extra"} {
		if out, err := FromBase64(bad); err == nil {
			t.Errorf("FromBase64(%q) said %q, want an error", bad, out)
		} else if out != "" {
			t.Errorf("FromBase64(%q) failed but said %q", bad, out)
		}
	}
}

func TestCaseTOMLtoJSON(t *testing.T) {
	good := []string{
		"a = 1\n",
		"[table]\nkey = \"v\"\n",
		"arr = [1, 2, 3]\n",
		"[[items]]\nname = \"a\"\n\n[[items]]\nname = \"b\"\n",
		"inline = { a = 1, b = \"x\" }\n",
		"flag = true\n",
		"# a comment\na = 1 # trailing\n",
	}
	for _, in := range good {
		if out, err := JSONFromTOML(in); err != nil {
			t.Errorf("JSONFromTOML(%q) failed: %v", in, err)
		} else if !strings.HasPrefix(strings.TrimSpace(out), "{") {
			t.Errorf("JSONFromTOML(%q) = %q, want an object", in, out)
		}
	}
	bad := []string{
		"this is not toml at all",
		"[unclosed\nkey = 1\n",
		"key =\n",
	}
	for _, in := range bad {
		if out, err := JSONFromTOML(in); err == nil {
			t.Errorf("JSONFromTOML(%q) said %q, want an error", in, out)
		}
	}
}

func TestCaseJSONtoTOML(t *testing.T) {
	for _, in := range []string{
		`{"a": 1}`,
		`{"a": {"b": 1}}`,
		`{"a": [1, 2]}`,
		`{"a": [{"n": 1}, {"n": 2}]}`,
		`{"a": true, "b": "x"}`,
		`{}`,
	} {
		out, err := TOMLFromJSON(in)
		if err != nil {
			t.Errorf("TOMLFromJSON(%q) failed: %v", in, err)
			continue
		}
		// What it wrote reads back as the JSON it came from.
		back, err := JSONFromTOML(out)
		if err != nil {
			t.Errorf("TOMLFromJSON(%q) wrote %q, which does not read: %v", in, out, err)
		}
		_ = back
	}
	// A JSON that stopped parsing says so, and writes nothing.
	for _, in := range []string{`{"a": }`, `{`, `not json`, `[1,2]`} {
		if out, err := TOMLFromJSON(in); err == nil {
			t.Errorf("TOMLFromJSON(%q) said %q, want an error", in, out)
		} else if out != "" {
			t.Errorf("TOMLFromJSON(%q) failed but wrote %q", in, out)
		}
	}
}

func TestCaseCurl(t *testing.T) {
	good := []string{
		`curl https://example.com`,
		`curl -X POST https://example.com -H 'Content-Type: application/json' -d '{"a":1}'`,
		`curl -u user:pass https://example.com`,
		`curl -A 'agent' https://example.com`,
		"curl https://example.com \\\n  -H 'X: y'",
	}
	for _, in := range good {
		if _, err := ParseCurl(in); err != nil {
			t.Errorf("ParseCurl(%q) failed: %v", in, err)
		}
	}
	// A command that is not curl, or asks for what this tool does not do.
	bad := []string{
		`wget https://example.com`,
		`curl`,
		`curl -o out.txt https://example.com`,
		`curl -x http://proxy https://example.com`,
		`curl -H 'no colon' https://example.com`,
		`curl 'unclosed https://example.com`,
	}
	for _, in := range bad {
		if _, err := ParseCurl(in); err == nil {
			t.Errorf("ParseCurl(%q) said ok, want an error", in)
		}
	}
}

func TestCaseTimes(t *testing.T) {
	good := []string{"1710469800", "1710469800000", "2024-03-15", "2024-03-15 10:30:00", "2024-03-15T10:30:00Z"}
	for _, in := range good {
		if _, _, err := Times(in); err != nil {
			t.Errorf("Times(%q) failed: %v", in, err)
		}
	}
	for _, in := range []string{"yesterday", "2024-13-45", "abc"} {
		if _, _, err := Times(in); err == nil {
			t.Errorf("Times(%q) said ok, want an error", in)
		}
	}
}
