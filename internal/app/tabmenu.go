package app

import (
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// tabMenu chooses the tab a right click pressed and builds what the menu on
// it offers: the things a person does to that tab, in the order an editor
// offers them — close this one, then the others of its kind, then the file
// it stands for.
func (a *App) tabMenu(index int) {
	if index < 0 || index >= a.ws.Len() {
		return
	}
	// The tab pressed is the one the menu is about, so it is the one shown:
	// an item that closes it must close what the person was looking at.
	if index != a.ws.Active() {
		a.ws.SetActive(index)
		a.draw()
	}
	// The bar builds the menu of the row it was pressed on, and every frame
	// rebuilds it: the state keeps the tab, and the items are made from it
	// where they are asked for.
	a.tabMenuTab = index
	a.draw()
}

// tabMenuItems returns the items of the menu on the tab at index, for the
// file path its tab stands for.
func (a *App) tabMenuItems(index int) func(c *ui.Context, m *ui.Menu) {
	if index < 0 || index >= a.ws.Len() {
		return nil
	}
	path := tabPath(a.ws.Tabs()[index])
	return func(c *ui.Context, m *ui.Menu) {
		if item := m.Item(l10n.T("tab.menu.close")); item.Chosen() {
			a.closeAt(index)
		}
		others := a.otherTabs(index)
		if item := m.Item(l10n.T("tab.menu.closeOthers")).
			Disabled(len(others) == 0); item.Chosen() {
			a.requestClose(others, false)
		}
		if item := m.Item(l10n.T("tab.menu.closeSaved")).
			Disabled(!a.hasSavedTab(index)); item.Chosen() {
			a.requestClose(a.savedTabs(), false)
		}
		if path == "" {
			// A tab without a file offers nothing about one: saying so is
			// better than an item that would copy an empty string.
			m.Separator()
			m.Item(l10n.T("tab.noPath")).Disabled(true)
			return
		}
		m.Separator()
		if item := m.Item(l10n.T("tab.menu.copyPath")); item.Chosen() {
			if c != nil {
				c.WriteClipboard(path)
			}
			a.toast(l10n.T("tab.pathCopied"))
		}
		if item := m.Item(l10n.T("tab.menu.reveal")); item.Chosen() {
			// The file itself where the file manager can show it, and the
			// folder it would be in where it cannot.
			if err := mygo.Shell.OpenPath(path); err != nil {
				_ = mygo.Shell.OpenPath(filepath.Dir(path))
			}
		}
	}
}

// tabPath returns the file a tab stands for, "" for one that never had one.
func tabPath(tab workspace.Tab) string {
	if saver, ok := tab.(workspace.Saver); ok {
		return saver.Location()
	}
	return ""
}

// otherTabs returns every tab but the one at index.
func (a *App) otherTabs(index int) []workspace.Tab {
	tabs := a.ws.Tabs()
	out := make([]workspace.Tab, 0, len(tabs))
	for i, tab := range tabs {
		if i != index {
			out = append(out, tab)
		}
	}
	return out
}

// savedTabs returns the tabs whose work is on disk, which Close Saved
// closes: what is unsaved stays, since closing it would ask a question
// the item does not name.
func (a *App) savedTabs() []workspace.Tab {
	out := make([]workspace.Tab, 0, a.ws.Len())
	for _, tab := range a.ws.Tabs() {
		saver, ok := tab.(workspace.Saver)
		if !ok || saver.Dirty() {
			continue
		}
		out = append(out, tab)
	}
	return out
}

// hasSavedTab reports whether any tab but the one at index is saved: the
// item that closes them is offered only when there is one, beside the tab
// it was pressed on.
func (a *App) hasSavedTab(index int) bool {
	for i, tab := range a.ws.Tabs() {
		if i == index {
			continue
		}
		if saver, ok := tab.(workspace.Saver); ok && !saver.Dirty() {
			return true
		}
	}
	return false
}
