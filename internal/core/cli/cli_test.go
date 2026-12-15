package cli

import (
	"os"
	"path/filepath"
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

func TestReadHandlesImmediateCommands(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		wantOutput   string
		wantErr      bool
		wantExitCode int
	}{
		{name: "long help", args: []string{"--help"}, wantOutput: "diff -u", wantExitCode: 0},
		{name: "short help", args: []string{"-h"}, wantOutput: "--version", wantExitCode: 0},
		{name: "help command", args: []string{"help"}, wantOutput: "devtote diff a.txt b.txt", wantExitCode: 0},
		{name: "long version", args: []string{"--version"}, wantOutput: "devtote 1.2.3", wantExitCode: 0},
		{name: "short version", args: []string{"-v"}, wantOutput: "devtote 1.2.3", wantExitCode: 0},
		{name: "unknown flag", args: []string{"--unknown"}, wantErr: true, wantExitCode: 2},
		{name: "one diff file", args: []string{"diff", "one.txt"}, wantErr: true, wantExitCode: 2},
		{name: "too many diff files", args: []string{"diff", "a", "b", "c"}, wantErr: true, wantExitCode: 2},
		{name: "empty diff input", args: []string{"diff"}, wantErr: true, wantExitCode: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			command := Read(test.args, strings.NewReader(""), "1.2.3")
			if !command.Immediate {
				t.Fatal("the command would initialize the GUI")
			}
			if command.ExitCode != test.wantExitCode {
				t.Errorf("exit code = %d, want %d", command.ExitCode, test.wantExitCode)
			}
			if test.wantOutput != "" && !strings.Contains(command.Output, test.wantOutput) {
				t.Errorf("output = %q, want it to contain %q", command.Output, test.wantOutput)
			}
			if (command.Err != nil) != test.wantErr {
				t.Errorf("error = %v, want error %v", command.Err, test.wantErr)
			}
		})
	}
}

func TestReadValidDiffStillOpensTheWindow(t *testing.T) {
	command := Read([]string{"diff"}, strings.NewReader("--- a\n+++ b\n"), "1.2.3")
	if command.Immediate || command.Err != nil || command.ExitCode != 0 {
		t.Fatalf("valid diff = %+v", command)
	}
	if command.Diff != "--- a\n+++ b\n" {
		t.Errorf("diff = %q", command.Diff)
	}
}

func TestReadDiffRejectsOversizeInput(t *testing.T) {
	// Use the bounded helper with a small limit to exercise its boundary
	// without allocating tens of MiB in every ordinary test run.
	if _, err := readBounded(strings.NewReader("12345"), 4); err == nil {
		t.Fatal("unbounded stdin was accepted")
	}
	command := Read([]string{"diff"}, strings.NewReader("not a diff"), "test")
	if command.Err != nil || command.Diff != "not a diff" {
		t.Fatalf("ordinary diff input = %+v", command)
	}
}

func TestReadFilesValidatesBeforeOpeningWindow(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(existing, []byte("text"), 0o600); err != nil {
		t.Fatal(err)
	}
	good := Read([]string{existing}, strings.NewReader(""), "test")
	if good.Immediate || good.Err != nil || len(good.Files) != 1 || good.Files[0] != existing {
		t.Fatalf("existing file command = %+v", good)
	}
	missing := filepath.Join(dir, "missing.txt")
	bad := Read([]string{missing}, strings.NewReader(""), "test")
	if !bad.Immediate || bad.ExitCode != 1 || bad.Err == nil || !strings.Contains(bad.Err.Error(), missing) {
		t.Fatalf("missing file command = %+v", bad)
	}
	isDir := Read([]string{dir}, strings.NewReader(""), "test")
	if !isDir.Immediate || isDir.ExitCode != 1 || isDir.Err == nil || !strings.Contains(isDir.Err.Error(), "directory") {
		t.Fatalf("directory command = %+v", isDir)
	}
}
