package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/core/shell"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestSettingsPageOpensOnceAndBringsItselfForward(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	a.ws.Registry().Register(settingsTool, a.settingsPageFactory)
	t.Cleanup(func() { _ = a.ws.CloseAll() })

	a.run(cmdSettings)
	if _, ok := a.ws.Current().(*settingsTab); !ok {
		t.Fatalf("the settings command opened %T", a.ws.Current())
	}
	a.open(editorToolName)
	a.run(cmdSettings)
	pages := 0
	for _, tab := range a.ws.Tabs() {
		if _, ok := tab.(*settingsTab); ok {
			pages++
		}
	}
	if pages != 1 {
		t.Fatalf("settings pages = %d, want one", pages)
	}
	if _, ok := a.ws.Current().(*settingsTab); !ok {
		t.Fatal("the settings page was not brought forward")
	}
}

func TestSettingsPageShowsWhatTheAppRemembers(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))
	notesDir := filepath.Join(dir, "notes")
	if !a.setNotesDir(notesDir, true) {
		t.Fatal("the notes folder was not set")
	}
	page := newSettingsTab(1, a)

	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		page.View(c)
	}, 900, 700)
	tester.Frame()
	for _, want := range []string{
		l10n.T("settings.appearance"),
		l10n.T("settings.language"),
		l10n.T("settings.notes"),
		l10n.T("settings.programs"),
		l10n.T("settings.file"),
		notesDir,
	} {
		if !tester.HasText(want) {
			t.Errorf("the settings page does not show %q", want)
		}
	}
}

