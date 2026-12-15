// Package components holds the parts every tool draws its screen from, so
// that a screen written in one tool looks like the same screen written in
// another.
//
// The app is a set of tools by different hands — the jq panel, the QR panel,
// the time converter, the notes — and each of them, left to itself, brings
// its own paddings, its own idea of what a heading is, and its own way of
// saying that something is empty or wrong. What comes of it is a window where
// one panel sits flush to its edge and the next is indented, one error is
// red and the next is gray, and an empty panel is a paragraph in some places
// and a bare line in others.
//
// So the things a screen is made of are written here once: a panel that pads
// its content, a section that heads it, a row that holds its controls, a
// field, a card to pick from, a note that whatever is shown is empty or
// broken. All of them follow GitHub Primer's canvas, border, system type and
// compact spacing.
package components

import (
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/theme"
)

// The room the parts leave. They are multiples of the theme's Spacing, so
// that a theme that tightens everything tightens these too.
const (
	// padY and padX are the room inside a panel, between its edge and what
	// it holds: what makes a panel read as a panel rather than as text run
	// up to a line.
	padY = 12
	padX = 16
	// gapY is the room between the sections of a panel.
	gapY = 8
)

// Panel builds a tool's whole body: the room around it, the sections down
// it, and the scrolling it does when there is more than fits.
func Panel(c *ui.Context, key string, body func()) ui.Element {
	// Grow rather than Fill: a panel is shown under the window's title and
	// tab bars and beside its status line, so it takes the room those leave
	// instead of the full window height. Filling the window pushed the status
	// line off screen and made the last card's bottom unreachable.
	return ui.Column(c.Key(key)).Grow(1).FillWidth().MinHeight(0).Children(func() {
		ui.Scroll(c.Key(key + "-scroll")).Grow(1).FillWidth().Children(func() {
			ui.Column(c.Key(key+"-body")).FillWidth().
				Padding(padY, padX).Gap(gapY).Children(body)
		})
	})
}

// Grow is the part of a Panel that takes what the rest leaves.
func Grow(c *ui.Context, key string, body func()) ui.Element {
	return ui.Column(c.Key(key)).Grow(1).FillWidth().Children(body)
}

// PanelFixed is a Panel whose content is not to scroll.
func PanelFixed(c *ui.Context, key string, body func()) ui.Element {
	return ui.Column(c.Key(key)).Grow(1).FillWidth().MinHeight(0).
		Padding(padY, padX).Gap(gapY).Children(body)
}

// Section builds one part of a panel: a heading, and what it heads.
func Section(c *ui.Context, t *ui.Theme, key, title string, body func()) ui.Element {
	return ui.Column(c.Key(key)).FillWidth().Shrink(0).Gap(8).Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(theme.TextSmall).FontWeight(600).TextColor(t.TextMuted)
		}
		body()
	})
}

// Toolbar builds the row of controls at the top of a panel.
func Toolbar(c *ui.Context, key string, body func()) ui.Element {
	return ui.Row(c.Key(key)).FillWidth().Shrink(0).Gap(8).
		AlignItems(ui.Center).Children(body)
}

// TopPanel builds a modal quick chooser at the top of the window: the place
// for a command palette, a mode picker, or any list that opens over the
// title bar and should cover the control that opened it. A centered dialog
// is for a task with a form; a chooser belongs at the top, where the
// pointer and the eye already are.
//
// It is modal: the backdrop consumes the press that closes it, so a click
// cannot fall through to the editor or the tab bar behind it. The body may
// style the panel further, as a list with different padding does. A width
// of zero uses the command palette's 560 DIPs.
func TopPanel(c *ui.Context, open *bool, width float32, body func(panel ui.Element)) {
	if width <= 0 {
		width = 560
	}
	t := c.Theme()
	ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .40))
		// DialogBase centers its panel; attaching its top to the window's
		// top is what keeps a quick chooser from drifting to the middle.
		panel.Attach(ui.AnchorTop, ui.AnchorTop).Top(4)
		panel.Width(width).MaxWidthPercent(94).MaxHeightPercent(90).
			Padding(8).Gap(8).Radius(theme.RadiusLarge).
			Background(theme.SurfaceHigh(t)).Border(1, theme.CardBorder(t)).
			Shadow(0, 8, 24, 0, theme.CardShadowLift(t))
		panel.Children(func() {
			body(panel)
		})
	})
}

// Field builds a GitHub text input: the canvas inside a border and the small
// Primer radius, with the accent border while focused.
func Field(c *ui.Context, t *ui.Theme, key string, e ui.Element) ui.Element {
	e.Padding(8, 12).Radius(theme.FieldRadius(t)).Background(theme.Field(t))
	if e.Focused() {
		e.Border(1, t.Accent)
	} else {
		e.Border(1, theme.FieldBorder(t))
	}
	return e
}

// Card builds a GitHub box: the canvas inside a border, with Primer's quiet
// shadow rather than a tonal elevation.
func Card(c *ui.Context, t *ui.Theme, key string, body func()) ui.Element {
	return ui.Column(c.Key(key)).FillWidth().Shrink(0).
		Padding(16).Gap(8).Radius(theme.RadiusSmall).
		Background(theme.Card(t)).Border(1, theme.CardBorder(t)).
		Shadow(0, 1, 0, 0, theme.CardShadow(t)).
		Children(body)
}

