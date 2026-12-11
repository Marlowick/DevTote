package app

import (
	"path/filepath"
	"testing"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/ui/theme"
)

func TestFontCommandOpensPicker(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	a.commands = a.buildCommands()
	if _, ok := commandByID(a.paletteCommands(), cmdFont); !ok {
		t.Fatal("the font command is missing from the palette")
	}
	a.run(cmdFont)
	if !a.fontPick.Open {
		t.Fatal("the font command did not open the picker")
	}
	if _, ok := a.fontNames["font:system"]; !ok {
		t.Fatal("the system font is missing from the picker")
	}
	a.chooseFont("font:system")
	if a.fontPick.Open {
		t.Fatal("choosing a font left the picker open")
	}
	if theme.UIFont() != "" {
		t.Fatalf("chosen font = %q, want the system sans", theme.UIFont())
	}
}

func TestFontSettingAppliesToTheme(t *testing.T) {
	old := theme.UIFont()
	t.Cleanup(func() { theme.SetUIFont(old) })
	path := filepath.Join(t.TempDir(), "settings.json")
	store := settings.Open(path)
	store.SetFont("Inter")
	a, _ := commandTestApp(t, "en")
	a.store = store
	a.applySettings()
	if got := theme.UIFont(); got != "Inter" {
		t.Fatalf("applied font = %q, want Inter", got)
	}
}
