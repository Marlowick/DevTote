package diff

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestEditorDialogCancelRestoresAndDoneKeeps(t *testing.T) {
	owner := workspace.New(workspace.NewRegistry())
	made, err := New(owner, NewDiff)(1)
	if err != nil {
		t.Fatal(err)
	}
	d := made.(*Tab)
	queued := make(chan func(), 4)
	d.SetReload(func(fn func()) { queued <- fn })
	d.Old().SetCollapsed("old")
	d.New().SetCollapsed("new")
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		d.View(c)
	}, 900, 600)

	d.New().Open()
	tester.Frame()
	if !d.New().IsOpen() {
		t.Fatal("the editor dialog did not open")
	}
	tester.ClickAt(450, 350)
	tester.Type(" changed")
	tester.Frame()
	if d.New().Text == "new" {
		t.Fatalf("typing did not reach the side editor: %q", d.New().Text)
	}
	if err := tester.Click(l10n.T("action.cancel")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if d.New().Text != "new" || d.New().IsOpen() {
		t.Fatalf("cancel kept the edit: text=%q open=%v", d.New().Text, d.New().IsOpen())
	}

	// Done keeps the edited text and requests a new comparison.
	d.New().Open()
	tester.Frame()
	tester.ClickAt(450, 350)
	tester.Type(" kept")
	tester.Frame()
	if err := tester.Click(l10n.T("action.done")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if d.New().Text != "new kept" || d.New().IsOpen() {
		t.Fatalf("done lost the edit: text=%q open=%v", d.New().Text, d.New().IsOpen())
	}
	select {
	case fn := <-queued:
		fn()
	case <-time.After(2 * time.Second):
		t.Fatal("Done did not start a comparison")
	}
	tester.Frame()
	oldText, newText, _ := d.Debug()
	if oldText != "old" || newText != "new kept" {
		t.Fatalf("comparison after Done = %q / %q", oldText, newText)
	}
}

func TestEditorDialogEscapeRestores(t *testing.T) {
	owner := workspace.New(workspace.NewRegistry())
	made, err := New(owner, NewDiff)(1)
	if err != nil {
		t.Fatal(err)
	}
	d := made.(*Tab)
	d.Old().SetCollapsed("old")
	d.New().SetCollapsed("new")
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		d.View(c)
	}, 900, 600)
	d.New().Open()
	tester.Frame()
	tester.ClickAt(450, 350)
	tester.Type(" changed")
	tester.Frame()
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if d.New().Text != "new" || d.New().IsOpen() {
		t.Fatalf("Escape kept the edit: text=%q open=%v", d.New().Text, d.New().IsOpen())
	}
}
