package editor

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"

	"github.com/Marlowick/DevTote/internal/l10n"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
)

// ToggleSplit shows the source and its rendering side by side, or the
// source alone.
func (t *Tab) ToggleSplit() {
	if t.mode == Markdown {
		t.split = !t.split
		if t.split {
			// A note shown rendered alone gives way to the split, which
			// shows it rendered anyway. Its old bounds belong to the other view.
			t.preview = false
		}
	}
}

// Split reports whether the source and its rendering show side by side.
func (t *Tab) Split() bool { return t.split }

// viewSplit builds the split: the source, which edits, and the rendered
// note, which follows it. Both panes carry the same heading bar, so that the
// two sides read as one row and their labels line up across the divider.
func (t *Tab) viewSplit(c *ui.Context) {
	theme := c.Theme()
	t.splitSync.prepare(t.buf.String(), t.md.Extensions)
	t.syncSplitScroll()
	// The source on the left and the note rendered on the right, with the
	// divider between them dragged to give either more room.
	sideBySide(c, "split", &t.splitShare,
		func() {
			ui.Column(c.Key("split-source")).Fill().Children(func() {
				// The source is what the tab edits: its heading names the
				// side and carries no action, since closing the split is the
				// × beside the tabs.
				paneTitle(c, theme, "source", l10n.T("editor.paneSource"))
				t.editorView(c, "source").Grow(1).FillWidth()
			})
		},
		func() {
			t.md.Theme = uitheme.EditorMarkdown(theme)
			ui.Column(c.Key("split-preview")).Fill().Children(func() {
				// The rendering is a view of the source, so its heading says
				// so and offers the way out of the split: its × puts the
				// source back, which is what closing a view means here.
				t.paneHeading(c, theme, "preview", l10n.T("editor.panePreview"), "",
					func() {
						t.split = false
						t.preview = false
					})
				scroll := ui.Scroll(c.Key("preview")).Grow(1).FillWidth().TrackScroll(&t.previewScroll)
				viewport := scroll.Bounds()
				t.splitSync.beginFrame(float64(viewport.Y), float64(viewport.H),
					t.splitSync.lastScroll, float64(t.previewScroll.MaxY))
				scroll.Children(func() {
					t.md.Block = t.splitBlockMarker
					uitheme.EditorMarkdownColumn(c, "md", func() {
						markdown.View(c.Key("text"), t.buf.String(), &t.md)
					})
					t.md.Block = nil
					if t.splitSync.finishFrame() {
						t.syncPreviewFromSource()
					}
					t.splitSync.lastScroll = float64(t.previewScroll.Y)
				})
			})
		},
	)
}

// splitBlockMarker answers the Markdown view's block hook: it places a
// zero-size marker at the start of each top-level block and records where
// the previous frame laid that block out. The hook runs before the block is
// shown, so returning false lets the view build the block as usual inside
// the box that holds the marker.
func (t *Tab) splitBlockMarker(c *ui.Context, d *parser.Document, i int) bool {
	if d.Block(i).Parent != 0 {
		return false
	}
	// A one-DIP-wide, zero-high marker leaves the layout unchanged but is
	// non-empty once a frame has laid it out, so a block that was only
	// added in this frame is not mistaken for one at the window origin.
	marker := ui.Box(c.Key("sync-marker-" + itoa(i))).Width(1).Height(0)
	if r := marker.Bounds(); r.W > 0 {
		t.splitSync.observe(i, float64(r.Y))
	}
	return false
}

// paneTitle builds the heading of a pane that has no actions: its name, and
// the room to its right, so that the headings of both panes line up.
func paneTitle(c *ui.Context, theme *ui.Theme, key, title string) {
	ui.Row(c.Key("pane-"+key)).Shrink(0).FillWidth().Height(34).
		Padding(0, 8).AlignItems(ui.Center).
		Background(uitheme.SurfaceLow(theme)).
		BorderWidth(0, 0, 1, 0).BorderColor(uitheme.Outline(theme)).Children(func() {
		ui.Text(c, title).FontSize(uitheme.ControlFontSize).FontWeight(600).
			TextColor(theme.TextMuted).Grow(1).SingleLine()
	})
}

// paneHeading builds a heading row with a label and one action, its ×, which
// the split's rendering and the whole rendered view both use.
func (t *Tab) paneHeading(c *ui.Context, theme *ui.Theme, key, title, detail string, close func()) {
	ui.Row(c.Key("pane-"+key)).Shrink(0).FillWidth().Height(34).
		Padding(0, 8).Gap(6).AlignItems(ui.Center).
		Background(uitheme.SurfaceLow(theme)).
		BorderWidth(0, 0, 1, 0).BorderColor(uitheme.Outline(theme)).Children(func() {
		ui.Text(c, title).FontSize(uitheme.ControlFontSize).FontWeight(600).
			TextColor(theme.TextMuted).Grow(1).SingleLine()
		if detail != "" {
			ui.Text(c, detail).FontSize(uitheme.TextSmall).TextColor(theme.TextMuted).SingleLine()
		}
		if close != nil {
			b := ui.Box(c.Key("pane-close-"+key)).Shrink(0).Size(24, 24).Center().
				Radius(uitheme.RadiusSmall).Focusable().Role(ui.RoleButton).
				Label(l10n.T("editor.splitClose")).Tooltip(l10n.T("editor.splitClose"))
			b.TextColor(theme.TextMuted)
			b.Children(func() { ui.Text(c, "×").FontSize(uitheme.TextBody) })
			if b.Hovered() {
				b.Background(theme.SurfaceHover).TextColor(theme.Text)
			}
			if b.Clicked() {
				close()
			}
		}
	})
}
