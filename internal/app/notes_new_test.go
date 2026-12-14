package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Marlowick/DevTote/internal/tools/notes"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestNewNoteEditsSavesAndJoinsTheNotebook(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	dir := t.TempDir()
	ix, err := notes.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := commandTestApp(t, "en")
	a.notes = ix
	nb := notes.NewNotebook(workspace.TabID(1), dir, nil)
	a.notebook = nb
	a.prepareNotebook(nb)
	if err := a.ws.Add(nb); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.commands = a.buildCommands()
	if _, ok := commandByID(a.paletteCommands(), cmdNotesNew); !ok {
		t.Fatal("the palette has no new-note command")
	}

	a.run(cmdNotesNew)
	if nb.Len() != 1 {
		t.Fatalf("notebook holds %d notes, want 1", nb.Len())
	}
	ed := nb.Editors()[0]
	if !ed.IsNew() || ed.Preview() || !ed.Dirty() {
		t.Fatalf("new note = new %v, preview %v, dirty %v; want an unsaved source", ed.IsNew(), ed.Preview(), ed.Dirty())
	}
	if text := ed.Text(); !strings.Contains(text, "# Untitled") {
		t.Fatalf("starter text = %q", text)
	}
	ed.SetText("# My new note\n\nBody.\n")
	a.saveNotebook()

	data, err := os.ReadFile(ed.Path())
	if err != nil || !strings.Contains(string(data), "# My new note") {
		t.Fatalf("saved note = %q, %v", data, err)
	}
	if ed.IsNew() || !ed.Preview() {
		t.Fatalf("finished note = new %v, preview %v; want a shown card", ed.IsNew(), ed.Preview())
	}
	if !nb.Has(ed.Path()) {
		t.Fatal("the saved note is not in the notebook")
	}
	readNotes(t, a)
	if got, ok := a.notes.Find(ed.Path()); !ok || got.Title != "My new note" {
		t.Fatalf("indexed note = %+v, %v", got, ok)
	}
	if filepath.Base(ed.Path()) != "Untitled.md" {
		t.Fatalf("new note path = %q", ed.Path())
	}
}
