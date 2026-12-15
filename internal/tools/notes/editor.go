package notes

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Marlowick/DevTote/internal/core/diagram"
	"github.com/Marlowick/DevTote/internal/core/fileio"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/diagramblock"
	"github.com/Marlowick/DevTote/internal/ui/icons"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// Editor is one note as the notebook shows it: its Markdown, rendered or as
// source, written back to its file.
type Editor struct {
	note Note
	buf  *editor.Buffer
	code *editor.State
	// md is the Markdown view's options, which read the front matter the
	// notes carry, as metadata rather than as text.
	md markdown.Options

	// preview shows the note rendered; the source is what is edited.
	preview bool
	// err is what the last write failed with, and pasteErr what the last
	// pasted image failed with.
	err      error
	pasteErr error
	// saveMu serializes a write with the start and end of a deletion:
	// Begin waits for a save already writing, and a save that comes after
	// Begin sees deleting and is refused, so the file cannot be put back
	// after the removal.
	saveMu sync.Mutex
	// deleting says the note is being deleted: a save is refused until the
	// deletion is confirmed or abandoned.
	deleting bool
	// isNew says the note came from New note and has no file yet: its text
	// is saved even when the starter was left untouched.
	isNew bool
	// beforeWrite, when set, runs in Save after the deletion check and
	// before the file is written, so a test can hold a save in flight.
	beforeWrite func()
	// services is the window's clipboard, read by a pasted image, and
	// pendingInsert is the link the image left for the view to insert, as
	// a paste is handled between frames.
	services      ui.Services
	pendingInsert string
	// attachmentRoot returns the notes folder, under which pasted images
	// are kept; the notebook sets it.
	attachmentRoot func() string
	// builtinImage returns a picture the program carries, by its relative
	// path: a guide shows its mark without a file beside it.
	builtinImage func(string) ([]byte, bool)

	// anchor is the heading to scroll to within the note, and anchorSeq
	// counts the requests for one, so that asking for the same heading
	// twice scrolls twice.
	anchor    string
	anchorSeq uint64
	// onNote asks to show another note, given its file and the heading to
	// land on. The notebook sets it to follow a note: link; a failure is
	// returned so the card can show why the jump failed.
	onNote func(file, anchor string) error
	// linkErr is the last note-link failure, shown above the note until
	// another link is followed or succeeds.
	linkErr error
	// onClose asks to take the card out of the notebook. The notebook sets
	// it; the note's file is untouched either way.
	onClose func()
	// moreOpen says the card's ... actions menu shows.
	moreOpen bool
	// onDelete asks to delete the note, after the app confirms it with the
	// notes that link to it. The notebook sets it.
	onDelete func()
	// onDone asks to stop editing, which the notebook sets: the note gives
	// the tab back to the list.
	onDone func()
	// splitShare is how much of the tab the source takes while it is
	// edited beside its rendering.
	splitShare float32
	// previewScroll is where the rendering is scrolled, which follows the
	// source: a note read at its middle shows its rendering at the same
	// place, rather than at whatever place it was left.
	previewScroll ui.ScrollState
	// syncSource and syncPreview are the scroll offsets the source and the
	// rendering had when they were last reconciled; syncReady skips the
	// first frame, which only records them.
	syncSource, syncPreview float64
	syncReady               bool
	// The echo flags swallow the change a programmatic scroll causes in the
	// other pane, so that only a person's scroll moves both.
	sourceEcho, previewEcho     bool
	sourceEchoAt, previewEchoAt float64
	// onReveal asks for the note's card to be scrolled into view, from its
	// top, as following a link does. The notebook sets it.
	onReveal func()
	// after runs fn on the UI thread, once a dialog answered on another
	// goroutine closes. The notebook sets it to the window's Update.
	after func(func())
	// meta builds the note's footer: its tags, the notes linking to it,
	// and when it changed. The notebook sets it.
	meta func(c *ui.Context)

	// lifetime cancels the diagram renderers when the card closes, and
	// trustText is the text the diagrams were allowed for, and trustAsk is
	// how the question about drawing them is put.
	trustText string
	trustAsk  func(ask func(bool), languages []string)
	// diagrams are the pictures its fenced blocks drew.
	lifetime context.Context
	cancel   context.CancelFunc
	diagrams *diagramblock.Blocks

	// outline is the note's headings, read when the text changes, and
	// section is the one the reader is in: the last heading whose top went
	// past the top of the card. Both are what the navigation shows.
	outline   Outline
	outlineAt string // the text the outline was read from
	section   string // the slug of the section being read
	// place is the heading chosen from the outline, which names the section
	// until the card moves: a scroll inside the note does not change the
	// card's own fraction, so the fraction cannot follow it.
	place *Heading
}

