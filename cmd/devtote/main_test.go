package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Marlowick/DevTote/internal/core/cli"
)

func TestWriteImmediateUsesStandardStreams(t *testing.T) {
	tests := []struct {
		name       string
		command    cli.Command
		wantStdout string
		wantStderr string
	}{
		{
			name:       "help",
			command:    cli.Command{Immediate: true, Output: "usage: devtote"},
			wantStdout: "usage: devtote\n",
		},
		{
			name: "usage error",
			command: cli.Command{
				Immediate: true,
				Output:    "",
				Err:       errTest,
				ExitCode:  2,
			},
			wantStderr: "devtote: test error\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := writeImmediate(test.command, &stdout, &stderr); got != test.command.ExitCode {
				t.Errorf("exit code = %d, want %d", got, test.command.ExitCode)
			}
			if stdout.String() != test.wantStdout {
				t.Errorf("stdout = %q, want %q", stdout.String(), test.wantStdout)
			}
			if stderr.String() != test.wantStderr {
				t.Errorf("stderr = %q, want %q", stderr.String(), test.wantStderr)
			}
		})
	}
}

var errTest = &testError{}

type testError struct{}

func (*testError) Error() string { return "test error" }

func TestUsageDocumentsHelpAndVersion(t *testing.T) {
	command := cli.Read([]string{"help"}, strings.NewReader(""), version)
	for _, flag := range []string{"--help", "--version", "diff -u"} {
		if !strings.Contains(command.Output, flag) {
			t.Errorf("help output %q does not mention %q", command.Output, flag)
		}
	}
}
