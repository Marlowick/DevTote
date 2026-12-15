package app

import (
	"sort"
	"strings"

	"github.com/egoist/mygo/ui/command"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tool"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
)

// toolCommandPrefix starts the ID of the command that opens a tool beside
// the text, so that a choice can be told from the app's own commands.
const toolCommandPrefix = "panel:"

// editorActionPrefix starts the ID of a command that acts on the editor:
// choosing its mode, formatting, escapes, preview or split. The mode
// command opens the mode picker; the others name their action alone.
const editorActionPrefix = "editor:"

// paletteCommands returns static and context-sensitive commands in stable
// category order. Search still ranks matches by quality inside the palette.
//
// Every command the app has is listed, file and tab commands included: a
// keyboard-first app whose palette hides Open, Save or Close Tab makes them
// reachable only by remembering a chord. They sort into their own groups,
// after the tools, rather than being left out.
func (a *App) paletteCommands() []command.Item {
	items := make([]command.Item, 0, len(a.commands)+8)
	for _, item := range a.commands {
		if item.ID == cmdPalette {
			// The palette is already open: listing itself adds nothing.
			continue
		}
		items = append(items, item)
	}
	// What the tab shown contributes: an editor's panels and actions. The
	// tab answers for itself, so the palette does not ask which tool it is.
	items = append(items, a.tabCommandItems(a.ws.Current())...)
	items = append(items, a.newFileModeItems()...)
	sort.SliceStable(items, func(i, j int) bool {
		ci, cj := a.commandCategories[items[i].ID], a.commandCategories[items[j].ID]
		if ci.Rank() != cj.Rank() {
			return ci.Rank() < cj.Rank()
		}
		pi, pj := palettePriority(items[i].ID), palettePriority(items[j].ID)
		if pi != pj {
			return pi < pj
		}
		if items[i].Disabled != items[j].Disabled {
			return !items[i].Disabled
		}
		return false
	})
	return items
}

// palettePriority orders the commands within one category: the current
// tab's panels and actions come first, so a plain editor opens on useful
// tools rather than on a disabled command.
func palettePriority(id string) int {
	switch {
	case strings.HasPrefix(id, toolCommandPrefix):
		return 0
	case strings.HasPrefix(id, editorActionPrefix):
		return 1
	default:
		return 2
	}
}

// newFileModeItems returns one palette command per language mode, so that
// "new JSON" is searchable: the New File chooser and the three-modifier
// chord stay, but neither is the only way in.
func (a *App) newFileModeItems() []command.Item {
	items := make([]command.Item, 0, len(a.modes))
	for _, mode := range a.modes {
		items = append(items, a.paletteTitled(tool.CategoryFile,
			l10n.Tf("command.newMode.prefix", map[string]any{"mode": mode.Title}),
			command.Item{
				ID:     newFilePrefix + mode.Name,
				Title:  l10n.T("command.newMode.title"),
				Detail: l10n.T("command.newMode.detail"),
				Keywords: mode.Keywords + " " + mode.Title + " " + mode.Name + " " +
					l10n.Search("command.newMode.search"),
			}))
	}
	return items
}

// editorCommandItems returns the palette commands for the editor: one to
// open the mode picker, and the actions on the text, enabled only where
// they can run.
func (a *App) editorCommandItems(t *editorTool.Tab) []command.Item {
	items := make([]command.Item, 0, 7)
	items = append(items, a.paletteItem(tool.CategoryEditor, command.Item{
		ID:       editorActionPrefix + "mode",
		Title:    l10n.T("command.editorMode.title"),
		Detail:   l10n.T("command.editorMode.detail"),
		Keywords: l10n.Search("command.editorMode.search"),
	}))
	for _, action := range []struct {
		name, prefix, titleKey string
		disabled               bool
	}{
		{"format", "JSON", "editor.format", t.Mode() != editorTool.JSON},
		{"minify", "JSON", "editor.minify", t.Mode() != editorTool.JSON},
		{"escape", l10n.T("command.textPrefix"), "editor.escape", !t.CanEscape()},
		{"unescape", l10n.T("command.textPrefix"), "editor.unescape", !t.CanUnescape()},
		{"preview", "Markdown", "editor.preview", !t.CanPreviewMarkdown()},
		{"split", "Markdown", "command.splitPreview.title", !t.CanPreviewMarkdown()},
	} {
		if action.disabled {
			// A command that cannot act on this mode or text is not a
			// choice: hiding it is the VSCode quick-pick behavior.
			continue
		}
		items = append(items, a.paletteTitled(tool.CategoryEditor, action.prefix, command.Item{
			ID:       editorActionPrefix + action.name,
			Title:    l10n.T(action.titleKey),
			Detail:   l10n.T("palette.editorDetail") + " · " + l10n.T("editor."+action.name+"Hint"),
			Keywords: l10n.Search("command.editorAction.search") + " " + l10n.Search("editor."+action.name),
		}))
	}
	return items
}

// openPaletteTool opens the tool a palette ID names, and reports whether the
// ID was one.
func (a *App) openPaletteTool(id string) bool {
	if len(id) <= len(toolCommandPrefix) || id[:len(toolCommandPrefix)] != toolCommandPrefix {
		return false
	}
	e, ok := a.ws.Current().(*editorTool.Tab)
	if !ok {
		return true
	}
	e.OpenPanel(id[len(toolCommandPrefix):])
	a.draw()
	return true
}

// runEditorAction runs the editor command a palette ID names, and reports
// whether the ID was one.
func (a *App) runEditorAction(id string) bool {
	if !strings.HasPrefix(id, editorActionPrefix) {
		return false
	}
	e, ok := a.ws.Current().(*editorTool.Tab)
	if !ok {
		return true
	}
	name := strings.TrimPrefix(id, editorActionPrefix)
	if name == "mode" {
		a.openModePicker(e)
	} else {
		e.RunAction(name)
	}
	a.draw()
	return true
}

// editorPanelItems returns the palette commands that open a tool beside the
// editor: one per panel the mode offers.
func (a *App) editorPanelItems(e *editorTool.Tab) []command.Item {
	panels := e.Panels()
	items := make([]command.Item, 0, len(panels))
	for _, p := range panels {
		items = append(items, a.paletteTitled(tool.CategoryEditor, l10n.T("category.tools"), command.Item{
			ID:       toolCommandPrefix + p.Name,
			Title:    p.Title,
			Detail:   l10n.T("palette.panelDetail") + " · " + p.Detail,
			Keywords: l10n.Search("panel."+p.Name+".search") + " " + l10n.Search("search.panel"),
		}))
	}
	return items
}
