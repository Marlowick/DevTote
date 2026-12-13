package app

import (
	"log"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/tools/diff"
)

// watchOpenFiles opens the files the desktop asks the app to open: a
// double-clicked document, or one dropped on the Dock icon. The app is told
// through the system rather than the command line on macOS, where the
// process may already be running.
func (a *App) watchOpenFiles() {
	if a.openFiles != nil {
		return
	}
	a.openFiles = mygo.App.OnOpenFile(func(path string) {
		if path == "" {
			return
		}
		a.reload(func() { a.openPath(path) })
	})
}

// openStartup shows what the program was asked for on its command line: a
// diff to read, or files to open. It runs once the window is ready, as the
// tabs it makes need one to draw them.
func (a *App) openStartup() {
	cmd := a.opts.Startup
	if cmd.Err != nil {
		a.toastError(cmd.Err.Error())
		return
	}
	for _, path := range cmd.Files {
		path := path
		a.reload(func() { a.openPath(path) })
	}
	if cmd.Diff == "" {
		return
	}
	// The diff is shown by the tool that reads one, which parses it into
	// the two texts it describes and compares them in the formats it has.
	a.reload(func() {
		tab, err := a.ws.Open(previewDiffTool)
		if err != nil {
			log.Printf("app: open the diff from the command line: %v", err)
			return
		}
		a.bindDiff(tab)
		if d, ok := tab.(*diff.Tab); ok {
			d.SetPasted(cmd.Diff)
			d.ReadPasted()
		}
		a.draw()
	})
}
