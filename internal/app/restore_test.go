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

	a.restoreWorkspace()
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
	a.restoreWorkspace()
	if a.ws.Len() != 0 {
		t.Fatalf("an unknown snapshot version restored %d tabs", a.ws.Len())
	}

	if err := os.WriteFile(snapshot, []byte(`{"version": 1, "tabs": [{"tool": "plain", "path": "/definitely/missing/file.md"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a.restoreWorkspace()
	if a.ws.Len() != 0 {
		t.Fatalf("a missing file restored %d tabs", a.ws.Len())
	}
}
