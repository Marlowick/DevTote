package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"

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

func TestFirstNotesUseAsksForAFolderAndRemembersIt(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))
	chosen := filepath.Join(dir, "my-notes")

	asked := make(chan struct{}, 1)
	a.openDialog = func(opts mygo.OpenDialogOptions) ([]string, error) {
		if !opts.Directory {
			t.Errorf("the chooser does not ask for a folder")
		}
		asked <- struct{}{}
		return []string{chosen}, nil
	}

	// A first run has no folder in the settings: reading the notes asks for
	// one instead.
	a.open(notebookTool)
	a.loadNotes()
	select {
	case <-asked:
	case <-time.After(2 * time.Second):
		t.Fatal("the first use of notes did not ask for a folder")
	}
	// The chooser runs on its own goroutine and answers through the app's
	// reload, which a window would give as a frame; the folder is written
	// beside the test's temporary one, which is cleared with it.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		a.reload(func() {})
		if got := a.store.Data().NotesDir; got == chosen {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if got := a.store.Data().NotesDir; got != chosen {
		t.Fatalf("stored notesDir = %q, want %q", got, chosen)
	}
	if _, err := os.Stat(chosen); err != nil {
		t.Errorf("the chosen folder was not made: %v", err)
	}
	// The chooser's goroutine may still be returning as the test ends.
	time.Sleep(20 * time.Millisecond)
}
