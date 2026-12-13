package shell

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestProbeFindsTheShellItself(t *testing.T) {
	probe := ProbeVersion(context.Background(), "sh", "")
	if !probe.Found() {
		t.Fatalf("sh: %+v", probe)
	}
	if probe.Path == "" || !strings.HasSuffix(probe.Path, "sh") {
		t.Fatalf("path = %q", probe.Path)
	}
}

func TestProbeReportsWhatIsMissing(t *testing.T) {
	probe := ProbeVersion(context.Background(), "devtote-no-such-program", "")
	if probe.Found() {
		t.Fatal("a missing program was found")
	}
	if !errors.Is(probe.Err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", probe.Err)
	}
	if probe.Path != "" || probe.Version != "" {
		t.Fatalf("a missing program reported %+v", probe)
	}
}

func TestProbeKeepsAProgramThatCannotSayItsVersion(t *testing.T) {
	probe := ProbeVersion(context.Background(), "sh", "-no-such-flag")
	if !probe.Found() {
		t.Fatalf("a program that rejects its version flag is unusable: %+v", probe)
	}
	if probe.Version != "" && strings.Contains(probe.Version, "\n") {
		t.Fatalf("version = %q, want one line or none", probe.Version)
	}
}
