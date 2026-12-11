package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/tools/notes"
)

func TestNotesDirectorySettingIsAppliedAndPersisted(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	path := filepath.Join(t.TempDir(), "settings.json")
	a.store = settings.Open(path)
	dir := filepath.Join(t.TempDir(), "notes")
	if !a.setNotesDir(dir, true) {
		t.Fatal("the notes folder was not set")
	}
	if a.notesDir() != dir {
		t.Fatalf("notesDir = %q, want %q", a.notesDir(), dir)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal(err)
	}
	if got := a.store.Data().NotesDir; got != dir {
		t.Fatalf("stored notesDir = %q, want %q", got, dir)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(string(data), `"notesDir"`) {
		t.Fatalf("settings = %q, want notesDir", data)
	}
}

func TestNotesDirectorySwitchDoesNotMoveOldFiles(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	a.open(notebookTool)
	nb, ok := a.ws.Current().(*notes.Notebook)
	if !ok {
		t.Fatal("the notebook did not open")
	}
	oldDir, newDir := t.TempDir(), t.TempDir()
	nb.SetNotesDir(oldDir)
	path := filepath.Join(oldDir, "one.md")
	if err := os.WriteFile(path, []byte("# One\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nb.Append(notes.Note{Path: path, Title: "One", Text: "# One\n"})
	if !a.setNotesDir(newDir, false) {
		t.Fatal("the notes directory did not switch")
	}
	if nb.Len() != 0 {
		t.Fatal("the old notebook cards followed the directory switch")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the old note was moved: %v", err)
	}
}

func contains(s, part string) bool {
	return strings.Contains(s, part)
}
