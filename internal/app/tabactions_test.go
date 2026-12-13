package app

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/settings"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestTabBarFoldsExtraActionsIntoAMenu(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	a.open(string(editorTool.JSON))

	styles := a.opts.BarStyles
	styles.Icon = a.tabIcon
	styles.Action = a.statusAction
	styles.More = a.tabActionsMore
	// Five actions, three positions: two wait behind the "…".
	styles.Actions = append(styles.Actions, []workspace.StatusItem{
		{ID: "a", Kind: workspace.StatusAction, Label: "A"},
		{ID: "b", Kind: workspace.StatusAction, Label: "B"},
		{ID: "c", Kind: workspace.StatusAction, Label: "C"},
		{ID: "d", Kind: workspace.StatusAction, Label: "D"},
		{ID: "e", Kind: workspace.StatusAction, Label: "E"},
	}...)
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		workspace.Bar(c, a.ws, a.bar, styles)
	}, 900, 60)
	tester.Frame()
	for _, shown := range []string{"A", "B", "C"} {
		if _, ok := tester.Access(shown); !ok {
			t.Errorf("the action %q is missing", shown)
		}
	}
	for _, folded := range []string{"D", "E"} {
		if _, ok := tester.Access(folded); ok {
			t.Errorf("the action %q did not fold into the menu", folded)
		}
	}
	found := false
	for _, info := range tester.AccessAll() {
		if info.Role == ui.RoleMenuButton {
			found = true
		}
	}
	if !found {
		t.Error("the menu button is missing")
	}
}
