package notes

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/Marlowick/DevTote/internal/workspace"
)

// Notebook is the tab that collects the notes chosen from the command
// palette, as a card each: each one is appended below the ones before it,
// so that a search leaves a trail to read rather than a tab per note.
//
// It is the only tab of its kind: the app opens it the first time a note is
// chosen, and appends to it after that.
type Notebook struct {
	id  workspace.TabID
	dir string
	// bindings are the note editors' key bindings, which the app gives
	// without the keys it owns on the window.
	bindings []editor.Binding

	// mu guards the editors, which the app appends to from the UI thread
	// and the tests read from theirs.
	mu      sync.Mutex
	editors []*Editor

	// reload asks the window for a frame, once a note was appended.
	reload func(func())
	// onDelete asks the app to confirm and delete a note; the notebook
	// sets it, and the app calls RemoveNote once the note is gone.
	onDelete func(DeleteRequest)
	// onSaved runs after a card writes its note, so that the app reads the
	// notes again and the backlinks follow what was written.
	onSaved func()
	// onLinkError reports a note-link failure to the shell, which shows it
	// where the reader will see it even when the card header is offscreen.
	onLinkError func(string)
	// cardTrust wires a card's diagram question to the app.
	cardTrust func(e *Editor)
	// indexFn finds the notes of the folder, for the links between them;
	// nil until the app gives it one.
	indexFn func() *Index
	// builtinImage returns a picture the program carries, by its relative
	// path, which a guide links to.
	builtinImage func(string) ([]byte, bool)

	// revealAt is the card to bring to the top of the notebook once the
	// frame that builds it has, -1 for none.
	revealAt int
	// scrolledTo is the card scrolled to, -1 for none. It pins the place
	// until a frame builds that was not scrolled: a frame builds in
	// several passes, and the boxes of the passes that follow a scroll are
	// still those of before it, so recomputing the place from them would
	// undo the scroll the user just asked for.
	scrolledTo int
	// after runs work on the UI thread once a dialog answered elsewhere
	// closes, as the window's Update.
	after func(func())

	// top is the card the reader is in: the last whose top went above the
	// top of the notebook. It is what the navigation names the place of.
	top int
	// cardTops is where each card sat in the window last frame, by index,
	// which is how top is worked out.
	cardTops map[int]ui.Rect
	// viewTop is the window's y where the notebook's first card starts
	// showing, as last frame laid it out.
	viewTop float32
	// topSlack is how far below viewTop a card may start and still be the
	// one being read: the notebook's padding, and the rounding of a scroll.
	topSlack float32
	// scroll is how far the cards are scrolled: the notebook scrolls them,
	// and a card asked for is brought to the top by moving this.
	scroll ui.ScrollState
}

// NewNotebook returns the notebook of the notes in dir, with the editor
// bindings the app gives it.
func NewNotebook(id workspace.TabID, dir string, bindings []editor.Binding) *Notebook {
	return &Notebook{
		id:         id,
		dir:        dir,
		bindings:   bindings,
		revealAt:   -1,
		scrolledTo: -1,
		top:        -1,
		topSlack:   16,
		cardTops:   make(map[int]ui.Rect),
	}
}

// SetReload gives the notebook the way to ask its window for a frame.
func (n *Notebook) SetReload(fn func(func())) { n.reload = fn }

// SetIndex gives the notebook the notes of the folder, which a link to
// another note is followed with.
func (n *Notebook) SetIndex(fn func() *Index) {
	n.indexFn = fn
	if n.dir == "" && fn != nil {
		if ix := fn(); ix != nil {
			n.dir = ix.Dir
		}
	}
}

// SetDelete gives the notebook the app's deletion flow, which confirms
// with the user and removes the file.
func (n *Notebook) SetDelete(fn func(DeleteRequest)) { n.onDelete = fn }

// loadedFromFolder reports whether path is a note of the folder the notebook
// reads, rather than a tutorial shown beside them.
func (n *Notebook) loadedFromFolder(path string) bool {
	dir := n.notesDir()
	if dir == "" || path == "" {
		return false
	}
	return filepath.Dir(filepath.Clean(path)) != "" && strings.HasPrefix(filepath.Clean(path), filepath.Clean(dir)+string(filepath.Separator))
}

// SetCardTrust gives every card the way to ask whether its note's fenced
// diagrams may be drawn, and the way to say the answer changed.
func (n *Notebook) SetCardTrust(set func(e *Editor)) { n.cardTrust = set }

// SetSaved gives the notebook what to run after a card writes its note.
func (n *Notebook) SetSaved(fn func()) { n.onSaved = fn }

