package editor

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestRegexPanelAggregatesTheDocument(t *testing.T) {
	owner := workspace.New(workspace.NewRegistry())
	made, err := New(Plain, owner)(1)
	if err != nil {
		t.Fatal(err)
	}
	tab := made.(*Tab)
	t.Cleanup(func() { _ = tab.Close() })
	tab.SetText("alpha beta alpha gamma alpha")
	panel := false
	for _, p := range tab.Panels() {
		if p.Name == "regex" {
			panel = true
		}
	}
	if !panel {
		t.Fatal("the editor does not offer the regex panel")
	}
	tab.OpenPanel("regex")
	if got := tab.PanelName(); got != "regex" {
		t.Fatalf("panel = %q, want regex", got)
	}
	tab.SetRegexExpr(`alpha`)
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 900, 600)
	groups, total := tab.RegexResult()
	if groups != 1 || total != 3 {
		t.Fatalf("result = %d groups, %d matches; want 1 and 3", groups, total)
	}
	if answer := tab.RegexAnswer(); answer != "     3  alpha\n" {
		t.Fatalf("answer = %q", answer)
	}
	if err := tester.Click(l10n.T("regex.helpHint")); err == nil {
		tester.Frame()
		if !tab.RegexHelpShown() {
			t.Error("the ? button did not show the syntax guide")
		}
	}
}
