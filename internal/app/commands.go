package app

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
	uieditor "github.com/egoist/mygo/ui/editor"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tool"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// Command IDs, beside the tools' own tool.ID(name).
const (
	cmdNewTab      = "tab.new"
	cmdCloseTab    = "tab.close"
	cmdNextTab     = "tab.next"
	cmdPrevTab     = "tab.prev"
	cmdCloseAll    = "tab.closeAll"
	cmdSave        = "tab.save"
	cmdSaveAs      = "tab.saveAs"
	cmdOpenFile    = "file.open"
	cmdRun         = "tab.run"
	cmdCompareTab  = "diff.compareWith"
	cmdPalette     = "app.palette"
	cmdFont        = "app.font"
	cmdSettings    = "app.settings"
	cmdQuit        = "app.quit"
	cmdLangSystem  = "app.language.system"
	cmdLangEnglish = "app.language.en"
	cmdLangChinese = "app.language.zhHans"
)

// buildCommands returns the palette's items from the app's state: one to
// open each tool, and the ones that act on the tab shown, which are
// disabled when their tab does not take them.
func (a *App) buildCommands() []command.Item {
	items := make([]command.Item, 0, len(a.tools.All())+20)
	for _, d := range a.tools.All() {
		// The editor modes live in the File menu; the diff preview is a
		// paste-only tool the CLI still uses; the notebook is reached
		// through the one New note command.
		if a.isEditorModeTool(d.Name) || d.Name == previewDiffTool || d.Name == notebookTool {
			continue
		}
		category := d.Category
		title := l10n.Tf("command.newTool", map[string]any{"tool": d.Title})
		switch d.Name {
		case diffTool:
			category = tool.CategoryCompare
			title = l10n.T("command.openDiff.title")
		case timeTool:
			category = tool.CategoryTools
			title = l10n.T("tool.time.title")
		}
		items = append(items, a.paletteItem(category, command.Item{
			ID:       tool.ID(d.Name),
			Title:    title,
			Detail:   d.Detail,
			Keywords: d.Keywords + " " + l10n.Search("command.newTab.search"),
			Shortcut: d.Shortcut,
		}))
	}
	specs := []struct {
		id, copyKey string
		category    tool.Category
		shortcut    command.Shortcut
		disabled    bool
	}{
		{cmdOpenFile, "command.openFile", tool.CategoryFile, command.Shortcut{Mods: ui.Cmd, Key: ui.KeyO}, false},
		{cmdSaveAs, "command.saveAs", tool.CategoryFile, command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyS}, !a.saveTabVisible()},
		{cmdSave, "command.save", tool.CategoryFile, command.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}, !a.can(hasSaverDirty)},
		{cmdNewTab, "command.newTab", tool.CategoryTabs, command.Shortcut{Mods: ui.Cmd, Key: ui.KeyT}, false},
		{cmdCloseTab, "command.closeTab", tool.CategoryTabs, command.Shortcut{Mods: ui.Cmd, Key: ui.KeyW}, false},
		{cmdNextTab, "command.nextTab", tool.CategoryTabs, command.Shortcut{Mods: ui.Ctrl, Key: ui.KeyTab}, false},
		{cmdPrevTab, "command.previousTab", tool.CategoryTabs, command.Shortcut{Mods: ui.Ctrl | ui.Shift, Key: ui.KeyTab}, false},
		{cmdCloseAll, "command.closeAll", tool.CategoryTabs, command.Shortcut{}, false},
		{cmdRun, "command.run", tool.CategoryEditor, command.Shortcut{Mods: ui.Cmd, Key: ui.KeyEnter}, !a.can(hasRunner)},
		{cmdCompareTab, "command.compare", tool.CategoryCompare, command.Shortcut{}, !a.canCompare()},
		{cmdNotesNew, "command.newNote", tool.CategoryNotes, command.Shortcut{}, false},
		{cmdNotesSearch, "command.searchNotes", tool.CategoryNotes, command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyN}, false},
		{cmdNotesReindex, "command.reindexNotes", tool.CategoryNotes, command.Shortcut{}, false},
		{cmdNotesFolder, "command.openNotesFolder", tool.CategoryNotes, command.Shortcut{}, false},
		{cmdNotesChooseFolder, "command.chooseNotesFolder", tool.CategoryNotes, command.Shortcut{}, false},
		{cmdNotesDelete, "command.deleteNote", tool.CategoryNotes, command.Shortcut{}, !a.canDeleteNote()},
		{cmdPalette, "command.palette", tool.CategoryApplication, command.Shortcut{Mods: ui.Cmd, Key: ui.KeyK}, false},
		{cmdSettings, "command.settings", tool.CategoryApplication, command.Shortcut{Mods: ui.Cmd, Key: ui.KeyComma}, false},
		{cmdFont, "command.font", tool.CategoryApplication, command.Shortcut{}, false},
		{cmdQuit, "command.quit", tool.CategoryApplication, command.Shortcut{Mods: ui.Cmd, Key: ui.KeyQ}, false},
	}
	for _, spec := range specs {
		items = append(items, a.paletteItem(spec.category, command.Item{
			ID:       spec.id,
			Title:    l10n.T(spec.copyKey + ".title"),
			Detail:   l10n.T(spec.copyKey + ".detail"),
			Keywords: l10n.Search(spec.copyKey + ".search"),
			Shortcut: spec.shortcut,
			Disabled: spec.disabled,
		}))
	}
	return items
}

