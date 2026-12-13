package app

import (
	"github.com/egoist/mygo"
)

// watchDroppedFiles opens the documents dropped on the window.
//
// The drop is taken by the window rather than by an element: the elements
// that would take it — the editor, a panel's pane — ask for the pointer on
// every frame, and an overlay drawn over them to say "drop here" changes
// which one is under the pointer. That flickers, and a drop can land
// nowhere. A window listener sees the drop once, wherever it lands.
func (a *App) watchDroppedFiles() {
	if a.win == nil || a.droppedFiles != nil {
		return
	}
	a.droppedFiles = a.win.OnFileDrop(func(e *mygo.FileDropEvent) {
		if len(e.Paths) == 0 {
			return
		}
		paths := append([]string(nil), e.Paths...)
		a.reload(func() { a.openDropped(paths) })
	})
}

// openDropped opens the files a drop carried, in the order they came: a
// folder is offered to the notes folder, and everything else opens as a
// document.
func (a *App) openDropped(paths []string) {
	for _, path := range paths {
		if path == "" {
			continue
		}
		path := path
		a.reload(func() { a.openPath(path) })
	}
}
