package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/icons"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// statusBar builds the line along the bottom of the window: what the tab
// shown is set to at the left, where the reader is in the middle, and what
// it offers to do at the right.
//
// Every part comes from the tab, through workspace.Status: the bar knows no
// mode of its own, so a new tool describes itself there without the bar
// changing.
func (a *App) statusBar(c *ui.Context) {
	theme := c.Theme()
	items := a.statusItems()
	ui.Row(c.Key("status")).Shrink(0).AlignItems(ui.Center).Padding(6, 16).
		Gap(8).Background(uitheme.SurfaceLow(theme)).
		BorderWidth(1, 0, 0, 0).BorderColor(uitheme.Outline(theme)).Children(func() {
		// Left: the choices, as the editor's mode.
		for _, it := range items {
			if it.Kind == workspace.StatusChoice {
				a.statusChoice(c, it)
			}
		}
		if len(items) > 0 {
			ui.Box(c).Shrink(0).Width(1).Height(14).Background(theme.Border)
		}

		// Middle: the tab's position, and what it is.
		for _, it := range items {
			if it.Kind == workspace.StatusText {
				ui.Text(c, it.Label).FontSize(uitheme.TextSmall).TextColor(theme.TextMuted)
			}
		}
		ui.Box(c).Grow(1)

		// Right: what the tab offers, then the window's own tab count.
		for _, it := range items {
			if it.Kind == workspace.StatusAction {
				a.statusAction(c, it)
			}
		}
		ui.Text(c, l10n.Tf("app.tabPosition", map[string]any{"current": a.ws.Active() + 1, "total": a.ws.Len()})).
			FontSize(uitheme.TextSmall).TextColor(theme.TextMuted)
	})
}

// statusItems asks the tab shown to describe itself.
func (a *App) statusItems() []workspace.StatusItem {
	if s, ok := a.ws.Current().(workspace.Status); ok {
		return s.StatusItems()
	}
	return nil
}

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
	b := ui.Box(c.Key("status-action-"+statusItemKey(it))).Shrink(0).Padding(4, 10).
		Radius(uitheme.RadiusSmall).Focusable().Role(ui.RoleButton).Label(it.Label)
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
			icon := ui.Icon(c, it.Icon).Size(13, 13)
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
