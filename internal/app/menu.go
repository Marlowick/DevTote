package app

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/command"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tool"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
)

// installMenu builds the native menu from the same commands as the palette.
// Stable command IDs keep the menu, shortcuts and palette behavior aligned.
//
// It follows the order every editor of the desktop uses — File, Edit, View,
// Tools, Notes, Window, Help — with the application menu first, as macOS requires:
// a person who knows one app of the platform knows this one. Appearance,
// language and settings sit where a person looks for them rather than in a
// menu of their own.
func (a *App) installMenu() {
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		a.appMenu(),
		a.fileMenu(),
		a.editMenu(),
		a.viewMenu(),
		a.toolsMenu(),
		a.notesMenu(),
		{Role: mygo.RoleWindowMenu},
		a.helpMenu(),
	}))
}

// appMenu builds the application menu: about, the standard macOS services and
// hiding, and quit. On the platforms that have no such menu the items are
// what their menus call Quit and About anyway, so they are built here rather
// than left to a role alone.
func (a *App) appMenu() *mygo.MenuItem {
	// The application menu takes the app's own name, as every macOS app's
	// does, rather than a sentence: the menu bar reads DevTote beside the
	// others, not "Application".
	return &mygo.MenuItem{Label: a.appName, Submenu: []*mygo.MenuItem{
		{
			Label: l10n.Tf("menu.about", map[string]any{"app": a.appName}),
			Click: func(*mygo.MenuItem, *mygo.Window) { a.showAbout() },
		},
		mygo.Separator(),
		a.commandMenuItem(cmdSettings, "CmdOrCtrl+,"),
		mygo.Separator(),
		{Role: mygo.RoleServices},
		mygo.Separator(),
		{Role: mygo.RoleHide},
		{Role: mygo.RoleHideOthers},
		{Role: mygo.RoleUnhide},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	}}
}

// fileMenu builds File: the ways a document is made, opened and written, and
// the way a tab is closed. The mode chooser lives here because it makes a
// document, not because it is an editor action.
func (a *App) fileMenu() *mygo.MenuItem {
	return &mygo.MenuItem{Label: l10n.T("menu.file"), Submenu: []*mygo.MenuItem{
		{
			Label:       l10n.T("menu.newText"),
			Accelerator: "CmdOrCtrl+N",
			Click:       func(*mygo.MenuItem, *mygo.Window) { a.newPlainFile() },
		},
		{
			Label:       l10n.T("menu.newFromMode"),
			Accelerator: "Ctrl+Alt+Cmd+N",
			Click:       func(*mygo.MenuItem, *mygo.Window) { a.openNewFilePicker() },
		},
		mygo.Separator(),
		a.commandMenuItem(cmdOpenFile, "CmdOrCtrl+O"),
		a.recentFilesItem(),
		mygo.Separator(),
		a.commandMenuItem(cmdSave, "CmdOrCtrl+S"),
		a.commandMenuItem(cmdSaveAs, "CmdOrCtrl+Shift+S"),
		mygo.Separator(),
		a.commandMenuItem(cmdCloseTab, "CmdOrCtrl+W"),
		a.commandMenuItem(cmdCloseAll, ""),
		{Role: mygo.RoleClose},
	}}
}

// viewMenu builds View: what the window shows of the work, and how it looks.
// A comparison starts from a document too, so it sits with the views that
// show one rather than in the File menu.
func (a *App) viewMenu() *mygo.MenuItem {
	return &mygo.MenuItem{Label: l10n.T("menu.view"), Submenu: []*mygo.MenuItem{
		a.commandMenuItem(cmdPalette, "CmdOrCtrl+K"),
		mygo.Separator(),
		{
			Label: l10n.T("command.openDiff.title"),
			Click: func(*mygo.MenuItem, *mygo.Window) { a.open(diffTool) },
		},
		a.commandMenuItem(cmdCompareTab, ""),
		mygo.Separator(),
		a.commandMenuItem(cmdNextTab, "Ctrl+Tab"),
		a.commandMenuItem(cmdPrevTab, "Ctrl+Shift+Tab"),
		mygo.Separator(),
		a.themeMenu(),
		a.languageMenu(),
		a.commandMenuItem(cmdFont, ""),
		mygo.Separator(),
		{Role: mygo.RoleToggleFullScreen},
	}}
}

// toolsMenu exposes the current editor's panels and the standalone tools
// through the native menu bar as well as the command palette.
func (a *App) toolsMenu() *mygo.MenuItem {
	items := []*mygo.MenuItem{}
	if a.ws != nil {
		if e, ok := editorOf(a.ws.Current()); ok {
			for _, panel := range a.editorPanelItems(e) {
				items = append(items, a.commandItemMenu(panel, ""))
			}
		}
	}
	standalone := []*mygo.MenuItem{}
	for _, item := range a.commands {
		name, ok := toolName(item.ID)
		if !ok || name == diffTool {
			continue
		}
		standalone = append(standalone, a.commandItemMenu(item, ""))
	}
	if len(items) > 0 && len(standalone) > 0 {
		items = append(items, mygo.Separator())
	}
	items = append(items, standalone...)
	return &mygo.MenuItem{
		Label:    l10n.T("menu.tools"),
		Submenu:  items,
		Disabled: len(items) == 0,
	}
}

// notesMenu builds Notes, its name saying what it holds: a person looking
// for the notebook finds it in the menu bar, not inside File.
func (a *App) notesMenu() *mygo.MenuItem {
	return &mygo.MenuItem{Label: l10n.T("menu.notes"), Submenu: []*mygo.MenuItem{
		a.commandMenuItem(cmdNotesNew, ""),
		a.commandMenuItem(cmdNotesSearch, "CmdOrCtrl+Shift+N"),
		mygo.Separator(),
		a.commandMenuItem(cmdNotesFolder, ""),
		a.commandMenuItem(cmdNotesChooseFolder, ""),
		a.commandMenuItem(cmdNotesReindex, ""),
	}}
}