// paletteItem labels an item's second line with its category, which the
// palette no longer draws as a badge, and remembers it for the ordering.
func (a *App) paletteItem(category tool.Category, item command.Item) command.Item {
	if a.commandCategories == nil {
		a.commandCategories = make(map[string]tool.Category)
	}
	a.commandCategories[item.ID] = category
	label := category.Label()
	// A primary tool (Create) stands on its own; every other command names
	// the primary group it belongs to in front of its own title.
	if category != tool.CategoryCreate {
		item.Title = label + ": " + item.Title
	}
	item.Keywords = strings.TrimSpace(item.Keywords + " " + label + " " + l10n.Search("category."+string(category)))
	return item
}

// paletteTitled is paletteItem with a caller-chosen prefix: editor
// actions name their mode (JSON, Markdown, text) rather than the generic
// Editor group.
func (a *App) paletteTitled(category tool.Category, prefix string, item command.Item) command.Item {
	if a.commandCategories == nil {
		a.commandCategories = make(map[string]tool.Category)
	}
	a.commandCategories[item.ID] = category
	item.Title = prefix + ": " + item.Title
	item.Keywords = strings.TrimSpace(item.Keywords + " " + prefix + " " + category.Label())
	return item
}

// capabilities describe what the tab shown can do, for enabling commands.
type capabilities int

const (
	hasSaverDirty capabilities = 1 << iota
	hasRunner
)

// can reports whether the tab shown has every capability in want.
func (a *App) can(want capabilities) bool {
	tab := a.ws.Current()
	if tab == nil {
		return false
	}
	if want&hasSaverDirty != 0 {
		if s, ok := tab.(workspace.Saver); !ok || !s.Dirty() {
			return false
		}
	}
	if want&hasRunner != 0 {
		r, ok := tab.(workspace.Runner)
		if !ok || r.Running() {
			return false
		}
	}
	return true
}

// run runs the command with palette ID id.
func (a *App) run(id string) {
	if a.runEditorAction(id) {
		return
	}
	if a.openPaletteTool(id) {
		return
	}
	if name, ok := toolName(id); ok {
		a.open(name)
		return
	}
	if name, ok := strings.CutPrefix(id, newFilePrefix); ok {
		if a.isEditorModeTool(name) {
			a.open(name)
			return
		}
	}
	switch id {
	case cmdNewTab:
		// One command, one behavior: the palette, the menu and Cmd+T all
		// open a plain editor, as an editor's New does.
		a.newEditor()
	case cmdSave:
		a.saveTab()
	case cmdSaveAs:
		a.saveTabAs()
	case cmdOpenFile:
		a.openFile()
	case cmdRun:
		if r, ok := a.ws.Current().(workspace.Runner); ok && !r.Running() {
			r.Run()
			a.draw()
		}
	case cmdCloseTab:
		a.closeAt(a.ws.Active())
	case cmdNextTab:
		a.ws.Next()
		a.draw()
	case cmdPrevTab:
		a.ws.Previous()
		a.draw()
	case cmdCloseAll:
		a.closeAll()
	case cmdCompareTab:
		a.chooseTabToCompare()
	case cmdNotesNew:
		a.newNote()
	case cmdNotesSearch:
		a.openNotesSearch()
	case cmdNotesReindex:
		a.reindex()
	case cmdNotesFolder:
		a.openNotesFolder()
	case cmdNotesChooseFolder:
		a.chooseNotesFolder()
	case cmdNotesDelete:
		if nb := a.notebookTab(); nb != nil {
			nb.DeleteTop()
		}
	case cmdPalette:
		a.openPalette()
	case cmdSettings:
		a.openSettings()
	case cmdFont:
		a.openFontPicker()
	case cmdQuit:
		a.quitApplication()
	}
}

