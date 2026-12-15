// Package editor is the text editor of the app, with a mode that decides
// how its text is highlighted and, for Calc, what each line is worth.
//
// The four modes are plain text, JSON, Markdown and Calc: JSON and
// Markdown highlight with the editor's own languages, and Calc highlights
// numbers, names and operators and shows each line's result at its end.
package editor

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	uieditor "github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/Marlowick/DevTote/internal/core/diagram"
	"github.com/Marlowick/DevTote/internal/tools/diagramblock"
	"github.com/Marlowick/DevTote/internal/tools/editor/codec"
	"github.com/Marlowick/DevTote/internal/tools/editor/convert"
	"github.com/Marlowick/DevTote/internal/tools/editor/curl"
	"github.com/Marlowick/DevTote/internal/tools/editor/jq"
	"github.com/Marlowick/DevTote/internal/tools/editor/merMarkdown"
	"github.com/Marlowick/DevTote/internal/tools/editor/plantuml"
	"github.com/Marlowick/DevTote/internal/tools/editor/qr"
	"github.com/Marlowick/DevTote/internal/tools/editor/regexpanel"
	"github.com/Marlowick/DevTote/internal/tools/editor/urlparse"

	"github.com/Marlowick/DevTote/internal/core/calc"
	"github.com/Marlowick/DevTote/internal/l10n"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// Mode says how a tab's text is read.
type Mode string

const (
	// Plain is text with no highlighting of its own.
	Plain Mode = "plain"
	// JSON highlights JSON, and says where it is wrong.
	JSON Mode = "json"
	// Markdown highlights Markdown.
	Markdown Mode = "markdown"
	// Calc evaluates one expression per line, and shows each line's result
	// at its end.
	Calc Mode = "calc"
)

// Modes returns the modes the editor offers, in the order its menu lists
// them.
func Modes() []Mode { return []Mode{Plain, JSON, Markdown, Calc} }

// String names the mode as a person reads it.
func (m Mode) String() string {
	switch m {
	case JSON:
		return "JSON"
	case Markdown:
		return "Markdown"
	case Calc:
		return l10n.T("mode.calc")
	default:
		return l10n.T("mode.plain")
	}
}

// language returns the editor language that highlights the mode, nil for
// text. Calc has one of the app's own.
func (m Mode) language() *uieditor.Language {
	switch m {
	case JSON:
		return uieditor.LanguageFor("a.json")
	case Markdown:
		return uieditor.LanguageFor("a.md")
	case Calc:
		return calcLanguage
	default:
		return nil
	}
}

// starts returns the text a new tab of the mode opens with, so that a
// first look at a mode shows what it does.
func (m Mode) starts() string {
	switch m {
	case JSON:
		return l10n.Raw("sample.json")
	case Markdown:
		return l10n.Raw("sample.markdown")
	case Calc:
		return l10n.Raw("sample.calc")
	default:
		return ""
	}
}

// Descriptor names a mode for the registry and the app's menus.
type Descriptor struct {
	// Name is the registry key, and the mode stored with a tab.
	Name string
	// Title names it in menus, and opens a tab with it as its title when
	// the tab is the first of its kind.
	Title string
	// Detail says what the mode is for, in the command palette.
	Detail string
	// Keywords are the palette's search aliases.
	Keywords string
}

// descriptors returns the descriptor of each mode.
func descriptors() []Descriptor {
	return []Descriptor{
		{
			Name:     string(Plain),
			Title:    l10n.T("tool.plain.title"),
			Detail:   l10n.T("tool.plain.detail"),
			Keywords: l10n.Search("tool.plain.search"),
		},
		{
			Name:     string(JSON),
			Title:    l10n.T("tool.json.title"),
			Detail:   l10n.T("tool.json.detail"),
			Keywords: l10n.Search("tool.json.search"),
		},
		{
			Name:     string(Markdown),
			Title:    l10n.T("tool.markdown.title"),
			Detail:   l10n.T("tool.markdown.detail"),
			Keywords: l10n.Search("tool.markdown.search"),
		},
		{
			Name:     string(Calc),
			Title:    l10n.T("tool.calc.title"),
			Detail:   l10n.T("tool.calc.detail"),
			Keywords: l10n.Search("tool.calc.search"),
		},
	}
}

