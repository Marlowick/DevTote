package shell

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestProbeFindsTheShellItself(t *testing.T) {
	probe := ProbeVersion(context.Background(), "sh", "")
	if !probe.Found() {
		t.Fatalf("sh: %+v", probe)
	}
	base := strings.ToLower(filepath.Base(probe.Path))
	if probe.Path == "" || (base != "sh" && base != "sh.exe") {
		t.Fatalf("path = %q, want the sh program", probe.Path)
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

func TestRunReportsMissingProgramAsErrNotFound(t *testing.T) {
	_, err := Run(context.Background(), Command{Name: filepath.Join(t.TempDir(), "no-such-program")})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestProbeRecordsWhyVersionCommandFailed(t *testing.T) {
	probe := ProbeVersion(context.Background(), "sh", "-no-such-flag")
	if !probe.Found() {
		t.Fatalf("program that ran its version flag was not found: %+v", probe)
	}
	if probe.VersionErr == nil {
		t.Fatalf("failed version command reported no reason: %+v", probe)
	}
}