// NewEditor returns the editor of note, keyed with the editor bindings the
// app gives it: those without the keys the app owns on the window.
func NewEditor(note Note, bindings []editor.Binding) *Editor {
	buf := editor.NewBuffer(note.Text)
	buf.SetLanguage(editor.LanguageFor("note.md"))
	lifetime, cancel := context.WithCancel(context.Background())
	e := &Editor{note: note, buf: buf, lifetime: lifetime, cancel: cancel}
	e.diagrams = diagramblock.New(lifetime, e.reload)
	// Front matter is the note's metadata, not a block of its prose: the
	// header shows the title and the footer its tags, so the reading view
	// starts at the first heading rather than at a box of YAML.
	e.md.Extensions = parser.Default | parser.ExtFrontmatter
	// A long code line wraps in the reading view, rather than hiding behind
	// a horizontal scrollbar in the note card.
	e.md.WrapCode = true
	e.md.OnLink = e.follow
	e.md.LoadImage = e.loadImage
	e.md.Code = map[string]func(c *ui.Context, b *markdown.CodeBlockView){
		string(diagram.Mermaid):  e.diagrams.Builder(diagram.Mermaid),
		string(diagram.PlantUML): e.diagrams.Builder(diagram.PlantUML),
	}
	e.code = &editor.State{
		Buffer:     buf,
		Label:      note.Title,
		SoftWrap:   true,
		Bindings:   bindings,
		WrapGuides: []int{100},
	}
	// A note opens as it reads; Cmd+E shows the source to change it.
	e.preview = true
	// An image on the clipboard is written beside the notes and inserted
	// as a link; other pastes go to the editor as usual. The editor's
	// input sees the key before its own paste command.
	e.code.OnInput = e.onInput
	return e
}

// SetTrustPrompt gives the note the way to ask whether its fenced diagrams
// may be drawn: a diagram is a program run on this computer, on the note's
// own words, so a note is source until its reader says otherwise.
func (e *Editor) SetTrustPrompt(prompt func(ask func(bool), languages []string), changed func()) {
	e.trustAsk = prompt
	e.diagrams.SetTrustPrompt(func(answer func(bool)) {
		prompt(func(trusted bool) { answer(trusted) }, e.askedDiagramLanguages())
	}, changed)
}

// MarkOwnNote tells the note that it is read from the person's notes folder,
// whose diagrams are drawn without asking.
func (e *Editor) MarkOwnNote() { e.diagrams.TrustOwn() }

// TrustDiagrams records the answer for this note's diagrams.
func (e *Editor) TrustDiagrams(trusted bool) { e.diagrams.Trust(trusted) }

// DiagramsTrusted reports whether the note's diagrams may be drawn.
func (e *Editor) DiagramsTrusted() bool { return e.diagrams.Trusted() }

// askedDiagramLanguages names the diagrams the question is about.
func (e *Editor) askedDiagramLanguages() []string {
	if lang := string(e.diagrams.AskedLanguage()); lang != "" {
		return []string{lang}
	}
	return nil
}

// SetAttachmentRoot gives the editor the notes folder, under which pasted
// images are kept, in dated folders.
func (e *Editor) SetAttachmentRoot(fn func() string) { e.attachmentRoot = fn }

// loadImage reads an image beside the note: a path relative to the note's
// folder, or an absolute path, that stays inside the notes folder. A link
// that leaves it is refused, as a note link that climbs out is.
//
// A picture the program carries — the mark a built-in guide shows — is read
// from the program rather than from a file, so a guide reads the same
// whether or not a notes folder exists.
func (e *Editor) loadImage(url string) (ui.ImageSource, error) {
	if e.builtinImage != nil {
		if data, ok := e.builtinImage(url); ok {
			return ui.ParseSVG(data)
		}
	}
	root := ""
	if e.attachmentRoot != nil {
		root = e.attachmentRoot()
	}
	if root == "" {
		root = filepath.Dir(e.note.Path)
	}
	return loadImageIn(root, filepath.Dir(e.note.Path), url)
}

// SetBuiltinImage gives the editor the pictures the program carries, by the
// relative path a note links to them with: a guide shows its mark without a
// file beside it.
func (e *Editor) SetBuiltinImage(fn func(string) ([]byte, bool)) { e.builtinImage = fn }

// onInput takes Cmd+V when the clipboard holds an image, and leaves every
// other key and paste to the editor.
func (e *Editor) onInput(ev ui.InputEvent) bool {
	if ev.Kind != ui.InputKeyDown || ev.Key != ui.KeyV || ev.Mods != ui.Cmd || ev.Repeat {
		return false
	}
	return e.pasteImage()
}

