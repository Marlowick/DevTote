package workspace

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/icons"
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
	// Icon returns the mark a tab wears, by its kind and the name it was
	// made with; nil leaves the tab with its title alone. The app supplies
	// it, so that the bar knows no tool of its own.
	Icon func(tab Tab) *ui.SVG
	// Actions are the tab shown's shortcuts, drawn at the right of the bar
	// as an editor draws its own: the preview, the JSON rewrite, jq. They
	// come from the tab, which describes what it offers, and the bar draws
	// them with Action.
	//
	// The region they live in has a fixed width — MaxActions of them — so
	// that a long title or another tab does not move the row; what does not
	// fit is behind a "…" that opens it in a menu.
	Actions []StatusItem
	// Action draws one action of Actions, and More the "…" that opens the
	// ones that did not fit: the app supplies both, so that the bar keeps no
	// drawing of the app's controls.
	Action func(c *ui.Context, it StatusItem)
	More   func(c *ui.Context, rest []StatusItem)
	// MaxActions is how many actions the bar shows before it folds the rest
	// into a menu, 3 when 0.
	MaxActions int
	// ContextMenu fills the menu a right click on a tab opens, told which
	// tab was pressed; nil leaves the tabs without one. The app supplies
	// it, for the same reason as Icon: the bar knows no action of its own.
	ContextMenu func(c *ui.Context, m *ui.Menu, index int)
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

// statusActionSize is the width of one action button and the gap beside it:
// the actions region's width is a multiple of it.
const statusActionSize float32 = 32

// actionsOf returns the actions of its list, leaving out anything that is not
// one.
func actionsOf(items []StatusItem) []StatusItem {
	out := make([]StatusItem, 0, len(items))
	for _, it := range items {
		if it.Kind == StatusAction {
			out = append(out, it)
		}
	}
	return out
}

