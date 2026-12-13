package app

import (
	"github.com/egoist/mygo/ui/command"

	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// The app talks to the tabs it shows through these small interfaces rather
// than through the tools' own types. A tool that wants the shell's help
// implements one of them, and the shell never names another tool.
//
// The one exception left is the notebook, whose folder and deletion flow are
// features of its own; those stay in notes.go, where the shell mounts it.

// editorTab is the editor as the shell sees it: a document a mode is chosen
// for, panels beside it, and the actions the palette offers.
type editorTab = editorTool.Tab

// editorOf returns tab as an editor, if it is one.
func editorOf(tab workspace.Tab) (*editorTab, bool) {
	e, ok := tab.(*editorTab)
	return e, ok
}

// paletteCommandsFor adds the commands a shown tab contributes: an editor's
// panels and actions. The contribution is a method the tab itself answers,
// so that the palette does not ask which tool it is looking at.
func (a *App) tabCommandItems(tab workspace.Tab) []command.Item {
	if e, ok := editorOf(tab); ok {
		items := make([]command.Item, 0, 12)
		items = append(items, a.editorPanelItems(e)...)
		items = append(items, a.editorCommandItems(e)...)
		return items
	}
	return nil
}

var _ command.Item
