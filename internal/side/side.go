// Package side is one text of a comparison: where it comes from, and the
// text itself. Tools that compare two texts — the diff tool, and any later
// one that needs two inputs — take two of these, so that the ways of
// getting a text are written once.
//
// A side collapses as soon as its text is settled: once the person stops
// typing, or picks a tab or a file, the editor gives way to one line saying
// what the side holds, and the comparison has the room. A press on that
// line opens the side again to change it.
package side

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	uieditor "github.com/egoist/mygo/ui/editor"

	"github.com/Marlowick/DevTote/internal/l10n"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// TabOption is one open tab a side can read: its stable ID, and a label
// that tells it apart from another tab with the same title.
type TabOption struct {
	ID    workspace.TabID
	Label string
}

// TabOptions returns the tabs that hold text, labelled by title and folder
// (or by their place among identical labels) so that duplicate titles never
// collapse into one choice.
func TabOptions(tabs []workspace.Tab) []TabOption {
	out := make([]TabOption, 0, len(tabs))
	used := make(map[string]bool, len(tabs))
	for _, tab := range tabs {
		if tab == nil {
			continue
		}
		if _, ok := tab.(workspace.TextDocument); !ok {
			continue
		}
		base := tab.Title()
		if saver, ok := tab.(workspace.Saver); ok {
			if loc := saver.Location(); loc != "" {
				if dir := filepath.Dir(loc); dir != "" && dir != "." {
					base += " — " + dir
				}
			}
		}
		label := base
		for n := 2; used[label]; n++ {
			label = fmt.Sprintf("%s (%d)", base, n)
		}
		used[label] = true
		out = append(out, TabOption{ID: tab.ID(), Label: label})
	}
	return out
}

// Source is where a side's text comes from.
type Source int

const (
	// FromText is text typed or pasted into the side itself.
	FromText Source = iota
	// FromTab is the text of another tab of the window: a file opened in
	// the editor, a note, anything the tab can show as text.
	FromTab
	// FromFile is a file on disk, read when the comparison is made.
	FromFile
)

// String names a source as a person reads it.
func (s Source) String() string {
	return sourceLabel(s)
}

// DisplayLabel localizes the built-in side names while Label stays a
// stable identifier for widget keys and comparison behavior.
func (s *Side) DisplayLabel() string {
	switch s.Label {
	case "Old":
		return l10n.T("diff.old")
	case "New":
		return l10n.T("diff.new")
	default:
		return s.Label
	}
}

func sourceLabel(s Source) string {
	switch s {
	case FromTab:
		return l10n.T("side.source.tab")
	case FromFile:
		return l10n.T("side.source.file")
	default:
		return l10n.T("side.source.text")
	}
}

// Sources returns the sources a side may take, in the order its menu lists
// them.
func Sources() []Source { return []Source{FromText, FromTab, FromFile} }

// SourceAt returns the source at index i of that list.
func SourceAt(i int) Source {
	list := Sources()
	if i < 0 || i >= len(list) {
		return FromText
	}
	return list[i]
}

// settle is how long typing has to stop before the side collapses: a press
// of the keyboard ending a paste, a line finished.
const settle = 600 * time.Millisecond

// Side is one text being compared.
//
// The ways of giving it are alternatives, not modes of a form: typed text
// is kept while another source is chosen, and comes back when it is chosen
// again, so that trying a tab does not throw away what was pasted.
type Side struct {
	// Label names the side, "Old" or "New".
	Label string
	// Source is where the text comes from.
	Source Source
	// Text is the text as typed, kept while other sources are used.
	Text string
	// provided records that the person or tool supplied typed text,
	// including an empty or whitespace-only text meant as one side of a
	// comparison. It is separate from whether Text has visible characters.
	provided bool
	// Tab identifies the tab read, when Source is FromTab; TabLabel is the
	// label shown for it, including after the tab has been closed.
	Tab      workspace.TabID
	TabLabel string
	// Path is the file read, when Source is FromFile.
	Path string

	// open reports whether the side shows its editor rather than the one
	// line saying what it holds.
	open bool
	// settledAt is when the text last changed, after which the side
	// collapses.
	settledAt time.Time

	// sourceName is the source as the row's menu shows it: a select
	// chooses among strings, and the side keeps the source they name.
	sourceName string

	// editor is the editor of the typed text, kept across frames so that
	// its scroll and selection stay where they were.
	editor *uieditor.State
}

// Open shows the side's editor, to give or change its text.
func (s *Side) Open() {
	s.open = true
	s.settledAt = time.Time{}
}

// Collapse hides the side's editor, leaving the line that says what it
// holds.
func (s *Side) Collapse() { s.open = false }

