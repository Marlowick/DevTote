// Package diff is the diff tool. It is entered two ways:
//
//   - "New diff" starts as a page: A holds the tab it was opened over,
//     and B waits empty, each taking its text from wherever suits: typed
//     and pasted, another tab, or a file.
//   - "Preview diff" takes a diff as a tool wrote it — `diff a.txt b.txt`,
//     git, and the like — reads its two texts back, and shows what it says
//     with the tool's own controls.
//
// The tab lays out in three parts:
//
//  1. the inputs, A ⇄ B, each choosing where its text comes from;
//  2. the options: how the texts are read, how they are shown, and the
//     button that compares them;
//  3. the result, which loads while the comparison is being made.
package diff

import (
	"context"
	"fmt"

	"github.com/egoist/mygo/ui"
	uieditor "github.com/egoist/mygo/ui/editor"

	"github.com/Marlowick/DevTote/internal/core/diff"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/side"
	"github.com/Marlowick/DevTote/internal/ui/components"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// Entry says how a comparison was started, which decides what it shows
// first.
type Entry int

const (
	// NewDiff starts with two sides to fill.
	NewDiff Entry = iota
	// PreviewDiff starts with a box to paste a diff into.
	PreviewDiff
)

// Tab is one comparison.
type Tab struct {
	id     workspace.TabID
	number int
	old    side.Side
	new    side.Side

	// entry is how the comparison was started.
	entry Entry
	// pasted is the diff text typed in the preview entry, and pasteOpen
	// whether the box that takes it shows.
	pasted    string
	pasteOpen bool
	pasteErr  string
	// pasteEditor holds the pasted diff, kept across frames.
	pasteEditor *uieditor.State
	// pasteShare is the percentage of the tab its box takes.
	pasteShare float32

	// state is the viewer, made once the sides hold something.
	state *uieditor.DiffState
	// format says how the texts are read before they are compared, its
	// options, and what it last compared.
	format      diff.Format
	formatName  string
	jsonOpts    diff.JSONOptions
	comparedOld string
	comparedNew string

	// run asks for a comparison; running says one is being made, and
	// resultReady says one has been made at least once.
	run         bool
	running     bool
	resultReady bool
	// ctx is the tab's lifetime and taskCancel cancels the comparison in
	// flight; compareGen drops a result from an older or canceled request.
	ctx         context.Context
	cancel      context.CancelFunc
	taskCancel  context.CancelFunc
	compareGen  uint64
	reload      func(func())
	closed      bool
	sideErr     string
	editDraft   string
	editDraftOK bool
	editSide    *side.Side

	// formatErr is what a format failed to read, shown in the status bar,
	// and noChange reports that the texts compare equal.
	formatErr error
	noChange  bool

	// layout is the viewer's: side by side, or one under the other.
	layout uieditor.DiffLayout

	// tabsFn and readTab and readFile are what the sides read other tabs
	// and files with, given by the app.
	tabsFn   func() []workspace.Tab
	readTab  func(id workspace.TabID) (string, bool)
	readFile func(path string) (string, error)
	// pickFile asks the app for a file for a side.
	pickFile func(s *side.Side)
}

// Opener is what a factory asks for the tabs already open, to number the
// one it makes.
type Opener interface {
	Tabs() []workspace.Tab
}

// New returns a factory for a comparison started with entry.
func New(o Opener, entry Entry) workspace.Factory {
	return func(id workspace.TabID) (workspace.Tab, error) {
		ctx, cancel := context.WithCancel(context.Background())
		t := &Tab{
			id:         id,
			number:     nextNumber(o, entry),
			entry:      entry,
			layout:     uieditor.DiffSplit,
			jsonOpts:   diff.DefaultJSONOptions(),
			pasteShare: 40,
			ctx:        ctx,
			cancel:     cancel,
		}
		t.old = side.Side{Label: "Old"}
		t.new = side.Side{Label: "New"}
		// A comparison opens as a page, not as two edit dialogs: A may have
		// text from the tab that opened it, and B waits for its own.
		t.pasteOpen = entry == PreviewDiff
		return t, nil
	}
}

// nextNumber numbers comparisons of the same kind already open.
func nextNumber(o Opener, entry Entry) int {
	n := 1
	for _, tab := range o.Tabs() {
		if d, ok := tab.(*Tab); ok && d.entry == entry {
			n++
		}
	}
	return n
}

// ID implements workspace.Tab.
func (t *Tab) ID() workspace.TabID { return t.id }

// Title implements workspace.Tab.
func (t *Tab) Title() string {
	base := l10n.T("diff.title")
	if t.entry == PreviewDiff {
		base = l10n.T("diff.previewTitle")
	}
	if t.number <= 1 {
		return base
	}
	return l10n.Tf("diff.numbered", map[string]any{"name": base, "number": t.number})
}

// Kind implements workspace.Tab.
func (t *Tab) Kind() workspace.Kind { return workspace.KindTool }

// Close implements workspace.Tab: it cancels the comparison in flight and
// makes a late result harmless.
func (t *Tab) Close() error {
	if t.closed {
		return nil
	}
	t.closed = true
	t.cancelCompare()
	if t.cancel != nil {
		t.cancel()
		t.cancel = nil
	}
	return nil
}

// SetReload gives the tab the app's way to run a background result on the
// UI thread and ask for a frame.
func (t *Tab) SetReload(fn func(func())) { t.reload = fn }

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

// SetReader gives the tool what it reads other tabs and files with. The app
// calls it once, when it makes the tab.
func (t *Tab) SetReader(tabs func() []workspace.Tab, readTab func(workspace.TabID) (string, bool), readFile func(path string) (string, error)) {
	t.tabsFn, t.readTab, t.readFile = tabs, readTab, readFile
}

// SeedOld gives the comparison its old text as it opens, with neither side
// showing its editor: A is the text of the tab that opened the comparison,
// and B waits for its own.
func (t *Tab) SeedOld(text string) {
	t.old = side.Side{Label: "Old"}
	t.new = side.Side{Label: "New"}
	t.old.SetCollapsed(text)
	t.comparedOld, t.comparedNew = "", ""
}

// Debug returns what the comparison holds, for tests.
func (t *Tab) Debug() (oldText, newText string, layout uieditor.DiffLayout) {
	if t.state == nil {
		return "", "", t.layout
	}
	return t.state.Old.String(), t.state.New.String(), t.state.Layout
}

// DebugRun reports the comparison's state, for tests.
func (t *Tab) DebugRun() (run, running, ready bool) { return t.run, t.running, t.resultReady }

// Old and New return the sides, for a command that fills them. Setting a
// side's text is followed by Compare, which asks for the comparison again.
func (t *Tab) Old() *side.Side { return &t.old }
func (t *Tab) New() *side.Side { return &t.new }

// SetFormat chooses how the texts are read, and asks for the comparison
// again, as the format menu does.
func (t *Tab) SetFormat(f diff.Format) {
	t.format = f
	t.formatName = f.String()
	t.compareAgain()
}

// Layer returns the viewer's layout, for tests.
func (t *Tab) Layer() uieditor.DiffLayout { return t.layout }

// Compare asks for the comparison again, as the button does.
func (t *Tab) Compare() {
	t.comparedOld, t.comparedNew = "", ""
	t.run = true
}

// View implements workspace.Tab, in its three parts.
//
// The comparison asked for is made as the frame is built, so that the
// loader shows in the frame that asks and the result in the one after.
func (t *Tab) View(c *ui.Context) {
	theme := c.Theme()
	t.advance()
	if t.entry == PreviewDiff && t.pasteOpen {
		t.viewPaste(c)
		return
	}
	ui.Column(c.Key("diff")).Fill().Children(func() {
		t.viewInputs(c, theme)
		t.viewOptions(c, theme)
		t.viewResult(c, theme)
	})
	// A side typed into is edited in a dialog over the window, which gives
	// the comparison the whole tab while it is read.
	t.viewEditorDialog(c, theme)
}

// viewInputs builds the first part: A ⇄ B, each choosing where its text
// comes from, and the arrow between them that swaps the two.
func (t *Tab) viewInputs(c *ui.Context, theme *ui.Theme) {
	ui.Row(c.Key("inputs")).Shrink(0).Padding(6, 12).Gap(8).
		AlignItems(ui.Center).Background(uitheme.SurfaceLow(theme)).
		BorderWidth(0, 0, 1, 0).BorderColor(theme.Border).
		Children(func() {
			// The sides take equal room, so that A and B read as the two
			// ends of one comparison, with the arrow between them.
			ui.Row(c.Key("a")).Grow(1).AlignItems(ui.Center).Children(func() {
				t.old.Row(c, "A", t.otherTabOptions(), t.pickFileFor(&t.old))
				ui.Box(c).Grow(1)
			})
			swap := ui.Box(c.Key("swap")).Shrink(0).Size(28, 28).Center().
				Radius(uitheme.RadiusSmall).Focusable().Role(ui.RoleButton).
				Label(l10n.T("diff.swapHint"))
			swap.Children(func() { ui.Text(c, "⇄").FontSize(14) })
			if swap.Hovered() {
				swap.Background(uitheme.SurfaceHigh(theme))
			}
			if swap.Clicked() {
				t.old, t.new = t.new, t.old
				t.old.Label, t.new.Label = "Old", "New"
				t.comparedOld, t.comparedNew = "", ""
				t.run = true
			}
			ui.Row(c.Key("b")).Grow(1).AlignItems(ui.Center).Children(func() {
				t.new.Row(c, "B", t.otherTabOptions(), t.pickFileFor(&t.new))
				ui.Box(c).Grow(1)
			})
			if t.entry == PreviewDiff {
				if ui.Button(c.Key("paste-again"), l10n.T("diff.paste")).Clicked() {
					t.pasteOpen = true
				}
			}
		})
}

// pickFileFor returns the function that asks for a file for s, reporting
// what went wrong in the row when one cannot be read.
func (t *Tab) pickFileFor(s *side.Side) func() {
	return func() {
		if t.pickFile == nil {
			return
		}
		t.pickFile(s)
	}
}

// SetPicker gives the tool the way to ask for a file, which the app does
// with the system's dialog on a goroutine of its own.
func (t *Tab) SetPicker(fn func(s *side.Side)) { t.pickFile = fn }

// formatLabel localizes DevTote's Plain format while retaining protocol names.
func formatLabel(f diff.Format) string {
	if f == diff.Plain {
		return l10n.T("diff.format.plain")
	}
	return f.String()
}

// viewOptions builds the second part: how the texts are read on the left,
// how they are shown and the button that compares them on the right.
func (t *Tab) viewOptions(c *ui.Context, theme *ui.Theme) {
	ui.Row(c.Key("options")).Shrink(0).Padding(6, 8).Gap(8).
		AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(theme.Border).
		Children(func() {
			// Left: the format, and the options it has.
			labels := make([]string, 0, 3)
			for _, f := range diff.Formats() {
				labels = append(labels, formatLabel(f))
			}
			t.formatName = formatLabel(t.format)
			// The label says what the menu chooses, which its values do
			// not: "Plain" alone could be a layout as much as a format.
			ui.Text(c, l10n.T("diff.compareAs")).FontSize(11).TextColor(theme.TextMuted)
			ui.Select(c.Key("format"), &t.formatName, labels).
				Label(l10n.T("diff.compareHint")).Width(110).Radius(uitheme.RadiusSmall)
			for i, f := range diff.Formats() {
				if labels[i] == t.formatName && f != t.format {
					t.format = f
					t.comparedOld, t.comparedNew = "", ""
					t.run = true
				}
			}
			if t.format == diff.JSON {
				t.viewJSONOptions(c, theme)
			}

			ui.Box(c).Grow(1)

			// Right: how the result is shown, and the button that makes it.
			// The segments are Unified then Split, so that the words read
			// in the order they sit; the layouts are named the other way
			// round, which is why the choice is mapped rather than cast.
			layout := 0
			if t.layout == uieditor.DiffSplit {
				layout = 1
			}
			segments := ui.Segmented(c.Key("layout"), &layout, l10n.T("diff.unified"), l10n.T("diff.split"))
			if segments.Changed() {
				t.layout = []uieditor.DiffLayout{uieditor.DiffUnified, uieditor.DiffSplit}[layout]
			}
			run := ui.PrimaryButton(c.Key("run"), l10n.T("diff.title"))
			run.Disabled(t.running)
			if run.Clicked() {
				t.comparedOld, t.comparedNew = "", ""
				t.run = true
			}
			if t.running {
				cancel := ui.Button(c.Key("cancel"), l10n.T("action.cancel")).Height(28)
				if cancel.Clicked() {
					t.cancelCompare()
				}
			}

			// What the last comparison came to, beside the button that
			// makes the next one.
			if t.resultReady && t.state != nil && !t.running && !t.state.Comparing() {
				added, deleted := t.state.Stats()
				ui.Textf(c, "+%d −%d", added, deleted).FontSize(11).TextColor(theme.TextMuted)
				if t.noChange {
					ui.Text(c, l10n.T("diff.identical")).FontSize(11).TextColor(theme.TextMuted)
				}
			}
		})
}

// viewJSONOptions builds what JSON is read by: its keys, its indent and how
// it writes characters outside ASCII.
//
// Each option is a label and its control, held together with a gap, and the
// options are spaced apart: a label set loose in the row would run into the
// control after it.
func (t *Tab) viewJSONOptions(c *ui.Context, theme *ui.Theme) {
	ui.Row(c.Key("json-options")).Shrink(0).Gap(14).AlignItems(ui.Center).Children(func() {
		// Sort keys: the label, then the box.
		ui.Row(c.Key("opt-sort")).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c, l10n.T("diff.sortKeys")).FontSize(11).TextColor(theme.TextMuted)
			sortKeys := t.jsonOpts.SortKeys
			ui.Checkbox(c.Key("sortkeys"), &sortKeys, "").
				Label(l10n.T("diff.sortKeysHint"))
			if sortKeys != t.jsonOpts.SortKeys {
				t.jsonOpts.SortKeys = sortKeys
				t.compareAgain()
			}
		})

		// Indent: the label, the field, and the arrows that step it.
		ui.Row(c.Key("opt-indent")).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c, l10n.T("diff.indent")).FontSize(11).TextColor(theme.TextMuted)
			indent := float64(t.jsonOpts.Indent)
			numberField(c, "indent", l10n.T("diff.indent"), &indent, 0, 8, 1, func() {
				t.jsonOpts.Indent = int(indent)
				t.compareAgain()
			})
		})

		// ensure_ascii: the label, then the box.
		ui.Row(c.Key("opt-ascii")).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "ensure_ascii").FontSize(11).TextColor(theme.TextMuted)
			ensureASCII := t.jsonOpts.EnsureASCII
			ui.Checkbox(c.Key("ascii"), &ensureASCII, "").
				Label(l10n.T("diff.asciiHint"))
			if ensureASCII != t.jsonOpts.EnsureASCII {
				t.jsonOpts.EnsureASCII = ensureASCII
				t.compareAgain()
			}
		})
	})
}

