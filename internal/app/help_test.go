package app

import (
	"strings"
	"testing"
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
