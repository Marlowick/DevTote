package timeconv

import (
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/plugin"
	"github.com/Marlowick/DevTote/internal/tool"
)

// Plugin mounts the time conversion tool.
type Plugin struct{}

// Name implements plugin.Plugin.
func (Plugin) Name() string { return "time" }

// Mount registers the time tool.
func (Plugin) Mount(h *plugin.Host) {
	h.AddTool(plugin.Tool{
		Descriptor: tool.Descriptor{
			Name:     tool.Time,
			Title:    l10n.T("tool.time.title"),
			Detail:   l10n.T("tool.time.detail"),
			Keywords: l10n.Search("tool.time.search"),
			Category: tool.CategoryTools,
		},
		Factory: New(h),
	})
}