// compareAgain asks for a comparison with the options as they are now.
func (t *Tab) compareAgain() {
	t.comparedOld, t.comparedNew = "", ""
	t.run = true
}

// viewResult builds the third part: the comparison, or what it is doing
// while it is made. An earlier result stays visible under an updating bar
// while the next one runs.
func (t *Tab) viewResult(c *ui.Context, theme *ui.Theme) {
	ui.Column(c.Key("result")).Fill().Children(func() {
		if !t.sidesFilled() {
			ui.Column(c.Key("empty")).Grow(1).Center().Children(func() {
				ui.Text(c, l10n.T("diff.empty")).
					FontSize(12).TextColor(theme.TextMuted)
			})
			return
		}
		if t.running && (!t.resultReady || t.state == nil) {
			t.viewLoading(c, theme)
			return
		}
		if t.resultReady && t.state != nil {
			if t.running {
				t.viewUpdating(c, theme)
			}
			if t.sideErr != "" {
				components.Error(c, theme, "side-error", t.sideErr)
			}
			// What a format could not read, above the result it left alone.
			if t.formatErr != nil {
				components.Error(c, theme, "format-error", l10n.Tf("diff.invalidFormat", map[string]any{"format": formatLabel(t.format), "error": firstLine(t.formatErr.Error())}))
			}
			ui.Column(c.Key("viewer")).Fill().Children(func() {
				t.state.Layout = t.layout
				uieditor.DiffView(c.Key("view"), t.state).Fill()
			})
			return
		}
		if t.sideErr != "" {
			components.Error(c, theme, "side-error", t.sideErr)
			return
		}
		if !t.resultReady {
			ui.Column(c.Key("idle")).Grow(1).Center().Children(func() {
				ui.Text(c, l10n.T("diff.idle")).
					FontSize(12).TextColor(theme.TextMuted)
			})
			return
		}
	})
}

