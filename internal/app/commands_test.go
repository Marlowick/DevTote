package app

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tool"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func commandTestApp(t *testing.T, locale string) (*App, map[string]workspace.Factory) {
	t.Helper()
	t.Setenv("MYGO_LOCALE", locale)
	ws := workspace.New(workspace.NewRegistry())
	host := built(ws, nil, nil)
	return &App{
		ws:          ws,
		tools:       host.Tools(),
		modes:       host.Modes(),
		defaultTool: editorToolName,
	}, host.Factories()
}

func commandByID(items []command.Item, id string) (command.Item, bool) {
	for _, item := range items {
		if item.ID == id {
			return item, true
		}
	}
	return command.Item{}, false
}

func TestCommandIdentityShortcutsAndCategories(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	items := a.buildCommands()
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if item.ID == "" || seen[item.ID] {
			t.Fatalf("empty or duplicate command ID %q", item.ID)
		}
		seen[item.ID] = true
		if item.Title == "" || a.commandCategories[item.ID] == "" {
			t.Errorf("%q has no title or category: %+v", item.ID, item)
		}
	}

	tests := []struct {
		id       string
		category tool.Category
		mods     ui.Modifiers
		key      ui.Key
	}{
		{cmdOpenFile, tool.CategoryFile, ui.Cmd, ui.KeyO},
		{cmdSave, tool.CategoryFile, ui.Cmd, ui.KeyS},
		{cmdSaveAs, tool.CategoryFile, ui.Cmd | ui.Shift, ui.KeyS},
		{cmdNewTab, tool.CategoryTabs, ui.Cmd, ui.KeyT},
		{cmdCloseTab, tool.CategoryTabs, ui.Cmd, ui.KeyW},
		{cmdNextTab, tool.CategoryTabs, ui.Ctrl, ui.KeyTab},
		{cmdPrevTab, tool.CategoryTabs, ui.Ctrl | ui.Shift, ui.KeyTab},
		{cmdRun, tool.CategoryEditor, ui.Cmd, ui.KeyEnter},
		{cmdNotesSearch, tool.CategoryNotes, ui.Cmd | ui.Shift, ui.KeyN},
		{cmdPalette, tool.CategoryApplication, ui.Cmd, ui.KeyK},
		{cmdQuit, tool.CategoryApplication, ui.Cmd, ui.KeyQ},
	}
	for _, test := range tests {
		item, ok := commandByID(items, test.id)
		if !ok {
			t.Errorf("missing command %q", test.id)
			continue
		}
		if got := a.commandCategories[test.id]; got != test.category {
			t.Errorf("%s category = %q, want %q", test.id, got, test.category)
		}
		if item.Shortcut.Mods != test.mods || item.Shortcut.Key != test.key {
			t.Errorf("%s shortcut = %+v, want mods=%v key=%v", test.id, item.Shortcut, test.mods, test.key)
		}
	}
	for _, id := range []string{cmdLangSystem, cmdLangEnglish, cmdLangChinese} {
		if _, ok := commandByID(items, id); ok {
			t.Errorf("language command %q is still in the palette", id)
		}
	}
}

func TestPaletteCategoryOrderAndEditorPanels(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	tab, err := factories[editorToolName](1)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.ws.Add(tab); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.commands = a.buildCommands()
	items := a.paletteCommands()

	order := []string{
		tool.CategoryEditor.Label(), tool.CategoryTools.Label(),
		tool.CategoryCompare.Label(), tool.CategoryNotes.Label(),
		tool.CategoryFile.Label(), tool.CategoryTabs.Label(),
		tool.CategoryApplication.Label(),
	}
	rank := func(category tool.Category) int { return slices.Index(order, category.Label()) }
	for i := 1; i < len(items); i++ {
		before, after := a.commandCategories[items[i-1].ID], a.commandCategories[items[i].ID]
		if rank(before) > rank(after) {
			t.Fatalf("categories out of order at %d: %q before %q", i, before, after)
		}
	}
	for _, name := range []string{"url", "base64", "convert", "mermaid", "plantuml", "qr", "curl"} {
		item, ok := commandByID(items, toolCommandPrefix+name)
		if !ok {
			t.Errorf("missing dynamic panel command %q", name)
			continue
		}
		if got := a.commandCategories[item.ID]; got != tool.CategoryEditor {
			t.Errorf("panel %q category = %q", name, got)
		}
		aliases := l10n.Search("panel." + name + ".search")
		if aliases != " " && !strings.Contains(item.Keywords, aliases) {
			t.Errorf("panel %q lost bilingual aliases %q", name, aliases)
		}
	}
	if _, ok := commandByID(items, toolCommandPrefix+"jq"); ok {
		t.Fatal("plain-text palette unexpectedly offers jq")
	}

	jsonTab, err := factories["json"](2)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.ws.Add(jsonTab); err != nil {
		t.Fatal(err)
	}
	items = a.paletteCommands()
	if item, ok := commandByID(items, toolCommandPrefix+"jq"); !ok || a.commandCategories[item.ID] != tool.CategoryEditor {
		t.Errorf("JSON palette does not offer categorized jq: %+v, %v", item, ok)
	}
}

