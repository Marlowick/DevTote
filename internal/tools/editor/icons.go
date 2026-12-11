package editor

import "github.com/Marlowick/DevTote/internal/ui/icons"

// The editor's action drawings are DevTote's own line art. A small framed
// document is read more easily at the bar's size than "{ }" or a line glyph:
// Format keeps a structured document, Minify its compact lines, Preview a
// rendered page, and Split its two panes.
var (
	formatIcon  = icons.Format
	minifyIcon  = icons.Minify
	previewIcon = icons.Preview
	splitIcon   = icons.Split
)