// SetLinkError gives the notebook the way to report a failed note link, so
// the shell can show the reason even when the card is scrolled past its
// header.
func (n *Notebook) SetLinkError(fn func(string)) { n.onLinkError = fn }

// saved tells the app that a note was written.
func (n *Notebook) saved() {
	if n.onSaved != nil {
		n.onSaved()
	}
}

// DeleteRequest is one note to delete, with what the confirmation needs to
// say: whether it has unsaved changes, and the notes linking to it.
type DeleteRequest struct {
	Note      Note
	Dirty     bool
	Referrers []Note
	// begin and cancel stop and resume the note's saves while the app
	// confirms, so a save racing the confirmation cannot put the file
	// back after it is removed.
	begin  func()
	cancel func()
}

// Begin stops the note's saves while the deletion is confirmed.
func (r DeleteRequest) Begin() {
	if r.begin != nil {
		r.begin()
	}
}

// Cancel lets the note's saves through again: the user said no, or the
// file could not be removed.
func (r DeleteRequest) Cancel() {
	if r.cancel != nil {
		r.cancel()
	}
}

// notesDir returns the folder the notes live in: the one the notebook was
// made with, or the index's, which the app gives it once the window knows
// where the user's documents are.
func (n *Notebook) notesDir() string {
	if n.dir != "" {
		return n.dir
	}
	if n.indexFn != nil {
		if ix := n.indexFn(); ix != nil {
			return ix.Dir
		}
	}
	return ""
}

// Dir returns the folder the notebook is reading, empty before one is known.
func (n *Notebook) Dir() string { return n.notesDir() }

// SetNotesDir points the notebook at another folder. It resets the cards:
// they are a reading trail of the old folder, not files to write into the
// new one. Existing files are never moved, and a note that was not saved
// stays in the old folder rather than following the switch. A folder already
// in use is left alone, so reloading unchanged settings keeps the cards and
// their unsaved edits.
func (n *Notebook) SetNotesDir(dir string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	current := n.dir
	if current == "" && n.indexFn != nil {
		if ix := n.indexFn(); ix != nil {
			current = ix.Dir
		}
	}
	if current != "" && dir != "" && filepath.Clean(current) == filepath.Clean(dir) {
		n.dir = dir
		return
	}
	n.dir = dir
	n.editors = nil
	n.revealAt, n.scrolledTo, n.top = -1, -1, -1
	n.cardTops = make(map[int]ui.Rect)
	n.scroll.X, n.scroll.Y = 0, 0
}

// SetAfter gives the notebook the way to run work on the UI thread once a
// dialog the notes opened is answered.
func (n *Notebook) SetAfter(fn func(func())) {
	for _, e := range n.Editors() {
		e.SetAfter(fn)
	}
	n.after = fn
}

// ID implements workspace.Tab.
func (n *Notebook) ID() workspace.TabID { return n.id }

// Title implements workspace.Tab.
func (n *Notebook) Title() string {
	if k := n.Len(); k > 0 {
		return l10n.Tf("notes.withCount", map[string]any{"count": k})
	}
	return l10n.T("notes.search.label")
}

// Kind implements workspace.Tab.
func (n *Notebook) Kind() workspace.Kind { return workspace.KindNotebook }

// Len returns how many notes the notebook holds.
func (n *Notebook) Len() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.editors)
}

// Editors returns the notes, in the order they were appended.
func (n *Notebook) Editors() []*Editor {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]*Editor(nil), n.editors...)
}

// Has reports whether the note at path is already in the notebook.
func (n *Notebook) Has(path string) bool { return n.index(path) >= 0 }

// SetBuiltinImage gives the notebook's cards the pictures the program
// carries, so that a guide it shows reads its mark without a file beside it.
func (n *Notebook) SetBuiltinImage(fn func(string) ([]byte, bool)) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.builtinImage = fn
	for _, e := range n.editors {
		e.SetBuiltinImage(fn)
	}
}

// Append adds note at the end of the notebook and reports its index. A note
// already there is not added again: Append reports where it is, so that
// choosing it twice brings it into view instead of duplicating it.
func (n *Notebook) Append(note Note) (index int, added bool) {
	if i := n.index(note.Path); i >= 0 {
		n.reveal(i)
		return i, false
	}
	n.mu.Lock()
	e := newCardEditor(n, note)
	n.editors = append(n.editors, e)
	i := len(n.editors) - 1
	n.mu.Unlock()
	n.reveal(i)
	return i, true
}

