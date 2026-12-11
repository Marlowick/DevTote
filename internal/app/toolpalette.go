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
func (a *App) paletteCommands() []command.Item {
	// File and tab commands live in the menus and their shortcuts. The
	// palette itself is already open, so it does not list itself either.
	items := make([]command.Item, 0, len(a.commands))
	for _, item := range a.commands {
		if !hiddenFromPalette(item.ID) {
			items = append(items, item)
		}
	}
	if e, ok := a.ws.Current().(*editorTool.Tab); ok {
		for _, p := range e.Panels() {
			items = append(items, a.paletteTitled(tool.CategoryEditor, l10n.T("category.tools"), command.Item{
				ID:       toolCommandPrefix + p.Name,
				Title:    p.Title,
				Detail:   p.Detail,
				Keywords: l10n.Search("panel."+p.Name+".search") + " " + l10n.Search("search.panel"),
			}))
		}
		items = append(items, a.editorCommandItems(e)...)
	}
	sort.SliceStable(items, func(i, j int) bool {
		return a.commandCategories[items[i].ID].Rank() < a.commandCategories[items[j].ID].Rank()
	})
	return items
}

// hiddenFromPalette reports whether a command belongs to a menu or
// shortcut rather than the palette's searchable list.
func hiddenFromPalette(id string) bool {
	switch id {
	case cmdPalette, cmdOpenFile, cmdSave, cmdSaveAs,
		cmdNewTab, cmdCloseTab, cmdNextTab, cmdPrevTab, cmdCloseAll:
		return true
	}
	return false
}

// editorCommandItems returns the palette's commands for the editor: one to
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
			Detail:   l10n.T("editor." + action.name + "Hint"),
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
