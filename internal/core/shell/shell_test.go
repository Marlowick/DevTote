package shell

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRunBoundsOutput(t *testing.T) {
	res, err := Run(context.Background(), helperCommand("output", 16))
	if !errors.Is(err, ErrOutputLimit) {
		t.Fatalf("Run result = %+v, error = %v, want ErrOutputLimit", res, err)
	}
	if !res.StdoutTruncated || !res.StderrTruncated || res.OK() {
		t.Fatalf("truncation not reported: %+v", res)
	}
	if got := len(res.Stdout); got != 16 {
		t.Fatalf("stdout length = %d, want 16", got)
	}
	if got := len(res.Stderr); got != 16 {
		t.Fatalf("stderr length = %d, want 16", got)
	}
}

func TestRunCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	started := time.Now()
	_, err := Run(ctx, helperCommand("sleep", 0))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error = %v, want context.Canceled", err)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("canceled command took %v", elapsed)
	}
}

func TestRunPreservesDiagnostics(t *testing.T) {
	res, err := Run(context.Background(), helperCommand("fail", 64))
	if err == nil || res.OK() || res.Code == 0 {
		t.Fatalf("failed command = %+v, %v", res, err)
	}
	if !strings.Contains(res.Error(), "helper failed") {
		t.Fatalf("diagnostic = %q", res.Error())
	}
}

func helperCommand(mode string, limit int) Command {
	return Command{
		Name:        os.Args[0],
		Args:        []string{"-test.run=TestShellHelperProcess", "--", mode},
		Env:         []string{"DEVTOTE_SHELL_HELPER=1"},
		Timeout:     2 * time.Second,
		OutputLimit: limit,
	}
}

// TestShellHelperProcess runs only in the subprocess started by these tests.
func TestShellHelperProcess(t *testing.T) {
	if os.Getenv("DEVTOTE_SHELL_HELPER") != "1" {
		return
	}
	mode := os.Args[len(os.Args)-1]
	switch mode {
	case "output":
		_, _ = fmt.Fprint(os.Stdout, strings.Repeat("o", 32))
		_, _ = fmt.Fprint(os.Stderr, strings.Repeat("e", 32))
	case "fail":
		_, _ = fmt.Fprint(os.Stderr, "helper failed")
		os.Exit(7)
	case "sleep":
		time.Sleep(time.Minute)
	}
	os.Exit(0)
}