// AppendNotes appends notes that come from the program rather than the
// folder — the guides — without revealing each one: they are shown in the
// order given, and the notebook scrolls nowhere.
func (n *Notebook) AppendNotes(notes []Note) {
	if len(notes) == 0 {
		return
	}
	n.mu.Lock()
	for _, note := range notes {
		if n.indexLocked(note.Path) >= 0 {
			continue
		}
		n.editors = append(n.editors, newCardEditor(n, note))
	}
	last := len(n.editors) - 1
	n.mu.Unlock()
	if last >= 0 {
		n.reveal(last)
	}
}

// indexLocked returns the place of the note at path, with mu held.
func (n *Notebook) indexLocked(path string) int {
	for i, e := range n.editors {
		if e.Path() == path {
			return i
		}
	}
	return -1
}

// newCardEditor makes the editor of a card, wired to the notebook.
func newCardEditor(n *Notebook, note Note) *Editor {
	e := NewEditor(note, n.bindings)
	e.SetAttachmentRoot(n.notesDir)
	if n.builtinImage != nil {
		e.SetBuiltinImage(n.builtinImage)
	}
	// A card read from the notes folder is the person's own note: its
	// diagrams draw without asking, since the words are theirs.
	if n.loadedFromFolder(note.Path) {
		e.MarkOwnNote()
	}
	if n.cardTrust != nil {
		n.cardTrust(e)
	}
	e.SetMeta(func(c *ui.Context) { n.metaView(c, e) })
	e.SetDelete(func() { n.deleteEditor(e) })
	e.onNote = n.followNote
	e.SetClose(func() { n.closeCard(e) })
	e.onDone = func() { n.doneEditing(e) }
	e.SetReveal(func() {
		if i := n.index(e.Path()); i >= 0 {
			n.reveal(i)
		}
	})
	if n.after != nil {
		e.SetAfter(n.after)
	}
	return e
}

// followNote shows the note a link named, appending it to the notebook when
// it is not there, and brings that card to the top so the link's target is
// read from its start. A failure returns the reason and is reported to the
// shell, so the click is never silently ignored.
func (n *Notebook) followNote(file, anchor string) error {
	err := n.openNoteLink(file, anchor)
	if err != nil && n.onLinkError != nil {
		n.onLinkError(err.Error())
	}
	return err
}

// openNoteLink resolves and opens the target of a note: link.
func (n *Notebook) openNoteLink(file, anchor string) error {
	display := file
	if unescaped, err := url.PathUnescape(file); err == nil {
		display = unescaped
	}
	display = filepath.ToSlash(display)
	if n.indexFn == nil {
		return errors.New(l10n.T("notes.linkUnavailable"))
	}
	ix := n.indexFn()
	if ix == nil {
		return errors.New(l10n.T("notes.linkUnavailable"))
	}
	path, heading := ResolveNote(ix.Dir, "", file)
	if anchor != "" {
		heading = anchor
	}
	if path == "" {
		return errors.New(l10n.Tf("notes.linkInvalid", map[string]any{"target": display}))
	}
	var note Note
	found := false
	if ix.Dir != "" {
		if got, ok := ix.Find(path); ok {
			note, found = got, true
		} else {
			// A note added since the index was read, as an outside editor
			// just saved it: look for it on disk once.
			got, err := readNote(path)
			if err == nil {
				note, found = got, true
			} else if !os.IsNotExist(err) {
				return errors.New(l10n.Tf("notes.linkReadFailed", map[string]any{
					"target": display, "error": err.Error(),
				}))
			}
		}
	}
	if !found {
		// Built-in guides live in the notebook under guide:<name>, not on
		// disk; a link from one guide to another resolves to that card.
		if guidePath, _ := ResolveNote("", "", file); guidePath != "" {
			guideKey := "guide:" + filepath.ToSlash(guidePath)
			if got, ok := ix.Find(guideKey); ok {
				note, found = got, true
			} else if i := n.index(guideKey); i >= 0 {
				if editors := n.Editors(); i < len(editors) {
					editors[i].Show(heading)
				}
				n.reveal(i)
				return nil
			}
		}
	}
	if !found {
		if ix.Dir == "" {
			return errors.New(l10n.T("notes.linkNoFolder"))
		}
		return errors.New(l10n.Tf("notes.linkMissing", map[string]any{"target": display}))
	}
	i, _ := n.Append(note)
	if editors := n.Editors(); i >= 0 && i < len(editors) {
		editors[i].Show(heading)
	}
	n.reveal(i)
	return nil
}

// closeCard takes an editor's card out of the notebook. It writes the note
// first when it has unsaved changes, so that closing a card loses nothing;
// a save that fails leaves the card where it is. The note's file is never
// deleted.
func (n *Notebook) closeCard(e *Editor) {
	if e.IsNew() {
		if err := e.SaveNew(); err != nil {
			return
		}
		e.setNew(false)
		n.saved()
	} else if e.Dirty() {
		if err := e.Save(); err != nil {
			return
		}
		n.saved()
	}
	i := n.index(e.Path())
	if i < 0 {
		return
	}
	n.Remove(i)
	n.request()
}

