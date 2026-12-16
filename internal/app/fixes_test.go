package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tool"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestOpenPathWiresTrustAndToolHistories(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err := a.store.RememberFilter(".fromHistory"); err != nil {
		t.Fatal(err)
	}
	a.applySettings()

	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("# Doc\n\n```mermaid\ngraph TD\nA-->B\n```\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.openPath(md)
	e, ok := a.ws.Current().(*editorTool.Tab)
	if !ok {
		t.Fatalf("opened %T, want an editor", a.ws.Current())
	}
	if e.DiagramsTrusted() {
		t.Fatal("an external file was trusted without asking")
	}
	e.RunAction("preview")
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		e.View(c)
	}, 900, 600)
	tester.Frame()
	tester.Frame()
	if a.trustAsk == nil {
		t.Fatal("opening a file did not wire the diagram trust prompt")
	}

	jsonPath := filepath.Join(dir, "data.json")
	if err := os.WriteFile(jsonPath, []byte(`{"a":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	a.openPath(jsonPath)
	je, ok := a.ws.Current().(*editorTool.Tab)
	if !ok {
		t.Fatalf("opened %T, want a JSON editor", a.ws.Current())
	}
	if got := je.JQHistory(); len(got) != 1 || got[0] != ".fromHistory" {
		t.Fatalf("jq history on opened file = %v, want the stored filter", got)
	}
}

func TestOpenPathMissingUsesOrdinaryErrorNotRecentDialog(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	asked := false
	a.messageDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		asked = true
		return mygo.MessageResult{}, nil
	}
	missing := filepath.Join(t.TempDir(), "gone.md")
	a.openPath(missing)
	if asked {
		t.Fatal("opening a missing file directly asked the recent-file question")
	}
	if len(a.toasts) == 0 || !strings.Contains(a.toasts[0].Title, missing) {
		t.Fatalf("toasts = %+v, want an open error naming the file", a.toasts)
	}
}

func TestPaletteStartsWithContextualPanelAndNarrowsSearch(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.open(editorToolName)
	a.commands = a.buildCommands()
	items := a.paletteCommands()
	if len(items) == 0 || !strings.HasPrefix(items[0].ID, toolCommandPrefix) {
		t.Fatalf("first palette item = %+v, want the current editor's panel", items[0])
	}
	if items[0].Disabled {
		t.Fatalf("first palette item is disabled: %+v", items[0])
	}
	got := rankedCommands(items, "json")
	has := make(map[string]bool, len(got))
	for _, item := range got {
		has[item.ID] = true
	}
	if !has[newFilePrefix+"json"] {
		t.Errorf("json search = %v, want New JSON", has)
	}
	for _, unwanted := range []string{tool.ID("time"), cmdNotesNew, cmdNotesSearch, toolCommandPrefix + "curl", toolCommandPrefix + "regex"} {
		if has[unwanted] {
			t.Errorf("json search includes unrelated %q", unwanted)
		}
	}
}

func TestNotesCardOffersEditAndOpensEditor(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "alpha.md"), []byte("# Alpha\n\nProse.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	if !a.setNotesDir(dir, true) {
		t.Fatal("setNotesDir")
	}
	readNotes(t, a)
	note, ok := a.notes.Find(filepath.Join(dir, "alpha.md"))
	if !ok {
		t.Fatal("alpha not indexed")
	}
	a.showNote(note)
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.view(c)
	}, 1080, 720)
	tester.SetTitleBar(ui.TitleBar{Height: 48, Left: 78})
	tester.Frame()
	tester.Frame()
	if !tester.HasText(l10n.T("action.edit")) {
		t.Fatalf("note card shows no Edit button: %q", tester.Texts())
	}
	if err := tester.Click(l10n.T("action.edit")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	nb := a.notebookTab()
	if nb == nil || nb.Editors()[0].Preview() {
		t.Fatal("Edit did not open the note's source")
	}
}

func TestNotesSearchShowsPlainSnippetsAndGuideBadge(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "prose.md"), []byte("# Prose note\n\nSee **bold** and [a link](note:other.md).\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	if !a.setNotesDir(dir, true) {
		t.Fatal("setNotesDir")
	}
	readNotes(t, a)
	a.openGuides()
	readNotes(t, a)
	a.openNotesSearch()
	readNotes(t, a)
	var prose, guide bool
	for _, item := range a.noteItems {
		switch item.Title {
		case "Prose note":
			prose = true
			if strings.Contains(item.Detail, "**") || strings.Contains(item.Detail, "](") {
				t.Errorf("prose snippet kept Markdown: %q", item.Detail)
			}
		case "Notebook guide":
			guide = true
			if !strings.HasPrefix(item.Detail, l10n.T("notes.guideBadge")+" · ") {
				t.Errorf("guide detail = %q, want guide badge", item.Detail)
			}
		}
	}
	if !prose || !guide {
		t.Fatalf("search items prose=%v guide=%v: %+v", prose, guide, a.noteItems)
	}
}

func TestEmptyViewOffersWorkingNewTabAction(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.defaultTool = tool.Diff // The empty state must not repeat the last tool.
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.emptyView(c)
	}, 900, 500)
	tester.Frame()
	if err := tester.Click(l10n.T("command.newTab.title")); err != nil {
		t.Fatal(err)
	}
	if a.ws.Len() != 1 {
		t.Fatalf("new tab opened %d tabs, want 1", a.ws.Len())
	}
	if _, ok := a.ws.Current().(*editorTool.Tab); !ok {
		t.Fatalf("empty state opened %T, want a plain editor", a.ws.Current())
	}
}
