package app

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/tools/diff"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/tools/notes"
	"github.com/Marlowick/DevTote/internal/ui/icons"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// tabIcon returns the mark a tab wears in the tab bar: a page with its
// language's glyph for a document, a notebook for the notes, a clock for the
// time tool, and so on. A tab the app has no mark for keeps its title alone.
func (a *App) tabIcon(tab workspace.Tab) *ui.SVG {
	switch t := tab.(type) {
	case *editorTool.Tab:
		return modeIcon(t.Mode(), t.FileName())
	case *notes.Notebook:
		return icons.Notebook
	case *settingsTab:
		return icons.Settings
	case *diff.Tab:
		return icons.FileDiff
	}
	switch tab.Kind() {
	case workspace.KindTool:
		return icons.Tool
	}
	return nil
}

// modeIcon returns the mark of a language mode, by the file it edits where
// the name says more than the mode does: a JSON file is data, a plain text
// file is text, and a Markdown note is a document to read.
func modeIcon(mode editorTool.Mode, name string) *ui.SVG {
	switch mode {
	case editorTool.JSON:
		return icons.FileData
	case editorTool.Markdown:
		return icons.FileMarkdown
	case editorTool.Calc:
		return icons.FileCalc
	}
	// A plain text tab is the one Cmd+N makes: it shows the code mark for
	// what a developer writes there, and the text mark for a file whose
	// extension says it is prose.
	switch strings.ToLower(filepath.Ext(name)) {
	case ".log", ".txt", ".text":
		return icons.FileText
	}
	return icons.FileCode
}
