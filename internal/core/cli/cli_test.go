package cli

import (
	"strings"
	"testing"
)

func TestReadBounded(t *testing.T) {
	data, err := readBounded(strings.NewReader("1234"), 4)
	if err != nil || string(data) != "1234" {
		t.Fatalf("readBounded = %q, %v", data, err)
	}
	data, err = readBounded(strings.NewReader("12345"), 4)
	if err == nil || data != nil {
		t.Fatalf("oversize input = %q, %v", data, err)
	}
}

func TestReadDiffRejectsOversizeInput(t *testing.T) {
	// Use the bounded helper with a small limit to exercise its boundary
	// without allocating tens of MiB in every ordinary test run.
	if _, err := readBounded(strings.NewReader("12345"), 4); err == nil {
		t.Fatal("unbounded stdin was accepted")
	}
	command := Read([]string{"diff"}, strings.NewReader("not a diff"))
	if command.Err != nil || command.Diff != "not a diff" {
		t.Fatalf("ordinary diff input = %+v", command)
	}
}
