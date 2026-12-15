package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/tools/notes"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func deleteTestApp(t *testing.T, dir string) (*App, *notes.Notebook, notes.Note, notes.Note) {
	t.Helper()
	t.Setenv("MYGO_LOCALE", "en")
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("# A\n\n[To B](note:b.md)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.md"), []byte("# B\n\nText.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ix, err := notes.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	nb := notes.NewNotebook(workspace.TabID(1), dir, nil)
	a := &App{ws: workspace.New(workspace.NewRegistry()), notes: ix, notebook: nb, notePaths: make(map[string]notes.Note, 2)}
	if err := a.ws.Add(nb); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	aNote, _ := ix.Find(filepath.Join(dir, "a.md"))
	bNote, _ := ix.Find(filepath.Join(dir, "b.md"))
	nb.Append(aNote)
	nb.Append(bNote)
	nb.SetIndex(func() *notes.Index { return a.notes })
	nb.SetAfter(a.reload)
	nb.SetDelete(a.deleteNote)
	nb.SetSaved(a.refreshNotes)
	return a, nb, aNote, bNote
}

func TestDeleteNoteConfirmsReferrersAndRemovesFile(t *testing.T) {
	dir := t.TempDir()
	a, nb, _, bNote := deleteTestApp(t, dir)
	var got mygo.MessageOptions
	a.messageDialog = func(opts mygo.MessageOptions) (mygo.MessageResult, error) {
		got = opts
		return mygo.MessageResult{Button: 1}, nil
	}
	done := make(chan struct{})
	a.deleteDone = func() { close(done) }
	if !nb.Has(bNote.Path) {
		t.Fatal("the note is not in the notebook before deletion")
	}
	a.deleteNote(notes.DeleteRequest{
		Note:      bNote,
		Dirty:     true,
		Referrers: a.notes.Referrers(bNote.Path),
	})
	<-done

	if !strings.Contains(got.Message, bNote.Title) || !strings.Contains(got.Detail, "These notes link to it: A") {
		t.Errorf("dialog = %+v, want the note and its referrer", got)
	}
	if !strings.Contains(got.Detail, "unsaved changes") {
		t.Errorf("dialog detail = %q, want the unsaved warning", got.Detail)
	}
	if len(got.DestructiveButtons) != 1 || got.DestructiveButtons[0] != 1 {
		t.Errorf("destructive buttons = %v, want Delete", got.DestructiveButtons)
	}
	if _, err := os.Stat(bNote.Path); !os.IsNotExist(err) {
		t.Errorf("the file still exists: %v", err)
	}
	if nb.Has(bNote.Path) {
		t.Error("the card was not taken out of the notebook")
	}
	readNotes(t, a)
	if _, ok := a.notes.Find(bNote.Path); ok {
		t.Error("the index still holds the deleted note")
	}
}

func TestDeleteNoteCancelKeepsFileAndCard(t *testing.T) {
	dir := t.TempDir()
	a, nb, _, bNote := deleteTestApp(t, dir)
	var got mygo.MessageOptions
	a.messageDialog = func(opts mygo.MessageOptions) (mygo.MessageResult, error) {
		got = opts
		return mygo.MessageResult{Button: 0}, nil
	}
	done := make(chan struct{})
	a.deleteDone = func() { close(done) }
	a.deleteNote(notes.DeleteRequest{Note: bNote})
	<-done
	if !strings.Contains(got.Detail, "cannot be undone") {
		t.Errorf("dialog detail = %q", got.Detail)
	}
	if _, err := os.Stat(bNote.Path); err != nil {
		t.Errorf("cancel removed the file: %v", err)
	}
	if !nb.Has(bNote.Path) {
		t.Error("cancel took the card out of the notebook")
	}
}

func dirtyDeleteApp(t *testing.T) (*App, *notes.Notebook, *notes.Editor) {
	t.Helper()
	t.Setenv("MYGO_LOCALE", "en")
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("# Note\n\nOld.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ix, err := notes.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	note, _ := ix.Find(path)
	nb := notes.NewNotebook(workspace.TabID(1), dir, nil)
	a := &App{ws: workspace.New(workspace.NewRegistry()), notes: ix, notebook: nb, notePaths: make(map[string]notes.Note)}
	if err := a.ws.Add(nb); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.prepareNotebook(nb)
	nb.Append(note)
	ed := nb.Editors()[0]
	ed.SetText("# Note\n\nUnsaved edit.\n")
	// The deletion reads the folder again, and an answer landing is work
	// of its own: it is waited for before the test ends.
	t.Cleanup(func() { readNotes(t, a) })
	return a, nb, ed
}

func TestDeletingDirtyNoteRefusesLaterSave(t *testing.T) {
	a, nb, ed := dirtyDeleteApp(t)
	a.messageDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		return mygo.MessageResult{Button: 1}, nil
	}
	done := make(chan struct{})
	a.deleteDone = func() { close(done) }
	nb.DeleteTop()
	<-done
	readNotes(t, a)
	if _, err := os.Stat(ed.Path()); !os.IsNotExist(err) {
		t.Fatalf("the file was not removed: %v", err)
	}
	if err := ed.Save(); !errors.Is(err, notes.ErrDeletingNote) {
		t.Fatalf("save after deletion = %v, want ErrDeletingNote", err)
	}
	if _, err := os.Stat(ed.Path()); !os.IsNotExist(err) {
		t.Fatal("a save after deletion put the file back")
	}
}

