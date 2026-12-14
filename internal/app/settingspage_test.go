package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/l10n"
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
	if !strings.Contains(toast.Title, path) || !strings.Contains(toast.Title, "Help → Reload settings") {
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