// Descriptors returns the descriptors of every mode.
func Descriptors() []Descriptor { return descriptors() }

// DescriptorFor returns the descriptor of a mode.
func DescriptorFor(m Mode) (Descriptor, bool) {
	for _, d := range descriptors() {
		if d.Name == string(m) {
			return d, true
		}
	}
	return Descriptor{}, false
}

// Tab is one text being edited, in one mode.
type Tab struct {
	id    workspace.TabID
	name  string
	mode  Mode
	buf   *uieditor.Buffer
	state *uieditor.State
	// path is the file the tab is saved to, "" until it has one, as a tab
	// that was never opened from a file.
	path string
	// modeChosen records that the reader picked the mode by hand, which
	// opening a file does not override.
	modeChosen bool
	// disk is the file as the tab last read or wrote it, which tells a
	// change made elsewhere from the tab's own save.
	disk externalChange

	// sheet is the Calc evaluation of the text, nil in other modes.
	sheet *calc.Sheet
	// sheetText is the text the sheet was evaluated from, so that a frame
	// that changed nothing does not evaluate again.
	sheetText string
	// results holds the inlays that show each line's result, and shown
	// whether they were set on the editor.
	results []uieditor.Inlay
	shown   bool

	// preview shows the Markdown rendered instead of its source.
	preview bool
	// md is the Markdown view's options, which read front matter as
	// metadata rather than as text.
	md markdown.Options
	// formatErr is what formatting last failed with, shown in the status
	// bar until the text changes.
	formatErr error
	// diags is where the text stops being JSON, underlined in the editor,
	// with diagText and diagVersion the text they were made from, so that a
	// frame that changed nothing checks nothing.
	diags       []uieditor.Diagnostic
	diagText    string
	diagVersion uint64
	// trustText is the text the diagrams were allowed for: changing it takes
	// the answer back, and trustAsk is how the question is put.
	trustText string
	trustAsk  func(ask func(bool), languages []string)
	// notesFolder is the person's notes folder, whose files need no asking.
	notesFolder string

	// split shows the Markdown source and its rendering side by side, with
	// splitShare the part of the tab the source takes. previewScroll and
	// splitSync keep the panes at the same document position as either moves.
	split         bool
	splitShare    splitShare
	previewScroll ui.ScrollState
	splitSync     splitScroll
	// panel is the tool shown beside the text, and share how much of the
	// tab the text takes: a tab has one right half, so one tool at a time.
	// panelInput is what the tool reads: the editor's text, or the
	// selection captured when it was opened from the context menu.
	panel      panelKind
	panelInput panelInput
	share      splitShare
	// menuInput is what the context menu was opened with. The editor
	// collapses a selection on the secondary press before its menu is
	// built, so the capture-phase observer keeps the selection from just
	// before that press; a later panel command uses it.
	menuInput panelInput
	// writeBackRefused says the last write-back could not find its range,
	// and writeBackMoved says it found it somewhere else; both are cleared
	// by the panel, which says so beside its answer.
	writeBackRefused bool
	writeBackMoved   bool
	// notice runs a message on the UI thread once a write-back happened
	// somewhere the person did not expect. The app sets it.
	notice func(string)
	// saveDialog asks where a tool's answer goes, and after runs work on the
	// UI thread once a dialog answered elsewhere. The app sets both.
	saveDialog func(title, name string) (string, error)
	after      func(func())
	// copiedKey names the result last copied, which says so for a moment.
	copiedKey string

	// diagrams are the pictures the note's fenced blocks drew, by their
	// source: kept for as long as the tab, so that reading the note again
	// does not draw them again.
	diagrams *diagramblock.Blocks

	// jq is the panel of the jq tool. reload asks the window for a frame
	// when a panel's run ends, and the app gives it when it makes the tab.
	jq jq.State
	// regex is the panel of the regular expression tool.
	regex regexpanel.State

	// The panels beside the text: each reads the document it is shown next
	// to, and each keeps what it drew across frames.
	url      urlparse.State
	qr       qr.State
	codec    codec.State
	conv     convert.State
	mermaid  merMarkdown.State
	plantuml plantuml.State
	curl     curl.State

	// The flags that say a program is drawing: the loader shows until the
	// answer comes.
	qrBusy       bool
	mermaidBusy  bool
	plantumlBusy bool
	reload       func(func())
	// lifetime cancels every background helper when this tab closes.
	lifetime context.Context
	cancel   context.CancelFunc
	closed   bool
}

