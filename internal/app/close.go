package app

import (
	"errors"
	"log"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/l10n"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// beforeQuit records why the native application is quitting. Session-ending
// events cannot be canceled and must not wait for an asynchronous prompt.
func (a *App) beforeQuit(e *mygo.QuitEvent) {
	a.quitRequested = true
	a.sessionEnding = e.SessionEnding
}

func (a *App) quitCanceled() {
	if !a.closeBusy {
		a.quitRequested = false
		a.sessionEnding = false
	}
}

// windowClose prevents the first native close with unsaved changes. The
// confirmed close flow admits only its subsequent explicit close or quit.
func (a *App) windowClose(e *mygo.CloseEvent) {
	if a.allowWindowClose || a.sessionEnding || !a.hasUnsavedChanges() {
		return
	}
	e.PreventDefault()
	a.requestClose(append([]workspace.Tab(nil), a.ws.Tabs()...), true)
}

// windowClosed is idempotent because Workspace.CloseAll forgets each tab.
func (a *App) windowClosed() {
	if a.openFiles != nil {
		a.openFiles()
		a.openFiles = nil
	}
	if a.droppedFiles != nil {
		a.droppedFiles()
		a.droppedFiles = nil
	}
	// What was open is remembered before the tabs are closed, so that the
	// next run lands where this one left off, and what was unsaved is kept
	// as a draft beside the file rather than lost with the window.
	a.saveDirtyDrafts()
	a.saveWorkspace()
	// A read of the notes folder still running stops with the window: its
	// answer has no window left to land in.
	if a.noteCancel != nil {
		a.noteCancel()
		a.noteCancel = nil
	}
	a.allowWindowClose = false
	a.quitRequested = false
	a.sessionEnding = false
	if err := a.ws.CloseAll(); err != nil {
		log.Printf("app: close tabs: %v", err)
	}
}

// hasUnsavedChanges reports whether closing the window needs a decision
// from the user. Every tab that can hold unsaved work implements Saver,
// including the notebook whose Save writes all changed notes.
func (a *App) hasUnsavedChanges() bool {
	for _, tab := range a.ws.Tabs() {
		if saver, ok := tab.(workspace.Saver); ok && saver.Dirty() {
			return true
		}
	}
	return false
}

// requestClose closes tabs in order, asking about each unsaved document.
// windowClose resumes the native close or application quit afterward. All
// state transitions return to the UI thread; only native dialogs block a
// worker goroutine.
func (a *App) requestClose(tabs []workspace.Tab, windowClose bool) {
	if a.closeBusy {
		return
	}
	a.closeBusy = true
	a.closeNext(tabs, windowClose)
}

func (a *App) closeNext(tabs []workspace.Tab, windowClose bool) {
	for len(tabs) > 0 {
		tab := tabs[0]
		tabs = tabs[1:]
		if a.ws.IndexOf(tab) < 0 {
			continue
		}
		saver, needsSave := tab.(workspace.Saver)
		if needsSave && saver.Dirty() {
			a.confirmClose(tab, saver, tabs, windowClose)
			return
		}
		if !a.closeOne(tab) {
			a.closeCanceled()
			return
		}
	}
	a.closeBusy = false
	defer a.notifyCloseDone()
	if !windowClose {
		return
	}
	// Only this second, explicitly confirmed close may pass the guard.
	if a.quitRequested {
		a.allowWindowClose = true
		a.quitApplication()
		return
	}
	if a.closeWindow != nil {
		a.allowWindowClose = true
		a.closeWindow()
	} else if a.win != nil {
		a.allowWindowClose = true
		a.win.Close()
	}
}

func (a *App) closeOne(tab workspace.Tab) bool {
	if c, ok := tab.(workspace.Closer); ok && !c.CanClose() {
		return false
	}
	if err := a.ws.Close(a.ws.IndexOf(tab)); err != nil {
		log.Printf("app: close tab: %v", err)
		a.toastError(l10n.Tf("app.closeFailed", map[string]any{"error": err.Error()}))
		return false
	}
	a.draw()
	return true
}

func (a *App) closeCanceled() {
	a.closeBusy = false
	a.quitRequested = false
	a.sessionEnding = false
	a.allowWindowClose = false
	a.draw()
	a.notifyCloseDone()
}

// notifyCloseDone is a no-op in production and a completion rendezvous for
// tests of the native-dialog worker flow.
func (a *App) notifyCloseDone() {
	if a.closeDone != nil {
		a.closeDone()
	}
}

func (a *App) message(opts mygo.MessageOptions) (mygo.MessageResult, error) {
	if a.messageDialog != nil {
		return a.messageDialog(opts)
	}
	return mygo.Dialog.Message(opts)
}

func (a *App) saveDialogPath(opts mygo.SaveDialogOptions) (string, error) {
	if a.saveDialog != nil {
		return a.saveDialog(opts)
	}
	return mygo.Dialog.Save(opts)
}

func (a *App) quitApplication() {
	if a.quitApp != nil {
		a.quitApp()
		return
	}
	mygo.App.Quit()
}

func (a *App) confirmClose(tab workspace.Tab, saver workspace.Saver, rest []workspace.Tab, windowClose bool) {
	win := a.win
	name := tab.Title()
	go func() {
		result, err := a.message(mygo.MessageOptions{
			Parent:             win,
			Type:               mygo.MessageQuestion,
			Title:              l10n.T("file.unsavedTitle"),
			Message:            l10n.Tf("file.unsavedMessage", map[string]any{"name": name}),
			Detail:             l10n.T("file.unsavedDetail"),
			Buttons:            []string{l10n.T("file.save"), l10n.T("file.cancel"), l10n.T("file.discard")},
			DefaultButton:      0,
			CancelButton:       1,
			DestructiveButtons: []int{2},
		})
		a.reload(func() {
			if err != nil || result.Button != 0 && result.Button != 2 {
				if err != nil {
					a.toastError(l10n.Tf("app.closeFailed", map[string]any{"error": err.Error()}))
				}
				a.closeCanceled()
				return
			}
			if result.Button == 2 {
				if a.closeOne(tab) {
					a.closeNext(rest, windowClose)
				} else {
					a.closeCanceled()
				}
				return
			}
			a.saveThenClose(tab, saver, rest, windowClose)
		})
	}()
}

func (a *App) saveThenClose(tab workspace.Tab, saver workspace.Saver, rest []workspace.Tab, windowClose bool) {
	if a.ws.IndexOf(tab) < 0 {
		a.closeNext(rest, windowClose)
		return
	}
	err := saver.Save()
	if errors.Is(err, editorTool.ErrNoPath) {
		editor, ok := tab.(*editorTool.Tab)
		if !ok {
			a.closeCanceled()
			return
		}
		a.saveAsThenClose(editor, rest, windowClose)
		return
	}
	if err != nil {
		a.toastError(l10n.Tf("file.saveFailed", map[string]any{"error": err.Error()}))
		a.closeCanceled()
		return
	}
	if e, ok := saver.(*editorTool.Tab); ok {
		a.dropDraftOf(e)
	}
	if a.closeOne(tab) {
		a.closeNext(rest, windowClose)
	} else {
		a.closeCanceled()
	}
}

func (a *App) saveAsThenClose(tab *editorTool.Tab, rest []workspace.Tab, windowClose bool) {
	win := a.win
	go func() {
		path, err := a.saveDialogPath(mygo.SaveDialogOptions{
			Parent:      win,
			Title:       l10n.T("file.saveAsTitle"),
			DefaultPath: tab.FileName(),
			Filters:     editorTool.FiltersFor(tab.Mode()),
		})
		a.reload(func() {
			if err != nil {
				a.toastError(l10n.Tf("file.saveFailed", map[string]any{"error": err.Error()}))
				a.closeCanceled()
				return
			}
			if path == "" {
				a.closeCanceled()
				return
			}
			if a.ws.IndexOf(tab) < 0 {
				a.closeNext(rest, windowClose)
				return
			}
			previousPath := tab.Location()
			if err := tab.SaveAs(path); err != nil {
				a.toastError(l10n.Tf("file.saveFailed", map[string]any{"error": err.Error()}))
				a.closeCanceled()
				return
			}
			a.dropDraftOf(tab, previousPath)
			if a.closeOne(tab) {
				a.closeNext(rest, windowClose)
			} else {
				a.closeCanceled()
			}
		})
	}()
}
