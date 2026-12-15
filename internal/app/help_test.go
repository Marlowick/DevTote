package app

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestEmbeddedUserGuideIsAvailableInBothLanguages(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Setenv("MYGO_LOCALE", locale)
		guide := helpGuide()
		if !strings.Contains(guide, "notesDir") {
			t.Errorf("%s guide does not explain notesDir", locale)
		}
		if !strings.Contains(guide, "Cmd/Ctrl+K") {
			t.Errorf("%s guide does not explain the command palette", locale)
		}
	}
}

func TestHelpMenuOpensTheGuide(t *testing.T) {
	a := &App{}
	a.showHelp()
	if !a.helpOpen {
		t.Fatal("the Help menu did not open the guide")
	}
}

func TestShortcutListComesFromTheCommands(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	a.commands = a.buildCommands()
	list := a.shortcutList()
	if !strings.Contains(list, "|") || !strings.Contains(list, "Cmd") {
		t.Fatalf("shortcut list = %q, want a table of keys", list)
	}
	// A command with a chord is in the table, and one without is not.
	if !strings.Contains(list, l10nText("command.palette.title")) {
		t.Error("the palette command is missing from the shortcut list")
	}
	if strings.Contains(list, l10nText("command.newNote.title")) {
		t.Error("a command without a shortcut is listed")
	}
	for _, want := range []string{
		ui.ShortcutText(ui.Cmd, ui.KeyN),
		l10nText("help.shortcut.newPlain"),
		l10nText("help.shortcut.enlarge"),
		l10nText("help.shortcut.find"),
	} {
		if !strings.Contains(list, want) {
			t.Errorf("shortcut list is missing %q", want)
		}
	}
	if got := strings.Count(list, "| "+l10nText("command.searchNotes.title")+" |"); got != 1 {
		t.Errorf("Search notes appears %d times in the shortcut list, want once", got)
	}
}

func TestShortcutsPageIsReachable(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	a.commands = a.buildCommands()
	a.showShortcuts()
	if !a.helpOpen || a.helpPage != helpShortcutsPage {
		t.Fatalf("help = %v, page = %d", a.helpOpen, a.helpPage)
	}
	if got := a.helpText(); !strings.Contains(got, "---") {
		t.Fatalf("the shortcuts page = %q", got)
	}
	a.showHelp()
	if a.helpPage != helpGuidePage {
		t.Fatal("the guide page did not reopen")
	}
}

func TestGuideFollowsTheInterfaceLanguage(t *testing.T) {
	english := guideIn("en")
	chinese := guideIn("zh-Hans")
	if english == chinese {
		t.Fatal("both languages show the same guide")
	}
	if !strings.Contains(chinese, "使用指南") {
		t.Errorf("the Chinese guide = %q", chinese[:40])
	}
	if !strings.Contains(english, "DevTote user guide") {
		t.Errorf("the English guide = %q", english[:40])
	}
	if got := guideIn("ja"); got != english {
		t.Error("an unknown locale did not fall back to English")
	}
}

func TestHelpMenuHasNoSettingsItems(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	help := a.helpMenu()
	var labels []string
	for _, item := range help.Submenu {
		labels = append(labels, item.Label)
	}
	want := []string{l10n.T("help.guide"), l10n.T("help.tutorials"), l10n.T("help.shortcuts")}
	if strings.Join(labels, "|") != strings.Join(want, "|") {
		t.Fatalf("Help menu = %v, want %v", labels, want)
	}
}

func TestHelpSegmentedTabsSwitchPages(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.commands = a.buildCommands()
	a.showHelp()
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.view(c)
	}, 1000, 700)
	tester.Frame()
	if err := tester.Click(l10n.T("help.shortcuts")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if a.helpPage != helpShortcutsPage {
		t.Fatalf("help page = %v, want shortcuts", a.helpPage)
	}
	if !tester.HasText(l10n.T("help.shortcutsAction")) {
		t.Fatalf("shortcut table is not shown: %v", tester.Texts())
	}
}

func TestHelpDialogDoesNotShowOptionalProgramSettings(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	a.commands = a.buildCommands()
	a.showHelp()
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.view(c)
	}, 1000, 700)
	tester.Frame()
	if tester.HasText(l10n.T("help.helpers.retest")) || tester.HasText(l10n.T("help.helpersIntro")) {
		t.Fatalf("Help dialog still carries optional-program settings: %v", tester.Texts())
	}
	tabs := 0
	for _, info := range tester.AccessAll() {
		if info.Role == ui.RoleRadio {
			tabs++
		}
	}
	if tabs != 2 {
		t.Fatalf("Help dialog tabs = %d, want the guide and shortcuts only", tabs)
	}
}
