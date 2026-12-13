package app

import (
	"os"
	"path/filepath"
	"testing"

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
	a.restoreWorkspace()
	a.restoreDrafts()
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