// isEditorModeTool reports whether name is one of the mounted language
// modes. The mode commands live in the New File menu, not the palette.
func (a *App) isEditorModeTool(name string) bool {
	for _, mode := range a.modes {
		if name == mode.Name {
			return true
		}
	}
	return false
}

// toolName returns the tool a palette ID opens, when it opens one.
func toolName(id string) (string, bool) {
	const prefix = "tool:"
	if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
		return "", false
	}
	return id[len(prefix):], true
}

// closeAll asks about unsaved documents, then closes every tab. It does
// not quit; the separate Quit command follows the native app lifecycle.
func (a *App) closeAll() {
	a.requestClose(append([]workspace.Tab(nil), a.ws.Tabs()...), false)
}

// bindShortcuts declares the app's keys on the window, so that they arrive
// wherever the focus is: a code editor takes the keyboard once it is
// clicked, and a key polled with Context.Shortcut from the root is not
// reported while a control there has the focus.
//
// The editor's own bindings stay their own, apart from the few this app
// takes over: those are removed from its keymap by editorBindings below,
// so that pressing them here does not type into the text instead.
func (a *App) bindShortcuts(c *ui.Context) {
	if a.palette.Open || a.noteSearch.Open || a.tabPick.Open ||
		a.modePick.Open || a.fontPick.Open || a.newFilePick.Open {
		// A palette takes the keys while it shows.
		return
	}
	c.OnWindowShortcut(ui.Cmd, ui.KeyK, a.openPalette)
	c.OnWindowShortcut(ui.Cmd|ui.Shift, ui.KeyN, a.openNotesSearch)
	c.OnWindowShortcut(ui.Cmd, ui.KeyN, a.newPlainFile)
	c.OnWindowShortcut(newFromModeMods(), ui.KeyN, a.openNewFilePicker)
	// Cmd+T goes through the same command as the palette and the menu, so
	// that one chord cannot mean a second kind of new tab.
	c.OnWindowShortcut(ui.Cmd, ui.KeyT, func() { a.run(cmdNewTab) })
	// Cmd+1 to Cmd+9 choose a tab by its place, as browsers and editors do.
	for i, key := range numberKeys {
		index := i
		c.OnWindowShortcut(ui.Cmd, key, func() { a.chooseTab(index) })
	}
	c.OnWindowShortcut(ui.Cmd, ui.KeyW, func() { a.closeAt(a.ws.Active()) })
	c.OnWindowShortcut(ui.Ctrl, ui.KeyTab, func() {
		a.ws.Next()
		a.draw()
	})
	c.OnWindowShortcut(ui.Ctrl|ui.Shift, ui.KeyTab, func() {
		a.ws.Previous()
		a.draw()
	})
	c.OnWindowShortcut(ui.Cmd, ui.KeyE, a.toggleShownNote)
	c.OnWindowShortcut(ui.Cmd, ui.KeyS, func() { a.run(cmdSave) })
	c.OnWindowShortcut(ui.Cmd|ui.Shift, ui.KeyS, func() { a.run(cmdSaveAs) })
	c.OnWindowShortcut(ui.Cmd, ui.KeyO, func() { a.run(cmdOpenFile) })
	c.OnWindowShortcut(ui.Cmd, ui.KeyEnter, func() { a.run(cmdRun) })
	// The window's own size, as an editor binds it: Cmd+= enlarges (the key
	// beside the minus, wherever the layout puts the plus), Cmd+- narrows,
	// and Cmd+0 puts it back.
	c.OnWindowShortcut(ui.Cmd, ui.KeyEqual, func() { a.zoomBy(1) })
	c.OnWindowShortcut(ui.Cmd|ui.Shift, ui.KeyEqual, func() { a.zoomBy(1) })
	c.OnWindowShortcut(ui.Cmd, ui.KeyMinus, func() { a.zoomBy(-1) })
	c.OnWindowShortcut(ui.Cmd, ui.Key0, a.resetZoom)
}

