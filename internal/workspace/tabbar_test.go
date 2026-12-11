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
