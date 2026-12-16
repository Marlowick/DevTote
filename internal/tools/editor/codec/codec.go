// Package codec is the editor's base64 panel: the text on the left, encoded
// or decoded on the right.
package codec

import (
	"strings"

	"github.com/Marlowick/DevTote/internal/ui/components"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/convert"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/editor/result"
)

// State is the panel's state.
type State struct {
	// decode reads the text as base64 rather than writing it as base64.
	decode bool
	// urlSafe writes the URL-safe alphabet, which a token in a URL uses.
	urlSafe bool
	// out is what the panel last made, and err what went wrong.
	out string
	err error
	// from is the text out came from, so that it is made once per change.
	from string
	// fromDecode and fromURLSafe are the settings out was made with.
	fromDecode  bool
	fromURLSafe bool
	// view is the editor the result shows in, kept across frames.
	view result.Code
	// resultActions builds the row that copies, saves or writes the answer
	// back; onReplace writes it, which the editor gives.
	resultActions func(*ui.Context, string, string, func() bool)
	onReplace     func(string)
}

// View builds the panel: what to do, and what it comes to.
func (s *State) View(c *ui.Context, document string) {
	t := c.Theme()
	components.PanelFixed(c, "codec", func() {
		components.Toolbar(c, "codec-options", func() {
			mode := s.decode2()
			ui.Segmented(c.Key("mode"), &mode, l10n.T("codec.encode"), l10n.T("codec.decode"))
			if s.decode != (mode == 1) {
				s.decode = mode == 1
			}
			ui.Text(c, l10n.T("codec.urlSafe")).FontSize(11).TextColor(t.TextMuted)
			hint := l10n.T("codec.urlSafeHint")
			if s.decode {
				// Decoding accepts both alphabets, so the choice only
				// affects encoding; disable it rather than offering a
				// control that does nothing.
				hint = l10n.T("codec.urlSafeDecodeHint")
			}
			ui.Checkbox(c.Key("urlsafe"), &s.urlSafe, "").
				Label(hint).Tooltip(hint).Disabled(s.decode)
			ui.Box(c).Grow(1)
		})
		s.refresh(document)
		switch {
		case s.err != nil:
			// Nothing is shown of the result: a failure of this text is not
			// the answer of the one before.
			result.Error(c, "codec-error", s.err.Error())
		case s.out == "":
			components.Empty(c, t, "codec-idle", l10n.T("codec.empty.title"),
				l10n.T("codec.empty.body"), nil)
		default:
			// Whatever the encoder made can leave the panel: copied, saved,
			// or written back over the text it came from.
			s.actions(c, document)
			// What is made is code — the base64 of a document, a decoded
			// payload — and reads as code.
			s.view.Show(c, "codec-out", s.out, s.filename())
		}
	})
}

// actions builds the row that takes the answer out of the panel.
func (s *State) actions(c *ui.Context, document string) {
	if s.resultActions == nil {
		return
	}
	s.resultActions(c, "codec-actions", s.out, func() bool {
		s.replace(document)
		return true
	})
}

// replace writes the answer back over the text it came from, through the
// editor's own edit, which the panel does not make itself.
func (s *State) replace(document string) {
	if s.onReplace != nil {
		s.onReplace(s.out)
	}
}

// SetResultActions gives the panel the editor's row of result actions: copy,
// save, and write back.
func (s *State) SetResultActions(fn func(*ui.Context, string, string, func() bool)) {
	s.resultActions = fn
}

// SetReplace gives the panel the way to write its answer into the document.
func (s *State) SetReplace(fn func(string)) { s.onReplace = fn }

// filename names the result's language, which the editor picks by it: a
// decoded payload is JSON often enough to be worth highlighting.
func (s *State) filename() string {
	if !s.decode {
		return "a.txt"
	}
	if strings.HasPrefix(strings.TrimSpace(s.out), "{") || strings.HasPrefix(strings.TrimSpace(s.out), "[") {
		return "a.json"
	}
	return "a.txt"
}

// SetDecode makes the panel decode, which a test sets without a click.
func (s *State) SetDecode(on bool) { s.decode = on }

// decode2 returns the mode as the segmented control's index, and sets the
// mode from it: 0 encodes, 1 decodes.
func (s *State) decode2() int {
	if s.decode {
		return 1
	}
	return 0
}

// refresh makes the output again when the text or the settings changed.
func (s *State) refresh(document string) {
	if document == s.from && s.decode == s.fromDecode && s.urlSafe == s.fromURLSafe {
		return
	}
	s.from, s.fromDecode, s.fromURLSafe = document, s.decode, s.urlSafe
	s.err, s.out = nil, ""
	if document == "" {
		return
	}
	if s.decode {
		s.out, s.err = convert.FromBase64(document)
		return
	}
	s.out = convert.Base64(document, s.urlSafe)
}

// Output returns what the panel shows, for tests: the result, or "" when it
// shows an error.
func (s *State) Output() string {
	if s.err != nil {
		return ""
	}
	return s.out
}

// Err returns what went wrong, for tests.
func (s *State) Err() error { return s.err }
