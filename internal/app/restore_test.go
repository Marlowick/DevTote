package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Marlowick/DevTote/internal/core/settings"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
)

func TestWorkspaceSnapshotRestoresOpenFiles(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))

	path := filepath.Join(dir, "open.json")
	if err := os.WriteFile(path, []byte(`{"a":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if !a.openPathQuietly(path, string(editorTool.JSON)) {
		t.Fatal("the file did not open")
	}
	a.saveWorkspace()
	if _, err := os.Stat(filepath.Join(dir, "workspace.json")); err != nil {
		t.Fatalf("the snapshot was not written: %v", err)
	}
	if err := a.ws.CloseAll(); err != nil {
		t.Fatal(err)
	}

	a.restoreSession()
	if a.ws.Len() != 1 {
		t.Fatalf("tabs = %d, want the file reopened", a.ws.Len())
	}
	tab, ok := a.ws.Current().(*editorTool.Tab)
	if !ok || tab.Location() != path {
		t.Fatalf("restored %+v, want %s", tab, path)
	}
	if tab.Mode() != editorTool.JSON {
		t.Errorf("mode = %s, want the saved mode", tab.Mode())
	}
	if tab.Dirty() {
		t.Error("a restored file came back dirty")
	}
}

func TestWorkspaceSnapshotSkipsMissingFilesAndUnknownVersions(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))
	snapshot := filepath.Join(dir, "workspace.json")

	if err := os.WriteFile(snapshot, []byte(`{"version": 99, "tabs": [{"tool": "plain", "path": "/tmp/x"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a.restoreSession()
	if a.ws.Len() != 0 {
		t.Fatalf("an unknown snapshot version restored %d tabs", a.ws.Len())
	}

	if err := os.WriteFile(snapshot, []byte(`{"version": 1, "tabs": [{"tool": "plain", "path": "/definitely/missing/file.md"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a.restoreSession()
	if a.ws.Len() != 0 {
		t.Fatalf("a missing file restored %d tabs", a.ws.Len())
	}
}

func TestRestoringADraftedFileOpensItOnce(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))

	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("on disk\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !a.openPathQuietly(path, string(editorTool.Plain)) {
		t.Fatal("the file did not open")
	}
	a.ws.Current().(*editorTool.Tab).SetText("typed\n")
	a.saveWorkspace()
	a.saveDirtyDrafts()
	if err := a.ws.CloseAll(); err != nil {
		t.Fatal(err)
	}

	a.restoreSession()
	if a.ws.Len() != 1 {
		t.Fatalf("tabs = %d, want the file restored once", a.ws.Len())
	}
	e, ok := a.ws.Current().(*editorTool.Tab)
	if !ok || e.Location() != path {
		t.Fatalf("restored %T %+v, want %s", a.ws.Current(), a.ws.Current(), path)
	}
	if e.Text() != "typed\n" || !e.Dirty() {
		t.Errorf("text = %q, dirty = %v, want the draft over the file", e.Text(), e.Dirty())
	}
}

func TestRestoringPutsTheActiveTabOnTheFileItWas(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))

	first := filepath.Join(dir, "first.txt")
	second := filepath.Join(dir, "second.txt")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, []byte("text\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// An empty tab is what a session starts with, and it is not remembered:
	// the place of the tab shown counts the files, not the tabs.
	a.open(string(editorTool.Plain))
	a.openPathQuietly(first, string(editorTool.Plain))
	a.openPathQuietly(second, string(editorTool.Plain))
	for i, tab := range a.ws.Tabs() {
		if e, ok := tab.(*editorTool.Tab); ok && e.Location() == second {
			a.ws.SetActive(i)
		}
	}
	a.saveWorkspace()
	if err := a.ws.CloseAll(); err != nil {
		t.Fatal(err)
	}

	a.open(string(editorTool.Plain))
	a.restoreSession()
	e, ok := a.ws.Current().(*editorTool.Tab)
	if !ok || e.Location() != second {
		t.Fatalf("the restored active tab is %v, want %s", e, second)
	}
}