// New returns a factory that makes a tab of mode m, named after the tabs of
// that mode already open in o.
func New(m Mode, o Opener) workspace.Factory {
	return func(id workspace.TabID) (workspace.Tab, error) {
		buf := uieditor.NewBuffer(m.starts())
		buf.SetLanguage(m.language())
		lifetime, cancel := context.WithCancel(context.Background())
		t := &Tab{
			id:       id,
			name:     nameFor(m, o),
			mode:     m,
			buf:      buf,
			state:    &uieditor.State{Buffer: buf, Label: m.String(), SoftWrap: true},
			lifetime: lifetime,
			cancel:   cancel,
		}
		t.diagrams = diagramblock.New(lifetime, t.dispatch)
		t.state.ContextMenu = t.toolContextMenu
		// Code blocks wrap instead of scrolling sideways, so every line of a
		// rendered Markdown document stays readable in the preview.
		t.md.WrapCode = true
		// A note's fenced diagrams are drawn rather than shown as code,
		// with the program each language names.
		t.md.Code = map[string]func(c *ui.Context, b *markdown.CodeBlockView){
			string(diagram.Mermaid):  t.diagrams.Builder(diagram.Mermaid),
			string(diagram.PlantUML): t.diagrams.Builder(diagram.PlantUML),
		}
		return t, nil
	}
}

// Opener is what a factory asks for the tabs already open, to number the
// one it makes.
type Opener interface {
	Tabs() []workspace.Tab
}

// nameFor returns the name of a new tab of mode m: Untitled, with the mode
// for a mode that adds syntax, then "2", "3"… for the tabs of that mode
// already open. Saved documents take their file's name instead.
func nameFor(m Mode, o Opener) string {
	base := l10n.T("workspace.untitled")
	if m != Plain {
		base += " " + m.String()
	}
	n := 0
	for _, tab := range o.Tabs() {
		if t, ok := tab.(*Tab); ok && t.mode == m {
			n++
		}
	}
	if n == 0 {
		return base
	}
	return base + " " + itoa(n+1)
}

// itoa is strconv.Itoa, kept here so that the package reads one dependency
// fewer.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte('0' + i%10)
		i /= 10
	}
	return string(b[p:])
}

// ID implements workspace.Tab.
func (t *Tab) ID() workspace.TabID { return t.id }

// Title implements workspace.Tab: the file's name, or the name the tab was
// made with. Unsaved changes are the tab bar's dot, not part of the name: a
// title ending in a mark is the same name to every reader that compares one.
func (t *Tab) Title() string { return t.name }

// Dirty implements workspace.Saver, which the tab bar draws its dot from.
func (t *Tab) IsDirty() bool { return t.Dirty() }

// Kind implements workspace.Tab.
func (t *Tab) Kind() workspace.Kind { return workspace.KindEditor }

// Mode returns the tab's mode.
func (t *Tab) Mode() Mode { return t.mode }

// SetMode changes how the text is read, keeping it. A mode the reader
// changes by hand stays as files are opened into the tab.
func (t *Tab) SetMode(m Mode) {
	if m == t.mode {
		return
	}
	t.modeChosen = true
	t.mode = m
	if m != Markdown {
		t.preview = false
	}
	t.buf.SetLanguage(m.language())
	// The results of Calc no longer apply, and the buffer's language
	// changed, so the editor is told afresh next frame.
	t.sheet, t.sheetText = nil, ""
	t.results, t.shown = nil, false
}

// Text returns the tab's text.
func (t *Tab) Text() string { return t.buf.String() }

// SetText replaces the text, as an edit that leaves the tab dirty.
func (t *Tab) SetText(s string) { t.buf.Set(s) }

// Buffer returns the buffer the editor edits, for the app to copy and save.
func (t *Tab) Buffer() *uieditor.Buffer { return t.buf }

// Dirty implements workspace.Saver.
func (t *Tab) Dirty() bool { return t.buf.Modified() }

// Location implements workspace.Saver: the file the tab is saved to.
func (t *Tab) Location() string { return t.path }

// Save implements workspace.Saver, writing to the tab's file. A tab with no
// file yet returns ErrNoPath, and the app asks where to put it.
func (t *Tab) Save() error { return t.SaveFile() }

