package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/core/settings"
)

func TestForgettingARecentFileRemovesOnlyThatOne(t *testing.T) {
	dir := t.TempDir()
	store := settings.Open(filepath.Join(dir, "settings.json"))
	gone := filepath.Join(dir, "gone.txt")
	kept := filepath.Join(dir, "kept.txt")
	store.RememberFile(gone)
	store.RememberFile(kept)

	a := &App{store: store}
	a.forgetFile(gone)
	files := a.store.Data().Files
	if len(files) != 1 || files[0] != kept {
		t.Fatalf("recent files = %v, want only %s", files, kept)
	}
}

func TestOpenRecentAsksAboutAMissingFile(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))
	missing := filepath.Join(dir, "gone.txt")
	a.store.RememberFile(missing)

	asked := make(chan struct{}, 1)
	a.messageDialog = func(opts mygo.MessageOptions) (mygo.MessageResult, error) {
		asked <- struct{}{}
		return mygo.MessageResult{Button: 0}, nil
	}
	a.openRecent(missing)
	select {
	case <-asked:
	case <-time.After(2 * time.Second):
		t.Fatal("a missing recent file was opened without asking")
	}
	// The answer forgets it; the wait gives the reloaded callback its run.
	time.Sleep(50 * time.Millisecond)
	a.reload(func() {})
	if got := a.store.Data().Files; len(got) != 0 {
		t.Fatalf("recent files after forgetting = %v", got)
	}
}
