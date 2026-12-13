package workspace

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/ui/theme"
)

type barTestTab struct {
	id    TabID
	title string
	dirty bool
}

func (t *barTestTab) ID() TabID        { return t.id }
func (t *barTestTab) Title() string    { return t.title }
func (t *barTestTab) Kind() Kind       { return KindEditor }
func (t *barTestTab) View(*ui.Context) {}
func (t *barTestTab) Close() error     { return nil }
func (t *barTestTab) Dirty() bool      { return t.dirty }
func (t *barTestTab) Save() error      { return nil }
func (t *barTestTab) Location() string { return "" }

func TestTabBarShowsActiveTabCloseAndNew(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	ws := New(NewRegistry())
	first := &barTestTab{id: 1, title: "First"}
	second := &barTestTab{id: 2, title: "Second", dirty: true}
	if err := ws.Add(first); err != nil {
		t.Fatal(err)
	}
	if err := ws.Add(second); err != nil {
		t.Fatal(err)
	}
	styles := BarStyles{ShowClose: true, NewLabel: "New tab"}
	state := NewBarState()
	tester := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Light())
		Bar(c, ws, state, styles)
	}, 700, 80, ui.TesterOptions{})

	one, ok := tester.Access("First")
	if !ok || one.Role != ui.RoleTab || one.Selected {
		t.Errorf("first tab = %+v, %v; want a tab that is not chosen", one, ok)
	}
	two, ok := tester.Access("Second")
	if !ok || two.Role != ui.RoleTab || !two.Selected {
		t.Errorf("second tab = %+v, %v; want the chosen tab", two, ok)
	}
	if _, ok := tester.AccessByRole(ui.RoleButton, "New tab"); !ok {
		t.Error("the new-tab button is missing")
	}
	if !tester.HasText("×") {
		t.Error("the tabs do not draw their close buttons")
	}
	if err := tester.Click("×"); err != nil {
		t.Fatal(err)
	}
	if got := state.Last(); !got.Close || got.CloseAt != 0 {
		t.Errorf("close = %+v, want the first tab", got)
	}
}

func TestDirtyTitleKeepsTheNameAndDrawsADot(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	ws := New(NewRegistry())
	if err := ws.Add(&barTestTab{id: 1, title: "Report", dirty: true}); err != nil {
		t.Fatal(err)
	}
	tester := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Light())
		Bar(c, ws, NewBarState(), BarStyles{ShowClose: true})
	}, 400, 80, ui.TesterOptions{})
	// The name is the name: unsaved changes are the dot beside it, not a
	// bullet in the title a reader has to strip.
	if _, ok := tester.Access("Report"); !ok {
		t.Fatalf("the tab is not named %q", "Report")
	}
	if _, ok := tester.Access("Report •"); ok {
		t.Error("the title still carries the unsaved-changes mark")
	}
}

func TestBarKeepsTheNewTabButtonWithTheTabsAndTheActionsAtTheRight(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	ws := New(NewRegistry())
	if err := ws.Add(&barTestTab{id: 1, title: "First"}); err != nil {
		t.Fatal(err)
	}
	if err := ws.Add(&barTestTab{id: 2, title: "Second"}); err != nil {
		t.Fatal(err)
	}
	styles := BarStyles{
		ShowClose: true,
		Actions:   []StatusItem{{ID: "format", Kind: StatusAction, Label: "Format"}},
		Action:    func(c *ui.Context, it StatusItem) { ui.Button(c.Key(it.ID), it.Label) },
	}
	tester := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Light())
		Bar(c, ws, NewBarState(), styles)
	}, 900, 80, ui.TesterOptions{})
	tester.Frame()

	last, _ := tester.Access("Second")
	if _, ok := tester.AccessByRole(ui.RoleButton, "New tab"); !ok {
		t.Fatal("the new-tab button is missing")
	}
	// The button that opens a tab stands beside the last tab, not at the far
	// edge of the window.
	newTabBounds, _ := tester.Find("New tab")
	if newTabBounds.X < last.Bounds.X+last.Bounds.W-1 {
		t.Errorf("new-tab button at x=%v, want after the last tab ending at %v",
			newTabBounds.X, last.Bounds.X+last.Bounds.W)
	}
	// The actions close the row at the right.
	action, ok := tester.Access("Format")
	if !ok {
		t.Fatal("the action is missing from the bar")
	}
	if action.Bounds.X <= newTabBounds.X {
		t.Errorf("action at x=%v, want it right of the new-tab button at %v", action.Bounds.X, newTabBounds.X)
	}
}
