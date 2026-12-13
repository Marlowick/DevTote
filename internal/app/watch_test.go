package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Marlowick/DevTote/internal/core/settings"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
)

func TestChangedEditorsFindsAnOutsideWrite(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))

	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !a.openPathQuietly(path, string(editorTool.Plain)) {
		t.Fatal("the file did not open")
	}
	if got := len(a.changedEditors()); got != 0 {
		t.Fatalf("a freshly opened file reports %d changes", got)
	}

	later := time.Now().Add(2 * time.Second)
	if err := os.WriteFile(path, []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	changed := a.changedEditors()
	if len(changed) != 1 || changed[0].path != path {
		t.Fatalf("changed = %+v, want the outside write", changed)
	}
}

func TestKeepingAChangedFileLeavesTheText(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))

	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !a.openPathQuietly(path, string(editorTool.Plain)) {
		t.Fatal("the file did not open")
	}
	e := a.ws.Current().(*editorTool.Tab)
	e.SetText("mine\n")
	a.applyFileChoice(path, 1) // Keep this version
	if got := a.editorWithPath(path).Text(); got != "mine\n" {
		t.Fatalf("keeping the version changed it to %q", got)
	}
}

func TestReloadingAChangedFileTakesTheDiskText(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))

	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !a.openPathQuietly(path, string(editorTool.Plain)) {
		t.Fatal("the file did not open")
	}
	if err := os.WriteFile(path, []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.applyFileChoice(path, 0) // Reload from disk
	if got := a.editorWithPath(path).Text(); got != "two\n" {
		t.Fatalf("reload read %q, want the disk text", got)
	}
}
