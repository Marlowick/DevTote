package workspace

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/theme"
)

// BarStyles are the parts of the tab bar's look that the app chooses.
type BarStyles struct {
	// ShowClose draws a close button on every tab.
	ShowClose bool
	// CloseGlyph is the text of the close button, "×" when empty.
	CloseGlyph string
	// NewLabel labels the button that opens another tab, for assistive
	// technology.
	NewLabel string
	// MaxTitleWidth caps a tab's title before it is cut short, 160 DIPs
	// when 0.
	MaxTitleWidth float32
}

func (s BarStyles) closeGlyph() string {
	if s.CloseGlyph == "" {
		return "×"
	}
	return s.CloseGlyph
}

func (s BarStyles) newLabel() string {
	if s.NewLabel == "" {
		return l10n.T("command.newTab.title")
	}
	return s.NewLabel
}

func (s BarStyles) maxTitleWidth() float32 {
	if s.MaxTitleWidth <= 0 {
		return 160
	}
	return s.MaxTitleWidth
}

// BarInput is what the tab bar asks the app to do. The bar changes nothing
// itself: it reports, and the app applies the change to the workspace, so
// that closing a tab with unsaved changes is decided in one place.
//
// At most one request arrives per frame: a click on a tab's close button
// neither chooses the tab nor moves it.
type BarInput struct {
	// Close asks to close the tab at index CloseAt.
	Close   bool
	CloseAt int
	// NewTab asks for a tab of the app's default kind.
	NewTab bool
	// Choose reports that a tab was clicked; the bar has already shown
	// it, and the app may move the keyboard focus into the page.
	Choose bool
	// Moved reports that the user dropped the tab dragged at index From
	// onto index To, which it now sits beside.
	Moved bool
	From  int
	To    int
	// MenuAt is the index of the tab whose context menu was asked for by
	// a right click, or the tab shown when the empty part of the bar was
	// right-clicked.
	MenuAt int
}

// Any reports whether the user asked for anything.
func (in BarInput) Any() bool {
	return in.Close || in.NewTab || in.Moved || in.MenuAt >= 0
}

// BarState is what the tab bar keeps across frames, as an app keeps a
// ui.ListState: the tab under the pointer while a tab is dragged over it.
type BarState struct {
	over int // the tab a drag is over, -1 for none

	// pending holds the last request the bar reported, so that a test can
	// read it after the frame. An app acts on the value Bar returns in the
	// frame that reports it. It starts with no menu asked for.
	pending BarInput
}

// NewBarState returns the bar's state, ready for the first frame.
func NewBarState() *BarState { return &BarState{over: -1, pending: BarInput{MenuAt: -1}} }

// Over returns the index of the tab a drag is over, -1 when none.
func (s *BarState) Over() int { return s.over }

// Reset forgets where a drag was, as when the tabs change under it.
func (s *BarState) Reset() { s.over = -1 }

// Bar builds the row of tabs above the active tab's page. It shows the
// workspace's tabs, chooses the one clicked or reached with the arrows
// while the bar has the keyboard focus, and reports closes, moves and
// context menus. It changes no tab and closes none.
//
// The bar builds every frame, before the active tab's page, with the same
// state s. Tabs are reordered by dragging one onto another, which needs no
// state of the bar's own: ui.Drop reports the tab dropped.
func Bar(c *ui.Context, w *Workspace, s *BarState, styles BarStyles) BarInput {
	if s == nil {
		panic("workspace: Bar with a nil state")
	}
	in := BarInput{MenuAt: -1}
	s.over = -1
	if w.Len() == 0 {
		return in
	}
	t := c.Theme()

	row := ui.Row(c.Key("tabbar")).Shrink(0).Height(40).AlignItems(ui.Center).Gap(4).
		Padding(6, 8).Background(theme.SurfaceLow(t)).
		BorderWidth(0, 0, 1, 0).BorderColor(theme.Outline(t))
	row.Children(func() {
		idx := w.Active()
		tabs := ui.TabsBase(c.Key("tabs"), &idx, w.Len())
		tabs.List.Gap(4).Children(func() {
			for i, tab := range w.Tabs() {
				tabItem(c, tabs, w, s, i, tab, styles, &in)
			}
		})
		// The keys choose through the list; a click on a tab already
		// chosen arrives through the tab itself.
		if tabs.List.Changed() || in.Choose {
			w.SetActive(idx)
		}
		ui.Box(c).Grow(1)
		if !in.Close {
			newTabButton(c, styles, &in)
		}
	})
	if in.Any() {
		s.pending = in
	}
	return in
}