// viewLoading builds what shows while the first comparison is made: a
// spinner and what it is doing, over the result's place rather than in it,
// so that the layout does not jump when the result comes.
func (t *Tab) viewLoading(c *ui.Context, theme *ui.Theme) {
	ui.Column(c.Key("loading")).Grow(1).Center().Gap(8).Children(func() {
		ui.Spinner(c.Key("spinner")).Label(l10n.T("diff.comparing"))
		ui.Text(c, l10n.T("diff.comparing")).FontSize(11).TextColor(theme.TextMuted)
	})
}

// viewUpdating shows that a newer comparison is running without hiding the
// previous one.
func (t *Tab) viewUpdating(c *ui.Context, theme *ui.Theme) {
	ui.Row(c.Key("updating")).Shrink(0).Padding(4, 10).Gap(8).
		AlignItems(ui.Center).Background(uitheme.SurfaceLow(theme)).Children(func() {
		ui.Spinner(c.Key("spinner")).Label(l10n.T("diff.updating"))
		ui.Text(c, l10n.T("diff.updating")).FontSize(11).TextColor(theme.TextMuted)
	})
}

// advance starts the comparison asked for. Reading, normalizing and
// preparing the texts happen on a goroutine; the previous result stays
// visible until the new one lands.
func (t *Tab) advance() {
	if !t.run {
		return
	}
	t.startCompare()
}