// pasteImage takes an image from the clipboard, writes it under the notes
// folder, and leaves its Markdown link for the view to insert. It reports
// true for an image, which the editor's paste does not insert as text.
func (e *Editor) pasteImage() bool {
	formats := e.services.ClipboardFormats()
	if _, ok := transfer.PreferredFormat(formats, transfer.PNG); !ok {
		return false
	}
	data := e.services.ReadClipboardData(transfer.PNG)
	items := data.Items()
	if len(items) == 0 {
		return false
	}
	png, err := items[0].Read(transfer.PNG)
	if err != nil || len(png) == 0 {
		return false
	}
	if len(png) > 32<<20 {
		e.pasteErr = errors.New(l10n.T("notes.pasteTooLarge"))
		e.services.Invalidate()
		return true
	}
	link, err := e.attachPNG(png)
	if err != nil {
		e.pasteErr = err
		e.services.Invalidate()
		return true
	}
	e.pasteErr = nil
	if e.pendingInsert != "" {
		// A second image came before the frame that inserts the first:
		// keep both, in the order they were pasted.
		e.pendingInsert += "\n" + link
	} else {
		e.pendingInsert = link
	}
	// The images are on disk; the next frame inserts the links at the caret.
	e.services.Invalidate()
	return true
}

// attachPNG writes data under attachments/YYYY-MM-DD in the notes folder,
// and returns the Markdown link to it relative to the note.
func (e *Editor) attachPNG(data []byte) (string, error) {
	root := ""
	if e.attachmentRoot != nil {
		root = e.attachmentRoot()
	}
	if root == "" {
		return "", errors.New("no notes folder for the attachment")
	}
	now := time.Now()
	dir := filepath.Join(root, "attachments", now.Format("2006-01-02"))
	// The dated folder is under the notes folder even when a directory in
	// the way is a symlink elsewhere: the nearest part that exists is
	// checked before anything is made, and the folder again after.
	if err := confinedAncestor(root, dir); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		realRoot = filepath.Clean(root)
	}
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	if !within(realRoot, realDir) {
		return "", os.ErrPermission
	}
	stamp := now.Format("20060102-150405")
	path := filepath.Join(dir, "pasted-"+stamp+".png")
	for n := 2; ; n++ {
		_, err := os.Stat(path)
		if os.IsNotExist(err) {
			break
		}
		if err != nil {
			return "", err
		}
		path = filepath.Join(dir, fmt.Sprintf("pasted-%s-%d.png", stamp, n))
	}
	if err := fileio.WriteFileAtomic(path, data, 0o644); err != nil {
		return "", err
	}
	rel, err := filepath.Rel(filepath.Dir(e.note.Path), path)
	if err != nil {
		return "", err
	}
	return "![" + l10n.T("notes.pastedImage") + "](" + filepath.ToSlash(rel) + ")", nil
}

// loadImageIn returns a Markdown image loader for a note: urls are relative
// to noteDir, and no file outside root is read.
func loadImageIn(root, noteDir, urlPath string) (ui.ImageSource, error) {
	if strings.Contains(urlPath, "://") || strings.HasPrefix(urlPath, "data:") {
		return nil, os.ErrNotExist
	}
	path := strings.TrimPrefix(urlPath, "file:")
	if unescaped, err := url.PathUnescape(path); err == nil {
		path = unescaped
	}
	path = filepath.FromSlash(path)
	if !filepath.IsAbs(path) {
		path = filepath.Join(noteDir, path)
	}
	path = filepath.Clean(path)
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		realRoot = filepath.Clean(root)
	}
	realPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	if !within(realRoot, realPath) {
		return nil, os.ErrPermission
	}
	data, err := fileio.ReadFileLimited(realPath, 32<<20)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(filepath.Ext(realPath), ".svg") {
		return ui.ParseSVG(data)
	}
	return ui.DecodeBitmap(data)
}

// confinedAncestor reports whether the nearest existing part of path is
// under root, after symlinks: a path whose attachments folder is a symlink
// elsewhere is refused before a directory is made through it.
func confinedAncestor(root, path string) error {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		realRoot = filepath.Clean(root)
	}
	for {
		if _, err := os.Lstat(path); err == nil {
			real, err := filepath.EvalSymlinks(path)
			if err != nil {
				return err
			}
			if !within(realRoot, real) {
				return os.ErrPermission
			}
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}
		parent := filepath.Dir(path)
		if parent == path {
			return os.ErrNotExist
		}
		path = parent
	}
}

// within reports whether path is root or under it, after both were cleaned.
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// Note returns the note, as it was read.
func (e *Editor) Note() Note { return e.note }

// Title returns the note's title, as the notebook's header shows it.
func (e *Editor) Title() string { return e.note.Title }

// Path returns the note's file.
func (e *Editor) Path() string { return e.note.Path }

// Dirty reports whether the text changed since it was read or saved.
func (e *Editor) Dirty() bool { return e.buf.Modified() }

