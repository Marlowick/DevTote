package editor

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestChangedSeesAnOutsideWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tab := newWatchTab(t)
	if err := tab.Load(path); err != nil {
		t.Fatal(err)
	}
	if tab.Changed() {
		t.Fatal("a freshly loaded file reports a change")
	}

	// Another program writes it, with a later modification time.
	later := time.Now().Add(2 * time.Second)
	if err := os.WriteFile(path, []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	if !tab.Changed() {
		t.Fatal("an outside write was not noticed")
	}
	if err := tab.Reload(); err != nil {
		t.Fatal(err)
	}
	if got := tab.Text(); got != "two\n" {
		t.Fatalf("after reload = %q, want the file's text", got)
	}
	if tab.Changed() {
		t.Fatal("a reloaded file reports a change")
	}
}

func TestSaveDoesNotLookLikeAnOutsideChange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tab := newWatchTab(t)
	if err := tab.Load(path); err != nil {
		t.Fatal(err)
	}
	if err := tab.writeTo(path); err != nil {
		t.Fatal(err)
	}
	if tab.Changed() {
		t.Fatal("the tab's own save looks like an outside change")
	}
}

// newWatchTab makes an editor tab with the buffer and state Load writes to.
func newWatchTab(t *testing.T) *Tab {
	t.Helper()
	owner := workspace.New(workspace.NewRegistry())
	made, err := New(Plain, owner)(1)
	if err != nil {
		t.Fatal(err)
	}
	tab := made.(*Tab)
	t.Cleanup(func() { _ = tab.Close() })
	return tab
}