// compareInput is one side's source after the UI thread captured what it
// cannot read elsewhere: typed text, or a tab's current text. A file is
// read by the background task.
type compareInput struct {
	text     string
	path     string
	fromFile bool
}

// compareResult is what a background comparison returns to the UI thread.
type compareResult struct {
	oldText, newText string
	oldBuf, newBuf   *uieditor.Buffer
	formatErr        error
	noChange         bool
	sideErr          string
	canceled         bool
}

// startCompare snapshots the inputs and settings on the UI thread and runs
// reading, formatting and buffer preparation on a goroutine of its own.
func (t *Tab) startCompare() {
	t.run = false
	if !t.sidesFilled() {
		t.cancelCompare()
		return
	}
	oldIn, oldErr := t.snapshotInput(&t.old)
	newIn, newErr := t.snapshotInput(&t.new)
	sideErr := oldErr
	if sideErr == "" {
		sideErr = newErr
	}
	generation := t.compareGen + 1
	t.compareGen = generation
	if t.taskCancel != nil {
		t.taskCancel()
	}
	base := t.ctx
	if base == nil {
		base = context.Background()
	}
	ctx, cancel := context.WithCancel(base)
	t.taskCancel = cancel
	if t.old.IsOpen() || t.new.IsOpen() {
		t.old.Collapse()
		t.new.Collapse()
	}
	if sideErr != "" {
		t.sideErr = sideErr
		t.formatErr = nil
		t.resultReady = true
		t.running = false
		t.taskCancel = nil
		cancel()
		return
	}
	t.sideErr = ""
	t.running = true
	format, opts := t.format, t.jsonOpts
	readFile := t.readFile
	go func() {
		result := compareResult{}
		if ctx.Err() != nil {
			result.canceled = true
		} else {
			oldText, oldReadErr := oldIn.resolve(readFile)
			newText, newReadErr := newIn.resolve(readFile)
			switch {
			case oldReadErr != "":
				result.sideErr = oldReadErr
			case newReadErr != "":
				result.sideErr = newReadErr
			case ctx.Err() != nil:
				result.canceled = true
			default:
				normOld, errOld := format.Normalize(oldText, opts)
				if ctx.Err() != nil {
					result.canceled = true
					break
				}
				normNew, errNew := format.Normalize(newText, opts)
				if ctx.Err() != nil {
					result.canceled = true
					break
				}
				switch {
				case errOld != nil:
					result.formatErr = errOld
					normOld = oldText
				case errNew != nil:
					result.formatErr = errNew
					normNew = newText
				}
				result.oldText, result.newText = normOld, normNew
				result.oldBuf, result.newBuf = uieditor.NewBuffer(normOld), uieditor.NewBuffer(normNew)
				result.noChange = normOld == normNew
			}
		}
		t.dispatch(func() { t.finishCompare(generation, result) })
	}()
}

