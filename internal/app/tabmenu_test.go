package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestTabMenuOffersCloseOthersAndTheFile(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	dir := t.TempDir()

	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.openPathQuietly(path, string(editorTool.Plain))
	a.open(string(editorTool.Plain))

	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.barInput(c)
	}, 900, 60)
	tester.Frame()
	if menu := tester.Menu(); len(menu) != 0 {
		t.Fatalf("a menu was open before one was asked for: %v", menu)
	}

	// The second tab, the one just opened, holds no file. A right click is
	// what opens the menu, on the tab it pressed: find that tab by its
	// title rather than an x coordinate, whose tab widths depend on the
	// platform's font.
	var active ui.AccessInfo
	for _, info := range tester.AccessAll() {
		if info.Role == ui.RoleTab && info.Selected {
			active = info
			break
		}
	}
	if active.Bounds.W == 0 {
		t.Fatalf("the shown tab is missing: %+v", tester.AccessAll())
	}
	tester.RightClickAt(active.Bounds.X+active.Bounds.W/2, active.Bounds.Y+active.Bounds.H/2)
	tester.Frame()
	menu := tester.Menu()
	for _, want := range []string{l10n.T("tab.menu.close"), l10n.T("tab.menu.closeOthers"), l10n.T("tab.menu.closeSaved"), l10n.T("tab.noPath")} {
		if !hasMenuItem(menu, want) {
			t.Errorf("the menu on a tab without a file lacks %q: %v", want, menu)
		}
	}
	if hasMenuItem(menu, l10n.T("tab.menu.copyPath")) {
		t.Error("a tab without a file offers to copy its path")
	}
	tester.CloseMenu()

	// The tab with a file offers the file's own items instead.
	tester.CloseMenu()
	tester.Frame()
	if err := tester.RightClick("note.txt"); err != nil {
		t.Fatalf("no file tab to press: %v", err)
	}
	tester.Frame()
	menu = tester.Menu()
	for _, want := range []string{l10n.T("tab.menu.copyPath"), l10n.T("tab.menu.reveal")} {
		if !hasMenuItem(menu, want) {
			t.Errorf("the menu on a file's tab lacks %q: %v", want, menu)
		}
	}
	if hasMenuItem(menu, l10n.T("tab.noPath")) {
		t.Error("a tab with a file says it has none")
	}
}

func TestTabMenuCloseOthersKeepsTheTabPressedAndUnsavedOnesAsk(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()

	for range 3 {
		a.open(string(editorTool.Plain))
	}
	kept := a.ws.Tabs()[1]
	saved := a.ws.Tabs()[2]
	if e, ok := saved.(*editorTool.Tab); ok {
		// A tab that was typed into and saved is clean, as a file on disk:
		// an untouched new tab has nothing to save and is not saved work.
		e.SetText("clean\n")
		e.Buffer().MarkSaved()
	}
	for _, tab := range a.ws.Tabs()[:2] {
		if e, ok := tab.(*editorTool.Tab); ok {
			e.SetText("not saved\n")
		}
	}

	a.tabMenu(1)
	others := a.otherTabs(1)
	if len(others) != 2 {
		t.Fatalf("others = %d, want 2", len(others))
	}
	for _, tab := range others {
		if tab == kept {
			t.Fatal("the tab pressed is among the others")
		}
	}

	savedOnly := a.savedTabs()
	if len(savedOnly) != 1 || savedOnly[0] != saved {
		t.Fatalf("saved tabs = %v, want the one saved tab", savedOnly)
	}
	if !a.hasSavedTab(1) {
		t.Error("a saved tab beside the one pressed was not offered")
	}
	if a.hasSavedTab(a.ws.IndexOf(saved)) {
		t.Error("the only saved tab counted itself as another")
	}
}

// hasMenuItem reports whether menu holds want at any depth.
func hasMenuItem(menu []string, want string) bool {
	for _, item := range menu {
		if item == want {
			return true
		}
	}
	return false
}
