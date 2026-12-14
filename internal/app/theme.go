package app

import (
	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/l10n"
)

// The appearances the View menu offers. "system" follows the desktop; the
// other two hold a look of their own.
const (
	themeSystem = "system"
	themeLight  = "light"
	themeDark   = "dark"
)

// setTheme applies an appearance chosen in the View menu and remembers it.
func (a *App) setTheme(choice string) {
	if !a.applyTheme(choice) {
		return
	}
	a.keepSettings(func() error { return a.store.SetTheme(choice) })
	a.installMenu()
	a.draw()
}

// applyTheme applies an appearance without writing it: the menu's own
// choices and a settings reload both arrive here.
func (a *App) applyTheme(choice string) bool {
	switch choice {
	case themeSystem:
		a.opts.FollowSystemTheme = true
		if a.win != nil {
			// Reading the desktop's appearance needs the app's main loop.
			a.setDark(mygo.Theme.IsDark())
		}
	case themeLight:
		a.opts.FollowSystemTheme = false
		a.setDark(false)
	case themeDark:
		a.opts.FollowSystemTheme = false
		a.setDark(true)
	default:
		return false
	}
	return true
}

// themeMenu returns the appearance choices as radio items, so that the
// look in use is marked as the language choices are. A test builds it in a
// window-less app, where asking the system would block.

func (a *App) themeMenu() *mygo.MenuItem {
	return &mygo.MenuItem{
		Label: l10n.T("menu.theme"),
		Submenu: []*mygo.MenuItem{
			a.themeItem(themeSystem, "theme.system"),
			a.themeItem(themeLight, "theme.light"),
			a.themeItem(themeDark, "theme.dark"),
		},
	}
}

func (a *App) themeItem(choice, copyKey string) *mygo.MenuItem {
	return &mygo.MenuItem{
		Label:   l10n.T(copyKey),
		Type:    mygo.MenuItemRadio,
		Checked: a.themeChoice() == choice,
		Click:   func(*mygo.MenuItem, *mygo.Window) { a.setTheme(choice) },
	}
}

// themeChoice names the appearance in use, for the radio check.
func (a *App) themeChoice() string {
	if a.opts.FollowSystemTheme {
		return themeSystem
	}
	if a.opts.Dark {
		return themeDark
	}
	return themeLight
}