func TestCommandsStayBilingualAcrossLocaleChanges(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	english := a.buildCommands()
	open, _ := commandByID(english, cmdNotesNew)
	openTitle := l10n.Catalog.Format("en", "command.newNote.title", nil)
	if want := tool.CategoryNotes.Label() + ": " + openTitle; open.Title != want {
		t.Fatalf("English title = %q, want %q", open.Title, want)
	}

	t.Setenv("MYGO_LOCALE", "zh-Hans")
	// This is the same rebuild the locale-change listener performs.
	host := built(a.ws, nil, nil)
	a.tools = host.Tools()
	a.modes = host.Modes()
	a.commands = a.buildCommands()
	chinese := a.paletteCommands()
	translated, ok := commandByID(chinese, cmdNotesNew)
	if !ok || translated.ID != cmdNotesNew {
		t.Fatalf("stable command disappeared after locale change: %+v", translated)
	}
	translatedTitle := l10n.Catalog.Format("zh-Hans", "command.newNote.title", nil)
	if want := tool.CategoryNotes.Label() + ": " + translatedTitle; translated.Title != want {
		t.Errorf("Chinese title = %q, want %q", translated.Title, want)
	}
	for _, alias := range []string{"new", "新建", "notes", "笔记"} {
		if !strings.Contains(translated.Keywords, alias) {
			t.Errorf("Chinese command keywords %q lost %q", translated.Keywords, alias)
		}
	}
	menu := a.commandMenuItem(cmdNotesNew, "")
	if menu.Label != translatedTitle {
		t.Errorf("menu title %q, want the unprefixed %q", menu.Label, translatedTitle)
	}
	if _, ok := commandByID(chinese, tool.ID(previewDiffTool)); ok {
		t.Error("the removed diff-preview command is still in the palette")
	}
	if _, ok := commandByID(chinese, cmdOpenFile); !ok {
		t.Error("the file-open command is missing from the palette")
	}
}

func TestEditorPaletteActions(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	tab, err := factories["markdown"](1)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.ws.Add(tab); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.commands = a.buildCommands()

	items := a.paletteCommands()
	for _, id := range []string{
		editorActionPrefix + "mode",
		editorActionPrefix + "preview",
		editorActionPrefix + "split",
	} {
		item, ok := commandByID(items, id)
		if !ok {
			t.Errorf("missing editor command %q", id)
			continue
		}
		if got := a.commandCategories[item.ID]; got != tool.CategoryEditor {
			t.Errorf("%s category = %q", id, got)
		}
	}
	for _, m := range a.modes {
		if _, ok := commandByID(items, editorActionPrefix+"mode/"+m.Name); ok {
			t.Errorf("per-mode command %q is still in the palette", m.Name)
		}
	}
	if _, ok := commandByID(items, editorActionPrefix+"format"); ok {
		t.Error("JSON format is offered in Markdown")
	}
	if _, ok := commandByID(items, editorActionPrefix+"preview"); !ok {
		t.Error("Markdown preview is missing")
	}

	et, ok := tab.(*editorTool.Tab)
	if !ok {
		t.Fatal("the factory did not make an editor tab")
	}
	a.run(editorActionPrefix + "mode")
	if !a.modePick.Open {
		t.Fatal("the mode command did not open the mode picker")
	}
	if len(a.modeItems) != len(a.modes) {
		t.Fatalf("mode picker has %d items, want %d", len(a.modeItems), len(a.modes))
	}
	if got := a.modeItems[0].ID; got != modeCommandPrefix+a.modes[0].Name {
		t.Errorf("mode picker order starts on %q, want %q", got, a.modes[0].Name)
	}
	if got := a.modeItems[a.modePick.selected].ID; got != modeCommandPrefix+string(et.Mode()) {
		t.Errorf("mode picker selects %q, want the mode in use %q", got, et.Mode())
	}
	a.chooseMode(modeCommandPrefix + string(editorTool.JSON))
	if et.Mode() != editorTool.JSON {
		t.Fatal("the mode picker did not change the mode")
	}
	et.SetText(`{"a":1}`)
	a.run(editorActionPrefix + "format")
	if got := et.Text(); got != "{\n  \"a\": 1\n}\n" {
		t.Fatalf("format wrote %q", got)
	}
	a.run(editorActionPrefix + "minify")
	if got := et.Text(); got != "{\"a\":1}\n" {
		t.Fatalf("minify wrote %q", got)
	}
	items = a.paletteCommands()
	if _, ok := commandByID(items, editorActionPrefix+"format"); !ok {
		t.Error("JSON format is missing in JSON")
	}
	if _, ok := commandByID(items, editorActionPrefix+"preview"); ok {
		t.Error("Markdown preview is offered outside Markdown")
	}
}

