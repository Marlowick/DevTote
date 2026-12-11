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
func (a *App) installMenu() {
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: l10n.T("menu.file"), Submenu: []*mygo.MenuItem{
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
			a.commandMenuItem(cmdSave, "CmdOrCtrl+S"),
			a.commandMenuItem(cmdSaveAs, "CmdOrCtrl+Shift+S"),
			mygo.Separator(),
			a.commandMenuItem(cmdCloseTab, "CmdOrCtrl+W"),
			a.commandMenuItem(cmdCloseAll, ""),
			{Role: mygo.RoleClose},
			mygo.Separator(),
			{Label: l10n.T("menu.notes"), Submenu: []*mygo.MenuItem{
				a.commandMenuItem(cmdNotesNew, ""),
				a.commandMenuItem(cmdNotesSearch, "CmdOrCtrl+Shift+N"),
				a.commandMenuItem(cmdNotesReindex, ""),
				a.commandMenuItem(cmdNotesFolder, ""),
				a.commandMenuItem(cmdNotesChooseFolder, ""),
			}},
			{Label: l10n.T("menu.diff"), Submenu: []*mygo.MenuItem{
				{
					Label: l10n.T("command.openDiff.title"),
					Click: func(*mygo.MenuItem, *mygo.Window) { a.open(diffTool) },
				},
				a.commandMenuItem(cmdCompareTab, ""),
			}},
		}},
		a.editMenu(),
		{Label: l10n.T("menu.settings"), Submenu: []*mygo.MenuItem{
			{
				Label: l10n.T("menu.openSettings"),
				Click: func(*mygo.MenuItem, *mygo.Window) {
					if a.store == nil {
						return
					}
					if err := mygo.Shell.OpenPath(a.store.Path()); err != nil {
						a.toast(l10n.Tf("app.settingsOpenFailed", map[string]any{"error": err.Error()}))
					}
				},
			},
			{
				Label: l10n.T("menu.reloadSettings"),
				Click: func(*mygo.MenuItem, *mygo.Window) { a.reloadSettings() },
			},
		}},
		{Label: l10n.T("menu.view"), Submenu: []*mygo.MenuItem{
			a.commandMenuItem(cmdPalette, "CmdOrCtrl+K"),
			mygo.Separator(),
			a.languageMenu(),
			a.themeMenu(),
			a.commandMenuItem(cmdFont, ""),
			mygo.Separator(),
			a.commandMenuItem(cmdNextTab, "Ctrl+Tab"),
			a.commandMenuItem(cmdPrevTab, "Ctrl+Shift+Tab"),
			mygo.Separator(),
			{Role: mygo.RoleToggleFullScreen},
		}},
		{Role: mygo.RoleWindowMenu},
		{Label: l10n.T("menu.help"), Role: mygo.RoleHelp, Submenu: []*mygo.MenuItem{
			{Label: l10n.T("help.guide"), Click: func(*mygo.MenuItem, *mygo.Window) { a.showHelp() }},
		}},
	}))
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
	return &mygo.MenuItem{
		Label:       a.menuTitle(item),
		Accelerator: accelerator,
		Disabled:    item.Disabled,
		Click:       func(*mygo.MenuItem, *mygo.Window) { a.run(id) },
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
				a.reload(func() { a.openPath(path) })
			},
		})
	}
	item.Submenu = append(item.Submenu, mygo.Separator(), &mygo.MenuItem{
		Label: l10n.T("menu.clearRecent"),
		Click: func(*mygo.MenuItem, *mygo.Window) {
			a.store.Forget()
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
	e.OpenFind()
	if withReplacement {
		e.OpenReplace()
	}
}
