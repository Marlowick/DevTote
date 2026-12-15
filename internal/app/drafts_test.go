package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/core/settings"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
)

func TestDraftRoundTrip(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))

	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("on disk\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !a.openPathQuietly(path, string(editorTool.Plain)) {
		t.Fatal("the file did not open")
	}
	e := a.ws.Current().(*editorTool.Tab)
	e.SetText("typed but not saved\n")
	a.saveDirtyDrafts()

	drafts := a.drafts()
	if len(drafts) != 1 || drafts[0].Text != "typed but not saved\n" {
		t.Fatalf("drafts = %+v", drafts)
	}

	if err := a.ws.CloseAll(); err != nil {
		t.Fatal(err)
	}
	a.restoreSession()
	if a.ws.Len() == 0 {
		t.Fatal("the draft did not reopen the file")
	}
	restored, ok := a.ws.Current().(*editorTool.Tab)
	if !ok {
		t.Fatal("the restored tab is not an editor")
	}
	if got := restored.Text(); got != "typed but not saved\n" {
		t.Fatalf("text = %q, want the draft", got)
	}
	if !restored.Dirty() {
		t.Error("restored unsaved text came back clean")
	}
}

func TestRestoreDraftsRecoversEveryUntitledTab(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))

	a.open(string(editorTool.Plain))
	first := a.ws.Current().(*editorTool.Tab)
	first.SetText("first unsaved draft\n")
	a.open(string(editorTool.JSON))
	second := a.ws.Current().(*editorTool.Tab)
	second.SetText("{\"saved\": false}\n")
	a.saveDirtyDrafts()

	if got := len(a.drafts()); got != 2 {
		t.Fatalf("untitled drafts = %d, want 2", got)
	}
	if err := a.ws.CloseAll(); err != nil {
		t.Fatal(err)
	}
	a.restoreDrafts()
	if got := a.ws.Len(); got != 2 {
		t.Fatalf("restored tabs = %d, want 2", got)
	}
	for _, want := range []struct {
		text string
		mode editorTool.Mode
	}{
		{text: "first unsaved draft\n", mode: editorTool.Plain},
		{text: "{\"saved\": false}\n", mode: editorTool.JSON},
	} {
		var found *editorTool.Tab
		for _, tab := range a.ws.Tabs() {
			e, ok := tab.(*editorTool.Tab)
			if ok && e.Text() == want.text {
				found = e
				break
			}
		}
		if found == nil {
			t.Errorf("draft %q was not restored", want.text)
			continue
		}
		if found.Mode() != want.mode {
			t.Errorf("draft %q mode = %q, want %q", want.text, found.Mode(), want.mode)
		}
		if !found.Dirty() {
			t.Errorf("draft %q was restored as saved", want.text)
		}
	}

	a.restoreDrafts()
	if got := a.ws.Len(); got != 2 {
		t.Errorf("a second restore duplicated recovered tabs: got %d", got)
	}
}

func TestRestoreDraftsRecoversTheLegacyUntitledDraft(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err := os.MkdirAll(a.draftsDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	legacy := `{"version":1,"tool":"plain","mode":"plain","text":"legacy untitled text\n"}`
	if err := os.WriteFile(filepath.Join(a.draftsDir(), "untitled.json"), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}

	a.restoreDrafts()
	e, ok := a.ws.Current().(*editorTool.Tab)
	if !ok {
		t.Fatalf("legacy draft restored %T, want an editor", a.ws.Current())
	}
	if e.Text() != "legacy untitled text\n" || !e.Dirty() {
		t.Errorf("legacy draft text = %q, dirty = %v", e.Text(), e.Dirty())
	}
}

func TestSavingDropsTheDraft(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))

	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !a.openPathQuietly(path, string(editorTool.Plain)) {
		t.Fatal("the file did not open")
	}
	a.ws.Current().(*editorTool.Tab).SetText("new\n")
	a.saveDirtyDrafts()
	if len(a.drafts()) != 1 {
		t.Fatal("the draft was not written")
	}
	a.dropDraft(path)
	if got := len(a.drafts()); got != 0 {
		t.Fatalf("drafts after saving = %d, want none", got)
	}
}

