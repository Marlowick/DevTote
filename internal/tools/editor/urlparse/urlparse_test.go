package urlparse

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
)

func TestURLPanelLayoutAndActions(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	document := "https://www.kimi.com/chat/1a27a7c2-15a2-8533-8000-096b6f1a9dd0?chat_enter_method=project_page_input"
	var s State
	var saved string
	var savedOK bool
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		if got, ok := s.View(c, document); ok {
			saved, savedOK = got, ok
		}
	}, 560, 800)
	tester.Frame()
	for _, want := range []string{
		document,
		"chat_enter_method",
		"project_page_input",
		l10n.T("url.section.parts"),
		l10n.T("url.query"),
		l10n.T("url.field.scheme"),
		l10n.T("url.field.path"),
	} {
		if !tester.HasText(want) {
			t.Errorf("URL panel does not show %q: %v", want, tester.Texts())
		}
	}
	if err := tester.Click(l10n.T("url.copyHint")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if got := tester.Clipboard(); got != document {
		t.Fatalf("copied URL = %q, want %q", got, document)
	}

	// Adding a query parameter uses explicit fields and an Add button.
	add, ok := tester.AccessByRole(ui.RoleButton, l10n.T("url.addParam"))
	if !ok {
		t.Fatal("no add-parameter button")
	}
	if add.Bounds.W == 0 || add.Bounds.X+add.Bounds.W > 560 {
		t.Fatalf("add-parameter button is clipped: %+v", add.Bounds)
	}
	tester.ClickAt(add.Bounds.X+add.Bounds.W/2, add.Bounds.Y+add.Bounds.H/2)
	tester.Frame()
	nameField, ok := tester.AccessByRole(ui.RoleTextField, l10n.T("url.paramName"))
	if !ok {
		t.Fatalf("add row has no name field: %v", tester.AccessAll())
	}
	tester.ClickAt(nameField.Bounds.X+nameField.Bounds.W/2, nameField.Bounds.Y+nameField.Bounds.H/2)
	tester.Type("lang")
	valueField, ok := tester.AccessByRole(ui.RoleTextField, l10n.T("url.placeholder.paramValue"))
	if !ok {
		t.Fatalf("add row has no value field: %v", tester.AccessAll())
	}
	tester.ClickAt(valueField.Bounds.X+valueField.Bounds.W/2, valueField.Bounds.Y+valueField.Bounds.H/2)
	tester.Type("en")
	tester.Frame()
	if s.ParamCount() != 1 {
		t.Fatalf("typing alone added %d parameters, want 0", s.ParamCount())
	}
	if err := tester.Click(l10n.T("url.add")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if s.ParamCount() != 2 {
		t.Fatalf("parameters after Add = %d, want 2", s.ParamCount())
	}
	if got := s.Preview(); !strings.Contains(got, "lang=en") {
		t.Fatalf("preview after Add = %q, want new parameter", got)
	}
	if _, ok := tester.AccessByRole(ui.RoleButton, l10n.T("url.applyHint")); !ok {
		t.Fatalf("dirty URL panel has no Apply button: %v", tester.AccessAll())
	}
	if err := tester.Click(l10n.T("url.applyHint")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !savedOK || !strings.Contains(saved, "lang=en") {
		t.Fatalf("Apply returned (%q, %v), want the edited URL", saved, savedOK)
	}
}

func TestURLPanelSortsAndRemovesWithoutLosingValue(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	document := "https://example.com/?b=2&a=1"
	var s State
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		_, _ = s.View(c, document)
	}, 560, 600)
	tester.Frame()
	before := s.Preview()
	sortButton, ok := tester.AccessByRole(ui.RoleButton, l10n.T("url.sortHint"))
	if !ok {
		t.Fatal("no sort button")
	}
	tester.ClickAt(sortButton.Bounds.X+sortButton.Bounds.W/2, sortButton.Bounds.Y+sortButton.Bounds.H/2)
	tester.Frame()
	if !s.showSorted {
		t.Fatal("sort button did not switch to name order")
	}
	if got := s.Preview(); got != before {
		t.Fatalf("sorting changed the URL order: %q, want %q", got, before)
	}
	remove, ok := tester.AccessByRole(ui.RoleButton, l10n.Tf("url.removeParam", map[string]any{"name": "a"}))
	if !ok {
		t.Fatal("no remove button for parameter a")
	}
	tester.ClickAt(remove.Bounds.X+remove.Bounds.W/2, remove.Bounds.Y+remove.Bounds.H/2)
	tester.Frame()
	if s.ParamCount() != 1 || !strings.Contains(s.Preview(), "b=2") {
		t.Fatalf("after removing a: count=%d preview=%q", s.ParamCount(), s.Preview())
	}
}
