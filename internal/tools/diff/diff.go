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

	// formatErr is what a format failed to read, shown in the status bar,
	// and noChange reports that the texts compare equal.
	formatErr error
	noChange  bool

	// layout is the viewer's: side by side, or one under the other.
	layout uieditor.DiffLayout

	// tabsFn and readTab and readFile are what the sides read other tabs
	// and files with, given by the app.
	tabsFn   func() []workspace.Tab
	readTab  func(title string) (string, bool)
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
		t := &Tab{
			id:         id,
			number:     nextNumber(o, entry),
			entry:      entry,
			layout:     uieditor.DiffSplit,
			jsonOpts:   diff.DefaultJSONOptions(),
			pasteShare: 40,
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

// Close implements workspace.Tab.
func (t *Tab) Close() error { return nil }

// SetReader gives the tool what it reads other tabs and files with. The app
// calls it once, when it makes the tab.
func (t *Tab) SetReader(tabs func() []workspace.Tab, readTab func(string) (string, bool), readFile func(string) (string, error)) {
	t.tabsFn, t.readTab, t.readFile = tabs, readTab, readFile
}

// SeedOld gives the comparison its old text as it opens, with neither side
// showing its editor: A is the text of the tab that opened the comparison,
// and B waits for its own.
func (t *Tab) SeedOld(text string) {
	t.old.Source, t.old.Tab, t.old.Path = side.FromText, "", ""
	t.new.Source, t.new.Tab, t.new.Path = side.FromText, "", ""
	t.old.SetCollapsed(text)
	t.new.SetCollapsed("")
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
				t.old.Row(c, "A", t.otherTabTitles(), t.pickFileFor(&t.old))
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
				t.new.Row(c, "B", t.otherTabTitles(), t.pickFileFor(&t.new))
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
// while it is made.
func (t *Tab) viewResult(c *ui.Context, theme *ui.Theme) {
	ui.Column(c.Key("result")).Fill().Children(func() {
		if !t.sidesFilled() {
			ui.Column(c.Key("empty")).Grow(1).Center().Children(func() {
				ui.Text(c, l10n.T("diff.empty")).
					FontSize(12).TextColor(theme.TextMuted)
			})
			return
		}
		// The loader shows only while a comparison is being made: a spinner
		// left up with nothing behind it asks for a frame for every turn of
		// its arm, which is a window that never rests.
		if t.running {
			t.viewLoading(c, theme)
			return
		}
		if !t.resultReady {
			ui.Column(c.Key("idle")).Grow(1).Center().Children(func() {
				ui.Text(c, l10n.T("diff.idle")).
					FontSize(12).TextColor(theme.TextMuted)
			})
			return
		}
		if t.state == nil {
			return
		}
		// What a format could not read, above the result it left alone.
		if t.formatErr != nil {
			ui.Row(c.Key("format-error")).Shrink(0).Padding(3, 10).Children(func() {
				ui.Text(c, l10n.Tf("diff.invalidFormat", map[string]any{"format": formatLabel(t.format), "error": firstLine(t.formatErr.Error())})).
					FontSize(11).TextColor(theme.TextMuted).SingleLine()
			})
		}
		ui.Column(c.Key("viewer")).Fill().Children(func() {
			t.state.Layout = t.layout
			uieditor.DiffView(c.Key("view"), t.state).Fill()
		})
	})
}

// viewLoading builds what shows while the comparison is made: a spinner
// and what it is doing, over the result's place rather than in it, so that
// the layout does not jump when the result comes.
func (t *Tab) viewLoading(c *ui.Context, theme *ui.Theme) {
	ui.Column(c.Key("loading")).Grow(1).Center().Gap(8).Children(func() {
		ui.Spinner(c.Key("spinner")).Label(l10n.T("diff.comparing"))
		ui.Text(c, l10n.T("diff.comparing")).FontSize(11).TextColor(theme.TextMuted)
	})
}

// advance makes the comparison asked for: the loader shows in the frame
// that asks for it, and the result in the one after, so that the person
// sees it working rather than the window stopping and a result appearing.
func (t *Tab) advance() {
	if !t.run {
		return
	}
	if !t.running {
		t.running = true
		return
	}
	// One frame of loader is enough to see it: the comparison is made in
	// the frame after the one that asked for it.
	t.running = false
	t.run = false
	t.resultReady = true
	if t.old.IsOpen() || t.new.IsOpen() {
		t.old.Collapse()
		t.new.Collapse()
	}
	t.compare()
}

// compare reads the two texts, in the format, and hands them to the viewer.
func (t *Tab) compare() {
	if !t.sidesFilled() {
		return
	}
	oldText, oldErr := t.old.Resolve(t.readTab, t.readFile)
	newText, newErr := t.new.Resolve(t.readTab, t.readFile)
	if oldErr != "" || newErr != "" {
		return
	}
	t.formatErr = nil
	normOld, errOld := t.format.Normalize(oldText, t.jsonOpts)
	normNew, errNew := t.format.Normalize(newText, t.jsonOpts)
	switch {
	case errOld != nil:
		t.formatErr = errOld
		normOld = oldText
	case errNew != nil:
		t.formatErr = errNew
		normNew = newText
	}
	t.comparedOld, t.comparedNew = normOld, normNew
	t.noChange = normOld == normNew
	t.showTexts(normOld, normNew)
}

// showTexts hands the texts to the viewer, making it the first time.
func (t *Tab) showTexts(oldText, newText string) {
	if t.state == nil {
		t.state = &uieditor.DiffState{Layout: t.layout}
	}
	// The buffers are made once and edited after: the viewer follows the
	// edits of a buffer it knows, and a fresh one would leave it holding
	// the lines of the one before.
	if t.state.Old == nil {
		t.state.Old = uieditor.NewBuffer(oldText)
	} else if cur := t.state.Old.String(); cur != oldText {
		t.state.Old.Edit(uieditor.Edit{Start: 0, End: len(cur), Text: oldText})
	}
	if t.state.New == nil {
		t.state.New = uieditor.NewBuffer(newText)
	} else if cur := t.state.New.String(); cur != newText {
		t.state.New.Edit(uieditor.Edit{Start: 0, End: len(cur), Text: newText})
	}
}

// editorOpen reports whether a side is being typed into, which opens the
// dialog that edits it.
func (t *Tab) editorOpen() bool { return t.old.IsOpen() || t.new.IsOpen() }

// viewEditorDialog builds the dialog that edits a side, over the window.
func (t *Tab) viewEditorDialog(c *ui.Context, theme *ui.Theme) {
	if !t.editorOpen() {
		return
	}
	// The side the person pressed Edit on is the one open: both are
	// opened as a tab starts, so the first closed one is the one to edit.
	editing := &t.new
	if t.old.IsOpen() {
		editing = &t.old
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
					editing.Collapse()
				}
				if ui.PrimaryButton(c.Key("dialog-done"), l10n.T("action.done")).Clicked() {
					editing.Collapse()
					t.compareAgain()
				}
			})
		})
	})
	if !open {
		// Escape or a press outside closed it: the side keeps its text.
		editing.Collapse()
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

// otherTabTitles returns the titles of the tabs a side may read.
func (t *Tab) otherTabTitles() []string {
	out := make([]string, 0, 8)
	if t.tabsFn == nil {
		return out
	}
	for _, tab := range t.tabsFn() {
		if tab == workspace.Tab(t) {
			continue
		}
		if _, ok := tab.(*Tab); ok {
			continue
		}
		out = append(out, tab.Title())
	}
	return out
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
			ui.Text(c, l10n.T(t.pasteErr)).Shrink(0).FontSize(11).TextColor(theme.TextMuted)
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
