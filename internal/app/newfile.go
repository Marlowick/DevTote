package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/Marlowick/DevTote/internal/l10n"
)

// newFilePrefix starts the ID of a mode in the New File chooser.
const newFilePrefix = "newfile:"

// openNewFilePicker opens the top command menu with the editor modes, as
// the New File shortcut asks.
func (a *App) openNewFilePicker() {
	items := make([]command.Item, 0, len(a.modes))
	for _, mode := range a.modes {
		items = append(items, command.Item{
			ID:       newFilePrefix + mode.Name,
			Title:    mode.Title,
			Detail:   mode.Descriptor.Detail,
			Keywords: "new file mode 新建 文件 模式 " + mode.Title + " " + mode.Name + " " + mode.Keywords,
		})
	}
	a.newFileItems = items
	a.newFilePick.Label = l10n.T("newFile.picker")
	a.newFilePick.Placeholder = l10n.T("newFile.placeholder")
	a.newFilePick.EmptyText = l10n.T("newFile.empty")
	a.newFilePick.Query = ""
	a.newFilePick.queryAt = ""
	a.newFilePick.selected = 0
	a.newFilePick.scroll.Y = 0
	a.newFilePick.Open = true
	a.palette.Open = false
}

// newFilePickView draws the New File mode chooser in the command area.
func (a *App) newFilePickView(c *ui.Context) {
	a.showCommandMenu(c, &a.newFilePick, a.newFileItems, a.openNewFileMode)
}

// openNewFileMode opens a tab in the mode the New File chooser names.
func (a *App) openNewFileMode(id string) {
	name, ok := strings.CutPrefix(id, newFilePrefix)
	if !ok {
		return
	}
	a.newFilePick.Open = false
	a.open(name)
}
