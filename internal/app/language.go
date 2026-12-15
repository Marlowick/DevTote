package app

import (
	"strings"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/l10n"
)

// setLanguage applies a language command. An empty choice follows the
// operating system; mygo owns persistence and native-control localization.
func (a *App) setLanguage(id string) {
	switch id {
	case cmdLangSystem:
		mygo.App.SetLocale("")
	case cmdLangEnglish:
		mygo.App.SetLocale("en")
	case cmdLangChinese:
		mygo.App.SetLocale("zh-Hans")
	}
	a.invalidateSettingsPresets()
}

// languageMenu returns explicit radio choices rather than a one-way toggle.
func (a *App) languageMenu() *mygo.MenuItem {
	return &mygo.MenuItem{
		Label: l10n.T("menu.language"),
		Submenu: []*mygo.MenuItem{
			a.languageItem(cmdLangSystem, "language.system"),
			a.languageItem(cmdLangEnglish, "language.en"),
			a.languageItem(cmdLangChinese, "language.zhHans"),
		},
	}
}

func (a *App) languageItem(id, copyKey string) *mygo.MenuItem {
	return &mygo.MenuItem{
		Label:   l10n.T(copyKey),
		Type:    mygo.MenuItemRadio,
		Checked: a.languageChecked(id),
		Click:   func(*mygo.MenuItem, *mygo.Window) { a.setLanguage(id) },
	}
}

func (a *App) languageChecked(id string) bool {
	// A window-less app — a test, or a command that only builds menus —
	// has no locale of its own to ask about, and asking blocks.
	if a.win == nil {
		return id == cmdLangSystem
	}
	choice := mygo.App.ChosenLocale()
	chosen := choice != ""
	if id == cmdLangSystem {
		return !chosen
	}
	if !chosen {
		return false
	}
	switch id {
	case cmdLangEnglish:
		return strings.EqualFold(choice, "en") || strings.HasPrefix(strings.ToLower(choice), "en-")
	case cmdLangChinese:
		return choice == "zh-Hans"
	default:
		return false
	}
}
