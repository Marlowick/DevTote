package notes

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestNotebookCloseDoesNotWriteNotes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("# Note\n\nOld.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nb := NewNotebook(workspace.TabID(1), dir, nil)
	nb.Append(Note{Path: path, Title: "Note", Text: "# Note\n\nOld.\n"})
	ed := nb.Editors()[0]
	ed.SetText("# Note\n\nUnsaved.\n")

	if err := nb.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "# Note\n\nOld.\n" {
		t.Fatalf("Close wrote the note: %q", data)
	}
	if got := ed.Text(); got != "# Note\n\nUnsaved.\n" {
		t.Fatalf("Close lost the unsaved text: %q", got)
	}

	newPath := filepath.Join(dir, "Untitled.md")
	newNote, err := nb.NewNote()
	if err != nil {
		t.Fatal(err)
	}
	if err := nb.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(newPath); !os.IsNotExist(err) {
		t.Fatalf("Close created a new note file: %v", err)
	}
	if !newNote.IsNew() {
		t.Fatal("Close finished a new note instead of leaving it unsaved")
	}

	if err := nb.Save(); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "# Note\n\nUnsaved.\n" {
		t.Fatalf("Save wrote %q (%v)", data, err)
	}
	if data, err := os.ReadFile(newPath); err != nil || len(data) == 0 {
		t.Fatalf("Save did not write the new note: %q (%v)", data, err)
	}
	if nb.Dirty() {
		t.Fatal("Save left the notebook dirty")
	}
}