// SetText replaces the note's text, as an edit the app made would, which
// marks it dirty.
func (e *Editor) SetText(text string) { e.buf.Set(text) }

// Text returns the note's text as it is now, edited or not, for tests and
// for a tool that wants to show it elsewhere.
func (e *Editor) Text() string { return e.buf.String() }

// Anchor returns the heading the note was last asked to show, which is
// empty when it shows from its top.
func (e *Editor) Anchor() string { return e.anchor }

// Preview reports whether the note is shown rendered.
func (e *Editor) Preview() bool { return e.preview }

// Toggle switches between the rendered note and its source.
func (e *Editor) Toggle() { e.preview = !e.preview }

// Show makes the note rendered, and scrolls to anchor, a heading's slug,
// when it is not empty.
func (e *Editor) Show(anchor string) {
	e.preview = true
	if anchor == "" {
		return
	}
	e.anchor = anchor
	e.anchorSeq++
	// The section is the heading asked for: the card's own fraction does
	// not follow a scroll inside the note, so it would name the old one
	// until the notebook scrolls again. The heading is where the place
	// lands, which trackSection reads back as this heading.
	e.setSection(anchor)
	if i := e.outline.Index(anchor); i >= 0 {
		e.place = &e.outline[i]
	}
}

// SetClose gives the editor what its card's close button runs.
func (e *Editor) SetClose(fn func()) { e.onClose = fn }

// SetDelete gives the editor what its Delete button runs.
func (e *Editor) SetDelete(fn func()) { e.onDelete = fn }

// beginDelete refuses saves while the app confirms deleting the note, and
// cancelDelete lets them through again if the user or the file says no.
func (e *Editor) beginDelete() {
	e.saveMu.Lock()
	e.deleting = true
	e.saveMu.Unlock()
}

func (e *Editor) cancelDelete() {
	e.saveMu.Lock()
	e.deleting = false
	e.saveMu.Unlock()
}

// SetReveal gives the editor the way to bring its card into view.
func (e *Editor) SetReveal(fn func()) { e.onReveal = fn }

// SetAfter gives the editor the way to run work on the UI thread once a
// dialog it opened on a goroutine is answered.
func (e *Editor) SetAfter(fn func(func())) { e.after = fn }

// reload asks the window for a frame when a diagram renderer finishes.
func (e *Editor) reload(fn func()) {
	if e.after != nil {
		e.after(fn)
		return
	}
	fn()
}

// close cancels the diagram renderers a card started.
func (e *Editor) close() {
	if e.cancel != nil {
		e.cancel()
	}
	if e.diagrams != nil {
		e.diagrams.Close()
	}
}

// SetMeta gives the editor the footer that names its tags and referrers.
func (e *Editor) SetMeta(fn func(*ui.Context)) { e.meta = fn }

// Reveal asks for the note's card to be scrolled to its top, as following
// a link from another note does: the card the link opened shows whole,
// rather than wherever the notebook happened to be scrolled.
func (e *Editor) Reveal() {
	if e.onReveal != nil {
		e.onReveal()
	}
}

// Error returns what the last save failed with, if anything.
func (e *Editor) Error() error { return e.err }

// LinkError returns why the last note link could not be followed, if it
// failed; nil after a successful jump or before one was tried.
func (e *Editor) LinkError() error { return e.linkErr }

// FollowLink opens the destination of a link as clicking it in the note
// does, including reporting a failure to the card and the shell.
func (e *Editor) FollowLink(dest string) { e.follow(dest) }

// setLinkError records a failed note-link jump and redraws the card.
func (e *Editor) setLinkError(err error) {
	e.linkErr = err
	e.reload(func() {})
}

// clearLinkError removes a previous failure and redraws when one was shown.
func (e *Editor) clearLinkError() {
	if e.linkErr == nil {
		return
	}
	e.linkErr = nil
	e.reload(func() {})
}

// ErrDeletingNote is what a save of a note being deleted returns: the file
// is about to go, and a save must not put it back.
var ErrDeletingNote = errors.New("notes: the note is being deleted")

// Save writes the text back to the note's file, creating its directories
// when the note is new. A note whose deletion is being confirmed refuses to
// save, so closing the window or a pending close flow cannot recreate it.
func (e *Editor) Save() error { return e.save(false) }

// SaveNew writes a note made by New note even when its starter text was
// left untouched, so the note exists from the moment its edit is done.
func (e *Editor) SaveNew() error { return e.save(true) }

// IsNew reports whether the note came from New note and has not been
// written yet.
func (e *Editor) IsNew() bool { return e.isNew }

// setNew marks the note as one just made.
func (e *Editor) setNew(new bool) { e.isNew = new }

