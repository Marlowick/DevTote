package app

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/notes"
	"github.com/Marlowick/DevTote/internal/ui/components"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// Command IDs of the notes, beside the tools' own.
const (
	cmdNotesNew          = "notes.new"
	cmdNotesSearch       = "notes.search"
	cmdNotesReindex      = "notes.reindex"
	cmdNotesFolder       = "notes.folder"
	cmdNotesChooseFolder = "notes.chooseFolder"
	cmdNotesDelete       = "notes.delete"
)

// noteItemPrefix starts the ID of the palette item of a note, so that a
// choice can be told apart from a command.
const noteItemPrefix = "note:"

// noteSearchState is the notes' palette: its query, the item chosen, and
// where the results are scrolled. It is the app's own rather than the
// command palette's, because the notes are searched by tags, fields and
// expressions before the palette sees them.
type noteSearchState struct {
	Open     bool
	Query    string
	selected int
	scroll   ui.ScrollState
}

// loadNotes reads the notes directory into the index and prepares the
// palette's items. It runs when the notebook is first opened or searched, so
// that a session that never touches notes never touches the notes folder.
//
// A person who has chosen no folder yet is asked for one first: the notes go
// somewhere they chose, rather than into a folder the app picked for them.
func (a *App) loadNotes() {
	dir := a.notesFolderChosen()
	if dir == "" {
		a.askForNotesFolder()
		return
	}
	// The tutorials ship inside the app and are not written here: a folder
	// of one's own notes holds only one's own notes. Guides an earlier
	// release seeded are taken out, unless they were edited.
	if removed := notes.RemoveSamples(dir); removed > 0 {
		log.Printf("app: removed %d seeded sample notes from %s", removed, dir)
	}
	a.notes = a.readNotes(dir)
	if a.notebook != nil {
		// The window knows where the notes are only now; give a notebook
		// opened while the window was starting its folder.
		a.prepareNotebook(a.notebook)
	}
}

// notesFolderChosen returns the notes folder the person chose, empty when
// none was chosen yet: a first run, or a settings file without one.
func (a *App) notesFolderChosen() string {
	if a.opts.NotesDir != "" {
		return a.opts.NotesDir
	}
	if a.store == nil {
		return ""
	}
	return a.notesDirSetting(a.store.Data())
}

// askForNotesFolder asks where notes should live, before anything reads a
// folder: the answer is kept in the settings, and the notes are read from it.
func (a *App) askForNotesFolder() {
	if a.askingNotesFolder {
		return
	}
	a.askingNotesFolder = true
	suggest := a.notesDefaultDir()
	picker := a.openDialog
	if picker == nil {
		picker = mygo.Dialog.Open
	}
	win := a.win
	go func() {
		paths, err := picker(mygo.OpenDialogOptions{
			Parent:            win,
			Title:             l10n.T("notes.chooseFolder"),
			Message:           l10n.T("notes.chooseFolderFirst"),
			DefaultPath:       suggest,
			Directory:         true,
			CreateDirectories: true,
		})
		a.reload(func() {
			a.askingNotesFolder = false
			if err != nil {
				a.toastError(l10n.Tf("notes.chooseFolderFailed", map[string]any{"error": err.Error()}))
				return
			}
			if len(paths) == 0 || paths[0] == "" {
				// Cancelled: the notes stay unread, and the next attempt
				// asks again rather than reading a folder nobody chose.
				return
			}
			if a.setNotesDir(paths[0], true) {
				a.loadNotes()
			}
		})
	}()
}

// readNotes reads dir, and reports what went wrong without failing: a notes
// directory that cannot be read still leaves the app usable, with none.
func (a *App) readNotes(dir string) *notes.Index {
	ix, err := notes.Load(dir)
	if err != nil {
		log.Printf("app: reading notes in %s: %v", dir, err)
	}
	a.notePaths = make(map[string]notes.Note, ix.Len())
	return ix
}

// reindex reads the notes directory again, as after adding a file outside
// the app.
func (a *App) reindex() {
	dir := ""
	if a.notes != nil {
		dir = a.notes.Dir
	}
	a.notes = a.readNotes(dir)
	a.toast(l10n.Tf("notes.reindexed", map[string]any{"folder": dir}))
}

// refreshNotes reads the notes directory again without saying so: a save
// or a delete changes what links to what, and the footers and the palette
// follow.
func (a *App) refreshNotes() {
	if a.notes == nil {
		return
	}
	a.notes = a.readNotes(a.notes.Dir)
	if a.noteSearch.Open {
		a.refreshNoteItems(a.noteSearch.Query)
	}
}

