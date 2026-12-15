// Package convert is the editor's format panel: TOML and JSON, each read as
// the other.
package convert

import (
	"github.com/Marlowick/DevTote/internal/ui/components"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/convert"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/editor/result"
)

// Direction says which way the panel reads.
type Direction int

const (
	// TOMLToJSON reads the text as TOML and writes JSON.
	TOMLToJSON Direction = iota
	// JSONToTOML reads the text as JSON and writes TOML.
	JSONToTOML
)

// State is the panel's state.
type State struct {
	dir Direction
	// out is what the panel last wrote, and err what went wrong.
	out string
	err error
	// from is the text out came from, and fromDir the way it was read.
	from    string
	fromDir Direction
	// view is the editor the result shows in, kept across frames.
	view result.Code
	// resultActions builds the row that copies or saves the answer.
	resultActions func(*ui.Context, string, string, func() bool)
}

// SetResultActions gives the panel the editor's row of result actions.
func (s *State) SetResultActions(fn func(*ui.Context, string, string, func() bool)) {
	s.resultActions = fn
}

// View builds the panel: which way to read, and what it comes to.
func (s *State) View(c *ui.Context, document string) {
	t := c.Theme()
	components.PanelFixed(c, "convert", func() {
		components.Toolbar(c, "convert-options", func() {
			dir := int(s.dir)
			ui.Segmented(c.Key("dir"), &dir, "TOML → JSON", "JSON → TOML")
			if Direction(dir) != s.dir {
				s.dir = Direction(dir)
				s.from = "" // read again, the other way
			}
		})
		s.refresh(document)
		switch {
		case s.err != nil:
			// The result is not shown at all: a document that stopped
			// reading is not the one whose result is still there.
			result.Error(c, "convert-error", s.err.Error())
		case s.out == "":
			components.Empty(c, t, "convert-idle", l10n.T("convert.empty.title"),
				l10n.T("convert.empty.body"), nil)
		default:
			if s.resultActions != nil {
				s.resultActions(c, "convert-actions", s.out, nil)
			}
			s.view.Show(c, "convert-out", s.out, s.filename())
		}
	})
}

// filename names the result's language: JSON comes out of the TOML reader,
// and TOML out of the JSON one.
func (s *State) filename() string {
	if s.dir == TOMLToJSON {
		return "a.json"
	}
	return "a.toml"
}

// refresh reads the text again when it, or the direction, changed.
func (s *State) refresh(document string) {
	if document == s.from && s.dir == s.fromDir {
		return
	}
	s.from, s.fromDir = document, s.dir
	s.err, s.out = nil, ""
	if document == "" {
		return
	}
	if s.dir == TOMLToJSON {
		s.out, s.err = convert.JSONFromTOML(document)
		return
	}
	s.out, s.err = convert.TOMLFromJSON(document)
}

// SetDir makes the panel read the given way, for tests: 0 reads TOML, 1
// reads JSON.
func (s *State) SetDir(dir int) {
	s.dir = Direction(dir)
	s.from = ""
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
