// Package icons holds DevTote's small, self-drawn interface drawings.
//
// They are original line art, drawn from simple geometry rather than copied
// from a third-party icon set. The SVG is embedded as an ordinary file so a
// drawing can be read and edited without escaping it into Go source. All
// icons use currentColor, round caps and joins, and a 24-by-24 canvas; the
// caller decides the size and the color.
package icons

import (
	"embed"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/*.svg
var drawings embed.FS

// icon reads one embedded drawing and parses it. The files are compiled into
// the program: a missing or malformed drawing is a programming error, not a
// state a window can recover from.
func icon(name string) *ui.SVG {
	data, err := drawings.ReadFile("assets/" + name + ".svg")
	if err != nil {
		panic("icons: read " + name + ": " + err.Error())
	}
	return ui.MustParseSVG(data)
}

var (
	Search      = icon("search")
	ChevronDown = icon("chevron-down")
	SortUp      = icon("sort-up")
	SortDown    = icon("sort-down")
	Format      = icon("format")
	Minify      = icon("minify")
	Preview     = icon("preview")
	Split       = icon("split")
	// Dirty is the dot a tab wears while its document has unsaved changes.
	Dirty = icon("dirty")

	// The editor's own actions: format, minify, preview.
	Brace    = icon("brace")
	Compress = icon("compress")
	Eye      = icon("eye")

	// The marks a tab wears, by what it holds.
	FileCode     = icon("file-code")
	FileData     = icon("file-data")
	FileMarkdown = icon("file-markdown")
	FileText     = icon("file-text")
	FileCalc     = icon("file-calc")
	FileDiff     = icon("file-diff")
	Notebook     = icon("notebook")
	Tool         = icon("tool")
	Time         = icon("time")
	Settings     = icon("settings")
	Edit         = icon("edit")
	Trash        = icon("trash")
	Link         = icon("link")
)
