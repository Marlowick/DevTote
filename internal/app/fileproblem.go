package app

import (
	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/l10n"
)

// toastFileProblem reports why a file did not open. Missing remembered
// files are handled by openRecent, which offers to forget or locate them;
// a file named directly (Open, drag, CLI) gets an ordinary error instead
// of a dialog about recent files.
func (a *App) toastFileProblem(path string, err error) {
	_ = path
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