// ErrNoNotesFolder is what NewNote reports when the notes folder is not
// known yet.
var ErrNoNotesFolder = errors.New("notes: no notes folder")

// NewNote appends a note whose file is not written yet, and opens its
// source: its starter text is saved when the edit is done, which writes the
// file and finishes the note. A note already being edited is put back to
// preview, since the notebook edits one at a time.
func (n *Notebook) NewNote() (*Editor, error) {
	root := n.notesDir()
	if root == "" {
		return nil, ErrNoNotesFolder
	}
	for _, e := range n.Editors() {
		if !e.Preview() {
			e.Toggle()
		}
	}
	title := l10n.T("workspace.untitled")
	path := filepath.Join(root, title+".md")
	for i := 2; ; i++ {
		_, err := os.Stat(path)
		if os.IsNotExist(err) {
			break
		}
		if err != nil {
			return nil, err
		}
		path = filepath.Join(root, fmt.Sprintf("%s %d.md", title, i))
	}
	note := Note{Path: path, Title: title}
	i, _ := n.Append(note)
	editors := n.Editors()
	if i < 0 || i >= len(editors) {
		return nil, errors.New("notes: the new note was not appended")
	}
	e := editors[i]
	e.SetText("# " + title + "\n\n")
	e.setNew(true)
	e.Toggle()
	n.reveal(i)
	n.request()
	return e, nil
}

// doneEditing finishes a note's source: a new note is written and then
// shown as a card; an existing one is simply shown rendered again.
func (n *Notebook) doneEditing(e *Editor) {
	if e.IsNew() {
		if err := e.SaveNew(); err != nil {
			e.err = err
			n.request()
			return
		}
		e.setNew(false)
		n.saved()
	}
	if !e.Preview() {
		e.Toggle()
	}
	if i := n.index(e.Path()); i >= 0 {
		n.reveal(i)
	}
	n.request()
}

// FinishNewNotes shows the notes made by New note that have just been
// saved: their edits are done and their cards are brought into view.
func (n *Notebook) FinishNewNotes() {
	editors := n.Editors()
	for i, e := range editors {
		if !e.IsNew() || e.Dirty() {
			continue
		}
		e.setNew(false)
		if !e.Preview() {
			e.Toggle()
		}
		n.reveal(i)
	}
	n.request()
}

// ToggleTop switches the note the reader is in between rendered and its
// source, rather than a fixed card of the list.
func (n *Notebook) ToggleTop() {
	i := n.Top()
	editors := n.Editors()
	if i >= 0 && i < len(editors) {
		editors[i].Toggle()
	}
}

// DeleteTop asks the app to delete the note the reader is in, when the
// notebook holds one.
func (n *Notebook) DeleteTop() {
	if e := n.topEditor(); e != nil {
		n.deleteEditor(e)
	}
}

// deleteEditor builds the request the app confirms: the note's current
// state, and the notes whose links open it.
func (n *Notebook) deleteEditor(e *Editor) {
	if e == nil || n.onDelete == nil {
		return
	}
	req := DeleteRequest{
		Note:   e.Note(),
		Dirty:  e.Dirty(),
		begin:  e.beginDelete,
		cancel: e.cancelDelete,
	}
	if n.indexFn != nil {
		if ix := n.indexFn(); ix != nil {
			req.Referrers = ix.Referrers(req.Note.Path)
		}
	}
	n.onDelete(req)
}

// RemoveNote takes the note at path out of the notebook, after its file
// was deleted. It reports whether the note was there.
func (n *Notebook) RemoveNote(path string) bool {
	i := n.index(path)
	if i < 0 {
		return false
	}
	n.Remove(i)
	n.request()
	return true
}

// Remove takes the note at index i out of the notebook, asking the editor
// nothing: the caller decides what to do with unsaved changes.
func (n *Notebook) Remove(i int) {
	n.mu.Lock()
	if i < 0 || i >= len(n.editors) {
		n.mu.Unlock()
		return
	}
	e := n.editors[i]
	n.editors = append(n.editors[:i], n.editors[i+1:]...)
	n.mu.Unlock()
	e.close()
}

// index returns where the note at path is, -1 when it is not there.
func (n *Notebook) index(path string) int {
	n.mu.Lock()
	defer n.mu.Unlock()
	for i, e := range n.editors {
		if e.Path() == path {
			return i
		}
	}
	return -1
}