// IsOpen reports whether the side's editor shows.
func (s *Side) IsOpen() bool { return s.open }

// Filled reports whether the side has an input to compare. An empty or
// whitespace-only typed text is a valid input once it was provided; only a
// side nobody supplied anything to is empty.
func (s *Side) Filled() bool {
	switch s.Source {
	case FromText:
		return s.provided || s.Text != ""
	case FromTab:
		return s.Tab != 0
	case FromFile:
		return s.Path != ""
	default:
		return false
	}
}

// SetTab points the side at the tab with id, shown as label.
func (s *Side) SetTab(id workspace.TabID, label string) {
	s.Source = FromTab
	s.Tab = id
	s.TabLabel = label
}

// Row builds one line of the side, for a comparison that lays both of its
// sides out on one row: the letter that names it, where its text comes
// from, and what that source holds.
//
// What follows the menu is the source's own: a file's name and the button
// that picks another, a tab and the menu that picks another, or the button
// that opens the side to type in.
func (s *Side) Row(c *ui.Context, letter string, tabs []TabOption, pick func()) {
	t := c.Theme()
	ui.Row(c.Key("row-" + s.Label)).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, letter).FontSize(11).Bold().TextColor(t.TextMuted).Width(12)

		labels := make([]string, 0, 3)
		for _, src := range Sources() {
			labels = append(labels, src.String())
		}
		// The menu holds its choice by name, which a select's string
		// pointer takes; the side keeps the source it names. The controls
		// stay one compact line: the comparison itself needs the room.
		s.sourceName = s.Source.String()
		source := ui.Select(c.Key("source"), &s.sourceName, labels).Width(104).
			Height(28).Radius(uitheme.RadiusSmall)
		source.FontSize(12)
		if next := sourceNamed(s.sourceName); next != s.Source {
			s.Source = next
			if next != FromText {
				s.open = false
			}
		}

		switch s.Source {
		case FromFile:
			// The file's name, and the button that picks another.
			name := l10n.T("side.noFile")
			if s.Path != "" {
				name = baseName(s.Path)
			}
			ui.Text(c, name).FontSize(11).SingleLine().MaxWidth(220)
			pickButton := ui.Button(c.Key("pick"), l10n.T("side.choose")).
				Height(28).Padding(0, 10).FontSize(12)
			pickButton.Label(l10n.T("side.choose"))
			if pickButton.Clicked() && pick != nil {
				pick()
			}
		case FromTab:
			if len(tabs) == 0 {
				ui.Text(c, l10n.T("side.noTextTab")).FontSize(11).TextColor(t.TextMuted)
				return
			}
			labels, byLabel := tabLabels(tabs)
			if s.Tab == 0 {
				s.Tab = tabs[0].ID
				s.TabLabel = tabs[0].Label
			}
			selected := s.TabLabel
			for _, opt := range tabs {
				if opt.ID == s.Tab {
					selected = opt.Label
					s.TabLabel = opt.Label
					break
				}
			}
			chosen := selected
			tabSelect := ui.Select(c.Key("tab"), &chosen, labels).Radius(uitheme.RadiusSmall).
				Width(200).Height(28)
			tabSelect.FontSize(12)
			if chosen != selected {
				if id, ok := byLabel[chosen]; ok {
					s.Tab = id
					s.TabLabel = chosen
				}
			}
		default:
			// Typed text: the button that opens the side, which is how the
			// text is chosen again.
			edit := ui.Button(c.Key("edit"), l10n.T("action.edit")).Height(28).Padding(0, 10).FontSize(12)
			edit.Label(l10n.Tf("side.editText", map[string]any{"side": s.DisplayLabel()}))
			if edit.Clicked() {
				s.open = !s.open
			}
			if s.filledTyped() {
				ui.Text(c, s.summary()).FontSize(11).TextColor(t.TextMuted).SingleLine().
					MaxWidth(180)
			} else {
				ui.Text(c, l10n.T("side.nothingTyped")).FontSize(11).
					TextColor(t.TextMuted).SingleLine().MaxWidth(180)
			}
		}
	})
}

// filledTyped reports whether the side holds typed text, which the row says
// in a line beside its button.
func (s *Side) filledTyped() bool { return s.provided || s.Text != "" }

// tabLabels returns the labels of the tab choices and the ID each names.
func tabLabels(tabs []TabOption) ([]string, map[string]workspace.TabID) {
	labels := make([]string, 0, len(tabs))
	byLabel := make(map[string]workspace.TabID, len(tabs))
	for _, opt := range tabs {
		labels = append(labels, opt.Label)
		byLabel[opt.Label] = opt.ID
	}
	return labels, byLabel
}