func TestLoadSettingsShowsHowToRepairInvalidJSON(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"theme":`), 0o600); err != nil {
		t.Fatal(err)
	}
	a.opts.SettingsPath = path

	a.loadSettings()
	if len(a.toasts) != 1 {
		t.Fatalf("settings notifications = %d, want one error", len(a.toasts))
	}
	toast := a.toasts[0]
	if toast.Type != "error" || toast.Timeout >= 0 {
		t.Errorf("settings error toast = %+v, want a persistent error", toast)
	}
	if !strings.Contains(toast.Title, path) || !strings.Contains(toast.Title, "Settings → Reload settings") {
		t.Errorf("settings error = %q, want the path and recovery action", toast.Title)
	}
}

func TestReloadSettingsDoesNotReportSuccessAfterFailure(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	path := filepath.Join(t.TempDir(), "settings.json")
	a.store = settings.Open(path)
	a.store.SetTheme("dark")
	if err := os.WriteFile(path, []byte(`{"theme":`), 0o600); err != nil {
		t.Fatal(err)
	}

	a.reloadSettings()
	if len(a.toasts) != 1 || a.toasts[0].Type != "error" {
		t.Fatalf("reload notifications = %+v, want one persistent error", a.toasts)
	}
	if strings.Contains(a.toasts[0].Title, l10n.T("app.settingsReloaded")) {
		t.Errorf("failed reload reported success: %q", a.toasts[0].Title)
	}
	if got := a.store.Data().Theme; got != "dark" {
		t.Errorf("failed reload replaced the old theme with %q", got)
	}
}

func TestSettingsThemeButtonsWriteTheChoice(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))
	// A window-less app applies the stored choice without asking the
	// desktop, which needs the main loop.
	a.applyTheme(themeDark)
	a.store.SetTheme(themeDark)
	if got := a.store.Data().Theme; got != themeDark {
		t.Fatalf("stored theme = %q, want %q", got, themeDark)
	}
}

func TestAFailedSettingsWriteSaysSo(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	a.store = settings.Open(path)
	a.setTheme("dark")
	said := ""
	for _, toast := range a.toasts {
		said += toast.Title
	}
	if said == "" {
		t.Fatal("a theme that could not be written was not reported")
	}
	if a.store.Data().Theme != "dark" {
		t.Error("the change was dropped instead of kept for a second try")
	}
}

func TestSettingsSegmentedThemeChoiceAppliesAndPersists(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	page := newSettingsTab(1, a)
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		page.View(c)
	}, 900, 700)
	tester.Frame()
	if err := tester.Click(l10n.T("theme.dark")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if got := a.store.Data().Theme; got != themeDark {
		t.Fatalf("stored theme = %q, want %q", got, themeDark)
	}
	if got := a.themeChoice(); got != themeDark {
		t.Fatalf("theme in use = %q, want %q", got, themeDark)
	}
}

func TestAppMenuSettingsOpensSettingsPage(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	a.ws.Registry().Register(settingsTool, a.settingsPageFactory)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.commands = a.buildCommands()
	var item *mygo.MenuItem
	for _, candidate := range a.appMenu().Submenu {
		if candidate.Label == l10n.T("menu.settings") {
			item = candidate
			break
		}
	}
	if item == nil || item.Click == nil || item.Accelerator != "CmdOrCtrl+," {
		t.Fatalf("application menu Settings item = %+v, want clickable Cmd/Ctrl+, entry", item)
	}
	item.Click(item, nil)
	if _, ok := a.ws.Current().(*settingsTab); !ok {
		t.Fatalf("Settings menu opened %T, want the settings page", a.ws.Current())
	}
}

func TestSettingsPageManagesOptionalPrograms(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	list := helpers()
	a.helpersMu.Lock()
	a.helperProbes = make([]shell.Probe, len(list))
	a.helperDone = make([]bool, len(list))
	for i := range list {
		a.helperDone[i] = true
	}
	a.helperProbes[0] = shell.Probe{Path: "/opt/bin/mmdc", Version: "1.2.3"}
	a.helpersProbed = true
	a.helpersProbing = false
	a.helpersMu.Unlock()
	page := newSettingsTab(1, a)
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		page.View(c)
	}, 1000, 1600)
	tester.Frame()
	for _, want := range []string{
		l10n.T("settings.programs"),
		l10n.T("help.helpersIntro"),
		l10n.T("help.helpers.ready"),
		l10n.T("help.helpers.missing"),
		list[1].install,
		l10n.T("help.helpers.copy"),
		l10n.T("help.helpers.retest"),
	} {
		if !tester.HasText(want) {
			t.Errorf("settings page does not show %q: %v", want, tester.Texts())
		}
	}
	findCopy := func() (ui.AccessInfo, bool) {
		for _, info := range tester.AccessAll() {
			if info.Role == ui.RoleButton && info.Name == l10n.T("help.helpers.copy") {
				return info, true
			}
		}
		return ui.AccessInfo{}, false
	}
	copyButton, ok := findCopy()
	if !ok {
		t.Fatal("no copy install command button on the settings page")
	}
	// The programs section can sit below the fold, depending on the
	// platform's font metrics: scroll the page until the button is in view
	// before checking its bounds and pressing it.
	for i := 0; i < 60 && (copyButton.Offscreen || copyButton.Bounds.W == 0 || copyButton.Bounds.H == 0); i++ {
		tester.Scroll(500, 800, 0, 240)
		tester.Frame()
		copyButton, ok = findCopy()
		if !ok {
			t.Fatal("the copy install command button disappeared while scrolling")
		}
	}
	if copyButton.Offscreen || copyButton.Bounds.W == 0 || copyButton.Bounds.H == 0 {
		t.Fatalf("copy install command button is not visible after scrolling: %+v", copyButton)
	}
	if copyButton.Bounds.Y < 0 || copyButton.Bounds.Y+copyButton.Bounds.H > 1600 {
		t.Fatalf("copy install command button is clipped by the window: %+v", copyButton)
	}
	tester.ClickAt(copyButton.Bounds.X+copyButton.Bounds.W/2, copyButton.Bounds.Y+copyButton.Bounds.H/2)
	tester.Frame()
	if got := tester.Clipboard(); got != list[1].install {
		t.Fatalf("copied install command = %q, want %q", got, list[1].install)
	}
}

func TestSettingsPageShowsAndEditsJQAndRegexPresets(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err := a.store.SetRecipes([]settings.Recipe{{Filter: ".items", Says: "Items"}}); err != nil {
		t.Fatal(err)
	}
	if err := a.store.SetRegexRecipes([]settings.RegexRecipe{{Expr: `\d+`, Flags: "i", Says: "Numbers"}}); err != nil {
		t.Fatal(err)
	}
	page := newSettingsTab(1, a)
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		page.View(c)
	}, 1000, 1500)
	tester.Frame()
	for _, want := range []string{
		l10n.T("settings.jqPresets"),
		l10n.T("settings.regexPresets"),
		l10n.T("settings.presetFilter"),
		l10n.T("settings.presetExpression"),
	} {
		if !tester.HasText(want) {
			t.Errorf("settings page does not show %q: %v", want, tester.Texts())
		}
	}
	fields := make(map[string][]ui.AccessInfo)
	for _, info := range tester.AccessAll() {
		if info.Role == ui.RoleTextField {
			fields[info.Name] = append(fields[info.Name], info)
		}
	}
	if got := fields[l10n.T("settings.presetFilter")]; len(got) != 1 || got[0].Value != ".items" {
		t.Fatalf("jq filter fields = %+v, want .items", got)
	}
	if got := fields[l10n.T("settings.presetExpression")]; len(got) != 1 || got[0].Value != `\d+` {
		t.Fatalf("regex expression fields = %+v, want \\d+", got)
	}
	if got := fields[l10n.T("regex.flags")]; len(got) != 1 || got[0].Value != "i" {
		t.Fatalf("regex flags fields = %+v, want i", got)
	}

	// Adding a preset gives a new row; typing in it persists the list and
	// updates the panel recipes for open editors.
	if err := tester.Click(l10n.T("settings.addJQPreset")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	fields = make(map[string][]ui.AccessInfo)
	for _, info := range tester.AccessAll() {
		if info.Role == ui.RoleTextField {
			fields[info.Name] = append(fields[info.Name], info)
		}
	}
	filters := fields[l10n.T("settings.presetFilter")]
	if len(filters) != 2 {
		t.Fatalf("jq filter fields after Add = %d, want 2", len(filters))
	}
	empty := filters[1]
	if empty.Bounds.W == 0 {
		t.Fatal("new jq preset field is not visible")
	}
	tester.ClickAt(empty.Bounds.X+empty.Bounds.W/2, empty.Bounds.Y+empty.Bounds.H/2)
	tester.Type(".payload")
	tester.Frame()
	recipes := a.store.Data().JQRecipes
	if len(recipes) != 2 || recipes[1].Filter != ".payload" {
		t.Fatalf("stored jq presets = %+v, want original plus .payload", recipes)
	}

	// Removing the first row deletes it from settings and leaves the rest.
	var removeButton ui.AccessInfo
	for _, info := range tester.AccessAll() {
		if info.Role == ui.RoleButton && info.Name == l10n.T("settings.removePreset") {
			removeButton = info
			break
		}
	}
	if removeButton.Bounds.W == 0 {
		t.Fatal("no remove preset button")
	}
	tester.ClickAt(removeButton.Bounds.X+removeButton.Bounds.W/2, removeButton.Bounds.Y+removeButton.Bounds.H/2)
	tester.Frame()
	recipes = a.store.Data().JQRecipes
	if len(recipes) != 1 || recipes[0].Filter != ".payload" {
		t.Fatalf("stored jq presets after remove = %+v, want only .payload", recipes)
	}

	// Restoring defaults clears the custom list so panels use the built-ins.
	var restoreButton ui.AccessInfo
	for _, info := range tester.AccessAll() {
		if info.Role == ui.RoleButton && info.Name == l10n.T("settings.restoreDefaults") && !info.Disabled {
			restoreButton = info
			break
		}
	}
	if restoreButton.Bounds.W == 0 {
		t.Fatal("no enabled restore defaults button")
	}
	tester.ClickAt(restoreButton.Bounds.X+restoreButton.Bounds.W/2, restoreButton.Bounds.Y+restoreButton.Bounds.H/2)
	tester.Frame()
	if got := a.store.Data().JQRecipes; len(got) != 0 {
		t.Fatalf("stored jq presets after restore = %+v, want defaults", got)
	}
}

func TestSettingsPageShowsBuiltInPresetsWhenUnset(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	page := newSettingsTab(1, a)
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		page.View(c)
	}, 1000, 1600)
	tester.Frame()
	var filters, regexes int
	for _, info := range tester.AccessAll() {
		if info.Role != ui.RoleTextField {
			continue
		}
		switch info.Name {
		case l10n.T("settings.presetFilter"):
			filters++
		case l10n.T("settings.presetExpression"):
			regexes++
		}
	}
	if filters == 0 || regexes == 0 {
		t.Fatalf("built-in presets not shown: jq=%d regex=%d", filters, regexes)
	}
}

func TestSettingsTabScrollReachesBottomWithinStatusLine(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	a.ws.Registry().Register(settingsTool, a.settingsPageFactory)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	a.commands = a.buildCommands()
	a.run(cmdSettings)
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.view(c)
	}, 960, 683)
	tester.SetTitleBar(ui.TitleBar{Height: 48, Left: 78})
	tester.Frame()
	for i := 0; i < 50; i++ {
		tester.Scroll(480, 340, 0, 300)
		tester.Frame()
	}
	reload, ok := tester.AccessByRole(ui.RoleButton, l10n.T("menu.reloadSettings"))
	if !ok {
		t.Fatal("settings file actions are missing")
	}
	if reload.Offscreen || reload.Bounds.W == 0 || reload.Bounds.Y+reload.Bounds.H > 683 {
		t.Fatalf("bottom of the settings page is clipped: %+v", reload)
	}
	if !tester.HasText("100%") {
		t.Fatalf("status line is pushed out of the window: %v", tester.Texts())
	}
}