// reveal brings the card at index i to the top of the notebook, once the
// frame that builds it has run.
func (n *Notebook) reveal(i int) {
	n.mu.Lock()
	n.revealAt = i
	n.mu.Unlock()
	n.request()
}

// request asks the window for a frame, through the app that made the
// notebook.
func (n *Notebook) request() {
	if n.reload != nil {
		n.reload(func() {})
	}
}

// View builds the notebook: a card per note, one under the other, and an
// invitation when it holds none yet. A card is closed on its own, without
// touching the note's file.
func (n *Notebook) View(c *ui.Context) {
	t := c.Theme()
	editors := n.Editors()
	revealAt := n.takeReveal()
	// A note being edited takes the tab: its source and its rendering side
	// by side, with no list and no headings beside them, which are room the
	// note reads better with.
	if focused := n.editing(); focused != nil {
		ui.Row(c.Key("notebook-root")).Grow(1).FillWidth().MinHeight(0).
			AlignItems(ui.Stretch).Children(func() {
			focused.viewFocused(c)
		})
		return
	}
	ui.Row(c.Key("notebook-root")).Grow(1).FillWidth().MinHeight(0).
		AlignItems(ui.Stretch).Children(func() {
		n.sideBar(c, editors)
		n.scrollView(c, t, editors, revealAt)
	})
}

// scrollView builds the cards, inside the one scroll container the notebook
// scrolls.
func (n *Notebook) scrollView(c *ui.Context, t *ui.Theme, editors []*Editor, revealAt int) {
	scroll := ui.Scroll(c.Key("notebook")).Grow(1).FillWidth().Clip().
		TrackScroll(&n.scroll)
	if r := scroll.Bounds(); r.H > 0 {
		n.viewTop = r.Y
	}
	// A card was asked for: scroll so that its top meets the notebook's.
	// Its box is that of the frame before, so the scroll lands a little
	// short; the frame that follows corrects what is left, which is why
	// the request lasts two frames.
	if revealAt >= 0 {
		if r, ok := n.cardRect(revealAt); ok {
			n.scroll.Y += r.Y - n.viewTop
			n.doneReveal(revealAt)
		}
	}
	scroll.Children(func() {
		ui.Column(c.Key("notes")).FillWidth().Padding(16).Gap(16).Children(func() {
			if len(editors) == 0 {
				ui.Column(c.Key("empty")).FillWidth().Padding(40, 24).Center().Gap(8).Children(func() {
					ui.Text(c, l10n.T("notes.empty.title")).FontSize(theme.TextTitle).Bold()
					ui.Text(c, l10n.T("notes.empty.body")).
						FontSize(theme.TextSmall).TextColor(t.TextMuted)
				})
				return
			}
			for i, e := range editors {
				card(c, t, i, n, func() { e.viewCard(c) })
			}
		})
	})
	n.trackTop()
}

// sideBar builds the notebook's navigation, down the left: one tree of the
// notes it holds and the headings under each. It follows GitHub's side
// navigation: a subtle canvas, compact rows, and an accent-subtle selection.
func (n *Notebook) sideBar(c *ui.Context, editors []*Editor) {
	if len(editors) == 0 {
		return
	}
	t := c.Theme()
	top := n.topEditor()
	ui.Column(c.Key("sidebar")).Shrink(0).Width(256).FillHeight().
		Background(theme.Navigation(t)).
		BorderWidth(0, 1, 0, 0).BorderColor(theme.OutlineVariant(t)).Children(func() {
		ui.Scroll(c.Key("sidebar-scroll")).Grow(1).FillWidth().Clip().Children(func() {
			ui.Column(c.Key("sidebar-body")).FillWidth().Padding(16, 12, 16, 12).Gap(2).Children(func() {
				for i, e := range editors {
					n.sideNote(c, i, e, e == top)
				}
			})
		})
	})
}

// sideItem is one row of the notebook's contents: a note, or one of its
// headings.
type sideItem struct {
	key     string
	level   int    // how deep a heading nests, from 1
	mark    string // the twisty of a note's title, empty for a heading
	text    string
	open    bool // a note showing the headings under it
	current bool // where the reader is
	note    bool // a note's title rather than one of its headings
	first   bool // the first note, with no note above to part from
	onClick func()
}