// Close cancels background helpers and makes late callbacks harmless. It is
// idempotent because workspace close and application shutdown can both run.
func (t *Tab) Close() error {
	if t.closed {
		return nil
	}
	t.closed = true
	if t.cancel != nil {
		t.cancel()
	}
	t.jq.Stop()
	if t.diagrams != nil {
		t.diagrams.Close()
	}
	return nil
}

// SetNotesFolder names the folder whose Markdown files are the person's own
// notes: a file read from it draws its diagrams without asking, since the
// words are theirs.
func (t *Tab) SetNotesFolder(dir string) {
	t.notesFolder = dir
	// A document already open from that folder is the person's own, which
	// needs no question: it was opened before the folder was known.
	if t.diagrams != nil && t.path != "" && within(t.path, dir) {
		t.diagrams.TrustOwn()
	}
}

// within reports whether path is dir or under it.
func within(path, dir string) bool {
	path, dir = filepath.Clean(path), filepath.Clean(dir)
	if dir == "" || dir == "." {
		return false
	}
	return path == dir || strings.HasPrefix(path, dir+string(filepath.Separator))
}

// SetTrustPrompt gives the tab the way to ask whether this document's fenced
// diagrams may be drawn, and the way to say that the answer changed.
//
// A diagram is drawn by a program on this computer, turning text that may
// have come from anyone into an invocation: the question is asked once per
// document, where the diagram is, and the note is source until it is
// answered.
func (t *Tab) SetTrustPrompt(prompt func(ask func(bool), languages []string), changed func()) {
	if t.diagrams == nil {
		return
	}
	t.trustAsk = prompt
	t.diagrams.SetTrustPrompt(func(answer func(bool)) {
		prompt(func(trusted bool) { answer(trusted) }, t.askedDiagramLanguages())
	}, changed)
}

// askedDiagramLanguages names the diagrams the question is about, which the
// cache knows as the kind of the block that asked.
func (t *Tab) askedDiagramLanguages() []string {
	if t.diagrams == nil {
		return nil
	}
	if lang := string(t.diagrams.AskedLanguage()); lang != "" {
		return []string{lang}
	}
	return nil
}

// TrustDiagrams records the answer for this document's diagrams.
func (t *Tab) TrustDiagrams(trusted bool) {
	if t.diagrams != nil {
		t.diagrams.Trust(trusted)
	}
}

// DiagramsTrusted reports whether this document's diagrams may be drawn.
func (t *Tab) DiagramsTrusted() bool {
	return t.diagrams != nil && t.diagrams.Trusted()
}

// SetNotice gives the tab the way to say something about a write-back,
// which the app shows over the window.
func (t *Tab) SetNotice(fn func(string)) { t.notice = fn }

// toast says msg when the tab has a way to; a tab in a test keeps it to a
// flag only.
func (t *Tab) toast(msg string) {
	if t.notice != nil {
		t.notice(msg)
	}
}

// dispatch applies a background result only while the tab is alive. The
// reload callback itself may run later, so the check is repeated inside it.
func (t *Tab) dispatch(fn func()) {
	if t.closed {
		return
	}
	if t.reload == nil {
		fn()
		return
	}
	t.reload(func() {
		if !t.closed {
			fn()
		}
	})
}

// View implements workspace.Tab: the text, and nothing above it. The
// mode and what the text is worth are in the window's status bar, where a
// reader looks for them, rather than in a bar of the tab's own.
func (t *Tab) View(c *ui.Context) {
	t.applyTheme(c.Theme())
	t.diagnoseJSON()
	t.advanceJQ()
	// A note whose words changed is a note nobody answered for: its
	// diagrams are source again until they are allowed once more. Only an
	// allowed note is answered for at all, so a note left as source asks
	// nothing as it is typed in.
	if t.diagrams != nil {
		// A Markdown file read from the notes folder is the person's own
		// note: its diagrams draw without asking, as the notebook's cards
		// do.
		if t.notesFolder != "" && t.path != "" && within(t.path, t.notesFolder) {
			t.diagrams.TrustOwn()
		}
		text := t.buf.String()
		if text != t.trustText {
			// The renderers of the text that was allowed are stopped here,
			// in the frame the new text is laid out, rather than waiting
			// for one of them to come back: a cancelled renderer asks for
			// no frame, and the note would draw with its old answer.
			if t.diagrams.Trusted() {
				t.diagrams.Revoke()
			}
			// A new text is a new cache: its blocks were keyed by the old
			// source, and their pictures are of words that are gone.
			t.diagrams.Reset()
			t.trustText = text
		}
	}
	switch {
	case t.panel != panelNone:
		t.viewPanel(c)
	case t.split && t.mode == Markdown:
		t.viewSplit(c)
	case t.mode == Calc:
		t.viewCalc(c)
	case t.mode == Markdown && t.preview:
		t.viewMarkdown(c)
	default:
		t.editorView(c, "text").Grow(1).FillWidth()
	}
}