// snapshotInput captures the part of a side the background task cannot
// read for itself.
func (t *Tab) snapshotInput(s *side.Side) (compareInput, string) {
	switch s.Source {
	case side.FromTab:
		if s.Tab == 0 {
			return compareInput{}, l10n.T("side.noTabChosen")
		}
		if t.readTab == nil {
			return compareInput{}, l10n.Tf("side.tabClosed", map[string]any{"tab": tabLabel(s)})
		}
		text, ok := t.readTab(s.Tab)
		if !ok {
			return compareInput{}, l10n.Tf("side.tabClosed", map[string]any{"tab": tabLabel(s)})
		}
		return compareInput{text: text}, ""
	case side.FromFile:
		if s.Path == "" {
			return compareInput{}, l10n.T("side.noFileChosen")
		}
		return compareInput{path: s.Path, fromFile: true}, ""
	default:
		return compareInput{text: s.Text}, ""
	}
}

func tabLabel(s *side.Side) string {
	if s.TabLabel != "" {
		return s.TabLabel
	}
	return fmt.Sprintf("#%d", s.Tab)
}

func (in compareInput) resolve(readFile func(string) (string, error)) (string, string) {
	if !in.fromFile {
		return in.text, ""
	}
	if readFile == nil {
		return "", l10n.T("side.noFileChosen")
	}
	text, err := readFile(in.path)
	if err != nil {
		return "", err.Error()
	}
	return text, ""
}

