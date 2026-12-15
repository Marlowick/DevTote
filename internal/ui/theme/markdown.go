package theme

import (
	"fmt"

	"github.com/Marlowick/DevTote/internal/core/diagram"
	"github.com/egoist/mygo/ui"
	uieditor "github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

const (
	// MarkdownMeasure is the reading measure of a GitHub document: wide
	// enough for tables and code, narrow enough for 16-DIP prose.
	MarkdownMeasure = 880

	markdownCodeFont = "SF Mono, Menlo, Consolas, Liberation Mono, monospace"
)

// MarkdownColumn builds the common reading column used by editor previews,
// split views and notes. The outer column keeps the scroll content's width;
// only the document measure is centered and constrained.
func MarkdownColumn(c *ui.Context, key string, body func()) ui.Element {
	return ui.Column(c.Key(key)).FillWidth().AlignItems(ui.Center).Padding(32, 24).Children(func() {
		ui.Column(c.Key(key + "-measure")).FillWidth().MinWidth(0).MaxWidth(MarkdownMeasure).Children(func() {
			body()
			// The document ends a little above the edge of what holds it:
			// a scroll that reaches its end shows the last line whole,
			// rather than flush with the window or the card's border.
			ui.Box(c.Key(key + "-tail")).Height(12)
		})
	})
}

// EditorMarkdownColumn builds the reading column of the editor's Markdown
// preview and split view. It uses the same compact gutter as the source
// editor instead of the centered reading measure of notes and help, so
// switching between source and preview does not move or resize the text.
func EditorMarkdownColumn(c *ui.Context, key string, body func()) ui.Element {
	return ui.Column(c.Key(key)).FillWidth().Padding(8, 16).Children(func() {
		ui.Column(c.Key(key + "-measure")).FillWidth().MinWidth(0).Children(func() {
			body()
			ui.Box(c.Key(key + "-tail")).Height(8)
		})
	})
}

// EditorMarkdown returns the compact Markdown theme of the editor preview
// and split view. Its body is one step above the 13-DIP editor text and
// shares the editor's line rhythm; headings and block spacing use a tighter
// scale than the GitHub document theme, so the preview reads as the same
// document as its source rather than a differently typeset page.
func EditorMarkdown(t *ui.Theme) *markdown.Theme {
	th := Markdown(t)
	th.FontSize = 14
	th.LineHeight = 1.45
	th.CodeLineHeight = 1.5
	th.CodeSize = 0.93
	th.InlineCodeSize = 0.9
	th.BlockSpacing = 0.75
	th.ItemSpacing = 0.2
	th.ListIndent = 1.5
	th.QuoteBarWidth = 3
	th.CodeBlockPadding = 0.75
	th.TableCellPadding = [2]float32{0.6, 0.35}
	sizes := [6]float32{1.55, 1.3, 1.15, 1, 0.93, 0.86}
	weights := [6]int{600, 600, 600, 600, 600, 600}
	tops := [6]float32{0.8, 0.9, 0.8, 0.7, 0.6, 0.5}
	bottoms := [6]float32{0.35, 0.3, 0.25, 0.2, 0.15, 0.15}
	for i := range th.Headings {
		th.Headings[i] = markdown.HeadingStyle{
			Size:   sizes[i],
			Weight: weights[i],
			Color:  th.Headings[i].Color,
			Top:    tops[i],
			Bottom: bottoms[i],
			Rule:   i < 2,
		}
	}
	th.Headings[5].Color = th.Muted
	return th
}

// Document is the type and ink a GitHub document is read in. The notebook's
// contents are set in it, so that the margin beside a note reads as part of
// the document rather than as another panel, and cannot drift from the note
// it names.
type Document struct {
	// Font is the system sans the notes are read in.
	Font string
	// Text is the body's ink, Muted the secondary ink of a table of
	// contents, Strong the ink of what is emphasized, Link the ink of what
	// points elsewhere, and Rule the hairlines that part the document from
	// the window.
	Text, Muted, Strong, Link, Rule ui.Color
}

// DocumentStyle returns the document's type and ink in an appearance, which
// Markdown draws with too.
func DocumentStyle(t *ui.Theme) Document {
	p := documentPalette(t)
	return Document{
		Font:   uiFont,
		Text:   p.text,
		Muted:  p.muted,
		Strong: p.strong,
		Link:   p.link,
		Rule:   p.rule,
	}
}

// documentPalette returns the inks of a GitHub document in the light or the
// dark appearance.
func documentPalette(t *ui.Theme) markdownPalette {
	return markdownPalette{
		text:   t.Text,
		muted:  t.TextMuted,
		strong: t.Text,
		link:   Link(t),
		code:   t.Text,
		wash:   CodeBackground(t),
		rule:   Outline(t),
		quote:  Outline(t),
	}
}

// Markdown returns DevTote's GitHub Markdown theme: 16-DIP body copy, the
// Primer heading scale, gray inline code, boxed code blocks, and bordered
// tables.
func Markdown(t *ui.Theme) *markdown.Theme {
	p := documentPalette(t)

	th := &markdown.Theme{
		FontSize:            16,
		Font:                uiFont,
		CodeFont:            markdownCodeFont,
		LineHeight:          1.5,
		CodeLineHeight:      1.45,
		Text:                p.text,
		Muted:               p.muted,
		Link:                p.link,
		Strong:              p.strong,
		StrongWeight:        600,
		LinkWeight:          400,
		Code:                p.code,
		CodeBackground:      p.wash,
		CodeSize:            0.85,
		InlineCodeSize:      0.85,
		BlockSpacing:        1,
		ItemSpacing:         0.25,
		ListIndent:          1.6,
		QuoteBar:            p.quote,
		QuoteText:           p.muted,
		QuoteBarWidth:       4,
		Rule:                p.rule,
		CodeBlockBackground: SurfaceLow(t),
		CodeBlockBorder:     OutlineVariant(t).Alpha(0.7),
		CodeBlockRadius:     RadiusSmall,
		CodeBlockPadding:    1,
		CodeColors:          CodeTheme(t),
		TableBorder:         p.rule,
		TableHeader:         SurfaceLow(t),
		TableStripe:         SurfaceLow(t),
		TableCellPadding:    [2]float32{0.75, 0.5},
		TableMaxColumn:      24,
		Mark:                ui.RGBA(0xbb, 0x80, 0x09, 0.20),
		Checkbox:            t.Accent,
		Alerts: [5]ui.Color{
			t.Accent,
			t.Success,
			ui.Hex("#8250df"),
			t.Warning,
			t.Danger,
		},
	}
	if t.Dark {
		th.Mark = ui.RGBA(0xbb, 0x80, 0x09, 0.40)
		th.Alerts[2] = ui.Hex("#a371f7")
	}

	sizes := [6]float32{2, 1.5, 1.25, 1, 0.875, 0.85}
	weights := [6]int{600, 600, 600, 600, 600, 600}
	tops := [6]float32{0.3, 1.6, 1.4, 1.2, 1, 0.9}
	bottoms := [6]float32{0.7, 0.6, 0.5, 0.4, 0.35, 0.3}
	for i := range th.Headings {
		th.Headings[i] = markdown.HeadingStyle{
			Size:   sizes[i],
			Weight: weights[i],
			Color:  p.text,
			Top:    tops[i],
			Bottom: bottoms[i],
		}
	}
	th.Headings[0].Rule = true
	th.Headings[1].Rule = true
	th.Headings[5].Color = p.muted
	return th
}

// CodeTheme returns GitHub's syntax colors. It is the editor's code theme as
// well as the theme of Markdown code blocks, so the same language reads the
// same in a preview and in its source.
func CodeTheme(t *ui.Theme) *uieditor.Theme {
	return uieditor.DefaultTheme(t)
}

// DiagramStyle returns the renderer palette that belongs to a Markdown
// appearance. Neutral and plain keep light diagrams quiet beside prose;
// their dark counterparts use the page's background rather than a white
// rectangle. Standalone diagram tools keep their explicitly selected theme.
func DiagramStyle(t *ui.Theme, lang diagram.Language) diagram.Style {
	style := diagram.Style{PlantUSVG: true}
	if lang == diagram.Mermaid {
		style.Theme = "neutral"
		style.Background = fmt.Sprintf("#%02x%02x%02x", t.Background.R, t.Background.G, t.Background.B)
		if t.Dark {
			style.Theme = "dark"
		}
		return style
	}
	style.Theme = "plain"
	if t.Dark {
		// Carbon Gray is a built-in PlantUML theme with light foregrounds
		// and a transparent background, so the document page shows through.
		style.Theme = "carbon-gray"
	}
	return style
}

type markdownPalette struct {
	text, muted, link, strong ui.Color
	code, wash, rule, quote   ui.Color
}
