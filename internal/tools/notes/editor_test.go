package notes

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestSaveUsesAtomicWriteAndPreservesPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not expose Unix permission bits")
	}
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("old"), 0o640); err != nil {
		t.Fatal(err)
	}
	e := NewEditor(Note{Path: path, Text: "old", Title: "Note"}, nil)
	e.SetText("new")
	if err := e.Save(); err != nil {
		t.Fatal(err)
	}
	if e.Dirty() {
		t.Fatal("successful note save left the editor dirty")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o640 {
		t.Fatalf("mode = %o, want 640", got)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "new" {
		t.Fatalf("saved data = %q, err = %v", data, err)
	}
	matches, err := filepath.Glob(filepath.Join(filepath.Dir(path), ".devtote-save-*"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("temporary files left behind: %v, err = %v", matches, err)
	}
}

func TestFailedSaveKeepsNoteDirty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-a-file")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	e := NewEditor(Note{Path: path, Text: "old", Title: "Note"}, nil)
	e.SetText("new")
	if err := e.Save(); err == nil {
		t.Fatal("save unexpectedly replaced a directory")
	}
	if !e.Dirty() {
		t.Fatal("failed note save marked the editor saved")
	}
	if e.Error() == nil {
		t.Fatal("failed note save did not retain its error")
	}
}

func TestFollowSplitsAnEncodedNoteScheme(t *testing.T) {
	e := NewEditor(Note{Path: "note.md", Text: "", Title: "Note"}, nil)
	var file, anchor string
	e.onNote = func(f, a string) error { file, anchor = f, a; return nil }
	e.follow("note:my%20note.md#top")
	if file != "my%20note.md" || anchor != "top" {
		t.Fatalf("follow = %q, %q; want the file and its heading", file, anchor)
	}
}

func TestBeginDeleteWaitsForAnInFlightSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := NewEditor(Note{Path: path, Text: "old", Title: "Note"}, nil)
	e.SetText("new")
	started := make(chan struct{})
	release := make(chan struct{})
	e.beforeWrite = func() {
		close(started)
		<-release
	}
	saved := make(chan error, 1)
	go func() { saved <- e.Save() }()
	<-started
	begun := make(chan struct{})
	go func() {
		e.beginDelete()
		close(begun)
	}()
	select {
	case <-begun:
		t.Fatal("Begin returned while a save was writing")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	if err := <-saved; err != nil {
		t.Fatalf("in-flight save: %v", err)
	}
	<-begun
	if err := e.Save(); !errors.Is(err, ErrDeletingNote) {
		t.Fatalf("save after Begin = %v, want ErrDeletingNote", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "new" {
		t.Fatalf("saved data = %q, %v", data, err)
	}
}

func TestNoteReadingWrapsCodeBlocks(t *testing.T) {
	e := NewEditor(Note{Path: "note.md", Title: "Note"}, nil)
	if !e.md.WrapCode {
		t.Fatal("note reading view keeps long code lines behind horizontal scrolling")
	}
}