// editorView builds the source with the input observer that keeps the
// selection a secondary press would otherwise collapse before the context
// menu is built.
func (t *Tab) editorView(c *ui.Context, key string) ui.Element {
	return uieditor.View(c.Key(key), t.state).ObserveInput(t.observePointer)
}

// observePointer runs before the editor handles a pointer press. A
// secondary press opens the context menu, so what is selected just before
// it is kept for the panel a tool command opens; a primary press starts
// over with no remembered selection.
func (t *Tab) observePointer(ev ui.InputEvent) {
	if ev.Kind != ui.InputPointerDown {
		return
	}
	if ev.Button != 1 {
		t.menuInput = panelInput{}
		return
	}
	t.menuInput = panelInput{source: inputEditor}
	if selected, ok := t.selectedInput(); ok {
		t.menuInput = selected
	}
}

// applyTheme gives the code editor GitHub's syntax colors, updating them
// only when the window's appearance changes.
func (t *Tab) applyTheme(theme *ui.Theme) {
	if t.state.Theme == nil || t.state.Theme.Background != theme.Background {
		t.state.Theme = uitheme.CodeTheme(theme)
	}
}

// ModeIndex returns mode m's place in the list the window's mode control
// shows, so that choosing there picks the mode.
func ModeIndex(m Mode) int { return modeIndex(m) }

// ModeAt returns the mode at index i of that list.
func ModeAt(i int) Mode {
	modes := Modes()
	if i < 0 || i >= len(modes) {
		return Plain
	}
	return modes[i]
}

// Cursor returns the caret's line and column, from 1, for the status bar.
func (t *Tab) Cursor() (line, col int) {
	p := t.state.CursorPos()
	return p.Line + 1, p.Col + 1
}

// modeIndex returns m's place in Modes.
func modeIndex(m Mode) int {
	for i, x := range Modes() {
		if x == m {
			return i
		}
	}
	return 0
}

// viewCalc builds the editor with a result at the end of each line that
// has one.
func (t *Tab) viewCalc(c *ui.Context) {
	// The text is evaluated once per change, not once per frame: typing
	// keeps the results in view until what is worth showing changes.
	if text := t.buf.String(); text != t.sheetText {
		t.sheetText = text
		t.sheet = calc.Evaluate(text)
		t.results = resultsOf(t.sheet, text)
		t.shown = false
	}
	if !t.shown {
		t.state.SetInlays(t.results)
		t.shown = true
	}
	t.editorView(c, "text").Grow(1).FillWidth()
}

// resultsOf returns the inlays that show each line's result at its end.
func resultsOf(sheet *calc.Sheet, text string) []uieditor.Inlay {
	if sheet == nil {
		return nil
	}
	var starts []int
	off := 0
	for _, line := range strings.Split(text, "\n") {
		starts = append(starts, off)
		off += len(line) + 1
	}
	out := make([]uieditor.Inlay, 0, len(sheet.Lines()))
	for _, line := range sheet.Lines() {
		r := line.Result()
		if r == "" {
			continue
		}
		i := line.Number - 1
		if i < 0 || i >= len(starts) {
			continue
		}
		// Trailing keeps the caret before the result and a selection to
		// the end of the line from covering it.
		out = append(out, uieditor.Inlay{
			Offset:   starts[i] + len(line.Text),
			Text:     "  " + r,
			Trailing: true,
			Ellipsis: "…",
		})
	}
	return out
}

