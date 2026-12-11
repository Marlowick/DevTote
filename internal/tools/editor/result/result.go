// Package result shows what a tool made of the text: as code, in a
// read-only editor, or as the error that stopped it.
//
// A result that is code — base64 of a document, TOML from JSON — reads as
// the code it is, with its own colors and wrapping, rather than as one long
// line of characters. A result that could not be made is not shown at all:
// what the tool said last is not what the text says now.
package result

import (
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/components"
	"github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/egoist/mygo/ui"
	uieditor "github.com/egoist/mygo/ui/editor"
)

// Code shows what a tool made of the text, as code: highlighted, and
// read-only.
//
// A result that is code — base64 of a document, TOML from JSON — reads as
// the code it is, with its own colors and its own wrapping, rather than as
// one long line of characters. The box is not edited: what the tool made is
// what the tool says, and a change belongs on the side it came from.
type Code struct {
	// state is the editor, made once and kept so that its scroll stays
	// where it was left.
	state *uieditor.State
	// text is what the editor shows, and lang the language of it.
	text string
	lang string
}

// Show builds the result as code in the language named by the file name —
// "a.json", "a.toml", "" for no highlighting.
func (v *Code) Show(c *ui.Context, key, text, filename string) {
	v.make(c, text, filename)
	// The result takes what its panel leaves under the toolbar: a box that
	// only filled would share the row with the toolbar and cut its first
	// line in half.
	components.Grow(c, key, func() {
		uieditor.View(c.Key("editor"), v.state).Fill()
	})
}

// ShowSized builds the result as code in a box of the given height, for a
// panel that shows two documents: one that fills, and one that takes what
// the other leaves.
//
// A height of 0 fills, as Show does.
func (v *Code) ShowSized(c *ui.Context, key, text, filename string, height float32) {
	v.make(c, text, filename)
	ui.Column(c.Key(key)).Shrink(0).FillWidth().Children(func() {
		if height <= 0 {
			uieditor.View(c.Key("editor"), v.state).Fill()
			return
		}
		uieditor.View(c.Key("editor"), v.state).Height(height).FillWidth()
	})
}

// make builds the editor when the text or the language changed.
func (v *Code) make(c *ui.Context, text, filename string) {
	if v.state != nil && v.text == text && v.lang == filename {
		if v.state.Theme == nil || v.state.Theme.Background != c.Theme().Background {
			v.state.Theme = theme.CodeTheme(c.Theme())
		}
		return
	}
	lang := uieditor.LanguageFor(filename)
	buf := uieditor.NewBuffer(text)
	buf.SetLanguage(lang)
	v.state = &uieditor.State{
		Buffer:      buf,
		SoftWrap:    true,
		ReadOnly:    true,
		LineNumbers: uieditor.LineNumbersOff,
		Theme:       theme.CodeTheme(c.Theme()),
		Label:       l10n.T("result.label"),
	}
	v.text, v.lang = text, filename
}

// Text builds a result that is not code: text that wraps, which a
// person reads and copies.
func Text(c *ui.Context, key, text string) {
	theme := c.Theme()
	ui.Scroll(c.Key(key)).Fill().FillWidth().Children(func() {
		ui.Column(c.Key(key+"-body")).FillWidth().Padding(10, 12).Children(func() {
			ui.Text(c, text).FontSize(12).Wrap().Selectable()
			_ = theme
		})
	})
}

// Error builds what went wrong, which a tool shows in place of its
// result: a result that cannot be made is not shown at all, rather than
// left from the time before.
func Error(c *ui.Context, key, msg string) {
	// The app's own way of saying a thing failed, rather than a gray line
	// that reads as a remark beside the answer.
	components.Error(c, c.Theme(), key, msg)
}
