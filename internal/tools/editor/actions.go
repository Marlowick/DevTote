package editor

import (
	"encoding/json"
	"strings"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/l10n"

	"github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/egoist/mygo/ui"
	uieditor "github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

// Format rewrites the text as JSON indented by two spaces, and Minify
// rewrites it on one line. Both return what went wrong when the text is not
// JSON, which the status bar shows; the text is then left exactly as the
// person typed it.
func (t *Tab) Format() error { return t.rewriteJSON("", "  ") }

// Minify writes the JSON on one line, with no space of its own: what a
// document sent over a wire, or pasted into one field, is.
func (t *Tab) Minify() error { return t.rewriteJSON("", "") }

// rewriteJSON writes the text back as JSON with prefix and indent, and
// moves the caret to where it was in the text as it is written.
//
// The caret stays on its line, which is where the reader was, clamped to
// the length of that line once written.
func (t *Tab) rewriteJSON(prefix, indent string) error {
	if t.mode != JSON {
		return nil
	}
	text := t.buf.String()
	if strings.TrimSpace(text) == "" {
		return nil
	}
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		return err
	}
	// MarshalIndent keeps its line breaks even with no indent, so the one
	// line case goes through Marshal, which writes none.
	var out []byte
	var err error
	if indent == "" {
		out, err = json.Marshal(v)
	} else {
		out, err = json.MarshalIndent(v, prefix, indent)
	}
	if err != nil {
		return err
	}
	written := string(out) + "\n"
	if written == text {
		return nil
	}
	line := t.state.CursorPos().Line
	t.buf.Set(written)
	at := caretOnLine(t.buf, line)
	t.state.SetSelections(uieditor.Selection{Anchor: at, Head: at})
	return nil
}

// caretOnLine returns the offset of the start of line, clamped to the
// text: the line the reader was on, in the text as it is now.
func caretOnLine(buf *uieditor.Buffer, line int) int {
	if line < 0 {
		return 0
	}
	if line >= buf.LineCount() {
		return buf.Len()
	}
	return buf.Offset(uieditor.Pos{Line: line})
}

// canPreview reports whether the mode has a rendered form to show.
func (t *Tab) canPreview() bool { return t.mode == Markdown }

// TogglePreview shows the Markdown rendered, or its source again.
func (t *Tab) TogglePreview() {
	if t.canPreview() {
		t.preview = !t.preview
	}
}

// Preview reports whether the Markdown is shown rendered.
func (t *Tab) Preview() bool { return t.preview }

// viewMarkdown builds the text rendered, in place of the source, with a
// heading that says so and the ways back: the source alone, or the source
// beside it.
func (t *Tab) viewMarkdown(c *ui.Context) {
	// Grow into the space the window leaves between its bars: filling the
	// whole window height pushed the bottom of a long preview past the
	// status line, so the end of the document could not be scrolled to.
	ui.Column(c.Key("rendered")).Grow(1).FillWidth().MinHeight(0).Children(func() {
		// The rendered view closes to its source with the × of its heading:
		// there is no second view to switch to, so that is the only action.
		t.paneHeading(c, c.Theme(), "rendered", l10n.T("editor.panePreview"),
			"", func() {
				t.preview = false
			})
		t.md.Theme = theme.EditorMarkdown(c.Theme())
		t.md.Block = nil
		ui.Scroll(c.Key("preview")).Grow(1).FillWidth().Children(func() {
			theme.EditorMarkdownColumn(c, "md", func() {
				markdown.View(c.Key("text"), t.buf.String(), &t.md)
			})
		})
	})
}

// FiltersFor returns the file filters a dialog offers for mode m, so that a
// file picker starts on the files that fit.
func FiltersFor(m Mode) []mygo.FileFilter { return filtersFor(m) }

// CanEscape reports whether the text shows line breaks that Escape would
// write as \n.
func (t *Tab) CanEscape() bool {
	return t.mode != JSON && !strings.Contains(t.buf.String(), `\n`) && strings.Contains(t.buf.String(), "\n")
}

// CanUnescape reports whether the text shows \n escapes that Unescape
// would write as line breaks.
func (t *Tab) CanUnescape() bool {
	return t.mode != JSON && strings.Contains(t.buf.String(), `\n`)
}

// CanPreviewMarkdown reports whether the tab shows Markdown.
func (t *Tab) CanPreviewMarkdown() bool { return t.mode == Markdown }

// RunAction runs one of the editor's text actions by its stable name, as
// the status bar and the command palette call it: "format", "minify",
// "escape", "unescape", "preview" or "split".
func (t *Tab) RunAction(name string) {
	switch name {
	case "format":
		t.formatErr = t.Format()
		t.reportFormatError()
	case "minify":
		t.formatErr = t.Minify()
		t.reportFormatError()
	case "escape":
		t.Escape()
		t.formatErr = nil
	case "unescape":
		t.Unescape()
		t.formatErr = nil
	case "preview":
		if t.split {
			t.ToggleSplit()
		}
		t.TogglePreview()
	case "split":
		t.ToggleSplit()
	}
}

// reportFormatError says what a rewrite failed with. The status line carries
// it too, but the text is the whole window and the line is a corner of it:
// a press that does nothing has to answer where the person is looking.
func (t *Tab) reportFormatError() {
	if t.formatErr == nil {
		return
	}
	t.toast(l10n.Tf("editor.invalidJSON", map[string]any{
		"error": firstLine(t.formatErr.Error()),
	}))
}
