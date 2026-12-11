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