// newFromModeMods is the modifier chord for the mode picker: the three-key
// chord on macOS, and a two-key chord where Option/Cmd are not the platform's.
func newFromModeMods() ui.Modifiers {
	if runtime.GOOS == "darwin" {
		return ui.Cmd | ui.Alt | ui.Ctrl
	}
	return ui.Ctrl | ui.Alt
}

// newFromModeAccelerator is the menu accelerator matching newFromModeMods.
func newFromModeAccelerator() string {
	if runtime.GOOS == "darwin" {
		return "Ctrl+Alt+Cmd+N"
	}
	return "Ctrl+Alt+N"
}

// numberKeys are the digits Cmd takes to a tab, in the order the tabs are
// counted from: Key1 first.
var numberKeys = []ui.Key{
	ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5,
	ui.Key6, ui.Key7, ui.Key8, ui.Key9,
}

// appKeys are the keys the app owns on the window. An editor in a tab
// leaves them alone, so that they reach the app rather than start a chord
// or type.
var appKeys = []struct {
	mods ui.Modifiers
	key  ui.Key
}{
	{ui.Cmd, ui.KeyK},
	{ui.Cmd, ui.KeyN},
	{newFromModeMods(), ui.KeyN},
	{ui.Ctrl, ui.KeyTab},
	{ui.Ctrl | ui.Shift, ui.KeyTab},
	{ui.Cmd, ui.Key1},
	{ui.Cmd, ui.Key2},
	{ui.Cmd, ui.Key3},
	{ui.Cmd, ui.Key4},
	{ui.Cmd, ui.Key5},
	{ui.Cmd, ui.Key6},
	{ui.Cmd, ui.Key7},
	{ui.Cmd, ui.Key8},
	{ui.Cmd, ui.Key9},
	{ui.Cmd | ui.Shift, ui.KeyN},
	{ui.Cmd, ui.KeyT},
	{ui.Cmd, ui.KeyW},
	{ui.Cmd, ui.KeyE},
	{ui.Cmd, ui.KeyS},
	{ui.Cmd | ui.Shift, ui.KeyS},
	{ui.Cmd, ui.KeyO},
	{ui.Cmd, ui.KeyEnter},
	{ui.Cmd, ui.KeyEqual},
	{ui.Cmd | ui.Shift, ui.KeyEqual},
	{ui.Cmd, ui.KeyMinus},
	{ui.Cmd, ui.Key0},
}

// editorBindings returns the editor's default bindings, without the chords
// that start with a key the app owns: the editor binds Cmd+K as the first
// key of "Cmd+K Cmd+0" and its like, and would swallow the palette's.
func editorBindings() []uieditor.Binding {
	def := uieditor.DefaultBindings()
	out := make([]uieditor.Binding, 0, len(def))
	for _, b := range def {
		if ownsKey(b.Mods, b.Key) {
			continue
		}
		out = append(out, b)
	}
	return out
}

// ownsKey reports whether the app binds mods+key itself.
func ownsKey(mods ui.Modifiers, key ui.Key) bool {
	for _, k := range appKeys {
		if k.mods == mods && k.key == key {
			return true
		}
	}
	return false
}

// refreshCommands rebuilds the items whose enabled state follows the tab
// shown, so that the palette is never out of date.
func (a *App) refreshCommands() {
	for i := range a.commands {
		switch a.commands[i].ID {
		case cmdSave:
			a.commands[i].Disabled = !a.can(hasSaverDirty)
		case cmdSaveAs:
			a.commands[i].Disabled = !a.saveTabVisible()
		case cmdCompareTab:
			a.commands[i].Disabled = !a.canCompare()
		case cmdRun:
			a.commands[i].Disabled = !a.can(hasRunner)
		case cmdNotesDelete:
			a.commands[i].Disabled = !a.canDeleteNote()
		}
	}
}