// sourceName is the choice the row's menu shows, kept on the side so that
// the menu holds what the person picked.
func sourceNamed(name string) Source {
	for _, src := range Sources() {
		if sourceLabel(src) == name {
			return src
		}
	}
	return FromText
}

// View builds the side: a header choosing where its text comes from, and
// either its editor or the line that says what it holds.
//
// now is the frame's clock, which times the pause after typing that
// collapses the side.
func (s *Side) View(c *ui.Context, now time.Time, tabs []TabOption, pick func()) {
	if s.open {
		s.viewOpen(c, now, tabs, pick)
		return
	}
	s.viewCollapsed(c)
}

// viewCollapsed builds the one line saying what the side holds, which a
// press opens.
func (s *Side) viewCollapsed(c *ui.Context) {
	t := c.Theme()
	row := ui.Row(c.Key("side-line-"+s.Label)).Shrink(0).FillWidth().
		Padding(5, 10).Gap(8).AlignItems(ui.Center).
		Focusable().Role(ui.RoleButton).Label(s.summary())
	row.Children(func() {
		ui.Text(c, s.DisplayLabel()).FontSize(11).Bold().TextColor(t.TextMuted)
		ui.Text(c, s.summary()).FontSize(11).TextColor(t.Text).SingleLine()
		ui.Box(c).Grow(1)
		ui.Text(c, l10n.T("side.change")).FontSize(11).TextColor(t.TextMuted)
	})
	if row.Hovered() {
		row.Background(t.Surface)
	}
	if row.Clicked() {
		s.Open()
	}
}

// summary says what the side holds, in a line.
func (s *Side) summary() string {
	switch s.Source {
	case FromTab:
		if s.Tab == 0 {
			return l10n.T("side.noTabChosen")
		}
		label := s.TabLabel
		if label == "" {
			label = fmt.Sprintf("#%d", s.Tab)
		}
		return l10n.Tf("side.fromTab", map[string]any{"tab": label})
	case FromFile:
		if s.Path == "" {
			return l10n.T("side.noFileChosen")
		}
		return baseName(s.Path)
	}
	if !s.provided && s.Text == "" {
		return l10n.T("side.nothingTyped")
	}
	lines := strings.Count(s.Text, "\n") + 1
	return l10n.Tf("side.typedLines", map[string]any{"count": lines})
}

// viewOpen builds the side with its editor, and the header that chooses its
// source.
func (s *Side) viewOpen(c *ui.Context, now time.Time, tabs []TabOption, pick func()) {
	t := c.Theme()
	ui.Column(c.Key("side-" + s.Label)).Fill().Children(func() {
		ui.Row(c.Key("header")).Shrink(0).Padding(4, 8).Gap(8).
			AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).
			Children(func() {
				ui.Text(c, s.DisplayLabel()).FontSize(11).Bold().TextColor(t.TextMuted)
				idx := int(s.Source)
				labels := make([]string, 0, 3)
				for _, src := range Sources() {
					labels = append(labels, src.String())
				}
				ui.Segmented(c.Key("source"), &idx, labels...)
				if next := SourceAt(idx); next != s.Source {
					s.Source = next
					// A chosen tab or file is settled as soon as it is
					// chosen: its text needs no typing.
					if next != FromText {
						s.open = false
					}
				}
				ui.Box(c).Grow(1)
				switch s.Source {
				case FromTab:
					s.viewTabPicker(c, tabs)
				case FromFile:
					s.viewFilePicker(c, pick)
				default:
					ui.Text(c, l10n.T("action.done")).FontSize(11).TextColor(t.TextMuted)
					if ui.Button(c.Key("done"), l10n.T("action.done")).Clicked() {
						s.open = false
					}
				}
			})
		if s.Source == FromText {
			s.viewEditor(c, now)
		}
	})
}

// viewEditor builds the editor of the typed text, and collapses the side
// once typing has stopped: the comparison wants the room back.
func (s *Side) viewEditor(c *ui.Context, now time.Time) {
	s.ensureEditor()
	// The editor's buffer is what the person is writing: it is read back
	// into the side, never written from it, or every frame would undo the
	// keystroke it draws.
	uieditor.View(c.Key("text"), s.editor).Grow(1).FillWidth()

	if typed := s.editor.Buffer.String(); typed != s.Text {
		s.Text = typed
		s.provided = true
		s.settledAt = now.Add(settle)
	}
	// The pause after typing ends the side, as a press of Done would.
	if !s.settledAt.IsZero() && !now.Before(s.settledAt) && s.provided {
		s.open = false
	}
}

