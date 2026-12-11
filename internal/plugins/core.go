// Package plugins mounts the tool set this build ships. The core set is
// ordinary plugins: a build can replace this list, leave one out, or add a
// package that mounts a mode or a tool of its own.
package plugins

import (
	"github.com/Marlowick/DevTote/internal/plugin"
	"github.com/Marlowick/DevTote/internal/tools/diff"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/tools/notes"
	"github.com/Marlowick/DevTote/internal/tools/timeconv"
)

// Core returns the plugins of the core build, in mount order: the editor's
// language modes, the comparison tools, the time tool, and the notebook.
func Core() []plugin.Plugin {
	out := editorTool.ModePlugins()
	out = append(out, diff.Plugin{}, timeconv.Plugin{}, notes.Plugin{})
	return out
}
