package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestNotesPaletteStartsScopedAndBackspaceClearsIt(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.bar = workspace.NewBarState()
	tab, err := factories[notebookTool](1)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.ws.Add(tab); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.commands = a.buildCommands()
	a.openPalette()
	if a.palette.Scope != commandScopeNotes {
		t.Fatalf("scope = %q, want notes", a.palette.Scope)
	}

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.DisableAnimations()
		a.view(c)
	}, 1100, 760, ui.TesterOptions{})
	tt.SetTitleBar(ui.TitleBar{Height: 48, Left: 70})
	tt.Frame()
	if !tt.HasText(l10n.T("notes.commandScopeHint")) {
		t.Fatalf("notes-scoped palette does not show its hint: %q", tt.Texts())
	}
	tt.Type("new")
	tt.Frame()
	if a.palette.Scope != commandScopeNotes {
		t.Fatal("typing removed the notes scope")
	}
	for range 4 {
		tt.Key(0, ui.KeyBackspace)
	}
	tt.Frame()
	if a.palette.Query != "" || a.palette.Scope != "" {
		t.Fatalf("after backspace query=%q scope=%q", a.palette.Query, a.palette.Scope)
	}
}