// finishCompare applies a background result on the UI thread unless a newer
// request, cancellation or closing the tab made it obsolete.
func (t *Tab) finishCompare(generation uint64, result compareResult) {
	if t.closed || generation != t.compareGen {
		return
	}
	t.running = false
	t.run = false
	t.taskCancel = nil
	if result.canceled {
		return
	}
	t.sideErr = result.sideErr
	t.resultReady = true
	if result.sideErr != "" {
		return
	}
	t.formatErr = result.formatErr
	t.noChange = result.noChange
	t.comparedOld, t.comparedNew = result.oldText, result.newText
	t.showBuffers(result.oldBuf, result.newBuf)
}

// cancelCompare cancels the comparison in flight and ignores its result,
// leaving any earlier result available.
func (t *Tab) cancelCompare() {
	if t.taskCancel != nil {
		t.taskCancel()
		t.taskCancel = nil
	}
	t.compareGen++
	t.running = false
	t.run = false
}

// showBuffers hands the prepared texts to the viewer, making it the first
// time.
func (t *Tab) showBuffers(oldBuf, newBuf *uieditor.Buffer) {
	if t.state == nil {
		t.state = &uieditor.DiffState{Layout: t.layout}
	}
	if oldBuf == nil {
		oldBuf = uieditor.NewBuffer("")
	}
	if newBuf == nil {
		newBuf = uieditor.NewBuffer("")
	}
	t.state.Old = oldBuf
	t.state.New = newBuf
}

// editorOpen reports whether a side is being typed into, which opens the
// dialog that edits it.
func (t *Tab) editorOpen() bool { return t.old.IsOpen() || t.new.IsOpen() }

// viewEditorDialog builds the dialog that edits a side, over the window.
func (t *Tab) viewEditorDialog(c *ui.Context, theme *ui.Theme) {
	if !t.editorOpen() {
		t.editSide = nil
		t.editDraft = ""
		t.editDraftOK = false
		return
	}
	// The side the person pressed Edit on is the one open.
	editing := &t.new
	if t.old.IsOpen() {
		editing = &t.old
	}
	// Keep the text the dialog opened with, so Cancel and Escape restore
	// it rather than leaving the edits made during the dialog behind.
	if t.editSide != editing {
		t.editSide = editing
		t.editDraft, t.editDraftOK = editing.SnapshotText()
	}
	canceled := false
	cancel := func() {
		if canceled {
			return
		}
		canceled = true
		editing.RestoreText(t.editDraft, t.editDraftOK)
		t.editSide = nil
		t.editDraft = ""
		t.editDraftOK = false
	}
	open := true
	ui.DialogBase(c.Key("editor-dialog"), &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .40)).Padding(24)
		panel.Width(680).MaxWidthPercent(92).Height(500).MaxHeightPercent(88).
			Padding(24).Gap(12).Radius(uitheme.RadiusExtraLarge).
			Background(uitheme.SurfaceHigh(theme)).Border(1, uitheme.CardBorder(theme)).
			Shadow(0, 8, 24, 0, uitheme.CardShadowLift(theme)).
			Label(l10n.Tf("diff.editSide", map[string]any{"side": editing.DisplayLabel()}))
		panel.Children(func() {
			components.DialogTitle(c, theme,
				l10n.Tf("diff.editSide", map[string]any{"side": editing.DisplayLabel()}),
				l10n.Tf("diff.editHint", map[string]any{"side": sideLetter(editing)}))
			editor := ui.Column(c.Key("dialog-editor")).Grow(1).MinHeight(0).Clip().
				Border(1, uitheme.CardBorder(theme)).Radius(uitheme.RadiusSmall).
				Background(uitheme.Field(theme))
			editor.Children(func() {
				editing.Body(c, c.Now(), 0)
			})
			components.DialogActions(c, func() {
				if ui.Button(c.Key("dialog-cancel"), l10n.T("action.cancel")).Clicked() {
					cancel()
					open = false
				}
				if ui.PrimaryButton(c.Key("dialog-done"), l10n.T("action.done")).Clicked() {
					editing.Collapse()
					t.editSide = nil
					t.editDraft = ""
					t.editDraftOK = false
					t.compareAgain()
				}
			})
		})
	})
	if !open {
		// Escape or a press outside cancels the edit, as Cancel does.
		cancel()
	}
}