// canDeleteNote reports whether the notebook is shown and holds a note to
// delete.
func (a *App) canDeleteNote() bool {
	nb := a.notebookTab()
	return nb != nil && nb.Len() > 0 && a.ws.Current() == workspace.Tab(nb)
}

// openElsewhere reports whether the note's file is open in a tab of its
// own, which could write the file again after the deletion.
func (a *App) openElsewhere(path string) bool {
	for _, tab := range a.ws.Tabs() {
		if saver, ok := tab.(workspace.Saver); ok && saver.Location() == path {
			return true
		}
	}
	return false
}

// deleteNote confirms deleting a note, naming the notes that link to it,
// and removes its file only after the user agrees. The card is taken out
// and the index read again once the file is gone.
func (a *App) deleteNote(req notes.DeleteRequest) {
	nb := a.notebookTab()
	if nb == nil {
		return
	}
	detail := l10n.T("notes.deleteDetail")
	if len(req.Referrers) > 0 {
		names := make([]string, len(req.Referrers))
		for i, ref := range req.Referrers {
			names[i] = ref.Title
		}
		detail += "\n\n" + l10n.Tf("notes.deleteReferenced", map[string]any{"notes": strings.Join(names, ", ")})
	}
	if req.Dirty {
		detail += "\n\n" + l10n.T("notes.deleteUnsaved")
	}
	if a.openElsewhere(req.Note.Path) {
		detail += "\n\n" + l10n.T("notes.deleteOpenTab")
	}
	win := a.win
	// No save may run while the confirmation is open: if the window is
	// closed or the note is saved by another flow, the file must not come
	// back after the removal.
	req.Begin()
	go func() {
		result, err := a.message(mygo.MessageOptions{
			Parent:             win,
			Type:               mygo.MessageWarning,
			Title:              l10n.Tf("notes.deleteTitle", map[string]any{"title": req.Note.Title}),
			Message:            l10n.Tf("notes.deleteMessage", map[string]any{"title": req.Note.Title}),
			Detail:             detail,
			Buttons:            []string{l10n.T("action.cancel"), l10n.T("action.delete")},
			DefaultButton:      0,
			CancelButton:       0,
			DestructiveButtons: []int{1},
		})
		a.reload(func() {
			defer func() {
				if a.deleteDone != nil {
					a.deleteDone()
				}
			}()
			if err != nil || result.Button != 1 {
				req.Cancel()
				return
			}
			remove := os.Remove
			if a.removeFile != nil {
				remove = a.removeFile
			}
			if err := remove(req.Note.Path); err != nil && !os.IsNotExist(err) {
				// The file stayed, and so does the card and its unsaved
				// text: saving works again once the dialog is gone.
				req.Cancel()
				a.toastError(l10n.Tf("notes.deleteFailed", map[string]any{"error": err.Error()}))
				return
			}
			a.refreshNotes()
			nb.RemoveNote(req.Note.Path)
			a.toast(l10n.Tf("notes.deleted", map[string]any{"title": req.Note.Title}))
			a.draw()
		})
	}()
}

// notesDir returns the directory the notes live in.
func (a *App) notesDir() string {
	if a.notes != nil {
		return a.notes.Dir
	}
	return a.opts.NotesDir
}

// newNote opens a note whose source is edited in the notebook. Saving it
// writes the file and shows the note as a card at the top.
func (a *App) newNote() {
	if a.notes == nil {
		a.loadNotes()
	}
	nb := a.notebookTab()
	if nb == nil {
		tab, err := a.ws.Open(notebookTool)
		if err != nil {
			a.toastError(l10n.Tf("notes.newFailed", map[string]any{"error": err.Error()}))
			return
		}
		nb, _ = tab.(*notes.Notebook)
		if nb == nil {
			return
		}
		a.prepareNotebook(nb)
		a.notebook = nb
	}
	if _, err := nb.NewNote(); err != nil {
		a.toastError(l10n.Tf("notes.newFailed", map[string]any{"error": err.Error()}))
		return
	}
	if i := a.ws.IndexOf(nb); i >= 0 {
		a.ws.SetActive(i)
	}
	a.draw()
}

// notesActive reports whether the notebook is the tab shown.
func (a *App) notesActive() bool {
	_, ok := a.ws.Current().(*notes.Notebook)
	return ok
}

