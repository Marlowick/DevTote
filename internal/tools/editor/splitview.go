package editor

import (
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
)

// splitShare is how much of a tab the left pane of a split takes, from 0 to
// 100. It is kept on the tab so that the divider stays where the person
// dragged it, across frames and across the panes being shown and hidden.
type splitShare float32

// defaultSplitShare is where a divider starts: half the room each, so that
// neither pane is the one that must be resized first.
const defaultSplitShare splitShare = 50

// sideBySide builds two panes with a divider between them, which the person
// drags to give one more room than the other, or moves with the arrows once
// it has the keyboard focus.
//
// It is the one way the app splits a tab, so that every split behaves the
// same however many there come to be. share is the left pane's part of the
// room, kept across frames: pass the address of a field on the tab.
func sideBySide(c *ui.Context, key string, share *splitShare, left, right func()) {
	percent := float32(*share)
	if percent <= 0 {
		percent = float32(defaultSplitShare)
	}
	ui.SplitPercent(c.Key(key), &percent, left, right).Grow(1).FillWidth().MinHeight(0)
	if percent != float32(*share) {
		*share = splitShare(percent)
	}
}

// toolTitle builds the heading that names a tool beside a document: the
// panel says what it is, and a badge says what it reads, so that a row of
// panes reads apart. The document the tab is about needs no heading — it
// is what the tab is.
//
// Every panel a tool opens beside a document uses this, so that the tools
// read alike however many there come to be.
// A tool that can be closed also gets a close button, which close runs:
// every panel beside a document can be put away, as a tool in a tab can be
// closed, so that the document has the whole tab again.
func toolTitle(c *ui.Context, name, source, description string, close func()) {
	t := c.Theme()
	ui.Column(c.Key("tool-title-"+name)).Shrink(0).Gap(6).
		Padding(8, 12).BorderWidth(0, 0, 1, 0).
		BorderColor(uitheme.OutlineVariant(t)).Children(func() {
		ui.Row(c.Key("tool-heading")).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, name).FontSize(uitheme.TextBody).FontWeight(600).SingleLine()
			if source != "" {
				badge := ui.Row(c.Key("tool-source")).Shrink(0).Height(20).Padding(1, 6).
					Radius(uitheme.RadiusSmall).Background(uitheme.SurfaceHigh(t)).
					Border(1, uitheme.OutlineVariant(t))
				badge.Children(func() {
					ui.Text(c, source).FontSize(11).TextColor(t.TextMuted).SingleLine()
				})
			}
			ui.Box(c).Grow(1)
			if close == nil {
				return
			}
			btn := ui.Box(c.Key("close")).Shrink(0).Size(28, 28).Center().Radius(uitheme.RadiusSmall).
				Focusable().Role(ui.RoleButton).Label(l10n.Tf("panel.close", map[string]any{"panel": name})).
				Cursor(ui.CursorPointer)
			btn.TextColor(t.TextMuted)
			btn.Children(func() {
				ui.Text(c, "×").FontSize(13)
			})
			if btn.Pressed() {
				btn.Background(t.SurfacePressed).TextColor(t.Text)
			} else if btn.Hovered() {
				btn.Background(uitheme.SurfaceHigh(t)).TextColor(t.Text)
			}
			if btn.Clicked() {
				close()
			}
		})
		if description != "" {
			ui.Text(c, description).FontSize(11).TextColor(t.TextMuted).Wrap().Tooltip(description)
		}
	})
}