func TestCanceledDeleteLetsTheNoteSaveAgain(t *testing.T) {
	a, nb, ed := dirtyDeleteApp(t)
	a.messageDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		return mygo.MessageResult{Button: 0}, nil
	}
	done := make(chan struct{})
	a.deleteDone = func() { close(done) }
	nb.DeleteTop()
	<-done
	if !nb.Has(ed.Path()) {
		t.Fatal("cancel took the card out")
	}
	if err := ed.Save(); err != nil {
		t.Fatalf("save after a canceled delete: %v", err)
	}
	data, err := os.ReadFile(ed.Path())
	if err != nil || !strings.Contains(string(data), "Unsaved edit") {
		t.Fatalf("saved note = %q, %v", data, err)
	}
}

func TestDeleteFailureKeepsTheCardAndDirtyText(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	dir := t.TempDir()
	// A non-empty directory cannot be removed as a file: os.Remove fails
	// on every supported platform, leaving the note and its text alone.
	notePath := filepath.Join(dir, "note.md")
	if err := os.MkdirAll(filepath.Join(notePath, "child"), 0o755); err != nil {
		t.Fatal(err)
	}
	nb := notes.NewNotebook(workspace.TabID(1), dir, nil)
	a := &App{ws: workspace.New(workspace.NewRegistry()), notebook: nb, notes: &notes.Index{}, notePaths: make(map[string]notes.Note)}
	if err := a.ws.Add(nb); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.prepareNotebook(nb)
	nb.Append(notes.Note{Path: notePath, Title: "Note", Text: "Unsaved text.\n"})
	ed := nb.Editors()[0]
	ed.SetText("Unsaved text.\n")
	a.messageDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		return mygo.MessageResult{Button: 1}, nil
	}
	done := make(chan struct{})
	a.deleteDone = func() { close(done) }
	nb.DeleteTop()
	<-done
	if _, err := os.Stat(notePath); err != nil {
		t.Fatalf("the failed delete removed the path: %v", err)
	}
	if !nb.Has(notePath) {
		t.Fatal("the failed delete took the card out")
	}
	if ed.Text() != "Unsaved text.\n" {
		t.Fatalf("the failed delete changed the text: %q", ed.Text())
	}
}

func TestDeleteRemoveFailureOnWritableFileLetsItSaveAgain(t *testing.T) {
	a, nb, ed := dirtyDeleteApp(t)
	a.removeFile = func(string) error { return errors.New("the disk said no") }
	a.messageDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		return mygo.MessageResult{Button: 1}, nil
	}
	done := make(chan struct{})
	a.deleteDone = func() { close(done) }
	nb.DeleteTop()
	<-done
	if !nb.Has(ed.Path()) {
		t.Fatal("the failed removal took the card out")
	}
	if err := ed.Save(); err != nil {
		t.Fatalf("save after a failed removal: %v", err)
	}
	data, err := os.ReadFile(ed.Path())
	if err != nil || !strings.Contains(string(data), "Unsaved edit") {
		t.Fatalf("saved note = %q, %v", data, err)
	}
}

func TestFailedNoteLinkShowsErrorToast(t *testing.T) {
	dir := t.TempDir()
	a, nb, _, _ := deleteTestApp(t, dir)
	a.prepareNotebook(nb)
	ed := nb.Editors()[0]
	ed.FollowLink("note:missing.md")
	if ed.LinkError() == nil {
		t.Fatal("the editor did not keep the link failure")
	}
	if len(a.toasts) != 1 || !strings.Contains(a.toasts[0].Title, "missing.md") {
		t.Fatalf("toasts = %+v, want one error naming the missing note", a.toasts)
	}
	if a.toasts[0].Type != "error" || a.toasts[0].Timeout >= 0 {
		t.Fatalf("link failure toast = %+v, want a persistent error", a.toasts[0])
	}
}