func TestNoteCommandsAreSecondaryAndPrefixed(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	a.commands = a.buildCommands()
	items := a.paletteCommands()
	for _, id := range []string{cmdNotesNew, cmdNotesSearch, cmdNotesReindex, cmdNotesFolder, cmdNotesDelete} {
		item, ok := commandByID(items, id)
		if !ok {
			t.Errorf("missing note command %q", id)
			continue
		}
		if got := a.commandCategories[id]; got != tool.CategoryNotes {
			t.Errorf("%s category = %q, want Notes", id, got)
		}
		if !strings.HasPrefix(item.Title, tool.CategoryNotes.Label()+": ") {
			t.Errorf("%s title %q lacks the Notes prefix", id, item.Title)
		}
		if menu := a.commandMenuItem(id, ""); menu.Label != strings.TrimPrefix(item.Title, tool.CategoryNotes.Label()+": ") {
			t.Errorf("%s menu title %q is not unprefixed", id, menu.Label)
		}
	}
	if _, ok := commandByID(items, tool.ID(notebookTool)); ok {
		t.Error("the notebook tool is still a palette command")
	}
}

func TestPaletteDoesNotListItself(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	a.commands = a.buildCommands()
	if _, ok := commandByID(a.buildCommands(), cmdPalette); !ok {
		t.Fatal("the View menu lost the command-palette command")
	}
	if _, ok := commandByID(a.paletteCommands(), cmdPalette); ok {
		t.Fatal("the command palette lists itself")
	}
}

func TestPaletteListsFileAndTabCommandsAfterTheTools(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	a.commands = a.buildCommands()
	items := a.paletteCommands()
	firstTool := -1
	for i, item := range items {
		if a.commandCategories[item.ID] == tool.CategoryTools {
			firstTool = i
			break
		}
	}
	if firstTool < 0 {
		t.Fatal("the palette lists no tool command")
	}
	for _, id := range []string{
		cmdOpenFile, cmdSave, cmdSaveAs, cmdNewTab, cmdCloseTab,
		cmdNextTab, cmdPrevTab, cmdCloseAll,
	} {
		item, ok := commandByID(items, id)
		if !ok {
			t.Fatalf("menu command %q is missing from the palette", id)
		}
		index := slices.IndexFunc(items, func(candidate command.Item) bool { return candidate.ID == item.ID })
		if index < firstTool {
			t.Errorf("menu command %q sorts before the tools", id)
		}
	}
	for _, id := range []string{
		tool.ID("plain"), tool.ID("json"), tool.ID("markdown"), tool.ID("calc"),
		tool.ID(previewDiffTool), tool.ID(notebookTool),
	} {
		if _, ok := commandByID(items, id); ok {
			t.Errorf("tool command %q is still in the palette", id)
		}
	}
}

func TestNewTabIsOneBehavior(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.open(string(editorTool.JSON))
	a.defaultTool = string(editorTool.JSON)

	// The command must not follow the last opened tool: Cmd+T and the palette
	// entry both mean "a new text file".
	a.run(cmdNewTab)
	tab, ok := a.ws.Current().(*editorTool.Tab)
	if !ok || tab.Mode() != editorTool.Plain {
		t.Fatalf("cmdNewTab opened %v, want a plain editor", tab)
	}
}