// helpMenu builds Help: the guide, the keys, the optional programs, and the
// two places the settings file is opened and read again from.
func (a *App) helpMenu() *mygo.MenuItem {
	return &mygo.MenuItem{Label: l10n.T("menu.help"), Role: mygo.RoleHelp, Submenu: []*mygo.MenuItem{
		{Label: l10n.T("help.guide"), Click: func(*mygo.MenuItem, *mygo.Window) { a.showHelp() }},
		{Label: l10n.T("help.tutorials"), Click: func(*mygo.MenuItem, *mygo.Window) { a.openGuides() }},
		{Label: l10n.T("help.shortcuts"), Click: func(*mygo.MenuItem, *mygo.Window) { a.showShortcuts() }},
		{Label: l10n.T("help.helpers"), Click: func(*mygo.MenuItem, *mygo.Window) { a.showHelpers() }},
		mygo.Separator(),
		{
			Label: l10n.T("menu.openSettings"),
			Click: func(*mygo.MenuItem, *mygo.Window) {
				if a.store == nil {
					return
				}
				if err := mygo.Shell.OpenPath(a.store.Path()); err != nil {
					a.toastError(l10n.Tf("app.settingsOpenFailed", map[string]any{"error": err.Error()}))
				}
			},
		},
		{
			Label: l10n.T("menu.reloadSettings"),
			Click: func(*mygo.MenuItem, *mygo.Window) { a.reloadSettings() },
		},
	}}
}

// commandMenuItem reuses a palette command's title and disabled state. The
// native accelerator syntax differs from command.Shortcut's display model.
func (a *App) commandMenuItem(id, accelerator string) *mygo.MenuItem {
	item := command.Item{ID: id, Title: id}
	for _, candidate := range a.commands {
		if candidate.ID == id {
			item = candidate
			break
		}
	}
	return a.commandItemMenu(item, accelerator)
}

func (a *App) commandItemMenu(item command.Item, accelerator string) *mygo.MenuItem {
	return &mygo.MenuItem{
		Label:       a.menuTitle(item),
		Accelerator: accelerator,
		Disabled:    item.Disabled,
		Click:       func(*mygo.MenuItem, *mygo.Window) { a.run(item.ID) },
	}
}

// menuTitle strips the palette's primary-group prefix from a command's
// title: a native menu already sits under its group.
func (a *App) menuTitle(item command.Item) string {
	category := a.commandCategories[item.ID]
	if category == "" || category == tool.CategoryCreate {
		return item.Title
	}
	return strings.TrimPrefix(item.Title, category.Label()+": ")
}

// recentFilesItem builds the submenu of the files opened before, newest
// first: what a person comes back to, a keystroke away instead of a walk
// through the file dialog.
func (a *App) recentFilesItem() *mygo.MenuItem {
	item := &mygo.MenuItem{Label: l10n.T("menu.openRecent")}
	if a.store == nil {
		item.Disabled = true
		return item
	}
	files := a.store.Data().Files
	if len(files) == 0 {
		item.Disabled = true
		return item
	}
	for _, path := range files {
		path := path
		item.Submenu = append(item.Submenu, &mygo.MenuItem{
			Label:    filepath.Base(path),
			Subtitle: filepath.Dir(path),
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.reload(func() { a.openRecent(path) })
			},
		})
	}
	item.Submenu = append(item.Submenu, mygo.Separator(), &mygo.MenuItem{
		Label: l10n.T("menu.clearRecent"),
		Click: func(*mygo.MenuItem, *mygo.Window) {
			// Only the list of files: the rest of the settings is not what
			// the item names.
			a.keepSettings(func() error { return a.store.ClearRecentFiles() })
			a.installMenu()
		},
	})
	return item
}

// editMenu spells out Find and Replace beside the native clipboard roles.
func (a *App) editMenu() *mygo.MenuItem {
	items := []*mygo.MenuItem{
		{Role: mygo.RoleUndo},
		{Role: mygo.RoleRedo},
		mygo.Separator(),
		{Role: mygo.RoleCut},
		{Role: mygo.RoleCopy},
		{Role: mygo.RolePaste},
		{Role: mygo.RoleSelectAll},
		mygo.Separator(),
		{
			Label:       l10n.T("menu.find"),
			Accelerator: "CmdOrCtrl+F",
			Click:       func(*mygo.MenuItem, *mygo.Window) { a.findInEditor(false) },
		},
		{
			Label:       l10n.T("menu.replace"),
			Accelerator: "CmdOrCtrl+Alt+F",
			Click:       func(*mygo.MenuItem, *mygo.Window) { a.findInEditor(true) },
		},
	}
	return &mygo.MenuItem{Label: l10n.T("menu.edit"), Submenu: items}
}

// findInEditor opens the find bar of the editor shown, or says that the tab
// shown does not find. A tab of another kind — the notebook, a diff — has
// no text of its own to search.
func (a *App) findInEditor(withReplacement bool) {
	e, ok := a.ws.Current().(*editorTool.Tab)
	if !ok {
		a.toast(l10n.T("app.noTextFind"))
		return
	}
	if withReplacement {
		e.OpenReplace()
	} else {
		e.OpenFind()
	}
	// The bar is built in the frame that follows: the window is asked for
	// one here, so that Cmd+F shows its field in the same breath.
	a.draw()
}