// sideNote builds note i of the tree: its title at the first level, and
// when it is the one being read, its headings under it.
func (n *Notebook) sideNote(c *ui.Context, i int, e *Editor, expanded bool) {
	// A note that opens its headings says so, as a tree's twisty does.
	mark := "▸"
	if expanded {
		mark = "▾"
	}
	n.sideRow(c, sideItem{
		key:     "note-" + strconv.Itoa(i),
		mark:    mark,
		text:    e.Title(),
		open:    expanded,
		current: expanded,
		note:    true,
		first:   i == 0,
		onClick: func() { n.reveal(i) },
	})
	if !expanded {
		return
	}
	section := e.Section()
	heads, base := sideHeadings(e)
	for j, h := range heads {
		// A heading is one level in from its note: the shallowest level it
		// shows nests directly under the title, and each level below nests
		// one more step in.
		n.sideRow(c, sideItem{
			key:     "h-" + strconv.Itoa(i) + "-" + strconv.Itoa(j),
			level:   h.Level - base + 1,
			text:    h.Text,
			current: h.Slug == section,
			onClick: func() {
				e.Show(h.Slug)
				e.Reveal()
				n.request()
			},
		})
	}
}

// sideHeadings returns the headings the contents show under a note, and the
// shallowest level among them, which reads as the first level under the
// title. A note's own title is not repeated under it, as a table of contents
// does not repeat the title of the document it opens.
func sideHeadings(e *Editor) ([]Heading, int) {
	heads := e.Outline()
	if len(heads) > 0 && heads[0].Level == 1 &&
		strings.EqualFold(strings.TrimSpace(heads[0].Text), strings.TrimSpace(e.Title())) {
		heads = heads[1:]
	}
	base := 1
	for i, h := range heads {
		if i == 0 || h.Level < base {
			base = h.Level
		}
	}
	return heads, base
}

// sideRow builds one row of GitHub's side navigation. The current note has
// the accent-subtle selection; the other rows lift on hover.
func (n *Notebook) sideRow(c *ui.Context, it sideItem) {
	t := c.Theme()
	doc := theme.DocumentStyle(t)
	// A note's headings line up with its title's text, one step in from
	// the twisty, and each level nests one more step in.
	indent := float32(10)
	if !it.note {
		indent += float32(20 + max(it.level-1, 0)*12)
	}
	top, bottom := float32(7), float32(7)
	if it.note {
		top, bottom = 10, 4
		if it.first {
			top = 4
		}
	}
	row := ui.Row(c.Key(it.key)).Shrink(0).FillWidth().AlignItems(ui.Center).Gap(8).
		Padding(top, 10, bottom, indent).Radius(theme.RadiusLarge).
		Focusable().Role(ui.RoleButton).Label(it.text).Cursor(ui.CursorPointer)
	if it.note {
		row.Expanded(it.open)
	}
	if it.current {
		row.Current(ui.CurrentLocation).Background(theme.SecondaryContainer(t))
	}
	var text ui.Element
	row.Children(func() {
		if it.note {
			ink := doc.Text
			if it.current {
				ink = theme.OnSecondaryContainer(t)
			}
			ui.Text(c, it.mark).FontSize(theme.TextCaption).TextColor(ink).Width(11).Shrink(0).AccessHidden(true)
			text = ui.Text(c, it.text).Font(doc.Font).FontSize(theme.TextBody).SingleLine()
			if it.current {
				text.FontWeight(600).TextColor(theme.OnSecondaryContainer(t))
			} else {
				text.TextColor(doc.Text)
			}
			return
		}
		// Every heading keeps the room of the dot, so that marking the
		// reader's place moves no text.
		gutter := ui.Row(c).Width(8).Shrink(0).AlignItems(ui.Center)
		if it.current {
			gutter.Children(func() {
				ui.Box(c).Width(4).Height(4).Radius(2).Background(theme.OnSecondaryContainer(t))
			})
		}
		text = ui.Text(c, it.text).FontSize(theme.TextSmall).SingleLine()
		if it.current {
			text.FontWeight(600).TextColor(theme.OnSecondaryContainer(t))
		} else {
			text.TextColor(doc.Muted)
		}
	})
	if row.Hovered() && !it.current {
		row.Background(theme.SurfaceHigh(t))
		if it.note {
			text.TextColor(doc.Strong)
		} else {
			text.TextColor(doc.Text)
		}
	}
	if row.Clicked() {
		it.onClick()
	}
}

// editing returns the note being edited, nil when every note reads.
//
// One at a time: a note being edited takes the tab, and the others wait in
// the list behind it.
func (n *Notebook) editing() *Editor {
	for _, e := range n.Editors() {
		if !e.Preview() {
			return e
		}
	}
	return nil
}

// ViewTop returns the window's y where the notebook's cards start showing.
func (n *Notebook) ViewTop() float32 {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.viewTop
}