// openNotesSearch opens the palette that searches the notes, over the
// command palette.
func (a *App) openNotesSearch() {
	if a.notes == nil {
		a.loadNotes()
	}
	a.noteSearch.Open = true
	a.noteSearch.Query = ""
	a.noteSearch.selected = 0
	a.noteSearch.scroll.X, a.noteSearch.scroll.Y = 0, 0
	a.lastNoteQuery = ""
	a.refreshNoteItems("")
}

// refreshNoteItems fills the search palette with what query matches.
func (a *App) refreshNoteItems(query string) {
	if a.notes == nil {
		a.noteItems = nil
		a.noteSearch.selected = 0
		return
	}
	if a.notePaths == nil {
		a.notePaths = make(map[string]notes.Note)
	}
	matches := a.notes.Search(query)
	items := make([]command.Item, 0, len(matches))
	for _, m := range matches {
		id := noteItemPrefix + m.Path
		a.notePaths[id] = m.Note
		detail := m.Detail
		if detail == "" {
			detail = m.Snippet()
		}
		items = append(items, command.Item{
			ID:    id,
			Title: m.Title,
			// The file's name is the second line when the text has
			// nothing better to show: it is what the user knows the note
			// by when its title is the same as another's.
			Detail: detail,
		})
	}
	a.noteItems = items
	a.noteSearch.selected = 0
	a.noteSearch.scroll.Y = 0
}

// notesSearchView builds the notes palette, searches what its query says,
// and appends the note chosen to the notebook.
func (a *App) notesSearchView(c *ui.Context) {
	if a.noteSearch.Query != a.lastNoteQuery {
		a.lastNoteQuery = a.noteSearch.Query
		a.refreshNoteItems(a.noteSearch.Query)
	}
	t := c.Theme()
	label := l10n.T("notes.search.label")
	placeholder := l10n.T("notes.search.placeholder")
	empty := l10n.T("notes.search.empty")
	const rowHeight, viewHeight = float32(48), float32(320)
	count := len(a.noteItems)

	chosen := -1
	components.TopPanel(c, &a.noteSearch.Open, 560, func(panel ui.Element) {
		panel.Padding(12).Label(label)
		field := ui.TextInput(c, &a.noteSearch.Query).Label(label).Placeholder(placeholder).
			Radius(uitheme.RadiusSmall).Role(ui.RoleComboBox).AutoComplete(ui.AutoCompleteList).HasPopup(ui.PopupListBox).Expanded(true)
		switch {
		case field.Shortcut(0, ui.KeyDown):
			if a.noteSearch.selected < count-1 {
				a.noteSearch.selected++
			}
		case field.Shortcut(0, ui.KeyUp):
			if a.noteSearch.selected > 0 {
				a.noteSearch.selected--
			}
		case field.Shortcut(0, ui.KeyPageDown):
			a.noteSearch.selected = min(a.noteSearch.selected+8, max(count-1, 0))
		case field.Shortcut(0, ui.KeyPageUp):
			a.noteSearch.selected = max(a.noteSearch.selected-8, 0)
		}
		if a.noteSearch.selected >= count {
			a.noteSearch.selected = max(count-1, 0)
		}
		// The list is as tall as its notes, up to the palette's maximum:
		// two notes should not leave a page of blank surface under them.
		listHeight := min(float32(count)*rowHeight, viewHeight)
		if count > 0 {
			top := float32(a.noteSearch.selected) * rowHeight
			if a.noteSearch.scroll.Y > top {
				a.noteSearch.scroll.Y = top
			}
			if a.noteSearch.scroll.Y+listHeight < top+rowHeight {
				a.noteSearch.scroll.Y = top + rowHeight - listHeight
			}
		}
		list := ui.Scroll(c).TrackScroll(&a.noteSearch.scroll).Height(listHeight).
			MinHeight(0).Shrink(1).Role(ui.RoleListBox).Label(label)
		field.Controls(list)
		if count == 0 {
			ui.Column(c).Grow(1).Padding(16).Gap(4).Children(func() {
				ui.Text(c, empty).TextColor(t.TextMuted)
			})
			return
		}
		list.Children(func() {
			for i, item := range a.noteItems {
				chosenNow := i == a.noteSearch.selected
				row := ui.Row(c.Key(item.ID)).Height(rowHeight).MinHeight(rowHeight).Shrink(0).Gap(12).
					Padding(5, 10).AlignItems(ui.Center).Role(ui.RoleOption).
					Label(item.Title).Description(item.Detail).Checked(chosenNow).
					AccessSelected(chosenNow).PositionInSet(i+1, count).KeepFocus().
					Radius(uitheme.RadiusMedium)
				if chosenNow {
					row.Background(uitheme.SecondaryContainer(t)).TextColor(uitheme.OnSecondaryContainer(t))
				} else if row.Hovered() {
					row.Background(uitheme.SurfaceHigh(t))
				}
				row.Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Children(func() {
						ui.Text(c, item.Title).FontWeight(500).SingleLine()
						if item.Detail != "" {
							detail := ui.Text(c, item.Detail).FontSize(12).SingleLine()
							if !chosenNow {
								detail.TextColor(t.TextMuted)
							}
						}
					})
				})
				if row.Clicked() {
					chosen = i
				}
			}
		})
		if field.Submitted() && count > 0 {
			chosen = a.noteSearch.selected
		}
	})
	if chosen < 0 || chosen >= len(a.noteItems) {
		return
	}
	note, ok := a.notePaths[a.noteItems[chosen].ID]
	if !ok {
		return
	}
	a.noteSearch.Open = false
	a.showNote(note)
}

