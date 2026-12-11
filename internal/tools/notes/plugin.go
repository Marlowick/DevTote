package notes

import (
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/plugin"
	"github.com/Marlowick/DevTote/internal/tool"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// Plugin mounts the notebook: the one tab that collects the notes rather
// than a document of its own.
type Plugin struct{}

// Name implements plugin.Plugin.
func (Plugin) Name() string { return "notes" }

// Mount registers the notebook tool.
func (Plugin) Mount(h *plugin.Host) {
	bindings := h.Bindings()
	h.AddTool(plugin.Tool{
		Descriptor: tool.Descriptor{
			Name:     tool.Notebook,
			Title:    l10n.T("tool.notebook.title"),
			Detail:   l10n.T("tool.notebook.detail"),
			Keywords: l10n.Search("tool.notebook.search"),
			Category: tool.CategoryNotes,
		},
		Factory: func(id workspace.TabID) (workspace.Tab, error) {
			return NewNotebook(id, "", bindings), nil
		},
	})
}
