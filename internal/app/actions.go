package app

import "github.com/Marlowick/DevTote/internal/tool"

// editorTool is the registry key of the plain editor, which the + button
// and Cmd+N open: a tab to write in, without choosing a mode first.
const editorToolName = tool.Plain

// newEditor opens a tab to write in: the plain editor, whatever was opened
// last. Cmd+N does this, as an editor's New does, and so does the + beside
// the tabs: a new tab is a place to write, not a repeat of the last tool.
func (a *App) newEditor() {
	if _, ok := a.tools.Get(editorToolName); !ok {
		// A build without the editor: fall back to the last tool opened,
		// so that the button still does something.
		a.open(a.defaultTool)
		return
	}
	a.open(editorToolName)
}

// newPlainFile opens the plain text file Cmd+N makes, even when the last
// tool opened was another mode.
func (a *App) newPlainFile() { a.open(editorToolName) }

// chooseTab shows the tab at index i of the tab bar, counting from 1 on the
// keyboard: Cmd+1 is the first. An index past the last tab does nothing,
// rather than closing the gap the way a wrap would.
func (a *App) chooseTab(i int) {
	if i < 0 || i >= a.ws.Len() {
		return
	}
	a.ws.SetActive(i)
	a.draw()
}
