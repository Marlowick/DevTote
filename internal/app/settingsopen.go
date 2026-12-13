package app

import (
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// settingsTool is the stable name of the settings page, which the workspace
// restores by and the command opens.
const settingsTool = "settings"

// settingsPageFactory makes the settings page, which the workspace opens by
// its stable name like any other tab.
func (a *App) settingsPageFactory(id workspace.TabID) (workspace.Tab, error) {
	return newSettingsTab(id, a), nil
}

// openSettings brings the settings page into view, making it the first time:
// a page of its own is a tab like any other, so it can be left open beside
// the work it configures.
func (a *App) openSettings() {
	for _, tab := range a.ws.Tabs() {
		if _, ok := tab.(*settingsTab); ok {
			if i := a.ws.IndexOf(tab); i >= 0 {
				a.ws.SetActive(i)
			}
			a.draw()
			return
		}
	}
	tab, err := a.ws.Open(settingsTool)
	if err != nil {
		a.toastError(l10nSettingsFailed(err))
		return
	}
	if _, ok := tab.(*settingsTab); !ok {
		return
	}
	a.draw()
}

// l10nSettingsFailed says why the page could not open.
func l10nSettingsFailed(err error) string {
	return l10n.Tf("app.settingsOpenFailed", map[string]any{"error": err.Error()})
}
