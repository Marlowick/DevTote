package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/icons"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
)

// titleBar builds the bar at the top of the window, which the view draws
// because the window hides the system's: the window controls stay where the
// system puts them, and the palette's entry sits in the middle.
//
// The bar drags the window, as a title bar does, everywhere but on what it
// holds: a press on the entry opens the palette rather than moving the
// window.
func (a *App) titleBar(c *ui.Context, t *ui.Theme) {
	bar := c.TitleBar()
	if bar.Height <= 0 {
		// A window that shows the system's title bar, as in a browser or
		// full screen: there is no room to draw in, and nothing to draw.
		return
	}
	// The bar is as high as the controls it holds, not as the room the
	// system reserves for them, which is half again as tall: a bar of that
	// height is a band of empty room around a small button. The window's
	// controls are placed in this bar too (WindowOptions.TrafficLightPosition),
	// so that the two sit on one line rather than the controls lower.
	height := float32(titleBarHeight)
	row := ui.Row(c.Key("titlebar")).Shrink(0).Height(height).
		AlignItems(ui.Center).Background(uitheme.Header(t)).
		BorderWidth(0, 0, 1, 0).BorderColor(uitheme.HeaderBorder(t)).
		// The controls are at the left on macOS and the right on Windows
		// and Linux, and the room they take is what the row keeps clear.
		Padding(0, bar.Right, 0, bar.Left).
		DragWindow()
	row.Children(func() {
		ui.Box(c).Grow(1)
		a.paletteEntry(c, t)
		ui.Box(c).Grow(1)
	})
}

var searchIcon = icons.Search

// openPalette opens the command palette over the window.
func (a *App) openPalette() {
	if !a.palette.Open {
		a.palette.Query = ""
		a.palette.queryAt = ""
		a.palette.Scope = ""
		a.palette.scopeAt = ""
		if a.notesActive() {
			a.palette.Scope = commandScopeNotes
		}
		a.palette.selected = 0
		a.palette.scroll.Y = 0
	}
	a.palette.Open = true
}

// paletteEntry builds the button in the middle of the title bar: a press
// opens the palette, which covers it as it shows.
//
// It is GitHub's header search: a compact field on the top bar.
func (a *App) paletteEntry(c *ui.Context, t *ui.Theme) {
	entry := ui.Row(c.Key("palette-entry")).Shrink(0).Height(searchBarHeight).
		Width(360).MaxWidthPercent(70).Radius(uitheme.RadiusSmall).Gap(8).AlignItems(ui.Center).
		Padding(0, 12).
		Focusable().Role(ui.RoleButton).Label(l10n.T("app.searchCommands")).Cursor(ui.CursorPointer)
	entry.Background(uitheme.HeaderField(t)).Border(1, uitheme.HeaderBorder(t))
	if entry.Pressed() || entry.Hovered() {
		entry.Background(uitheme.HeaderFieldHover(t))
	}
	entry.Children(func() {
		ui.Icon(c, searchIcon).Size(16, 16).TextColor(uitheme.HeaderMuted(t))
		ui.Text(c, l10n.T("app.searchCommands")).FontSize(uitheme.TextBody).
			TextColor(uitheme.HeaderMuted(t)).Grow(1)
		ui.Text(c, ui.ShortcutText(ui.Cmd, ui.KeyK)).FontSize(uitheme.TextSmall).
			FontWeight(500).TextColor(uitheme.HeaderMuted(t))
	})
	if entry.Clicked() {
		a.openPalette()
	}
}
