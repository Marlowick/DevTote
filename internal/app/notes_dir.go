package app

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/notes"
)

// chooseNotesFolder asks for the folder whose Markdown files are notes.
// The dialog blocks, so it runs on its own goroutine; the app applies the
// answer on the UI thread.
func (a *App) chooseNotesFolder() {
	picker := a.openDialog
	if picker == nil {
		picker = mygo.Dialog.Open
	}
	win := a.win
	go func() {
		paths, err := picker(mygo.OpenDialogOptions{
			Parent:            win,
			Title:             l10n.T("notes.chooseFolder"),
			DefaultPath:       a.notesDir(),
			Directory:         true,
			CreateDirectories: true,
		})
		if err != nil {
			a.toastError(l10n.Tf("notes.chooseFolderFailed", map[string]any{"error": err.Error()}))
			return
		}
		if len(paths) == 0 || paths[0] == "" {
			return // cancelled
		}
		path := paths[0]
		a.reload(func() { a.setNotesDir(path, true) })
	}()
}

// notesDirSetting returns the folder the settings name, falling back to the
// user's documents. A relative setting is resolved from the settings file's
// folder, so a checked-in or shared settings file can name a folder beside
// it rather than depending on the process's working directory.
func (a *App) notesDirSetting(data settings.Settings) string {
	if data.NotesDir == "" {
		return a.opts.NotesDir
	}
	dir := data.NotesDir
	if !filepath.IsAbs(dir) && a.store != nil {
		if base := filepath.Dir(a.store.Path()); base != "" && base != "." {
			return filepath.Clean(filepath.Join(base, dir))
		}
	}
	return dir
}

// notesSwitchAllowed refuses a folder switch while a note card holds edits
// that are not written yet, as both choosing a folder and reloading settings
// must not lose them.
func (a *App) notesSwitchAllowed() bool {
	nb := a.notebook
	if nb == nil {
		return true
	}
	for _, e := range nb.Editors() {
		if e.Dirty() || e.IsNew() {
			a.toastError(l10n.T("notes.switchWhileEditing"))
			return false
		}
	}
	return true
}

// notesDirCurrent names the folder the open notebook reads, falling back to
// the setting last applied when no folder is known to it yet.
func (a *App) notesDirCurrent() string {
	if a.notebook != nil {
		if dir := a.notebook.Dir(); dir != "" {
			return dir
		}
	}
	return a.opts.NotesDir
}

// applyNotesDirSetting applies a notes folder read again from the settings
// file. An unchanged folder leaves the notebook alone, and a real switch is
// refused while a note is being edited, exactly as choosing a folder by hand
// is. Unlike choosing one, it never creates a missing folder or writes the
// setting back.
func (a *App) applyNotesDirSetting(dir string) {
	if dir == "" {
		return
	}
	if sameDir(a.notesDirCurrent(), dir) {
		a.opts.NotesDir = dir
		return
	}
	if a.notebook == nil && a.notes != nil && sameDir(a.notes.Dir, dir) {
		a.opts.NotesDir = dir
		return
	}
	if !a.notesSwitchAllowed() {
		return
	}
	a.opts.NotesDir = dir
	if nb := a.notebook; nb != nil {
		nb.SetNotesDir(dir)
		a.readNotesFolder(dir)
	}
}

// setNotesDir switches the notebook's source. A folder the person chose is
// created on demand, but no notes are moved and an existing notebook's
// reading trail is not carried into another folder.
func (a *App) setNotesDir(dir string, persist bool) bool {
	if dir == "" {
		a.toast(l10n.T("notes.noFolderSet"))
		return false
	}
	info, err := os.Stat(dir)
	if err == nil && !info.IsDir() {
		a.toastError(l10n.Tf("notes.notFolder", map[string]any{"path": dir}))
		return false
	}
	if errors.Is(err, os.ErrNotExist) && persist {
		// A folder the person chose is made for them: a notes folder that
		// does not exist yet is one they are about to write in.
		if err := os.MkdirAll(dir, 0o750); err != nil {
			a.toastError(l10n.Tf("notes.chooseFolderFailed", map[string]any{"error": err.Error()}))
			return false
		}
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		a.toastError(l10n.Tf("notes.chooseFolderFailed", map[string]any{"error": err.Error()}))
		return false
	}
	if (a.notes != nil && sameDir(a.notes.Dir, dir)) ||
		(a.notebook != nil && sameDir(a.notebook.Dir(), dir)) {
		if persist {
			a.keepSettings(func() error { return a.store.SetNotesDir(dir) })
		}
		a.opts.NotesDir = dir
		return true
	}
	if !a.notesSwitchAllowed() {
		return false
	}
	if persist {
		// The folder is the person's answer whether or not it could be
		// written down, so it is used now and only the writing is reported.
		a.keepSettings(func() error { return a.store.SetNotesDir(dir) })
	}
	a.opts.NotesDir = dir
	if nb := a.notebook; nb != nil {
		nb.SetNotesDir(dir)
	}
	a.readNotesFolder(dir)
	a.draw()
	return true
}

// readNotesFolder indexes a chosen folder. It seeds nothing: a folder holds
// only the notes its owner wrote, and the tutorials are read from the app.
func (a *App) readNotesFolder(dir string) {
	a.readNotesAsync(dir, a.afterIndex)
}

// notesDefaultDir returns the platform's default notes directory.
func (a *App) notesDefaultDir() string {
	if docs, err := mygo.App.Path(mygo.PathDocuments); err == nil {
		return notes.DefaultDir(docs)
	}
	return ""
}