// Top returns the index of the card the reader is in, which the navigation
// names the place of, -1 when the notebook is empty.
func (n *Notebook) Top() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.top >= 0 && n.top < len(n.editors) {
		return n.top
	}
	if len(n.editors) > 0 {
		return 0
	}
	return -1
}

// topEditor returns the note the reader is in, which the navigation names
// the place of: the card at the top of the notebook.
func (n *Notebook) topEditor() *Editor {
	n.mu.Lock()
	i, ok := n.top, n.top >= 0 && n.top < len(n.editors)
	n.mu.Unlock()
	if !ok {
		if editors := n.Editors(); len(editors) > 0 {
			return editors[0]
		}
		return nil
	}
	return n.Editors()[i]
}

// trackTop sets the card the reader is in, and the section of it, from where
// the cards sat in the frame just built: the last card whose top went above
// the notebook's own.
func (n *Notebook) trackTop() {
	editors := n.Editors()
	if len(editors) == 0 {
		return
	}
	// A card was just scrolled to, so the places the box of the frame
	// before hold are those of where the notebook was, not where it is:
	// the card asked for is the place, until the next frame reads the
	// scroll's own result.
	n.mu.Lock()
	scrolledTo := n.scrolledTo
	n.mu.Unlock()
	if scrolledTo >= 0 {
		// The card asked for is the place, for the frames it takes the
		// scroll to land: the boxes read meanwhile are those of before it.
		i := min(scrolledTo, len(editors)-1)
		r, placed := n.cardRect(i)
		n.mu.Lock()
		n.top = i
		if placed && r.Y >= n.viewTop-n.topSlack && r.Y <= n.viewTop+n.topSlack {
			// It landed: from now on the place follows the scroll.
			n.scrolledTo = -1
		}
		n.mu.Unlock()
		editors[i].trackSection(0)
		return
	}

	if len(n.cardTops) == 0 {
		// The first frame places nothing yet: show the top, or the card
		// just asked for.
		n.mu.Lock()
		n.top = 0
		n.mu.Unlock()
		editors[0].trackSection(0)
		return
	}
	// The card being read is the last one that starts at or above the
	// notebook's top, and the first card otherwise: the notebook's own
	// padding is part of the top of the first card.
	top := 0
	for i := range editors {
		r, ok := n.cardTops[i]
		if !ok {
			continue
		}
		// A card starts where its box does; the notebook's top is where
		// the cards begin to show.
		if r.Y <= n.viewTop+n.topSlack {
			top = i
			continue
		}
		break
	}
	n.mu.Lock()
	n.top = top
	n.mu.Unlock()
	if top < len(editors) {
		editors[top].trackSection(n.placeOf(top))
	}
}

// takeReveal returns the card the next frame brings to the top, and clears
// it, so that a card is scrolled to once per request rather than on every
// frame.
// cardRect returns where the card at index i sat in the frame before.
func (n *Notebook) cardRect(i int) (ui.Rect, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	r, ok := n.cardTops[i]
	return r, ok
}

// takeReveal returns the card to scroll to, and keeps it until a frame has
// actually scrolled to it: a frame builds in passes, and the places the
// first pass reads are those of the frame before, so the request outlives
// the pass that could not yet act on it.
func (n *Notebook) takeReveal() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.revealAt
}

// doneReveal clears a scroll request once the frame that scrolled is built.
func (n *Notebook) doneReveal(i int) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.revealAt == i {
		n.revealAt = -1
		n.scrolledTo = i
	}
}

// card draws one note's card: its background, a hairline border and the
// rounded corners the theme gives controls, so that notes read as separate
// sheets rather than one column of text. revealing lines its top up with
// the notebook's.
func card(c *ui.Context, t *ui.Theme, i int, n *Notebook, content func()) {
	// A card is a GitHub box: canvas inside a border, with Primer's quiet
	// edge shadow.
	box := ui.Column(c.Key("card-"+strconv.Itoa(i))).FillWidth().Shrink(0).
		Background(theme.Card(t)).Border(1, theme.CardBorder(t)).
		Radius(theme.RadiusMedium).
		Shadow(0, 1, 3, 0, theme.CardShadow(t)).
		Clip()
	// Where the card sat in the window, and how high it is: a card is not
	// clipped itself, so it reports both, unlike what it holds.
	if r := box.Bounds(); r.W > 0 {
		n.mu.Lock()
		n.cardTops[i] = r
		n.mu.Unlock()
	}
	box.Children(content)
}

// placeOf returns how far into the card at index i the reader is, from 0 at
// its top edge to 1 at its bottom: the reading line is the notebook's top.
func (n *Notebook) placeOf(i int) float32 {
	n.mu.Lock()
	r, ok := n.cardTops[i]
	top := n.viewTop
	n.mu.Unlock()
	if !ok || r.H <= 0 {
		return 0
	}
	// The notebook's top edge, in the window, is the reading line: what is
	// above it has been read.
	read := top - r.Y
	return clamp01(read / r.H)
}

