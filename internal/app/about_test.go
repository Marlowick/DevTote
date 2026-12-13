package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
)

func TestAboutWindowShowsTheAppAndItsVersion(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	a.appName = "DevTote"
	a.showAbout()
	if !a.aboutOpen {
		t.Fatal("the About menu item did not open the window")
	}
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.aboutView(c)
	}, 700, 560)
	tester.Frame()
	for _, want := range []string{
		"DevTote",
		l10n.Tf("about.version", map[string]any{"version": appVersion}),
		l10n.T("about.licenseValue"),
		"mygo 0.11.1",
	} {
		if !tester.HasText(want) {
			t.Errorf("the About window does not show %q", want)
		}
	}
}

func TestMenusFollowThePlatformOrder(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	a.appName = "DevTote"
	menus := []*mygo.MenuItem{
		a.appMenu(), a.fileMenu(), a.editMenu(), a.viewMenu(), a.toolsMenu(), a.notesMenu(),
		{Role: mygo.RoleWindowMenu}, a.helpMenu(),
	}
	got := make([]string, 0, len(menus))
	for _, item := range menus {
		label := item.Label
		if label == "" && item.Role == mygo.RoleWindowMenu {
			// An item of a role is named by the system, not by the app.
			label = "Window"
		}
		got = append(got, label)
	}
	want := []string{"DevTote", "File", "Edit", "View", "Tools", "Notes", "Window", "Help"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("menu order = %v, want %v", got, want)
	}
	about := a.appMenu().Submenu[0]
	if about.Label != "About DevTote" {
		t.Errorf("the About item is %q", about.Label)
	}
	if about.Click == nil {
		t.Error("the About item does nothing")
	}
}

func TestToolsMenuRunsTheSameEditorPanelCommands(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	a.open(editorToolName)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.commands = a.buildCommands()
	e := a.ws.Current().(*editorTool.Tab)
	panels := a.editorPanelItems(e)
	if len(panels) == 0 {
		t.Fatal("the default editor has no panels to discover")
	}

	menu := a.toolsMenu()
	byLabel := make(map[string]*mygo.MenuItem, len(menu.Submenu))
	for _, item := range menu.Submenu {
		byLabel[item.Label] = item
	}
	for _, panel := range panels {
		item := byLabel[a.menuTitle(panel)]
		if item == nil || item.Click == nil {
			t.Errorf("panel %q has no runnable Tools menu item", panel.ID)
		}
	}
	base64 := byLabel[a.menuTitle(panels[0])]
	for _, panel := range panels {
		if panel.ID == toolCommandPrefix+"base64" {
			base64 = byLabel[a.menuTitle(panel)]
		}
	}
	if base64 == nil {
		t.Fatal("Base64 is missing from the Tools menu")
	}
	base64.Click(nil, nil)
	if got := e.PanelName(); got != "base64" {
		t.Errorf("Tools menu opened panel %q, want base64", got)
	}
}

func TestNativeMenuRefreshesWhenTheCurrentTabChanges(t *testing.T) {
	previous := mygo.App.Menu()
	t.Cleanup(func() { mygo.App.SetMenu(previous) })
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	a.commands = a.buildCommands()
	a.open(editorToolName)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.installMenu()
	plainMenu := mygo.App.Menu()

	a.open(string(editorTool.JSON))
	jsonMenu := mygo.App.Menu()
	if jsonMenu == plainMenu {
		t.Error("opening a JSON editor left the plain editor's native menu installed")
	}
	a.open(editorToolName)
	plainMenu = mygo.App.Menu()
	a.chooseTab(0)
	if mygo.App.Menu() == plainMenu {
		t.Error("switching back to JSON left the previous native menu installed")
	}
}

func TestDocumentTypesAreDeclared(t *testing.T) {
	// Without these, the Finder cannot offer DevTote for a .json or .md
	// file: the bundle says it opens no documents at all.
	data, err := os.ReadFile(filepath.Join("..", "..", "mygo.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Associations []struct {
			Ext  []string `json:"ext"`
			Name string   `json:"name"`
		} `json:"fileAssociations"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, a := range cfg.Associations {
		if a.Name == "" {
			t.Errorf("an association has no name: %+v", a)
		}
		for _, ext := range a.Ext {
			seen[ext] = true
		}
	}
	for _, ext := range []string{"txt", "json", "md", "markdown"} {
		if !seen[ext] {
			t.Errorf("the app does not open .%s files", ext)
		}
	}
}