// CardLift is the face of a Card under the pointer: a higher tonal step,
// and the second elevation.
func CardLift(e ui.Element, t *ui.Theme) ui.Element {
	return e.Background(theme.SurfaceLow(t)).
		Shadow(0, 2, 6, 0, theme.CardShadowLift(t))
}

// Empty builds what a panel says when it has nothing to show.
func Empty(c *ui.Context, t *ui.Theme, key, title, hint string, body func()) ui.Element {
	return ui.Column(c.Key(key)).FillWidth().Shrink(0).Gap(6).Children(func() {
		ui.Text(c, title).FontSize(theme.TextTitle).FontWeight(600).TextColor(t.Text)
		if hint != "" {
			ui.Text(c, hint).FontSize(theme.TextSmall).TextColor(t.TextMuted)
		}
		if body != nil {
			body()
		}
	})
}

// Error builds what a panel says when what it was given it cannot read.
// GitHub gives an error a subtle danger container and a dark red ink.
func Error(c *ui.Context, t *ui.Theme, key, message string) ui.Element {
	return ErrorTitled(c, t, key, l10n.T("common.cannotRead"), message)
}

// ErrorTitled is Error with a caller-chosen heading, so a renderer failure
// says it could not render rather than that it could not read input.
func ErrorTitled(c *ui.Context, t *ui.Theme, key, title, message string) ui.Element {
	return ui.Column(c.Key(key)).FillWidth().Shrink(0).Gap(4).
		Padding(12, 16).Radius(theme.RadiusSmall).
		Background(theme.ErrorContainer(t)).
		Children(func() {
			ui.Text(c, title).FontSize(theme.TextSmall).Bold().
				TextColor(theme.OnErrorContainer(t))
			ui.Text(c, message).FontSize(theme.TextSmall).TextColor(theme.OnErrorContainer(t))
		})
}

// Hint builds the line under a field.
func Hint(c *ui.Context, t *ui.Theme, text string) ui.Element {
	return ui.Text(c, text).FontSize(theme.TextSmall).TextColor(t.TextMuted).Wrap()
}

// Menu builds a list of choices hanging under the control that opened it:
// a GitHub overlay with a border and a small radius.
func Menu(c *ui.Context, t *ui.Theme, key string, body func()) ui.Element {
	return ui.Column(c.Key(key)).FillWidth().Shrink(0).
		Padding(6).Radius(theme.RadiusSmall).Gap(1).
		Background(theme.SurfaceHigh(t)).
		Border(1, theme.CardBorder(t)).
		Shadow(0, 8, 24, 0, theme.CardShadowLift(t)).
		Children(body)
}

// MenuItem builds one choice of a Menu: the value, and what it does.
func MenuItem(c *ui.Context, t *ui.Theme, key, mark, title, detail string) ui.Element {
	row := ui.Row(c.Key(key)).FillWidth().Shrink(0).
		Padding(6, 8).Gap(8).AlignItems(ui.Center).Radius(theme.RadiusSmall).
		BorderWidth(0, 0, 1, 0).BorderColor(theme.OutlineVariant(t).Alpha(0.45)).
		Focusable().Role(ui.RoleButton).Label(title).Tooltip(title)
	row.Children(func() {
		if mark != "" {
			ink := t.TextMuted
			if mark == "●" {
				ink = t.Accent
			}
			ui.Text(c, mark).FontSize(theme.TextCaption).Width(18).TextAlign(ui.End).
				TextColor(ink).AccessHidden(true)
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(theme.TextSmall).Font("monospace").
				Wrap().TextColor(t.Text)
			if detail != "" {
				ui.Text(c, detail).FontSize(theme.TextCaption).TextColor(t.TextMuted).SingleLine()
			}
		})
	})
	return row
}

// Hover is what a row of a list looks like under the pointer: the next
// tonal container, with no change to the text.
func Hover(e ui.Element, t *ui.Theme) ui.Element {
	return e.Background(t.SurfaceHover)
}

// Dialog builds a thing that takes the window while it is open: a GitHub
// overlay with the medium radius and a soft, wide shadow.
func Dialog(c *ui.Context, t *ui.Theme, key string, width, height float32, body func()) ui.Element {
	_, winH := c.Size()
	e := ui.Column(c.Key(key)).Width(width).MaxHeight(winH-80).
		Padding(24).Gap(16).Radius(theme.RadiusExtraLarge).
		Background(theme.SurfaceHigh(t)).
		Border(1, theme.CardBorder(t)).
		Shadow(0, 8, 24, 0, theme.CardShadowLift(t)).
		Children(body)
	if height > 0 {
		e.Height(height)
	}
	return e
}

// DialogTitle builds the head of a Dialog.
func DialogTitle(c *ui.Context, t *ui.Theme, title, detail string) ui.Element {
	return ui.Column(c.Key("dialog-title")).FillWidth().Shrink(0).Gap(6).Children(func() {
		ui.Text(c, title).FontSize(theme.TextDisplay).FontWeight(600).TextColor(t.Text)
		if detail != "" {
			ui.Text(c, detail).FontSize(theme.TextSmall).TextColor(t.TextMuted)
		}
	})
}

// DialogActions builds the row of buttons at the foot of a Dialog, set to
// the right, as GitHub dialogs set them.
func DialogActions(c *ui.Context, body func()) ui.Element {
	return ui.Row(c.Key("dialog-actions")).FillWidth().Shrink(0).Gap(8).
		Justify(ui.End).Children(func() {
		ui.Box(c).Grow(1)
		body()
	})
}