// clamp01 keeps f between 0 and 1.
func clamp01(f float32) float32 {
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return f
}

// Save implements workspace.Saver: it writes every note with unsaved
// changes, including a new note the person finished, and reports the first
// failures together. Saving is the explicit step of the close flow, never a
// side effect of tab cleanup.
func (n *Notebook) Save() error {
	editors := n.Editors()
	var errs []error
	for i, e := range editors {
		wasNew := e.IsNew()
		if !wasNew && !e.Dirty() {
			continue
		}
		var err error
		if wasNew {
			err = e.SaveNew()
		} else {
			err = e.Save()
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if wasNew {
			e.setNew(false)
			if !e.Preview() {
				e.Toggle()
			}
			n.reveal(i)
		}
	}
	return errors.Join(errs...)
}

// Location implements workspace.Saver: a notebook is a collection of notes
// rather than one file, so it has no single destination path.
func (n *Notebook) Location() string { return "" }

// Close implements workspace.Tab: it releases the renderers and background
// work each card holds. Saving belongs to Save and the close confirmation
// flow, so closing never silently writes or creates notes.
func (n *Notebook) Close() error {
	for _, e := range n.Editors() {
		e.close()
	}
	return nil
}

// Dirty reports whether any note in the notebook has unsaved changes,
// including a new note whose first save has not happened yet.
func (n *Notebook) Dirty() bool {
	for _, e := range n.Editors() {
		if e.Dirty() || e.IsNew() {
			return true
		}
	}
	return false
}

// metaView builds the footer of a note: its tags, the notes whose links
// open it, and when it changed. The footer is what makes a link a two-way
// thing: a reader can see what a note is part of before changing it.
func (n *Notebook) metaView(c *ui.Context, e *Editor) {
	doc := theme.DocumentStyle(c.Theme())
	note := e.Note()
	tags := frontMatterTags(e.Text())
	var refs []Note
	dir := ""
	if n.indexFn != nil {
		if ix := n.indexFn(); ix != nil {
			dir = ix.Dir
			refs = ix.Referrers(note.Path)
		}
	}
	ui.Column(c.Key("meta")).FillWidth().Shrink(0).
		Padding(16, 24, 16).Gap(8).Background(theme.SurfaceLow(c.Theme())).
		BorderWidth(1, 0, 0, 0).BorderColor(theme.Outline(c.Theme())).Children(func() {
		ui.Row(c.Key("meta-facts")).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			for _, tag := range tags {
				ui.Row(c.Key("tag-"+tag)).Shrink(0).Padding(2, 8).Radius(theme.RadiusFull).
					Background(theme.SecondaryContainer(c.Theme())).Children(func() {
					ui.Text(c, "#"+tag).FontSize(theme.TextCaption).
						TextColor(theme.OnSecondaryContainer(c.Theme()))
				})
			}
			ui.Box(c).Grow(1)
			if !note.Modified.IsZero() {
				ui.Text(c, l10n.Tf("notes.updated", map[string]any{"date": note.Modified.Format("2006-01-02")})).
					FontSize(theme.TextCaption).TextColor(doc.Muted)
			}
		})
		ui.Row(c.Key("meta-refs")).FillWidth().Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, l10n.T("notes.referencedBy")).FontSize(theme.TextCaption).Bold().TextColor(doc.Muted)
			if len(refs) == 0 {
				ui.Text(c, l10n.T("notes.noReferrers")).FontSize(theme.TextCaption).TextColor(doc.Muted)
				return
			}
			for j, ref := range refs {
				rel := ""
				if dir != "" {
					if r, err := filepath.Rel(dir, ref.Path); err == nil {
						rel = filepath.ToSlash(r)
					}
				}
				link := ui.Row(c.Key("meta-ref-" + strconv.Itoa(j))).Shrink(0).Gap(4).
					Focusable().Role(ui.RoleButton).Label(ref.Title).Cursor(ui.CursorPointer)
				var text ui.Element
				link.Children(func() {
					text = ui.Text(c, ref.Title).FontSize(theme.TextCaption).SingleLine().MaxWidth(200).Underline().
						TextColor(doc.Link)
				})
				if link.Hovered() {
					text.TextColor(doc.Text)
				}
				if link.Clicked() && rel != "" {
					if err := n.followNote(rel, ""); err != nil {
						e.setLinkError(err)
					} else {
						e.clearLinkError()
					}
				}
			}
		})
	})
}