// showNote appends note to the notebook, opening the notebook when it is not
// open yet, or brings it into view when it is already there.
func (a *App) showNote(note notes.Note) {
	nb := a.notebookTab()
	if nb == nil {
		tab, err := a.ws.Open(notebookTool)
		if err != nil {
			log.Printf("app: open notebook: %v", err)
			return
		}
		nb, _ = tab.(*notes.Notebook)
		if nb == nil {
			return
		}
		a.prepareNotebook(nb)
		a.notebook = nb
	}
	nb.Append(note)
	// The notebook is shown, wherever it was in the tab bar.
	if i := a.ws.IndexOf(nb); i >= 0 {
		a.ws.SetActive(i)
	}
	a.draw()
}

// prepareNotebook gives a notebook the app's index, frames, dialogs and
// deletion flow, whether the palette opened it or the Notes tool did.
func (a *App) prepareNotebook(nb *notes.Notebook) {
	nb.SetReload(a.reload)
	nb.SetIndex(func() *notes.Index { return a.notes })
	nb.SetAfter(a.reload)
	nb.SetDelete(a.deleteNote)
	nb.SetSaved(a.refreshNotes)
}

// notebookTab returns the notebook the app opened, nil when none is open.
// It forgets one that was closed in the tab bar.
func (a *App) notebookTab() *notes.Notebook {
	if a.notebook != nil {
		if a.ws.IndexOf(a.notebook) >= 0 {
			return a.notebook
		}
		a.notebook = nil
	}
	// A notebook may already be open without being the remembered one, as
	// after a tab opened from another path: find it before making another.
	for _, tab := range a.ws.Tabs() {
		if nb, ok := tab.(*notes.Notebook); ok {
			a.notebook = nb
			return nb
		}
	}
	return nil
}

// saveNotebook writes every note the notebook changed.
func (a *App) saveNotebook() {
	nb := a.notebookTab()
	if nb == nil {
		return
	}
	for _, e := range nb.Editors() {
		var err error
		if e.IsNew() {
			err = e.SaveNew()
		} else {
			err = e.Save()
		}
		if err != nil {
			a.toastError(l10n.Tf("file.saveFailed", map[string]any{"error": err.Error()}))
		}
	}
	a.refreshNotes()
	nb.FinishNewNotes()
	a.draw()
}

// toggleShownNote switches the note at the top of the notebook between
// rendered and source, when the notebook is the tab shown. Each note's own
// Edit button toggles it too.
func (a *App) toggleShownNote() {
	nb := a.notebookTab()
	if nb == nil || a.ws.Current() != workspace.Tab(nb) {
		return
	}
	if editors := nb.Editors(); len(editors) > 0 {
		editors[0].Toggle()
		a.draw()
	}
}

// openNotesFolder shows the notes directory in the file manager.
func (a *App) openNotesFolder() {
	dir := a.notesDir()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		a.toastError(l10n.Tf("notes.noFolder", map[string]any{"error": err.Error()}))
		return
	}
	if err := mygo.Shell.OpenPath(dir); err != nil {
		a.toastError(l10n.Tf("notes.cannotOpen", map[string]any{"folder": filepath.Base(dir), "error": err.Error()}))
	}
}
