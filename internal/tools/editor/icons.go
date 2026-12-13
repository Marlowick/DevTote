package editor

import "github.com/Marlowick/DevTote/internal/ui/icons"

// The editor's action drawings are DevTote's own line art, drawn for the
// size the status bar shows them at: a brace pair for Format, which is the
// shape a document takes once it is laid out by its nesting, and four equidistant
// rules for Minify, which is what the text becomes on one line.
var (
	formatIcon = icons.Brace
	minifyIcon = icons.Compress
	// The two Markdown views: the note rendered, and its source beside it.
	previewIcon = icons.Eye
	splitIcon   = icons.Split
)