// StatusItems implements workspace.Status: the mode as a choice at the start
// of the bar, where the caret is, and what the mode offers to do at its end.
func (t *Tab) StatusItems() []workspace.StatusItem {
	labels := make([]string, 0, len(Modes()))
	for _, m := range Modes() {
		labels = append(labels, m.String())
	}
	items := []workspace.StatusItem{{
		ID:      "mode",
		Kind:    workspace.StatusChoice,
		Label:   l10n.T("editor.mode"),
		Options: labels,
		Chosen:  ModeIndex(t.mode),
		Choose:  func(i int) { t.SetMode(ModeAt(i)) },
	}}

	line, col := t.Cursor()
	items = append(items, workspace.StatusItem{
		Kind:  workspace.StatusText,
		Label: l10n.Tf("editor.position", map[string]any{"line": line, "column": col}),
	})
	items = append(items, workspace.StatusItem{
		Kind:  workspace.StatusText,
		Label: l10n.Tf("editor.lines", map[string]any{"count": t.state.Buffer.LineCount()}),
	})

	// The bar offers only what a JSON document is read through: the two
	// rewrites and jq. Everything else — previews, escapes, the regex panel —
	// lives in the command palette and the context menu, so that the corner
	// stays quiet in other modes.
	//
	// Markdown keeps its two views there: the rendered note and the source
	// beside it are what a person switches between while writing, and a
	// command hidden behind a chord is a view they never find.
	if t.mode == Markdown {
		items = append(items,
			workspace.StatusItem{
				ID:     "preview",
				Kind:   workspace.StatusAction,
				Label:  l10n.T("editor.preview"),
				Icon:   previewIcon,
				Detail: l10n.T("editor.previewHint"),
				Active: t.preview && !t.split,
				Run:    func() { t.RunAction("preview") },
			},
			workspace.StatusItem{
				ID:     "split",
				Kind:   workspace.StatusAction,
				Label:  l10n.T("editor.split"),
				Icon:   splitIcon,
				Detail: l10n.T("editor.splitHint"),
				Active: t.split,
				Run:    func() { t.RunAction("split") },
			},
		)
	}
	if t.mode == JSON {
		items = append(items,
			workspace.StatusItem{
				ID:     "format",
				Kind:   workspace.StatusAction,
				Label:  l10n.T("editor.format"),
				Icon:   formatIcon,
				Detail: l10n.T("editor.formatHint"),
				Run:    func() { t.RunAction("format") },
			},
			workspace.StatusItem{
				ID:     "minify",
				Kind:   workspace.StatusAction,
				Label:  l10n.T("editor.minify"),
				Icon:   minifyIcon,
				Detail: l10n.T("editor.minifyHint"),
				Run:    func() { t.RunAction("minify") },
			},
			workspace.StatusItem{
				ID:     "jq",
				Kind:   workspace.StatusAction,
				Label:  "jq",
				Detail: panelDetail(panelJQ),
				Active: t.panel == panelJQ,
				Run:    t.ToggleJQ,
			},
		)
	}
	if t.formatErr != nil {
		// The complaint is an action of its own, in the danger ink: a line
		// of muted text among the counts is a line nobody reads.
		items = append(items, workspace.StatusItem{
			ID:     "format-error",
			Kind:   workspace.StatusAction,
			Label:  l10n.Tf("editor.invalidJSON", map[string]any{"error": firstLine(t.formatErr.Error())}),
			Detail: t.formatErr.Error(),
			Run: func() {
				// A press goes to the line it names, which is where the
				// fix is.
				t.showFormatErrorLine()
			},
		})
	}
	return items
}

// showFormatErrorLine puts the caret on the line a failed rewrite names: the
// message carries the offset of the byte JSON stopped at, and that line is
// what the person has to look at.
func (t *Tab) showFormatErrorLine() {
	var se *json.SyntaxError
	if !errors.As(t.formatErr, &se) || se.Offset <= 0 {
		return
	}
	offset := int(se.Offset) - 1
	if offset > t.buf.Len() {
		offset = t.buf.Len()
	}
	line := t.buf.Pos(offset).Line
	t.state.GoTo(uieditor.Pos{Line: line})
}

// firstLine returns the first line of s, which is what a bar has room for.
func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// Diagnostics returns where the text stops being JSON, for the app to read
// from a test: it is the editor's own list, shown under the text.
func (t *Tab) Diagnostics() []uieditor.Diagnostic { return t.state.Diagnostics() }
