package editor

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	uieditor "github.com/egoist/mygo/ui/editor"
)

// diagnoseJSON checks the text as it stands and tells the editor where it
// is wrong. The document stays as the reader typed it — no rewrite, no caret
// moved — so a JSON tab is checked as a document is checked by an editor's
// language server: a wrong character is underlined where it is, and the
// message shows when the pointer rests on it.
//
// It runs on the frame that shows the text, and only when the text or the
// mode changed since the last check, which is what keeps typing cheap.
func (t *Tab) diagnoseJSON() {
	if t.mode != JSON {
		if len(t.diags) > 0 {
			t.diags = nil
			t.state.SetDiagnostics(t.buf.Version(), nil)
		}
		t.diagText, t.diagVersion = "", 0
		return
	}
	// Read the version after the text: an edit between the two would leave
	// the diagnostics of a text that is gone.
	text := t.buf.String()
	version := t.buf.Version()
	if text == t.diagText && version == t.diagVersion {
		return
	}
	t.diagText, t.diagVersion = text, version
	t.diags = jsonDiagnostics(text)
	t.state.SetDiagnostics(version, t.diags)
}

// jsonDiagnostics returns where the text stops being JSON, as a range over
// the byte that stopped it. A text that parses has none.
func jsonDiagnostics(text string) []uieditor.Diagnostic {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	var v any
	err := json.Unmarshal([]byte(text), &v)
	if err == nil {
		return nil
	}
	start, end := jsonErrorRange(text, err)
	return []uieditor.Diagnostic{{
		Start:    start,
		End:      end,
		Severity: uieditor.SeverityError,
		Message:  err.Error(),
		Source:   "JSON",
	}}
}

// jsonErrorRange finds the stretch of text an error points at.
//
// A syntax error says the offset it stopped at, which names the byte that is
// wrong wherever one byte can be wrong. Elsewhere the byte is only where the
// decoder gave up, and the mark goes to the end of the text, where the
// document is unfinished.
func jsonErrorRange(text string, err error) (int, int) {
	var se *json.SyntaxError
	if !errors.As(err, &se) {
		return 0, 0
	}
	at := int(se.Offset) - 1
	if at < 0 {
		at = 0
	}
	if at > len(text) {
		at = len(text)
	}
	if at == len(text) {
		// Stopped at the end of the text: the last rune of it is what is
		// wrong, and a document ending a line keeps its last line marked.
		if at == 0 {
			return 0, 0
		}
		_, size := utf8.DecodeLastRuneInString(text[:at])
		return at - size, at
	}
	_, size := utf8.DecodeRuneInString(text[at:])
	return at, at + size
}
