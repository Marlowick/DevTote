package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/tools/diff"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/tools/notes"
	"github.com/Marlowick/DevTote/internal/ui/icons"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestTabIconsFollowTheDocument(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })

	cases := []struct {
		name string
		tab  workspace.Tab
		want any
	}{
		{"json", mustTab[*editorTool.Tab](t, factories, string(editorTool.JSON)), icons.FileData},
		{"markdown", mustTab[*editorTool.Tab](t, factories, string(editorTool.Markdown)), icons.FileMarkdown},
		{"calc", mustTab[*editorTool.Tab](t, factories, string(editorTool.Calc)), icons.FileCalc},
		{"plain", mustTab[*editorTool.Tab](t, factories, editorToolName), icons.FileCode},
		{"diff", mustTab[*diff.Tab](t, factories, diffTool), icons.FileDiff},
		{"notebook", notes.NewNotebook(workspace.TabID(99), t.TempDir(), nil), icons.Notebook},
		{"settings", newSettingsTab(workspace.TabID(98), a), icons.Settings},
	}
	for _, c := range cases {
		if got := a.tabIcon(c.tab); got != c.want {
			t.Errorf("%s icon = %p, want %p", c.name, got, c.want)
		}
	}
}

func TestTextFileKeepsTheTextMark(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	tab := mustTab[*editorTool.Tab](t, factories, editorToolName)
	if err := tab.Load(writeTemp(t, "readme.log")); err != nil {
		t.Fatal(err)
	}
	if got := a.tabIcon(tab); got != icons.FileText {
		t.Errorf("a .log file wears %p, want the text mark", got)
	}
}

// mustTab builds a tab by its factory name and casts it.
func mustTab[T any](t *testing.T, factories map[string]workspace.Factory, name string) T {
	t.Helper()
	var zero T
	f, ok := factories[name]
	if !ok {
		return zero
	}
	tab, err := f(workspace.TabID(1))
	if err != nil {
		t.Fatal(err)
	}
	if typed, ok := tab.(T); ok {
		return typed
	}
	return zero
}

// writeTemp writes a file under the test's temporary directory.
func writeTemp(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("log line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTabBarCarriesTheTabShortcuts(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.store = settingsOpen(t)
	a.open(string(editorTool.JSON))

	// The JSON tab's own actions — format, minify, jq — are in the tab bar,
	// and the status line keeps only what describes the document.
	var actions []string
	for _, it := range a.statusItems() {
		if it.Kind == workspace.StatusAction {
			actions = append(actions, it.ID)
		}
	}
	if len(actions) != 3 {
		t.Fatalf("JSON actions = %v, want format, minify and jq", actions)
	}
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.view(c)
	}, 1000, 700)
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleButton, "jq"); !ok {
		t.Error("the tab bar does not show the jq action")
	}
}

// settingsOpen opens a settings store in the test's temporary directory.
func settingsOpen(t *testing.T) *settings.Store {
	t.Helper()
	return settings.Open(filepath.Join(t.TempDir(), "settings.json"))
}
