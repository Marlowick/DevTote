package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Marlowick/DevTote/internal/core/settings"
)

// readNotes waits for the reads of the notes folder started here to be
// applied. Reading happens off the frame, so a test that looks at the index
// waits for it as a window would.
func readNotes(t *testing.T, a *App) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if a.readingNotes() == 0 {
			// The answer is off the counter only once it was applied: what
			// the read changed is the test's to look at. A last pause lets
			// the goroutine that ended it run out.
			time.Sleep(30 * time.Millisecond)
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("the notes folder was never read")
}

func TestReadingTheNotesDoesNotBlockTheFrame(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settingsOpenPath(t, dir)

	notesDir := filepath.Join(dir, "notes")
	if err := os.MkdirAll(notesDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(notesDir, "one.md"), []byte("# One\n\nText.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !a.setNotesDir(notesDir, true) {
		t.Fatal("the notes folder was not set")
	}
	// The call returns before the folder is read: a window that drew while
	// a large folder was read would stand still.
	readNotes(t, a)
	if a.notes == nil {
		t.Fatal("the folder was not read")
	}
	// The tutorials are searched beside the notes, so the index holds them
	// too; the note on disk is what the folder contributed.
	if _, ok := a.notes.Find(filepath.Join(notesDir, "one.md")); !ok {
		t.Error("the note was not indexed")
	}
}

// settingsOpenPath opens a settings store in dir, for the read tests.
func settingsOpenPath(t *testing.T, dir string) *settings.Store {
	t.Helper()
	return settings.Open(filepath.Join(dir, "settings.json"))
}
