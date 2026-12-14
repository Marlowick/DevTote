package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/l10n"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestANotesDiagramsAskBeforeTheyDraw(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))

	a.open(string(editorTool.Markdown))
	e, ok := a.ws.Current().(*editorTool.Tab)
	if !ok {
		t.Fatalf("opened %T, want the Markdown editor", a.ws.Current())
	}
	// The question the editor puts up is the app's, drawn over the window
	// with the words that say what would run.
	e.SetTrustPrompt(func(ask func(bool), languages []string) {
		a.trustAsk = ask
		a.trustTab = e
		a.trustLanguages = languages
	}, a.draw)

	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.trustNotice(c)
	}, 700, 480)
	tester.Frame()
	if len(tester.Texts()) != 0 {
		t.Fatal("a question was shown before a note asked one")
	}

	answered := false
	allowed := false
	a.trustAsk = func(trusted bool) { answered, allowed = true, trusted }
	a.trustLanguages = []string{"mermaid"}
	tester.Frame()
	texts := tester.Texts()
	found := false
	for _, text := range texts {
		if text == l10n.T("diagram.question") {
			found = true
		}
	}
	if !found {
		t.Fatalf("the question was not shown: %v", texts)
	}

	// Leaving it as source answers what is safe.
	if err := tester.Click(l10n.T("diagram.leaveSource")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !answered || allowed {
		t.Error("keeping the note as source did not answer it as source")
	}
	if a.trustAsk != nil {
		t.Error("the question stayed open after it was answered")
	}
}

func TestANoteOfTheNotesFolderIsDrawnWithoutAsking(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))

	dir := filepath.Join(t.TempDir(), "notes")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if !a.setNotesDir(dir, true) {
		t.Fatal("the notes folder was not set")
	}
	readNotes(t, a)

	// A Markdown file opened from the notes folder is the person's own note:
	// nothing about it is asked.
	own := filepath.Join(dir, "ideas.md")
	if err := os.WriteFile(own, []byte("# Ideas\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.openPathQuietly(own, string(editorTool.Markdown))
	e, ok := a.ws.Current().(*editorTool.Tab)
	if !ok {
		t.Fatalf("opened %T, want the Markdown editor", a.ws.Current())
	}
	if !e.DiagramsTrusted() {
		t.Error("a note of the notes folder was not trusted without asking")
	}

	// A file from elsewhere is not, and asks.
	elsewhere := filepath.Join(t.TempDir(), "from-someone.md")
	if err := os.WriteFile(elsewhere, []byte("# Sent\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.openPathQuietly(elsewhere, string(editorTool.Markdown))
	other, ok := a.ws.Current().(*editorTool.Tab)
	if !ok {
		t.Fatalf("opened %T, want the Markdown editor", a.ws.Current())
	}
	if other.DiagramsTrusted() {
		t.Error("a file from outside the notes folder was trusted without asking")
	}
}
