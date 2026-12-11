package diff

import (
	"strings"
	"testing"
)

func TestParseUnifiedNoNewlineBelongsToPreviousSide(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantOld string
		wantNew string
	}{
		{
			name:    "old only",
			input:   "--- a\n+++ b\n@@ -1 +1 @@\n-old\n\\ No newline at end of file\n+new\n",
			wantOld: "old", wantNew: "new\n",
		},
		{
			name:    "new only",
			input:   "--- a\n+++ b\n@@ -1 +1 @@\n-old\n+new\n\\ No newline at end of file\n",
			wantOld: "old\n", wantNew: "new",
		},
		{
			name:    "both through context",
			input:   "--- a\n+++ b\n@@ -1 +1 @@\n same\n\\ No newline at end of file\n",
			wantOld: "same", wantNew: "same",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseDiff(tt.input)
			if !got.Recognized || got.Old != tt.wantOld || got.New != tt.wantNew {
				t.Fatalf("ParseDiff() = %#v, want old %q new %q", got, tt.wantOld, tt.wantNew)
			}
		})
	}
}

func TestParseNormalNoNewlineBelongsToPreviousSide(t *testing.T) {
	got := ParseDiff("1c1\n< old\n\\ No newline at end of file\n---\n> new\n")
	if !got.Recognized || got.Old != "old" || got.New != "new\n" {
		t.Fatalf("ParseDiff() = %#v", got)
	}
}

func TestNormalizeJSONRejectsTrailingContent(t *testing.T) {
	for _, input := range []string{
		`{"a":1} {"b":2}`,
		`{"a":1} true`,
		`{"a":1} garbage`,
		`[1,2] []`,
	} {
		t.Run(input, func(t *testing.T) {
			got, err := JSON.Normalize(input, DefaultJSONOptions())
			if err == nil {
				t.Fatalf("Normalize(%q) unexpectedly succeeded with %q", input, got)
			}
			if got != input {
				t.Fatalf("Normalize() changed invalid input to %q", got)
			}
		})
	}
}

func TestNormalizeJSONAllowsTrailingWhitespace(t *testing.T) {
	got, err := JSON.Normalize("{\"b\":2,\"a\":1}\n \t", DefaultJSONOptions())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"a": 1`) || !strings.HasSuffix(got, "\n") {
		t.Fatalf("Normalize() = %q", got)
	}
}
