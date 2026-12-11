package diff

import (
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/plugin"
	"github.com/Marlowick/DevTote/internal/tool"
)

// Plugin mounts the comparison tools: a new comparison, and the reader for
// a diff pasted from another program.
type Plugin struct{}

// Name implements plugin.Plugin.
func (Plugin) Name() string { return "diff" }

// Mount registers the comparison tools.
func (Plugin) Mount(h *plugin.Host) {
	h.AddTool(plugin.Tool{
		Descriptor: tool.Descriptor{
			Name:     tool.Diff,
			Title:    l10n.T("tool.diff.title"),
			Detail:   l10n.T("tool.diff.detail"),
			Keywords: l10n.Search("tool.diff.search"),
			Category: tool.CategoryCompare,
		},
		Factory: New(h, NewDiff),
	})
	h.AddTool(plugin.Tool{
		Descriptor: tool.Descriptor{
			Name:     tool.DiffPreview,
			Title:    l10n.T("tool.diffPreview.title"),
			Detail:   l10n.T("tool.diffPreview.detail"),
			Keywords: l10n.Search("tool.diffPreview.search"),
			Category: tool.CategoryCompare,
		},
		Factory: New(h, PreviewDiff),
	})
}