// Last returns the last request the bar reported, for tests; an app acts on
// the value Bar returns in the frame that reports it.
func (s *BarState) Last() BarInput { return s.pending }

// tabItem builds tab i: its title, the mark of its unsaved changes, its
// close button, and the value it drags.
func tabItem(c *ui.Context, tabs ui.TabsParts, w *Workspace, s *BarState, i int, tab Tab, styles BarStyles, in *BarInput) {
	t := c.Theme()
	on := i == w.Active()

	item := tabs.Tab(i).Shrink(0).Height(32).Gap(8).AlignItems(ui.Center).
		Padding(0, 12).Radius(0)
	item.Focusable().Role(ui.RoleTab).Label(tab.Title()).Drag(tab.ID()).Selected(on)
	if on {
		// GitHub marks the chosen tab with the page's canvas and an accent
		// rule at its foot, rather than a filled pill.
		item.Background(t.Background).
			BorderWidth(0, 0, 2, 0).BorderColor(t.Accent)
	}
	if i == s.over && !item.Dragging() {
		item.Border(1, t.Accent)
	}
	if item.Dragging() {
		item.Opacity(0.4)
	}

	title := tab.Title()
	if title == "" {
		title = l10n.T("workspace.untitled")
	}
	dirty := false
	if saver, ok := tab.(Saver); ok {
		dirty = saver.Dirty()
	}

	var closeClicked bool
	item.Children(func() {
		text := ui.Text(c, singleLine(title)).FontSize(theme.TextSmall).SingleLine().MaxWidth(styles.maxTitleWidth())
		if on {
			text.FontWeight(600).TextColor(t.Text)
		} else {
			text.TextColor(t.TextMuted)
		}
		if dirty {
			ui.Box(c.Key("dirty")).Size(5, 5).Radius(3).Background(t.Accent)
		}
		if styles.ShowClose {
			closeClicked = closeButton(c, styles, tab, i, in, on)
		}
	})
	if closeClicked {
		return
	}

	if draggedOver, ok := ui.DragOver[TabID](item); ok {
		if j := w.Find(draggedOver); j >= 0 {
			s.over = i
		}
	}
	if dropped, ok := ui.Drop[TabID](item); ok {
		if from := w.Find(dropped); from >= 0 && from != i {
			in.Moved, in.From, in.To = true, from, i
			return
		}
	}

	if item.Hovered() && !on {
		item.Background(t.SurfaceHover)
	}
	if item.Clicked() {
		in.Choose = true
	}
	if item.RightClicked() {
		in.MenuAt = i
	}
}

// closeButton builds the × that closes tab i, and reports whether it was
// clicked this frame.
func closeButton(c *ui.Context, styles BarStyles, tab Tab, i int, in *BarInput, on bool) bool {
	t := c.Theme()
	b := ui.Box(c.Key("close")).Size(18, 18).Center().Radius(theme.RadiusSmall).
		Focusable().Role(ui.RoleButton).Label(l10n.Tf("panel.close", map[string]any{"panel": tab.Title()}))
	b.TextColor(t.TextMuted)
	b.Children(func() { ui.Text(c, styles.closeGlyph()).FontSize(theme.TextCaption) })
	if !on && !b.Hovered() {
		b.Opacity(0.55)
	}
	if b.Hovered() {
		b.Background(t.SurfaceHover)
		b.TextColor(t.Text)
		b.Opacity(1)
	}
	if !b.Clicked() {
		return false
	}
	in.Close, in.CloseAt = true, i
	return true
}

// newTabButton builds the trailing button that asks for a tab.
func newTabButton(c *ui.Context, styles BarStyles, in *BarInput) {
	t := c.Theme()
	b := ui.Box(c.Key("newtab")).Size(28, 28).Center().Radius(theme.RadiusSmall).
		Focusable().Role(ui.RoleButton).Label(styles.newLabel())
	b.TextColor(t.TextMuted)
	b.Children(func() { ui.Text(c, "+").FontSize(theme.TextTitle) })
	if b.Hovered() {
		b.Background(t.SurfaceHover)
		b.TextColor(t.Text)
	}
	if b.Clicked() {
		in.NewTab = true
	}
}

// singleLine flattens a title's line breaks, which a tab cannot show.
func singleLine(s string) string {
	if !strings.ContainsAny(s, "\r\n") {
		return s
	}
	return strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(s)
}
