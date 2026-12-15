package app

import (
	"errors"
	"log"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tool"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// openFile asks where a file is, and opens it in a new tab of the editor,
// in the mode its extension names.
//
// The system's dialog blocks until it is answered, so it runs on a
// goroutine of its own: the view never waits on it. What touches the
// workspace again goes through Window.Update.
func (a *App) openFile() {
	win := a.win
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  win,
			Title:   l10n.T("file.openTitle"),
			Filters: editorTool.FiltersFor(editorTool.Plain),
		})
		if err != nil {
			a.toastError(l10n.Tf("file.openFailed", map[string]any{"error": err.Error()}))
			return
		}
		if len(paths) == 0 {
			return // cancelled
		}
		// One tab per file, so that opening several at once works as it
		// does in an editor.
		for _, path := range paths {
			path := path
			a.reload(func() { a.openPath(path) })
		}
	}()
}

// openPath opens path in a new tab, reporting what went wrong in the
// notebook's stead when it cannot.
func (a *App) openPath(path string) {
	tab, err := a.ws.Open(string(editorTool.Plain))
	if err != nil {
		log.Printf("app: open a tab for %s: %v", path, err)
		return
	}
	e, ok := tab.(*editorTool.Tab)
	if !ok {
		return
	}
	if err := e.Load(path); err != nil {
		// The tab it opened for this file has nothing to show.
		if _, cerr := a.ws.CloseTab(tab); cerr != nil {
			log.Printf("app: close the empty tab: %v", cerr)
		}
		a.toastFileProblem(path, err)
		a.draw()
		return
	}
	// Wire the tab as one opened through App.open: trust, notes folder,
	// tool histories and the callbacks that redraw the window.
	a.attachFileTab(e)
	// A file loaded is a file saved: it starts clean, as an editor's does,
	// and any draft it had is what was just saved.
	e.Buffer().MarkSaved()
	a.dropDraft(path)
	// It goes to the front of the files the app remembers, which the File
	// menu lists.
	if a.store != nil {
		a.keepSettings(func() error { return a.store.RememberFile(path) })
		a.installMenu()
	}
	a.defaultTool = string(e.Mode())
	a.draw()
}

// attachFileTab gives a tab made for a file the app's lifecycle hooks.
func (a *App) attachFileTab(e *editorTool.Tab) {
	if a.tools != nil {
		if d, ok := a.tools.Get(editorToolName); ok {
			a.attach(e, d)
			return
		}
	}
	a.attach(e, tool.Descriptor{Name: editorToolName})
}

// saveTab saves the tab shown, asking where to put it when it has no file
// yet, as Save As does.
func (a *App) saveTab() {
	if nb := a.notebookTab(); nb != nil && a.ws.Current() == workspace.Tab(nb) {
		a.saveNotebook()
		return
	}
	saver, ok := a.ws.Current().(workspace.Saver)
	if !ok {
		return
	}
	if err := saver.Save(); err != nil {
		if errors.Is(err, editorTool.ErrNoPath) {
			a.saveTabAs()
			return
		}
		a.toastError(l10n.Tf("file.saveFailed", map[string]any{"error": err.Error()}))
		return
	}
	// The file holds what was typed, so the recovery copy is no longer the
	// newest text: it goes with the save, or a later run offers the words
	// the save replaced.
	if e, ok := saver.(*editorTool.Tab); ok {
		a.dropDraftOf(e)
	}
	a.draw()
}

// saveTabAs asks where to put the text, and writes it there.
func (a *App) saveTabAs() {
	e, ok := a.ws.Current().(*editorTool.Tab)
	if !ok {
		// A tab that is not the editor's, the notebook as it stands: its
		// own save writes every note it holds.
		a.saveTab()
		return
	}
	win := a.win
	name := e.FileName()
	go func() {
		path, err := a.saveDialogPath(mygo.SaveDialogOptions{
			Parent:      win,
			Title:       l10n.T("file.saveAsTitle"),
			DefaultPath: name,
			Filters:     editorTool.FiltersFor(e.Mode()),
		})
		if err != nil {
			a.toastError(l10n.Tf("file.saveFailed", map[string]any{"error": err.Error()}))
			return
		}
		if path == "" {
			return // cancelled
		}
		a.reload(func() {
			defer func() {
				if a.saveAsDone != nil {
					a.saveAsDone()
				}
			}()
			previousPath := e.Location()
			if err := e.SaveAs(path); err != nil {
				a.toastError(l10n.Tf("file.saveFailed", map[string]any{"error": err.Error()}))
				return
			}
			// The draft went with the save, under the name the tab had
			// before this one: an untitled draft stays at the end of the
			// tab, not at the end of the file.
			a.dropDraftOf(e, previousPath)
			// Saving under a name the mode's extension names changes how
			// the text reads: Save.as does that, and the tab is clean.
			a.draw()
		})
	}()
}

// saveTabVisible reports whether the tab shown can be saved, which the
// palette uses to enable the command.
func (a *App) saveTabVisible() bool {
	if nb := a.notebookTab(); nb != nil && a.ws.Current() == workspace.Tab(nb) {
		return true
	}
	_, ok := a.ws.Current().(workspace.Saver)
	return ok
}
