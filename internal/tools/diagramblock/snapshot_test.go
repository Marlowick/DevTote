package diagramblock

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Marlowick/DevTote/internal/core/diagram"
)

func TestRunSnapshotsRendererCommandBeforeTaskStarts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake renderer is a POSIX shell script")
	}
	prev := runtime.GOMAXPROCS(1)
	t.Cleanup(func() { runtime.GOMAXPROCS(prev) })

	oldCommand := diagram.Commands[diagram.Mermaid]
	t.Cleanup(func() { diagram.Commands[diagram.Mermaid] = oldCommand })

	dir := t.TempDir()
	release := filepath.Join(dir, "release")
	makeScript := func(name, argsFile string, block bool) string {
		t.Helper()
		blockCode := ""
		if block {
			blockCode = fmt.Sprintf("while [ ! -e %s ]; do sleep 0.01; done\n",
				"'"+strings.ReplaceAll(release, "'", `'\''`)+"'")
		}
		script := "#!/bin/sh\n" +
			"printf '%s\\n' \"$@\" > " +
			"'" + strings.ReplaceAll(argsFile, "'", `'\''`) + "'" + "\n" +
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
	firstScript := makeScript("first-mermaid", firstArgs, true)
	secondScript := makeScript("second-mermaid", secondArgs, false)

	diagram.Commands[diagram.Mermaid] = firstScript
	var blocks Blocks
	blocks.Trust(true)
	d := blocks.block(diagram.Mermaid, "graph TD; A-->B")
	done := make(chan func(), 2)
	style := diagram.Style{Theme: "neutral"}
	blocks.run(context.Background(), diagramKey(d.lang, d.source), d, style, func(fn func()) {
		done <- fn
	})

	// Change the configured program while the first render is blocked. It
	// must keep the program it was scheduled with.
	diagram.Commands[diagram.Mermaid] = secondScript

	waitForBlockPath(t, firstArgs)
	if err := os.WriteFile(release, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	applyBlockDone(t, done)
	if result := d.result(style); result.err != nil {
		t.Fatalf("first render failed: %v", result.err)
	}
	if _, err := os.Stat(secondArgs); err == nil {
		t.Fatal("the first render used the program configured after it started")
	}

	next := blocks.block(diagram.Mermaid, "graph TD; C-->D")
	blocks.run(context.Background(), diagramKey(next.lang, next.source), next, style, func(fn func()) {
		done <- fn
	})
	applyBlockDone(t, done)
	if result := next.result(style); result.err != nil {
		t.Fatalf("second render failed: %v", result.err)
	}
	if _, err := os.Stat(secondArgs); err != nil {
		t.Fatalf("the second render did not use the new program: %v", err)
	}
}

func waitForBlockPath(t *testing.T, path string) {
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

func applyBlockDone(t *testing.T, done <-chan func()) {
	t.Helper()
	select {
	case fn := <-done:
		fn()
	case <-time.After(5 * time.Second):
		t.Fatal("the render task did not finish")
	}
}