func (e *Editor) save(force bool) error {
	e.saveMu.Lock()
	defer e.saveMu.Unlock()
	if e.deleting {
		return ErrDeletingNote
	}
	if !force && !e.Dirty() {
		return nil
	}
	if e.beforeWrite != nil {
		e.beforeWrite()
	}
	text := e.buf.String()
	if err := os.MkdirAll(filepath.Dir(e.note.Path), 0o750); err != nil {
		e.err = err
		return err
	}
	if err := fileio.WriteFileAtomic(e.note.Path, []byte(text), 0o644); err != nil {
		e.err = err
		return err
	}
	e.buf.MarkSaved()
	e.note.Text = text
	e.note.Title = TitleOf(text, e.note.Path)
	e.note.Tags = frontMatterTags(text)
	e.note.Modified = time.Now()
	e.err = nil
	return nil
}

// View builds the note's body: its rendered text or its source. The card
// around it draws the title and the buttons, so that a note in the notebook
// and one anywhere else read the same.
func (e *Editor) View(c *ui.Context) {
	e.applyCodeTheme(c.Theme())
	e.services = c.Services()
	// A note whose words changed is a note nobody answered for: its
	// diagrams are source again until they are allowed once more. A note
	// of one's own keeps its answer — it is the person's own text, and
	// they are the ones typing it.
	if text := e.buf.String(); text != e.trustText {
		if e.diagrams.Trusted() {
			e.diagrams.Revoke()
		}
		e.diagrams.Reset()
		e.trustText = text
	}
	if e.preview {
		e.rendered(c)
		return
	}
	e.flushInsert()
	// The source edits as the app's Markdown editor does: the same
	// highlight, the same keys, and as high as its text so that the card
	// scrolls as one rather than in a box of its own.
	e.code.FitContent = true
	editor.View(c.Key("source"), e.code).FillWidth()
}

// applyCodeTheme gives the note's source GitHub's syntax colors.
func (e *Editor) applyCodeTheme(t *ui.Theme) {
	if e.code.Theme == nil || e.code.Theme.Background != t.Background {
		e.code.Theme = uitheme.CodeTheme(t)
	}
}

// flushInsert inserts the link a pasted image left, as an ordinary edit at
// the carets: the paste is seen between frames, and the view inserts what
// it made of it once it builds again.
func (e *Editor) flushInsert() {
	if e.pendingInsert == "" {
		return
	}
	e.code.Insert(e.pendingInsert)
	e.pendingInsert = ""
}

// viewFocused builds the note as the whole tab: its source on the left, and
// what it renders on the right, with a divider between them.
//
// A note being edited takes the tab, rather than a card of a list: its
// source and its rendering are read together, and a column of two hundred
// pixels of headings beside them is room the note could use.
func (e *Editor) viewFocused(c *ui.Context) {
	t := c.Theme()
	e.applyCodeTheme(t)
	e.services = c.Services()
	e.flushInsert()
	ui.Column(c.Key("focused")).Fill().Children(func() {
		e.viewHeader(c, t, true)
		e.viewLinkError(c, t)
		sideBySide(c, "note-split", &e.splitShare,
			func() {
				// As high as the tab: the source scrolls in its own pane,
				// beside the rendering rather than above it.
				e.code.FitContent = false
				editor.View(c.Key("source"), e.code).Fill()
			},
			func() {
				scroll := ui.Scroll(c.Key("mdscroll")).Fill().FillWidth().
					TrackScroll(&e.previewScroll)
				scroll.Children(func() {
					e.md.Theme = uitheme.Markdown(t)
					uitheme.MarkdownColumn(c, "md", func() {
						markdown.View(c.Key("text"), e.buf.String(), &e.md)
					})
					if e.meta != nil {
						e.meta(c)
					}
				})
			},
		)
		e.syncScroll()
	})
}

// syncScroll keeps the source and its rendering together. Each pane's
// place is a fraction of its own scroll range, so a long paragraph or a
// table does not leave the other pane behind. Whichever moved drives the
// other; the echo flags keep a programmatic scroll from driving back.
func (e *Editor) syncScroll() {
	source := e.code.ScrollY()
	preview := float64(e.previewScroll.Y)
	if !e.syncReady {
		e.syncReady = true
		e.syncSource, e.syncPreview = source, preview
		return
	}
	sourceChanged := math.Abs(source-e.syncSource) > 0.5
	previewChanged := math.Abs(preview-e.syncPreview) > 0.5
	if e.sourceEcho {
		e.sourceEcho = false
		if math.Abs(source-e.sourceEchoAt) <= 0.5 {
			e.syncSource = source
			sourceChanged = false
		}
	}
	if e.previewEcho {
		e.previewEcho = false
		if math.Abs(preview-e.previewEchoAt) <= 0.5 {
			e.syncPreview = preview
			previewChanged = false
		}
	}
	if !sourceChanged && !previewChanged {
		return
	}
	e.syncSource, e.syncPreview = source, preview
	lines := max(e.code.Buffer.LineCount(), 1)
	sourceMax := e.code.LineTop(lines) - e.code.ViewportHeight()
	previewMax := float64(e.previewScroll.MaxY)
	if sourceMax <= 0 || previewMax <= 0 {
		return
	}
	if sourceChanged {
		target := clamp01(float32(source/sourceMax)) * e.previewScroll.MaxY
		if math.Abs(float64(target)-preview) <= 0.5 {
			return
		}
		e.previewScroll.Y = target
		e.previewEcho = true
		e.previewEchoAt = float64(target)
		return
	}
	target := float64(clamp01(float32(preview/previewMax))) * sourceMax
	if math.Abs(target-source) <= 0.5 {
		return
	}
	e.code.SetScrollY(target)
	// SetScrollY clamps immediately; recording the actual offset keeps a
	// short editor from mistaking its own clamped echo for a person's scroll.
	e.sourceEcho = true
	e.sourceEchoAt = e.code.ScrollY()
}

