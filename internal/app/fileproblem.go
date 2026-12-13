package app

import (
	"errors"
	"os"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/l10n"
)

// toastFileProblem reports why a file did not open, and for a file that is
// gone asks whether to forget or to find it again: a remembered path that
// no longer works is not something a message alone can fix.
func (a *App) toastFileProblem(path string, err error) {
	if errors.Is(err, os.ErrNotExist) {
		a.askMissingFile(path)
		return
	}
	a.toastError(l10n.Tf("file.openFailed", map[string]any{"error": err.Error()}))
}

// askSavePath asks where a tool's answer goes, with the system's dialog. The
// dialog blocks, so the caller runs it on a goroutine.
func (a *App) askSavePath(title, name string) (string, error) {
	dialog := a.saveDialog
	if dialog == nil {
		dialog = mygo.Dialog.Save
	}
	return dialog(mygo.SaveDialogOptions{
		Parent:      a.win,
		Title:       title,
		DefaultPath: name,
	})
}
