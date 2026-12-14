package app

import (
	"errors"
	"os"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/l10n"
)

// openRecent opens a remembered file. A file that has gone is not an error
// to show and leave behind: the person is asked whether to forget it or to
// look for it somewhere else.
func (a *App) openRecent(path string) {
	if _, err := os.Stat(path); err == nil {
		a.openPath(path)
		return
	} else if !errors.Is(err, os.ErrNotExist) {
		a.toastError(l10n.Tf("file.openFailed", map[string]any{"error": err.Error()}))
		return
	}
	a.askMissingFile(path)
}

// askMissingFile asks what to do about a remembered file that is gone.
func (a *App) askMissingFile(path string) {
	win := a.win
	go func() {
		result, err := a.message(mygo.MessageOptions{
			Parent:        win,
			Type:          mygo.MessageWarning,
			Title:         l10n.T("app.missingTitle"),
			Message:       l10n.Tf("app.missingMessage", map[string]any{"path": path}),
			Detail:        l10n.T("app.missingDetail"),
			Buttons:       []string{l10n.T("app.missingForget"), l10n.T("app.missingLocate"), l10n.T("action.cancel")},
			DefaultButton: 0,
			CancelButton:  2,
		})
		a.reload(func() {
			if err != nil || result.Button == 2 {
				return
			}
			if result.Button == 0 {
				a.forgetFile(path)
				return
			}
			a.locateFile(path)
		})
	}()
}

// forgetFile takes a file out of the recent list.
func (a *App) forgetFile(path string) {
	if a.store == nil {
		return
	}
	a.keepSettings(func() error { return a.store.ForgetFile(path) })
	// The menu only lists what is remembered, and a window has one; a
	// caller without a window, as a test, needs none.
	if a.win != nil {
		a.installMenu()
	}
	a.draw()
}

// locateFile asks where a remembered file went, and opens it there.
func (a *App) locateFile(path string) {
	win := a.win
	picker := a.openDialog
	if picker == nil {
		picker = mygo.Dialog.Open
	}
	go func() {
		paths, err := picker(mygo.OpenDialogOptions{
			Parent:      win,
			Title:       l10n.T("app.missingLocateTitle"),
			DefaultPath: path,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		found := paths[0]
		a.reload(func() {
			a.forgetFile(path)
			a.openPath(found)
		})
	}()
}