// viewTabPicker builds the choice of tab, and what to do when none is open
// to choose.
func (s *Side) viewTabPicker(c *ui.Context, tabs []TabOption) {
	t := c.Theme()
	if len(tabs) == 0 {
		ui.Text(c, l10n.T("side.noTextTab")).FontSize(11).TextColor(t.TextMuted)
		return
	}
	labels, byLabel := tabLabels(tabs)
	if s.Tab == 0 {
		s.Tab = tabs[0].ID
		s.TabLabel = tabs[0].Label
	}
	selected := s.TabLabel
	for _, opt := range tabs {
		if opt.ID == s.Tab {
			selected = opt.Label
			s.TabLabel = opt.Label
			break
		}
	}
	chosen := selected
	ui.Select(c.Key("tab"), &chosen, labels).Radius(uitheme.RadiusSmall)
	if chosen != selected {
		if id, ok := byLabel[chosen]; ok {
			s.Tab = id
			s.TabLabel = chosen
		}
	}
}

// viewFilePicker builds the file's name and the button that picks it.
func (s *Side) viewFilePicker(c *ui.Context, pick func()) {
	t := c.Theme()
	name := l10n.T("side.noFile")
	if s.Path != "" {
		name = baseName(s.Path)
	}
	ui.Text(c, name).FontSize(11).TextColor(t.TextMuted).SingleLine().MaxWidth(220)
	if ui.Button(c.Key("pick"), l10n.T("side.choose")).Clicked() && pick != nil {
		pick()
	}
}

// ensureEditor makes the side's editor the first time it is needed: its
// state holds a buffer, which an editor reports as nil until it is built.
func (s *Side) ensureEditor() {
	if s.editor == nil {
		s.editor = &uieditor.State{SoftWrap: true, Buffer: uieditor.NewBuffer(s.Text)}
	}
}

// Set replaces the text, and opens or settles the side to match.
func (s *Side) Set(text string) {
	s.Text = text
	s.provided = true
	if s.editor != nil {
		s.editor.Buffer.Reset(text)
	}
	if text == "" {
		s.Open()
		return
	}
	s.open = false
}

// SetCollapsed puts text in the side without showing its editor: what a
// tool starts with, or reads from a diff, rather than a person's keystroke.
func (s *Side) SetCollapsed(text string) {
	s.Set(text)
	s.Collapse()
}

// SnapshotText returns the typed text and whether it was provided, for a
// dialog that may cancel the edits made while it was open.
func (s *Side) SnapshotText() (string, bool) { return s.Text, s.provided }

// RestoreText puts back a snapshot and closes the side without treating it
// as a new edit.
func (s *Side) RestoreText(text string, provided bool) {
	s.Text, s.provided = text, provided
	if s.editor != nil {
		s.editor.Buffer.Reset(text)
	}
	s.Collapse()
}

// Body builds only the editor of the typed text, for a tool that edits the
// side in a dialog of its own: the dialog draws the header and the
// buttons, and the editor takes what is left.
func (s *Side) Body(c *ui.Context, now time.Time, height float32) {
	s.ensureEditor()
	// The editor's buffer is what the person is writing: it is read back
	// into the side after the view is built, and never written from the
	// side here — writing s.Text into it every frame would undo the
	// keystroke the frame is drawing.
	s.editor.FitContent = false
	view := uieditor.View(c.Key("text"), s.editor).FillWidth()
	if height > 0 {
		view.Height(height)
	} else {
		view.Fill()
	}
	if typed := s.editor.Buffer.String(); typed != s.Text {
		s.Text = typed
		s.provided = true
	}
}

// Resolve returns the side's text, reading the tab or the file it names
// through readTab and readFile. What a source cannot give is reported as
// what it is: a tab that was closed, a file that cannot be read.
//
// It runs on the UI thread: readTab looks at tabs already open, and
// readFile reads a text the size the editor handles.
func (s *Side) Resolve(readTab func(workspace.TabID) (string, bool), readFile func(path string) (string, error)) (string, string) {
	switch s.Source {
	case FromTab:
		if s.Tab == 0 {
			return "", l10n.T("side.noTabChosen")
		}
		text, ok := readTab(s.Tab)
		if !ok {
			label := s.TabLabel
			if label == "" {
				label = fmt.Sprintf("#%d", s.Tab)
			}
			return "", l10n.Tf("side.tabClosed", map[string]any{"tab": label})
		}
		return text, ""
	case FromFile:
		if s.Path == "" {
			return "", l10n.T("side.noFileChosen")
		}
		text, err := readFile(s.Path)
		if err != nil {
			return "", err.Error()
		}
		return text, ""
	default:
		return s.Text, ""
	}
}

// baseName returns the last element of a slash- or backslash-separated
// path.
func baseName(path string) string {
	if i := strings.LastIndexAny(path, `/\`); i >= 0 {
		return path[i+1:]
	}
	return path
}
