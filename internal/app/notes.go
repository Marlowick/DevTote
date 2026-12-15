package app

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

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
	Open       bool
	Query      string
	selected   int
	selectedAt int
	scroll     ui.ScrollState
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
	a.notesMu.RLock()
	ix, loadingDir := a.notes, a.noteReadDir
	a.notesMu.RUnlock()
	if ix != nil && sameDir(ix.Dir, dir) {
		// The folder named is the one already held: reading it again would
		// replace a fresh answer with an older one.
		return
	}
	if loadingDir != "" && sameDir(loadingDir, dir) {
		// The folder named is already being read.
		return
	}
	// The tutorials ship inside the app and are not written here: a folder
	// of one's own notes holds only one's own notes. Guides an earlier
	// release seeded are taken out, unless they were edited.
	if removed := notes.RemoveSamples(dir); removed > 0 {
		log.Printf("app: removed %d seeded sample notes from %s", removed, dir)
	}
	a.readNotesAsync(dir, func(ix *notes.Index) {
		a.afterIndex(ix)
		if a.notebook != nil {
			// The window knows where the notes are only now; give a
			// notebook opened while the window was starting its folder.
			a.prepareNotebook(a.notebook)
		}
	})
}

// notesFolderChosen returns the notes folder the person chose, empty when
// none was chosen yet: a first run, or a settings file without one.
func (a *App) notesFolderChosen() string {
	if a.opts.NotesDir != "" {
		return a.opts.NotesDir
	}
	if a.store != nil {
		if data := a.store.Data(); data.NotesDir != "" {
			return a.notesDirSetting(data)
		}
	}
	// A folder already loaded, as when tests or a restored index hold the
	// notes without a settings file behind them.
	a.notesMu.RLock()
	dir := ""
	if a.notes != nil {
		dir = a.notes.Dir
	}
	a.notesMu.RUnlock()
	return dir
}

// askForNotesFolder asks where notes should live, before anything reads a
// folder: the answer is kept in the settings, and the notes are read from it.
func (a *App) askForNotesFolder() { a.askForNotesFolderThen(nil) }

// askForNotesFolderThen asks for the folder, and runs then once one is
// chosen: the action that needed a folder is the answer's continuation, so
// that a first New Note opens its note rather than an empty notebook.
//
// A request while one is open joins it instead of opening a second dialog,
// and the action is kept once rather than queued per press.
func (a *App) askForNotesFolderThen(then func()) {
	if then != nil {
		a.afterNotesFolder = then
	}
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
			// Read at once, before anything else can clear it: a window
			// without a view runs the update here, not later.
			then := a.afterNotesFolder
			defer func() { a.afterNotesFolder = nil }()
			if err != nil {
				a.toastError(l10n.Tf("notes.chooseFolderFailed", map[string]any{"error": err.Error()}))
				return
			}
			if len(paths) == 0 || paths[0] == "" {
				// Cancelled: the notes stay unread, and the next attempt
				// asks again rather than reading a folder nobody chose. An
				// action that asked for a folder says so rather than
				// leaving the press silent; a search palette shows its own
				// prompt for choosing one.
				if then != nil {
					a.toast(l10n.T("notes.noFolderSet"))
				}
				return
			}
			// setNotesDir reads the folder, off the frame, and the action
			// that needed it runs once that read has landed: a note is
			// made in a folder whose notes are known, not beside a read
			// still running. What waits is registered first, so that it
			// runs even where the answer lands at once.
			if then != nil {
				a.afterRead(then)
			}
			a.setNotesDir(paths[0], true)
		})
	}()
}