// viewCard builds the note as a card: its title bar with the buttons, and
// its body, with the footer the notebook gives it. The notebook uses it.
func (e *Editor) viewCard(c *ui.Context) {
	e.services = c.Services()
	ui.Column(c.Key("card-" + e.note.Path)).FillWidth().Shrink(0).Children(func() {
		e.viewHeader(c, c.Theme(), false)
		e.viewLinkError(c, c.Theme())
		e.View(c)
		if e.meta != nil {
			e.meta(c)
		}
	})
}

// viewLinkError builds the danger strip under a note's header when a
// note: link could not be opened, so the failure stays visible on the card
// rather than the click disappearing without a word.
func (e *Editor) viewLinkError(c *ui.Context, t *ui.Theme) {
	if e.linkErr == nil {
		return
	}
	ui.Row(c.Key("link-error")).FillWidth().Shrink(0).Padding(8, 20).Gap(8).
		AlignItems(ui.Center).Background(uitheme.ErrorContainer(t)).
		BorderWidth(0, 0, 1, 0).BorderColor(uitheme.OutlineVariant(t)).Children(func() {
		ui.Text(c, e.linkErr.Error()).FontSize(uitheme.TextSmall).
			TextColor(uitheme.OnErrorContainer(t)).Grow(1).MinWidth(0).
			Wrap().Selectable()
	})
}

// viewHeader builds the note's title, its state, and the buttons that act on
// it: the way it reads, and closing it.
//
// focused says the note is the tab rather than a card of the list, which
// changes what closing it means: a card leaves the list, the tab goes back
// to it.
func (e *Editor) viewHeader(c *ui.Context, t *ui.Theme, focused bool) {
	ui.Row(c.Key("header")).Shrink(0).Padding(12, 20).AlignItems(ui.Center).Gap(8).
		Background(uitheme.SurfaceLow(t)).
		BorderWidth(0, 0, 1, 0).BorderColor(uitheme.Outline(t)).Children(func() {
		label := ui.Text(c, e.title()).FontSize(uitheme.TextTitle).FontWeight(600).SingleLine()
		label.Label(e.note.Path)
		if e.Dirty() {
			ui.Text(c, l10n.T("notes.unsaved")).FontSize(uitheme.TextCaption).TextColor(t.TextMuted)
		}
		if e.err != nil {
			ui.Text(c, l10n.Tf("notes.saveFailed", map[string]any{"error": e.err.Error()})).FontSize(uitheme.TextCaption).TextColor(t.TextMuted)
		}
		if e.pasteErr != nil {
			ui.Text(c, l10n.Tf("notes.pasteFailed", map[string]any{"error": e.pasteErr.Error()})).FontSize(uitheme.TextCaption).TextColor(t.TextMuted)
		}
		ui.Box(c).Grow(1)
		if !focused {
			// A card offers Edit directly, since it is what a reader looks
			// for after reading; Delete and Copy link stay behind More.
			editLabel, editHint := l10n.T("action.edit"), l10n.T("notes.editSource")
			if !e.preview {
				editLabel, editHint = l10n.T("editor.preview"), l10n.T("notes.renderNote")
			}
			edit := ui.Button(c.Key("card-edit"), editLabel).Height(28).Tooltip(editHint)
			if edit.Clicked() {
				e.Toggle()
			}
			if e.onClose != nil {
				e.closeButton(c, t)
			}
			e.moreButton(c, t)
			return
		}
		// The tab shows the source and its rendering together: what the
		// header offers is the way out of editing, not a toggle between two
		// things both of which are there.
		ui.Text(c, l10n.T("notes.sourcePreview")).FontSize(uitheme.TextCaption).TextColor(t.TextMuted)
		done := ui.PrimaryButton(c.Key("done"), l10n.T("action.done"))
		done.Label(l10n.T("notes.doneHint"))
		if done.Clicked() {
			if e.onDone != nil {
				e.onDone()
			} else {
				e.Toggle()
			}
		}
		if e.onDelete != nil {
			del := ui.Button(c.Key("delete"), l10n.T("notes.delete")).TextColor(t.Danger)
			del.Label(l10n.T("notes.deleteHint"))
			if del.Clicked() {
				e.onDelete()
			}
		}
		if e.onClose != nil {
			e.closeButton(c, t)
		}
	})
}

