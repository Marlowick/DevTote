package app

import (
	"runtime"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/icons"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// statusBar builds the line along the bottom of the window. It keeps what
// describes the document at the right, as an editor does — the zoom, where
// the caret is, what the text is set to — and leaves the left for the window
// the page belongs to.
//
// Every part comes from the tab, through workspace.Status: the bar knows no
// mode of its own, so a new tool describes itself there without the bar
// changing.
func (a *App) statusBar(c *ui.Context) {
	theme := c.Theme()
	items := a.statusItems()
	ui.Row(c.Key("status")).Shrink(0).AlignItems(ui.Center).Padding(6, 16).
		Gap(10).Background(uitheme.SurfaceLow(theme)).
		BorderWidth(1, 0, 0, 0).BorderColor(uitheme.Outline(theme)).Children(func() {
		ui.Box(c).Grow(1)
		// The bar presses nothing. What the tab offers to do is in the tab
		// bar, beside the tab it acts on; here a line left over from the
		// first layout still drew every action, so a run of buttons sat in
		// the corner that was meant to hold a fault and nothing else.
		//
		// The one action kept is the fault itself: a message to read, in the
		// danger ink, where a person looks after a press that did nothing.
		for _, it := range items {
			if it.Kind == workspace.StatusAction && it.ID == statusIDDanger {
				a.statusAction(c, it)
			}
		}
		// The zoom, as an editor puts it: two buttons and the size between
		// them, so that a window of small type is one press from readable.
		a.zoomControl(c, theme)
		if len(items) > 0 {
			ui.Box(c).Shrink(0).Width(1).Height(14).Background(theme.Border)
		}
		// What describes the text, then what it is set to: the mode is the
		// last thing on the right, where an editor keeps its language picker.
		for _, it := range items {
			if it.Kind == workspace.StatusText {
				ui.Text(c, it.Label).FontSize(uitheme.TextSmall).TextColor(theme.TextMuted)
			}
		}
		for _, it := range items {
			if it.Kind == workspace.StatusChoice {
				a.statusChoice(c, it)
			}
		}
	})
}

// modifierName is the command-key label of the platform for messages.
func modifierName() string {
	if runtime.GOOS == "darwin" {
		return "Cmd"
	}
	return "Ctrl"
}

// zoomControl builds the two zoom buttons and the size they set, between
// them as an editor does: − narrows, + enlarges, and the text says by how
// much. The keys are the app's own, bound with the window's shortcuts.
func (a *App) zoomControl(c *ui.Context, theme *ui.Theme) {
	ui.Row(c.Key("zoom")).Shrink(0).Gap(2).AlignItems(ui.Center).Children(func() {
		out := ui.Box(c.Key("zoom-out")).Size(28, 24).Center().Radius(uitheme.RadiusSmall).
			Focusable().Role(ui.RoleButton).Label(l10n.Tf("status.zoomOut", map[string]any{"mod": modifierName()})).
			Tooltip(l10n.Tf("status.zoomOut", map[string]any{"mod": modifierName()})).
			Cursor(ui.CursorPointer)
		out.TextColor(theme.TextMuted)
		out.Children(func() { ui.Text(c, "−").FontSize(uitheme.TextSmall) })
		if out.Pressed() {
			out.Background(theme.SurfacePressed).TextColor(theme.Text)
		} else if out.Hovered() {
			out.Background(theme.SurfaceHover).TextColor(theme.Text)
		}
		if out.Clicked() {
			a.zoomBy(-1)
		}
		ui.Textf(c, "%d%%", int(a.zoom()*100+0.5)).FontSize(uitheme.TextSmall).
			TextColor(theme.TextMuted)
		in := ui.Box(c.Key("zoom-in")).Size(28, 24).Center().Radius(uitheme.RadiusSmall).
			Focusable().Role(ui.RoleButton).Label(l10n.Tf("status.zoomIn", map[string]any{"mod": modifierName()})).
			Tooltip(l10n.Tf("status.zoomIn", map[string]any{"mod": modifierName()})).
			Cursor(ui.CursorPointer)
		in.TextColor(theme.TextMuted)
		in.Children(func() { ui.Text(c, "+").FontSize(uitheme.TextSmall) })
		if in.Pressed() {
			in.Background(theme.SurfacePressed).TextColor(theme.Text)
		} else if in.Hovered() {
			in.Background(theme.SurfaceHover).TextColor(theme.Text)
		}
		if in.Clicked() {
			a.zoomBy(1)
		}
	})
}

// statusItems asks the tab shown to describe itself.
func (a *App) statusItems() []workspace.StatusItem {
	if s, ok := a.ws.Current().(workspace.Status); ok {
		return s.StatusItems()
	}
	return nil
}

// textWidth estimates the width a line of status text takes, in DIPs: the
// glyphs of a message are not known to the layout until it draws them, and a
// box left to itself is as wide as nothing.
func textWidth(s string) float32 {
	runes := 0
	for range s {
		runes++
	}
	return min(float32(runes)*7+24, 380)
}

// statusIDDanger marks the action that reports a fault, which the bar draws
// as a line of warning text rather than as a button.
const statusIDDanger = "format-error"

func statusItemKey(it workspace.StatusItem) string {
	if it.ID != "" {
		return it.ID
	}
	return it.Label
}

// statusChoice builds a choice as a drop-down button, as an editor's
// language picker: the value in use, a chevron, and a popup of the others
// below it.
func (a *App) statusChoice(c *ui.Context, it workspace.StatusItem) {
	theme := c.Theme()
	if len(it.Options) == 0 {
		return
	}
	chosen := clampIndex(it.Chosen, len(it.Options))
	pick := func(i int) {
		it.Choose(i)
		a.draw()
	}

	sel := ui.SelectBase(c.Key("status-choice-"+statusItemKey(it)), new(int))
	sel.Trigger.Shrink(0).Gap(6).Padding(4, 10).Radius(uitheme.RadiusSmall).
		Focusable().Role(ui.RoleButton).Label(it.Label + ": " + it.Options[chosen]).
		Children(func() {
			ui.Text(c, it.Options[chosen]).FontSize(uitheme.TextSmall)
			chevron(c, theme)
		})
	if sel.Trigger.Hovered() || sel.Open() {
		sel.Trigger.Background(uitheme.SurfaceHigh(theme))
	}
	sel.Popup(func(panel ui.Element) {
		panel.Margin(0, 0, 4, 0).Padding(8).Radius(uitheme.RadiusMedium).
			Background(uitheme.SurfaceContainer(theme)).
			Border(1, uitheme.OutlineVariant(theme))
		for i, opt := range it.Options {
			item := sel.Item(i).Padding(6, 12).Radius(uitheme.RadiusSmall).
				Focusable().Role(ui.RoleButton).Label(it.Label + ": " + opt)
			item.Children(func() {
				text := ui.Text(c, opt).FontSize(uitheme.TextSmall)
				if i == chosen {
					text.Bold().TextColor(uitheme.OnSecondaryContainer(theme))
				}
			})
			if i == chosen {
				item.Background(uitheme.SecondaryContainer(theme))
			}
			if item.Highlighted() || item.Hovered() {
				item.Background(uitheme.SurfaceHigh(theme))
			}
			if item.Clicked() {
				pick(i)
			}
		}
	})
}

// chevronIcon is the arrow of a drop-down button, as an editor's picker
// shows one.
var chevronIcon = icons.ChevronDown

// chevron draws the arrow of a drop-down button.
func chevron(c *ui.Context, t *ui.Theme) {
	ui.Icon(c, chevronIcon).Size(9, 9).TextColor(t.TextMuted)
}

// clampIndex keeps i inside a list of n.
func clampIndex(i, n int) int {
	if i < 0 {
		return 0
	}
	if i >= n {
		return n - 1
	}
	return i
}

// statusAction builds one of the things a tab offers to do, as a press
// with its glyph or its name.
func (a *App) statusAction(c *ui.Context, it workspace.StatusItem) {
	theme := c.Theme()
	// The glyph alone says nothing to a screen reader, and little to a
	// pointer that pauses on it: the item's own label names it, and its
	// detail is the tip that shows on hover, as a toolbar button's does.
	b := ui.Box(c.Key("status-action-"+statusItemKey(it))).Shrink(0).Size(28, 28).Center().
		Radius(uitheme.RadiusSmall).Focusable().Role(ui.RoleButton).Label(it.Label).
		Cursor(ui.CursorPointer)
	if it.ID == statusIDDanger {
		// An action that reports a fault wears the danger ink and the room
		// of a line of text: it is a message to read, not a button to find.
		b.Width(textWidth(it.Label)).Height(20).Padding(0, 8)
		b.TextColor(theme.Danger)
		// The line is a summary: the message a decoder writes is longer
		// than any bar holds, and it is cut where it is drawn. Resting on
		// it shows the whole of it, as resting on a clipped cell does.
		if it.Detail != "" {
			b.Tooltip(it.Detail)
		}
		b.Children(func() {
			ui.Text(c, it.Label).FontSize(uitheme.TextSmall).SingleLine().TextColor(theme.Danger)
		})
		if it.Run != nil && b.Clicked() {
			it.Run()
		}
		return
	}
	if it.Detail != "" {
		b.Tooltip(it.Detail)
	}
	text := it.Glyph
	if text == "" {
		text = it.Label
	}
	b.Children(func() {
		if it.Icon != nil {
			// A drawing in place of the text: a glyph set in the bar's font
			// is as wide as the font makes it, and as tall as a line.
			icon := ui.Icon(c, it.Icon).Size(15, 15)
			if it.Disabled {
				icon.TextColor(theme.TextMuted)
			}
			return
		}
		l := ui.Text(c, text).FontSize(uitheme.TextSmall)
		switch {
		case it.Disabled:
			l.TextColor(theme.TextMuted)
		case it.Active:
			l.Bold()
		}
	})
	switch {
	case b.Pressed() && !it.Disabled:
		b.Background(theme.SurfacePressed)
	case it.Active:
		b.Background(uitheme.SecondaryContainer(theme))
		b.TextColor(uitheme.OnSecondaryContainer(theme))
	case b.Hovered():
		b.Background(uitheme.SurfaceHigh(theme))
	}
	if !it.Disabled && b.Clicked() && it.Run != nil {
		it.Run()
		a.draw()
	}
}
