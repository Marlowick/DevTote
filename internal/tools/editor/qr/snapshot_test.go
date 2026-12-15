package qr

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func shellQuotePath(path string) string {
	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}

func TestRunSnapshotsCommandLevelAndScaleBeforeTaskStarts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake renderer is a POSIX shell script")
	}
	prev := runtime.GOMAXPROCS(1)
	t.Cleanup(func() { runtime.GOMAXPROCS(prev) })

	oldCommand := Command
	t.Cleanup(func() { Command = oldCommand })

	dir := t.TempDir()
	release := filepath.Join(dir, "release")
	makeScript := func(name, argsFile string, block bool) string {
		t.Helper()
		blockCode := ""
		if block {
			blockCode = fmt.Sprintf("while [ ! -e %s ]; do sleep 0.01; done\n", shellQuotePath(release))
		}
		script := "#!/bin/sh\n" +
			"out=''\nlevel=''\nscale=''\n" +
			"while [ $# -gt 0 ]; do\n" +
			"  case \"$1\" in\n" +
			"    -o) out=\"$2\"; shift 2 ;;\n" +
			"    -l) level=\"$2\"; shift 2 ;;\n" +
			"    -s) scale=\"$2\"; shift 2 ;;\n" +
			"    *) shift ;;\n" +
			"  esac\n" +
			"done\n" +
			"printf '%s %s\\n' \"$level\" \"$scale\" > " + shellQuotePath(argsFile) + "\n" +
			blockCode +
			"printf 'png' > \"$out\"\n"
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	firstArgs := filepath.Join(dir, "first.args")
	secondArgs := filepath.Join(dir, "second.args")
	firstScript := makeScript("first-qr", firstArgs, true)
	secondScript := makeScript("second-qr", secondArgs, false)

	Command = firstScript
	var state State
	state.level = "H"
	state.scale = 12
	done := make(chan func(), 2)
	state.RunContext(context.Background(), "hello", func(fn func()) { done <- fn })

	// Change every setting the task reads while it is still running. The
	// task must finish with the choices it was started with.
	Command = secondScript
	state.level = "L"
	state.scale = 3

	waitForPath(t, firstArgs)
	releaseTask(t, release)
	applyFinished(t, done)
	if state.image.Err() != nil {
		t.Fatalf("first task failed: %v", state.image.Err())
	}
	if got := strings.TrimSpace(readText(t, firstArgs)); got != "H 12" {
		t.Fatalf("first task used options %q, want H 12", got)
	}
	if _, err := os.Stat(secondArgs); err == nil {
		t.Fatal("the first task used the program configured after it started")
	}

	// The next task uses the new command and options.
	state.RunContext(context.Background(), "hello", func(fn func()) { done <- fn })
	applyFinished(t, done)
	if state.image.Err() != nil {
		t.Fatalf("second task failed: %v", state.image.Err())
	}
	if got := strings.TrimSpace(readText(t, secondArgs)); got != "L 3" {
		t.Fatalf("second task used options %q, want L 3", got)
	}
}

func waitForPath(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", path)
}

func releaseTask(t *testing.T, release string) {
	t.Helper()
	if err := os.WriteFile(release, nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

func applyFinished(t *testing.T, done <-chan func()) {
	t.Helper()
	select {
	case fn := <-done:
		fn()
	case <-time.After(5 * time.Second):
		t.Fatal("the render task did not finish")
	}
}

func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