func TestSavingThroughTheAppDropsTheDraft(t *testing.T) {
	// The sequence a person performs: type, quit, come back, type more,
	// save. The draft must not outlive the save, or the next run offers the
	// words the save replaced.
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))

	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("first\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !a.openPathQuietly(path, string(editorTool.Plain)) {
		t.Fatal("the file did not open")
	}
	a.ws.Current().(*editorTool.Tab).SetText("draft A\n")
	a.saveDirtyDrafts()
	if err := a.ws.CloseAll(); err != nil {
		t.Fatal(err)
	}

	// Coming back: the draft is over the file, and more typing follows.
	a.restoreSession()
	e := a.ws.Current().(*editorTool.Tab)
	if e.Text() != "draft A\n" {
		t.Fatalf("restored %q, want the draft", e.Text())
	}
	e.SetText("saved B\n")
	a.ws.SetActive(a.ws.IndexOf(e))
	a.saveTab()

	if got, err := os.ReadFile(path); err != nil || string(got) != "saved B\n" {
		t.Fatalf("the file holds %q (%v), want the save", got, err)
	}
	if got := len(a.drafts()); got != 0 {
		t.Fatalf("drafts after a save = %d, want none: the next run would offer stale words", got)
	}
	if err := a.ws.CloseAll(); err != nil {
		t.Fatal(err)
	}
	a.restoreSession()
	if n := a.ws.Len(); n != 0 {
		t.Fatalf("a restart restored %d tabs, want the saved file and nothing unsaved", n)
	}
}

func TestSavingAnUntitledTabDropsItsDraft(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))

	a.open(string(editorTool.Plain))
	e := a.ws.Current().(*editorTool.Tab)
	e.SetText("worth keeping\n")
	a.saveDirtyDrafts()
	if got := len(a.drafts()); got != 1 {
		t.Fatalf("drafts = %d, want the unsaved text kept", got)
	}
	path := filepath.Join(dir, "kept.txt")
	if err := e.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	a.dropDraftOf(e)
	if got := len(a.drafts()); got != 0 {
		t.Fatalf("drafts after Save As = %d, want none", got)
	}
}

func TestSaveAsExistingFileDropsOldPathDraft(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))

	original := filepath.Join(dir, "original.txt")
	if err := os.WriteFile(original, []byte("on disk\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !a.openPathQuietly(original, string(editorTool.Plain)) {
		t.Fatal("the file did not open")
	}
	e := a.ws.Current().(*editorTool.Tab)
	e.SetText("unsaved draft\n")
	a.saveDirtyDrafts()
	drafts := a.drafts()
	if len(drafts) != 1 || drafts[0].Path != original {
		t.Fatalf("drafts = %+v, want one for %s", drafts, original)
	}

	// Simulate the next run: close everything and restore the draft.
	if err := a.ws.CloseAll(); err != nil {
		t.Fatal(err)
	}
	a.restoreSession()
	if a.ws.Len() != 1 {
		t.Fatalf("restored tabs = %d, want the drafted file", a.ws.Len())
	}
	e = a.ws.Current().(*editorTool.Tab)
	if e.Location() != original || e.Text() != "unsaved draft\n" || !e.Dirty() {
		t.Fatalf("restored = %q dirty=%v, want draft at %s", e.Text(), e.Dirty(), original)
	}

	copyPath := filepath.Join(dir, "copy.txt")
	a.saveDialog = func(mygo.SaveDialogOptions) (string, error) { return copyPath, nil }
	a.ws.SetActive(a.ws.IndexOf(e))
	a.saveTabAs()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(copyPath); err == nil && string(data) == "unsaved draft\n" {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if data, err := os.ReadFile(copyPath); err != nil || string(data) != "unsaved draft\n" {
		t.Fatalf("saved copy = %q (%v)", data, err)
	}
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if len(a.drafts()) == 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if got := a.drafts(); len(got) != 0 {
		t.Fatalf("drafts after Save As = %+v, want none (stale old-path draft)", got)
	}
	// Let the SaveAs completion finish drawing before closing tabs.
	time.Sleep(100 * time.Millisecond)
	if err := a.ws.CloseAll(); err != nil {
		t.Fatal(err)
	}
	a.restoreSession()
	if a.ws.Len() != 0 {
		t.Fatalf("restart restored %d tabs after Save As, want none", a.ws.Len())
	}
}