// moreButton builds the card's ... control and its action menu.
func (e *Editor) moreButton(c *ui.Context, t *ui.Theme) {
	b := ui.Box(c.Key("more-actions")).Size(28, 28).Center().Radius(uitheme.RadiusSmall).
		Focusable().Role(ui.RoleButton).Label(l10n.T("notes.more")).Tooltip(l10n.T("notes.more"))
	b.TextColor(t.TextMuted)
	b.Children(func() { ui.Text(c, "…").FontSize(18) })
	if b.Hovered() || e.moreOpen {
		b.Background(t.SurfaceHover).TextColor(t.Text)
	}
	if b.Clicked() {
		e.moreOpen = !e.moreOpen
	}
	if !e.moreOpen {
		return
	}
	ui.PopoverBase(c, b, &e.moreOpen, func(panel ui.Element) {
		panel.Width(200).Padding(4).Radius(uitheme.RadiusSmall).
			Background(uitheme.SurfaceHigh(t)).Border(1, uitheme.CardBorder(t)).
			Shadow(0, 8, 24, 0, uitheme.CardShadowLift(t))
		panel.Children(func() {
			ui.Column(c).Gap(1).Children(func() {
				e.moreAction(c, t, "toggle", map[bool]string{
					true: l10n.T("action.edit"), false: l10n.T("editor.preview"),
				}[e.preview], editIcon, false, func() { e.Toggle() })
				if e.onDelete != nil {
					e.moreAction(c, t, "delete", l10n.T("notes.delete"), trashIcon, true, e.onDelete)
				}
				e.moreAction(c, t, "copy-link", l10n.T("notes.copyLink"), linkIcon, false, e.copyLink)
			})
		})
	})
}

// moreAction builds one action in the card menu.
func (e *Editor) moreAction(c *ui.Context, t *ui.Theme, key, label string, icon *ui.SVG, danger bool, run func()) {
	row := ui.Row(c.Key(key)).FillWidth().Shrink(0).Height(30).Padding(0, 8).
		Gap(8).AlignItems(ui.Center).Radius(uitheme.RadiusSmall).
		Focusable().Role(ui.RoleButton).Label(label)
	ink := t.TextMuted
	if danger {
		ink = t.Danger
	}
	row.Children(func() {
		ui.Icon(c, icon).Size(14, 14).TextColor(ink)
		text := ui.Text(c, label).FontSize(uitheme.TextSmall).TextColor(t.Text)
		if danger {
			text.TextColor(t.Danger)
		}
	})
	if row.Hovered() {
		row.Background(t.SurfaceHover)
	}
	if row.Clicked() {
		e.moreOpen = false
		run()
	}
}