// maxActions returns how many actions the bar shows at the right.
func (s BarStyles) maxActions() int {
	if s.MaxActions <= 0 {
		return 3
	}
	return s.MaxActions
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
// The tabs and the button that opens the next one sit together at the left;
// the tab shown's own shortcuts, if it has any, close the row at the right,
// where an editor keeps the views of its document.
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

	// The bar is the top of the page, not a band above it: the chosen tab
	// keeps the page's own colour, and the bar leaves no rule or gap under
	// it, so that the tab and the content it shows read as one piece.
	row := ui.Row(c.Key("tabbar")).Shrink(0).Height(36).AlignItems(ui.End).
		Padding(4, 8, 0, 8).Background(theme.TabStrip(t))
	row.Children(func() {
		// The tabs scroll sideways when they do not fit, as a code editor's
		// do, and the button that opens another stays at their end rather
		// than being scrolled away with them.
		ui.ScrollHorizontal(c.Key("tabs-scroll")).Grow(1).MinWidth(0).Height(36).
			AlignItems(ui.End).Children(func() {
			ui.Row(c.Key("tabs-row")).Shrink(0).Height(36).AlignItems(ui.End).Gap(2).Children(func() {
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
				if !in.Close {
					newTabButton(c, styles, &in)
				}
			})
		})
		// The tab shown's shortcuts close the row at the right, in a region
		// of a fixed width: three of them fit, and the rest wait behind "…",
		// so that the row does not move as tabs come and go.
		//
		// The region is always there, whether the tab has one action or none,
		// and its buttons are pushed to its right edge: a tab with two
		// actions and a tab with three then line up at the window's edge
		// instead of the shorter row ending in mid-air.
		actions := actionsOf(styles.Actions)
		limit := styles.maxActions()
		width := float32(limit+1) * statusActionSize
		ui.Row(c.Key("tab-actions")).Shrink(0).Height(36).Gap(2).
			AlignItems(ui.Center).Justify(ui.End).Padding(0, 4).Width(width).Children(func() {
			shown, more := actions, []StatusItem(nil)
			if len(shown) > limit {
				more = shown[limit:]
				shown = shown[:limit]
			}
			for _, it := range shown {
				if styles.Action != nil {
					styles.Action(c, it)
				}
			}
			if len(more) > 0 && styles.More != nil {
				styles.More(c, more)
			}
		})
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
//
// The chosen tab is raised off the bar: the page's own canvas, a rule round
// it, and a heavier title, so that it reads as the one the content below
// belongs to even at a glance. The others sit lower on the bar's surface,
// muted, and joined to each other.
func tabItem(c *ui.Context, tabs ui.TabsParts, w *Workspace, s *BarState, i int, tab Tab, styles BarStyles, in *BarInput) {
	t := c.Theme()
	on := i == w.Active()

	item := tabs.Tab(i).Shrink(0).Gap(8).AlignItems(ui.Center).Padding(0, 12)
	if on {
		// The tab shown is a card of the page's canvas standing out of the
		// darker strip, with the accent rule at its foot: the rule is what
		// the eye finds first, and the canvas is what joins it to the
		// content below.
		item.Height(34).Background(t.Background).
			BorderWidth(0, 0, 2, 0).BorderColor(t.Accent)
	} else {
		item.Height(30).Background(theme.TabStrip(t)).Margin(0, 0, 2, 0)
	}
	// AccessSelected says to assistive technology that this is the tab shown;
	// Selected would paint it in the accent colour, which is the filled pill
	// the bar does not want — the join to the page is the whole point.
	item.Focusable().Role(ui.RoleTab).Label(tab.Title()).Drag(tab.ID()).AccessSelected(on).
		Cursor(ui.CursorPointer)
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

	var closeClicked bool
	item.Children(func() {
		// A mark before the title, as every editor of the desktop gives a
		// tab: it says which kind of thing the tab is before its name is read.
		if styles.Icon != nil {
			if mark := styles.Icon(tab); mark != nil {
				ui.Icon(c, mark).Size(14, 14).Shrink(0).TextColor(map[bool]ui.Color{
					true: t.Text, false: t.TextMuted,
				}[on])
			}
		}
		text := ui.Text(c, singleLine(title)).FontSize(theme.ControlFontSize).SingleLine().MaxWidth(styles.maxTitleWidth())
		if on {
			// The title of the tab shown is the same ink as the text below
			// it, and heavier: a muted title on the page's canvas would read
			// as another inactive tab.
			text.FontWeight(700).TextColor(t.Text)
		} else {
			text.TextColor(t.TextMuted)
		}
		// A dot for unsaved changes, as every editor of the desktop draws
		// one: the title keeps the name the document has.
		if saver, ok := tab.(Saver); ok && saver.Dirty() {
			ui.Icon(c, icons.Dirty).Size(7, 7).Shrink(0).TextColor(t.Accent)
		}
		if styles.ContextMenu != nil {
			// The tab offers what is done to it where it is, as an editor's
			// tab does: right-clicking the row opens it on this tab, which
			// the bar reports so that the page can choose it first.
			item.PopoverMenu(func(m *ui.Menu) {
				in.MenuAt = i
				styles.ContextMenu(c, m, i)
			})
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

	if !on && item.Hovered() {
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
	b := ui.Box(c.Key("close")).Size(28, 28).Center().Radius(theme.RadiusSmall).
		Focusable().Role(ui.RoleButton).Label(l10n.Tf("panel.close", map[string]any{"panel": tab.Title()})).
		Tooltip(l10n.Tf("panel.close", map[string]any{"panel": tab.Title()})).
		Cursor(ui.CursorPointer)
	b.TextColor(t.TextMuted)
	b.Children(func() { ui.Text(c, styles.closeGlyph()).FontSize(theme.TextCaption) })
	if !on && !b.Hovered() {
		b.Opacity(0.55)
	}
	if b.Pressed() {
		b.Background(t.SurfacePressed)
		b.TextColor(t.Text)
		b.Opacity(1)
	} else if b.Hovered() {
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
	// The box centers its child, and the glyph is set as a line of the
	// bar's own height: a title-size "+" in a 28-DIP box sits on the
	// baseline the font gives it, which is what put it below the middle.
	b := ui.Box(c.Key("newtab")).Size(28, 28).Center().Radius(theme.RadiusSmall).
		Focusable().Role(ui.RoleButton).Label(styles.newLabel()).
		Cursor(ui.CursorPointer)
	b.TextColor(t.TextMuted)
	b.Children(func() {
		ui.Text(c, "+").FontSize(theme.ControlFontSize).FontWeight(500)
	})
	if b.Pressed() {
		b.Background(t.SurfacePressed).TextColor(t.Text)
	} else if b.Hovered() {
		b.Background(t.SurfaceHover).TextColor(t.Text)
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
