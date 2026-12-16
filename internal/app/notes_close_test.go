package app

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/notes"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func notesCloseTestApp(t *testing.T) (*App, *notes.Notebook, *notes.Editor, string) {
	t.Helper()
	t.Setenv("MYGO_LOCALE", "en")
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("# Note\n\nOld.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nb := notes.NewNotebook(workspace.TabID(1), dir, nil)
	if err := a.ws.Add(nb); err != nil {
		t.Fatal(err)
	}
	a.prepareNotebook(nb)
	a.notebook = nb
	nb.Append(notes.Note{Path: path, Title: "Note", Text: "# Note\n\nOld.\n"})
	ed := nb.Editors()[0]
	ed.SetText("# Note\n\nUnsaved edit.\n")
	return a, nb, ed, path
}

func TestNotebookCloseUsesSaveConfirmation(t *testing.T) {
	a, _, _, _ := notesCloseTestApp(t)
	if !a.hasUnsavedChanges() {
		t.Fatal("a dirty notebook did not count as unsaved")
	}
}

func TestNotebookCloseDialogChoices(t *testing.T) {
	tests := []struct {
		name      string
		button    int
		wantOpen  int
		wantText  string
		dialogErr error
	}{
		{name: "save", button: 0, wantOpen: 0, wantText: "# Note\n\nUnsaved edit.\n"},
		{name: "cancel", button: 1, wantOpen: 1, wantText: "# Note\n\nOld.\n"},
		{name: "discard", button: 2, wantOpen: 0, wantText: "# Note\n\nOld.\n"},
		{name: "dismiss", button: 0, wantOpen: 1, wantText: "# Note\n\nOld.\n", dialogErr: errors.New("dialog closed")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, _, ed, path := notesCloseTestApp(t)
			a.messageDialog = func(opts mygo.MessageOptions) (mygo.MessageResult, error) {
				if len(opts.Buttons) != 3 || opts.DefaultButton != 0 || opts.CancelButton != 1 {
					t.Errorf("unexpected dialog buttons: %+v", opts)
				}
				return mygo.MessageResult{Button: tt.button}, tt.dialogErr
			}
			done := closeCompletion(a)
			a.closeAt(0)
			waitClose(t, done)
			if a.ws.Len() != tt.wantOpen {
				t.Fatalf("open tabs = %d, want %d", a.ws.Len(), tt.wantOpen)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tt.wantText {
				t.Fatalf("note file = %q, want %q", data, tt.wantText)
			}
			if tt.wantOpen == 1 && ed.Text() != "# Note\n\nUnsaved edit.\n" {
				t.Fatalf("cancel lost the unsaved text: %q", ed.Text())
			}
		})
	}
}

func TestNotebookNewNoteIsNotCreatedUnlessSaved(t *testing.T) {
	a, nb, _, _ := notesCloseTestApp(t)
	nb.Remove(0)
	newNote, err := nb.NewNote()
	if err != nil {
		t.Fatal(err)
	}
	path := newNote.Path()
	a.messageDialog = messageButton(1) // Cancel
	done := closeCompletion(a)
	a.closeAt(0)
	waitClose(t, done)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("Cancel created the new note: %v", err)
	}
	if a.ws.Len() != 1 || nb.Len() != 1 {
		t.Fatal("Cancel closed the notebook or its new note")
	}
}

func TestReadOnlyNotesDirCloseKeepsTabAndText(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory write permissions are enforced differently on Windows")
	}
	a, nb, ed, path := notesCloseTestApp(t)
	dir := filepath.Dir(path)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	// Running as root or on a filesystem that ignores mode bits would let
	// the save succeed; skip there rather than assert the wrong outcome.
	probe := filepath.Join(dir, ".write-probe")
	if err := os.WriteFile(probe, nil, 0o600); err == nil {
		_ = os.Remove(probe)
		t.Skip("filesystem permits writes to a read-only directory")
	}
	index := a.ws.IndexOf(nb)
	a.ws.SetActive(index)
	a.messageDialog = messageButton(0) // Save fails in the read-only folder.
	done := closeCompletion(a)
	a.closeAt(index)
	waitClose(t, done)

	if a.ws.Len() != 1 || a.ws.Current() != workspace.Tab(nb) || a.ws.Active() != index {
		t.Fatalf("failed close lost the notebook or focus: len=%d active=%d", a.ws.Len(), a.ws.Active())
	}
	if nb.Len() != 1 || ed.Text() != "# Note\n\nUnsaved edit.\n" || !ed.Dirty() {
		t.Fatalf("failed close changed the note: len=%d text=%q dirty=%v", nb.Len(), ed.Text(), ed.Dirty())
	}
}

func TestNotebookCloseFailureKeepsTabAndText(t *testing.T) {
	a, _, _, _ := notesCloseTestApp(t)
	// Make the note's parent directory a regular file so saving fails on
	// every platform, as a read-only folder does.
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	unwritable := notes.Note{
		Path:  filepath.Join(blocker, "note.md"),
		Title: "Blocked",
		Text:  "# Blocked\n\nOld.\n",
	}
	nb := a.notebookTab()
	nb.Remove(0)
	nb.Append(unwritable)
	ed := nb.Editors()[0]
	ed.SetText("# Blocked\n\nUnsaved edit.\n")
	a.messageDialog = messageButton(0) // Save, which fails
	done := closeCompletion(a)
	a.closeAt(0)
	waitClose(t, done)

	if a.ws.Len() != 1 || a.ws.Current() != workspace.Tab(nb) {
		t.Fatalf("failed close removed the notebook: len=%d", a.ws.Len())
	}
	if nb.Len() != 1 || ed.Text() != "# Blocked\n\nUnsaved edit.\n" || !ed.Dirty() {
		t.Fatalf("failed close lost the note: len=%d text=%q dirty=%v", nb.Len(), ed.Text(), ed.Dirty())
	}
	found := false
	for _, toast := range a.toasts {
		if toast.Type == "error" && strings.Contains(toast.Title, l10n.Tf("file.saveFailed", map[string]any{"error": ""})) {
			found = true
		}
	}
	if !found {
		t.Fatalf("toasts = %+v, want a save failure", a.toasts)
	}
}
