package editor

import (
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/plugin"
	"github.com/Marlowick/DevTote/internal/tool"
)

// ModePlugin mounts one language mode. Modes are plugins rather than a list
// the shell knows: a build can mount another mode, or leave one out, and
// the New menu, the mode picker and the command palette all read what was
// mounted.
type ModePlugin struct {
	Mode Mode
}

// Name implements plugin.Plugin.
func (p ModePlugin) Name() string { return "editor.mode." + string(p.Mode) }

// Mount registers the mode and its factory.
func (p ModePlugin) Mount(h *plugin.Host) {
	descriptor, ok := DescriptorFor(p.Mode)
	if !ok {
		return
	}
	h.AddMode(plugin.Mode{
		Name:     descriptor.Name,
		Title:    p.Mode.String(),
		Detail:   l10n.T("mode." + descriptor.Name + ".detail"),
		Keywords: descriptor.Keywords + " " + p.Mode.String() + " " + descriptor.Name,
		Descriptor: tool.Descriptor{
			Name:     descriptor.Name,
			Title:    descriptor.Title,
			Detail:   descriptor.Detail,
			Keywords: descriptor.Keywords,
			Category: tool.CategoryCreate,
		},
		Factory: New(p.Mode, h),
	})
}

// ModePlugins returns one plugin for each language mode, in the order the
// mode picker lists them.
func ModePlugins() []plugin.Plugin {
	modes := Modes()
	out := make([]plugin.Plugin, 0, len(modes))
	for _, mode := range modes {
		out = append(out, ModePlugin{Mode: mode})
	}
	return out
}
