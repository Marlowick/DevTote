package editor

import (
	"github.com/Marlowick/DevTote/internal/l10n"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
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
// note, which follows it.
func (t *Tab) viewSplit(c *ui.Context) {
	theme := c.Theme()
	t.splitSync.prepare(t.buf.String(), t.md.Extensions)
	t.syncSplitScroll()
	// The source on the left and the note rendered on the right, with the
	// divider between them dragged to give either more room.
	sideBySide(c, "split", &t.splitShare,
		func() {
			ui.Column(c.Key("split-source")).Fill().Children(func() {
				label(c, theme, "Markdown", "Markdown")
				t.editorView(c, "source").Grow(1).FillWidth()
			})
		},
		func() {
			t.md.Theme = uitheme.Markdown(theme)
			ui.Column(c.Key("split-preview")).Fill().Children(func() {
				label(c, theme, "Preview", l10n.T("editor.preview"))
				scroll := ui.Scroll(c.Key("preview")).Grow(1).FillWidth().TrackScroll(&t.previewScroll)
				scroll.Children(func() {
					uitheme.MarkdownColumn(c, "md", func() {
						markdown.View(c.Key("text"), t.buf.String(), &t.md)
					})
				})
			})
		},
	)
}

// label builds the small heading above a pane of the split, so that the
// sides read apart.
func label(c *ui.Context, t *ui.Theme, key, text string) {
	ui.Row(c.Key("label-"+key)).Shrink(0).Padding(8, 12).
		BorderWidth(0, 0, 1, 0).BorderColor(uitheme.OutlineVariant(t)).Children(func() {
		ui.Text(c, text).FontSize(uitheme.TextSmall).FontWeight(600).TextColor(t.TextMuted)
	})
}