// sideLetter names a side as the inputs row does.
func sideLetter(s *side.Side) string {
	if s.Label == "Old" {
		return "A"
	}
	return "B"
}

// sidesFilled reports whether both sides hold something to compare.
func (t *Tab) sidesFilled() bool { return t.old.Filled() && t.new.Filled() }

// otherTabOptions returns the tabs that hold text, labelled distinctly so
// that same-named tabs remain separate choices.
func (t *Tab) otherTabOptions() []side.TabOption {
	if t.tabsFn == nil {
		return nil
	}
	return side.TabOptions(t.tabsFn())
}

// firstLine returns the first line of s, which is what a bar has room for.
func firstLine(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			return s[:i]
		}
	}
	return s
}

// viewPaste builds the box that takes a diff, above the comparison it will
// be read into.
func (t *Tab) viewPaste(c *ui.Context) {
	theme := c.Theme()
	if t.pasteEditor == nil {
		t.pasteEditor = &uieditor.State{SoftWrap: true, Buffer: uieditor.NewBuffer(t.pasted)}
	}
	if cur := t.pasteEditor.Buffer.String(); cur != t.pasted {
		t.pasteEditor.Buffer.Reset(t.pasted)
	}
	ui.Column(c.Key("paste")).Fill().Padding(14, 18).Gap(8).Children(func() {
		ui.Text(c, l10n.T("diff.pasteTitle")).Shrink(0).FontSize(15).Bold()
		ui.Text(c, l10n.T("diff.pasteBody")).
			Shrink(0).FontSize(11).TextColor(theme.TextMuted)
		if t.pasteErr != "" {
			components.Error(c, theme, "paste-error", l10n.T(t.pasteErr))
		}
		ui.Row(c.Key("paste-actions")).Shrink(0).Gap(8).Children(func() {
			ui.Box(c).Grow(1)
			if ui.Button(c.Key("cancel"), l10n.T("action.cancel")).Clicked() {
				t.pasteOpen = false
			}
			read := ui.PrimaryButton(c.Key("read"), l10n.T("diff.read")).
				Label(l10n.T("diff.readHint"))
			read.Disabled(t.pasted == "")
			if read.Clicked() {
				t.readPasted()
			}
		})
		ui.Column(c.Key("paste-fill")).Fill().Children(func() {
			uieditor.View(c.Key("input"), t.pasteEditor).Fill()
		})
	})
	t.pasted = t.pasteEditor.Buffer.String()
}

// ReadPasted reads the pasted diff into the two sides, and closes the box:
// the app calls it once it has filled the box from the command line.
func (t *Tab) ReadPasted() { t.readPasted() }

// readPasted reads the pasted diff into the two sides, and closes the box.
func (t *Tab) readPasted() {
	parsed := diff.ParseDiff(t.pasted)
	if !parsed.Recognized {
		t.pasteErr = "diff.invalidPaste"
		return
	}
	t.pasteErr = ""
	t.pasteOpen = false
	t.setSides(parsed.Old, parsed.New)
	t.comparedOld, t.comparedNew = "", ""
	t.run = true
}

// setSides puts two texts in the sides, collapsed.
func (t *Tab) setSides(oldText, newText string) {
	t.old.SetCollapsed(oldText)
	t.new.SetCollapsed(newText)
	t.entry = NewDiff
}

// SetPasted puts text in the box that takes a diff.
func (t *Tab) SetPasted(text string) {
	t.pasted = text
	t.pasteErr = ""
	if t.pasteEditor != nil {
		t.pasteEditor.Buffer.Reset(text)
	}
}
