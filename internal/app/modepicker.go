package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/Marlowick/DevTote/internal/l10n"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
)

// modeCommandPrefix starts the ID of a choice in the mode picker.
const modeCommandPrefix = "mode:"

// openModePicker opens the editor's language-mode chooser after the one
// mode command is chosen, with the mode in use first.
func (a *App) openModePicker(e *editorTool.Tab) {
	current := e.Mode()
	modes := a.modes
	items := make([]command.Item, 0, len(modes))
	for _, m := range modes {
		detail := m.Detail
		if m.Name == string(current) {
			detail = l10n.T("editor.modeCurrent") + " · " + detail
		}
		items = append(items, command.Item{
			ID:     modeCommandPrefix + m.Name,
			Title:  m.Title,
			Detail: detail,
			// Each choice names only itself: the shared search aliases
			// name every mode and would keep all of them matching.
			Keywords: m.Keywords + " " + m.Title + " " + m.Name + " " +
				l10n.T("editor.modePicker") + " " + l10n.T("editor.mode"),
		})
	}
	a.modeItems, a.modeTab = items, e
	a.modePick.Label = l10n.T("editor.modePicker")
	a.modePick.Placeholder = l10n.T("editor.modePicker.placeholder")
	a.modePick.EmptyText = l10n.T("editor.modePicker.empty")
	a.modePick.Query = ""
	a.modePick.queryAt = ""
	// Keep the mode list in its stable order; select the mode in use
	// instead of moving it to the top.
	a.modePick.selected = a.modeIndex(string(current))
	a.modePick.scroll.Y = 0
	a.modePick.Open = true
	a.palette.Open = false
}

// modePickView builds the language-mode chooser and applies the mode it
// names.
func (a *App) modePickView(c *ui.Context) {
	a.showCommandMenu(c, &a.modePick, a.modeItems, a.chooseMode)
}

// chooseMode applies a mode chosen from the picker to the editor that
// opened it, and closes the picker.
func (a *App) chooseMode(id string) {
	name, ok := strings.CutPrefix(id, modeCommandPrefix)
	if !ok {
		return
	}
	if a.modeTab != nil {
		a.modeTab.SetMode(editorTool.Mode(name))
	}
	a.modePick.Open = false
	a.modeTab = nil
	a.draw()
}

// modeIndex returns the place of mode name in the mounted mode list, zero
// when it is not there.
func (a *App) modeIndex(name string) int {
	for i, mode := range a.modes {
		if mode.Name == name {
			return i
		}
	}
	return 0
}
