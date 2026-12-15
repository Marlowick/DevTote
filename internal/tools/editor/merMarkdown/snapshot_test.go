package merMarkdown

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

func argAfter(t *testing.T, args []string, flag string) string {
	t.Helper()
	for i := 0; i+1 < len(args); i++ {
		if args[i] == flag {
			return args[i+1]
		}
	}
	return ""
}

func TestRunContextSnapshotsCommandAndThemeBeforeTaskStarts(t *testing.T) {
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
			"printf '%s\\n' \"$@\" > " + shellQuotePath(argsFile) + "\n" +
			"out=''\nprev=''\n" +
			"for arg in \"$@\"; do\n" +
			"  if [ \"$prev\" = '-o' ]; then out=\"$arg\"; fi\n" +
			"  prev=\"$arg\"\n" +
			"done\n" +
			blockCode +
			"printf 'svg' > \"$out\"\n"
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	firstArgs := filepath.Join(dir, "first.args")
	secondArgs := filepath.Join(dir, "second.args")
	firstScript := makeScript("first-mmdc", firstArgs, true)
	secondScript := makeScript("second-mmdc", secondArgs, false)

	Command = firstScript
	var state State
	state.theme = "forest"
	done := make(chan func(), 2)
	state.RunContext(context.Background(), "graph TD; A-->B", func(fn func()) { done <- fn })

	// Change the setting while the first task is still blocked. It must
	// keep the program and theme it started with.
	Command = secondScript
	state.theme = "dark"

	waitForPath(t, firstArgs)
	releaseTask(t, release)
	applyFinished(t, done)
	if state.image.Err() != nil {
		t.Fatalf("first task failed: %v", state.image.Err())
	}
	first := strings.Split(strings.TrimSpace(readText(t, firstArgs)), "\n")
	if got := argAfter(t, first, "-t"); got != "forest" {
		t.Fatalf("first task theme = %q, want forest (args %q)", got, first)
	}
	if _, err := os.Stat(secondArgs); err == nil {
		t.Fatal("the first task used the program configured after it started")
	}

	state.RunContext(context.Background(), "graph TD; A-->B", func(fn func()) { done <- fn })
	applyFinished(t, done)
	if state.image.Err() != nil {
		t.Fatalf("second task failed: %v", state.image.Err())
	}
	second := strings.Split(strings.TrimSpace(readText(t, secondArgs)), "\n")
	if got := argAfter(t, second, "-t"); got != "dark" {
		t.Fatalf("second task theme = %q, want dark (args %q)", got, second)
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