// readNotesAsync reads dir off the frame, and calls then on the UI thread
// once it is indexed. A directory of thousands of notes takes longer than a
// frame to read, and reading it where the window draws would freeze the
// window until it is done; what it read before another read began is thrown
// away, so that a reindex while one runs leaves the newer answer.
func (a *App) readNotesAsync(dir string, then func(ix *notes.Index)) {
	a.noteReads++
	gen := a.noteReads
	a.notesMu.Lock()
	a.noteReadDir = dir
	a.notesMu.Unlock()
	parent := a.lifetime
	if parent == nil {
		// No window opened the app, as in a test: the read ends with
		// the call.
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	// The read before this one is told to stop: its answer would be older
	// than the one this read will give.
	if a.noteCancel != nil {
		a.noteCancel()
	}
	a.noteCancel = cancel
	a.beginNoteRead()
	go func() {
		if ctx.Err() != nil {
			// Stopped before it began, by the read that replaced it: no
			// answer is coming, and the one counting on it waits no more.
			a.reload(func() {
				if gen == a.noteReads {
					a.notesMu.Lock()
					a.noteReadDir = ""
					a.notesMu.Unlock()
				}
			})
			a.endNoteRead()
			return
		}
		ix, err := notes.LoadContext(ctx, dir)
		if ctx.Err() != nil {
			// Stopped, by the read that replaced it or by the window
			// closing: what it gathered is thrown away, and the read that
			// stopped it counts for itself.
			a.reload(func() {
				if gen == a.noteReads {
					a.noteReadDir = ""
				}
			})
			a.endNoteRead()
			return
		}
		if err != nil {
			log.Printf("app: reading notes in %s: %v", dir, err)
		}
		a.reload(func() {
			if gen != a.noteReads {
				// A newer read replaced this one, and has its own answer
				// on the way: this one's is thrown away.
				a.endNoteRead()
				return
			}
			a.notePaths = make(map[string]notes.Note, ix.Len())
			a.notesMu.Lock()
			a.noteReadDir = ""
			a.notesMu.Unlock()
			if then != nil {
				then(ix)
			}
			a.runPendingReads()
			// Ended last: a test waiting on the count sees everything the
			// answer did before it sees the read finished. A last breath
			// lets a goroutine that ran a test's own work leave before the
			// test reads what it changed.
			time.Sleep(reloadSettle)
			a.endNoteRead()
		})
	}()
}

// afterRead queues fn to run as the read of the notes folder lands, or at
// once when none is running.
func (a *App) afterRead(fn func()) {
	a.readsMu.Lock()
	a.pendingReads = append(a.pendingReads, fn)
	a.readsMu.Unlock()
}

// runPendingReads runs what waited for the notes, in the order it waited.
func (a *App) runPendingReads() {
	a.readsMu.Lock()
	pending := a.pendingReads
	a.pendingReads = nil
	a.readsMu.Unlock()
	for _, fn := range pending {
		fn()
	}
}

// reindex reads the notes directory again, as after adding a file outside
// the app.
func (a *App) reindex() {
	dir := a.notesDir()
	a.readNotesAsync(dir, func(ix *notes.Index) {
		a.afterIndex(ix)
		a.toast(l10n.Tf("notes.reindexed", map[string]any{"folder": dir}))
	})
}

// refreshNotes reads the notes directory again without saying so: a save
// or a delete changes what links to what, and the footers and the palette
// follow.
func (a *App) refreshNotes() {
	if a.notes == nil {
		return
	}
	a.readNotesAsync(a.notesDir(), a.afterIndex)
}

// afterIndex takes a freshly read index: the tutorials are searched beside
// the notes, and what the palette lists is what the new index holds.
func (a *App) afterIndex(ix *notes.Index) {
	a.notesMu.Lock()
	a.notes = a.withGuides(ix)
	a.notesMu.Unlock()
	if a.noteSearch.Open {
		a.refreshNoteItems(a.noteSearch.Query)
	}
	a.draw()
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
	a.notesMu.RLock()
	dir := ""
	if a.notes != nil {
		dir = a.notes.Dir
	}
	a.notesMu.RUnlock()
	if dir != "" {
		return dir
	}
	return a.notesFolderChosen()
}

// notesLoadedFor reports whether the index for dir is loaded. Guides alone
// form an index with an empty directory, which is not a user notes folder.
func (a *App) notesLoadedFor(dir string) bool {
	if dir == "" {
		return false
	}
	a.notesMu.RLock()
	defer a.notesMu.RUnlock()
	return a.notes != nil && sameDir(a.notes.Dir, dir)
}

// newNote opens a note whose source is edited in the notebook. Saving it
// writes the file and shows the note as a card at the top.
//
// A first run has no notes folder yet. There is nowhere to write a note
// until one is chosen, so asking is the action, and making the note is what
// happens once the answer is a folder — not before, which would open an
// empty notebook and fail on a note with no folder to put it in.
func (a *App) newNote() {
	// A notebook may already exist from the built-in tutorials; that does
	// not mean the person has chosen a folder for their own notes.
	dir := a.notesFolderChosen()
	if dir == "" {
		a.askForNotesFolderThen(a.newNote)
		return
	}
	// The folder may be configured from the previous run while its index
	// is still being read. Wait for that read before the notebook asks for
	// a notes root, rather than failing with "no notes folder".
	if !a.notesLoadedFor(dir) {
		a.loadNotes()
		if !a.notesLoadedFor(dir) {
			a.afterRead(a.newNote)
			return
		}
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
	dir := a.notesFolderChosen()
	if dir == "" || !a.notesLoadedFor(dir) {
		a.loadNotes()
	}
	a.noteSearch.Open = true
	a.noteSearch.Query = ""
	a.noteSearch.selected = 0
	a.noteSearch.selectedAt = 0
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
		detail = plainNoteText(detail)
		if strings.HasPrefix(m.Path, "guide:") {
			detail = l10n.T("notes.guideBadge") + " · " + detail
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
	a.noteSearch.selectedAt = 0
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

	dir := a.notesFolderChosen()
	hasFolder := dir != ""
	loaded := hasFolder && a.notesLoadedFor(dir)
	chosen := -1
	components.TopPanel(c, &a.noteSearch.Open, 560, func(panel ui.Element) {
		panel.Padding(12).Label(label)
		if !hasFolder {
			ui.Column(c.Key("notes-no-folder")).FillWidth().Gap(8).Padding(4).Children(func() {
				ui.Text(c, l10n.T("notes.noFolderTitle")).FontWeight(600)
				ui.Text(c, l10n.T("notes.noFolderBody")).FontSize(uitheme.TextSmall).TextColor(t.TextMuted)
				if ui.PrimaryButton(c.Key("notes-choose-folder"), l10n.T("notes.chooseFolder")).Clicked() {
					a.chooseNotesFolder()
				}
			})
			return
		}
		if !loaded {
			ui.Column(c.Key("notes-loading")).FillWidth().Gap(8).Padding(4, 8).Children(func() {
				ui.Text(c, l10n.T("notes.loading")).TextColor(t.TextMuted)
			})
			return
		}
		field := ui.TextInput(c, &a.noteSearch.Query).Label(label).Placeholder(placeholder).
			Radius(uitheme.RadiusSmall).Role(ui.RoleComboBox).AutoComplete(ui.AutoCompleteList).
			HasPopup(ui.PopupListBox).Expanded(true).AutoFocus()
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
		// Only a move of the keyboard choice pulls the list to it; the
		// wheel's position is the reader's and must stay where it was.
		if a.noteSearch.selected != a.noteSearch.selectedAt && count > 0 {
			a.noteSearch.selectedAt = a.noteSearch.selected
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
		ui.Text(c, l10n.T("notes.search.syntaxHint")).FontSize(uitheme.TextCaption).
			TextColor(t.TextMuted).Padding(4, 4, 0, 4)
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

var (
	markdownLink  = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	markdownEmph  = regexp.MustCompile(`\*\*|__|~~|\x60`)
	markdownStars = regexp.MustCompile(`(^|[^A-Za-z0-9])\*([^*]+)\*`)
)

// plainNoteText turns a note's Markdown excerpt into prose for the search
// palette, where raw `**`, backticks and link targets are noise.
func plainNoteText(s string) string {
	s = markdownLink.ReplaceAllString(s, `$1`)
	s = markdownEmph.ReplaceAllString(s, "")
	s = markdownStars.ReplaceAllString(s, `$1$2`)
	return strings.TrimSpace(s)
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
	nb.SetIndex(func() *notes.Index {
		// The index is replaced as the folder is read again, off the frame.
		a.notesMu.RLock()
		defer a.notesMu.RUnlock()
		return a.notes
	})
	nb.SetAfter(a.reload)
	nb.SetDelete(a.deleteNote)
	nb.SetSaved(a.refreshNotes)
	nb.SetLinkError(a.toastError)
	// A note draws a fenced diagram only once its reader allowed it: the
	// question is the note's, and the answer holds for its tab. A card read
	// from the notes folder is the person's own note, and asks nothing.
	nb.SetCardTrust(a.attachNoteCardTrust)
}

// attachNoteCardTrust gives a card the app's question about drawing its
// note's diagrams, and its answer, which holds for that card's note.
func (a *App) attachNoteCardTrust(e *notes.Editor) {
	e.SetTrustPrompt(func(ask func(bool), languages []string) {
		a.trustAsk = ask
		a.trustTab = nil
		a.trustLanguages = languages
	}, a.draw)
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
	nb.ToggleTop()
	a.draw()
}

// sameDir reports whether two folder names name the same directory.
func sameDir(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	return filepath.Clean(a) == filepath.Clean(b)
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