// copyLink puts a Markdown note: link to this note on the clipboard.
func (e *Editor) copyLink() {
	root := filepath.Dir(e.note.Path)
	if e.attachmentRoot != nil {
		if r := e.attachmentRoot(); r != "" {
			root = r
		}
	}
	rel, err := filepath.Rel(root, e.note.Path)
	if err != nil {
		return
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	label := strings.NewReplacer(`\`, `\\`, `[`, `\[`, `]`, `\]`).Replace(e.note.Title)
	e.services.WriteClipboard("[" + label + "](note:" + strings.Join(parts, "/") + ")")
}

// closeButton builds the × that closes the note's card, without deleting
// it, and names it for assistive technology.
func (e *Editor) closeButton(c *ui.Context, t *ui.Theme) {
	b := ui.Box(c.Key("close-note")).Size(28, 28).Center().Radius(uitheme.RadiusSmall).
		Focusable().Role(ui.RoleButton).Label(l10n.T("notes.close")).Tooltip(l10n.T("notes.close"))
	b.TextColor(t.TextMuted)
	b.Children(func() { ui.Text(c, "×").FontSize(uitheme.TextBody) })
	if b.Hovered() {
		b.Background(uitheme.SurfaceHigh(t))
		b.TextColor(t.Text)
	}
	if b.Clicked() && e.onClose != nil {
		e.onClose()
	}
}

var (
	editIcon  = icons.Edit
	trashIcon = icons.Trash
	linkIcon  = icons.Link
)

// sideBySide builds two panes with a divider between them, which the person
// drags to give either more room.
func sideBySide(c *ui.Context, key string, share *float32, left, right func()) {
	percent := *share
	if percent <= 0 {
		percent = 50
	}
	ui.SplitPercent(c.Key(key), &percent, left, right).Fill()
	*share = percent
}

// rendered builds the note as Markdown, as high as its text: the notebook
// scrolls, so that a note is not cut short in a box of its own and anchors
// inside it can still be scrolled to.
func (e *Editor) rendered(c *ui.Context) {
	text := e.buf.String()
	e.refreshOutline(text)
	e.md.Theme = uitheme.Markdown(c.Theme())
	uitheme.MarkdownColumn(c, "md", func() {
		e.md.Anchor = e.anchor
		e.md.AnchorVersion = e.anchorSeq
		markdown.View(c.Key("text"), text, &e.md)
	})
}

// trackSection sets the section being read, given how far into the note the
// reader is as a fraction from 0 at its start to 1 at its end.
//
// Place is read from the scroll offset rather than from the headings' boxes:
// a card clips what it holds, and an element inside a clip reports no place.
// The source's lines are the note's own measure, so a heading is found from
// the line the reader's fraction lands on.
func (e *Editor) trackSection(place float32) {
	if e.place != nil {
		// A heading was chosen: it is the place until the card itself
		// moves, which is when the notebook scrolls.
		e.setSection(e.place.Slug)
		return
	}
	outline := e.outline
	if len(outline) == 0 {
		e.setSection("")
		return
	}
	lines := strings.Count(e.buf.String(), "\n") + 1
	if lines < 1 {
		lines = 1
	}
	at := int(place * float32(lines))
	slug := ""
	for _, h := range outline {
		if h.Line > at {
			break
		}
		slug = h.Slug
	}
	e.setSection(slug)
}

// refreshOutline reads the note's headings again when its text changed,
// which is what the navigation lists.
func (e *Editor) refreshOutline(text string) {
	if text == e.outlineAt {
		return
	}
	e.outlineAt = text
	e.outline = Headings(text)
}

// Outline returns the note's headings, as the navigation lists them.
func (e *Editor) Outline() Outline {
	e.refreshOutline(e.buf.String())
	return e.outline
}

// Section returns the slug of the heading the reader is in, which is empty
// above the first one. The notebook works it out from where the note's
// headings sit, once a frame.
func (e *Editor) Section() string { return e.section }

func (e *Editor) setSection(slug string) { e.section = slug }

// follow opens what a link in the note points at.
//
// Setting OnLink takes over every link, the note's own headings included,
// which is why the "#..." case scrolls here rather than leaving it to the
// Markdown view: without an OnLink it would, but a link to another note
// also needs one.
func (e *Editor) follow(dest string) {
	dest = strings.TrimSpace(dest)
	if dest == "" {
		return
	}
	hadError := e.linkErr != nil
	e.linkErr = nil
	switch {
	case strings.HasPrefix(dest, "#"):
		// A heading in this note: it stays here.
		e.Show(dest[1:])
		if hadError {
			e.reload(func() {})
		}
	case strings.HasPrefix(dest, NoteScheme):
		// Another note: its card is brought to the top of the notebook, so
		// that what the link opened is read from its start.
		file, anchor := splitNoteLink(strings.TrimPrefix(dest, NoteScheme))
		if file == "" {
			e.setLinkError(errors.New(l10n.Tf("notes.linkInvalid", map[string]any{
				"target": strings.TrimPrefix(dest, NoteScheme),
			})))
			return
		}
		if e.onNote == nil {
			e.setLinkError(errors.New(l10n.T("notes.linkUnavailable")))
			return
		}
		if err := e.onNote(file, anchor); err != nil {
			e.setLinkError(err)
			return
		}
		if hadError {
			e.reload(func() {})
		}
	default:
		// A web address or a file leaves the app, so the user is asked
		// first. The dialog blocks, hence the goroutine; the window draws
		// again once the answer comes.
		if hadError {
			e.reload(func() {})
		}
		after := e.after
		if after == nil {
			after = func(fn func()) { fn() }
		}
		confirmOpen(dest, after)
	}
}

// title returns the note's title, marked when it has unsaved changes.
func (e *Editor) title() string {
	if e.Dirty() {
		return e.note.Title + " •"
	}
	return e.note.Title
}

// SyncState reports where the source and the rendering are scrolled, for
// tests: the source's offset, the rendering's, and how far the rendering can
// go.
func (e *Editor) SyncState() (source, preview, max float32) {
	return float32(e.code.ScrollY()), e.previewScroll.Y, e.previewScroll.MaxY
}

// ScrollSource scrolls the source, as a person reading it does, for tests.
func (e *Editor) ScrollSource(y float64) { e.code.SetScrollY(y) }
