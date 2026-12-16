package diff

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/side"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func newCompareTab(t *testing.T) *Tab {
	t.Helper()
	owner := workspace.New(workspace.NewRegistry())
	made, err := New(owner, NewDiff)(1)
	if err != nil {
		t.Fatal(err)
	}
	return made.(*Tab)
}

func TestCompareRunsOffUIThreadAndCancels(t *testing.T) {
	d := newCompareTab(t)
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	d.SetReader(nil, nil, func(path string) (string, error) {
		if strings.HasPrefix(path, "/old") {
			started <- struct{}{}
			<-release
		}
		return "body:" + path, nil
	})
	d.Old().Source, d.Old().Path = side.FromFile, "/old"
	d.New().Source, d.New().Path = side.FromFile, "/new"
	queued := make(chan func(), 4)
	d.SetReload(func(fn func()) { queued <- fn })
	d.Compare()

	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		d.View(c)
	}, 900, 600)
	frameDone := make(chan struct{})
	go func() {
		tester.Frame()
		close(frameDone)
	}()
	select {
	case <-frameDone:
	case <-time.After(2 * time.Second):
		t.Fatal("the frame waited for the file read")
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("the background comparison did not start")
	}
	tester.Frame()
	if !tester.HasText(l10n.T("diff.comparing")) {
		t.Fatalf("running comparison does not show progress: %q", tester.Texts())
	}
	if _, ok := tester.AccessByRole(ui.RoleButton, l10n.T("action.cancel")); !ok {
		t.Fatal("running comparison offers no cancel button")
	}

	close(release)
	select {
	case fn := <-queued:
		fn()
	case <-time.After(2 * time.Second):
		t.Fatal("comparison result did not return")
	}
	tester.Frame()
	oldText, newText, _ := d.Debug()
	if oldText != "body:/old" || newText != "body:/new" {
		t.Fatalf("result = %q / %q", oldText, newText)
	}
	if run, running, ready := d.DebugRun(); run || running || !ready {
		t.Fatalf("state after result = run %v running %v ready %v", run, running, ready)
	}

	// A second comparison blocks while the previous result stays visible,
	// and Cancel discards its late answer.
	release = make(chan struct{})
	d.Old().Source, d.Old().Path = side.FromFile, "/old2"
	d.New().Source, d.New().Path = side.FromFile, "/new2"
	d.Compare()
	tester.Frame()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("the updating comparison did not start")
	}
	tester.Frame()
	if !tester.HasText(l10n.T("diff.updating")) {
		t.Fatalf("updating comparison does not show its status: %q", tester.Texts())
	}
	if old, _, _ := d.Debug(); old != "body:/old" {
		t.Fatalf("previous result disappeared while updating: %q", old)
	}
	cancel, ok := tester.AccessByRole(ui.RoleButton, l10n.T("action.cancel"))
	if !ok {
		t.Fatal("updating comparison lost the cancel button")
	}
	tester.ClickAt(cancel.Bounds.X+cancel.Bounds.W/2, cancel.Bounds.Y+cancel.Bounds.H/2)
	tester.Frame()
	if _, running, ready := d.DebugRun(); running || !ready {
		t.Fatalf("cancelled comparison state = running %v ready %v", running, ready)
	}
	close(release)
	select {
	case fn := <-queued:
		fn()
	case <-time.After(2 * time.Second):
		t.Fatal("cancelled comparison did not finish")
	}
	tester.Frame()
	oldText, _, _ = d.Debug()
	if oldText != "body:/old" {
		t.Fatalf("late cancelled result replaced the previous result: %q", oldText)
	}
}

func TestCompareSupportsEmptyAndWhitespaceSides(t *testing.T) {
	d := newCompareTab(t)
	queued := make(chan func(), 2)
	d.SetReload(func(fn func()) { queued <- fn })
	// Both sides are provided even when one is empty and the other is
	// only whitespace.
	d.Old().SetCollapsed("")
	d.New().SetCollapsed(" \t\n")
	if !d.Old().Filled() || !d.New().Filled() {
		t.Fatal("empty or whitespace text was not accepted as input")
	}
	d.Old().SetCollapsed("alpha")
	d.New().SetCollapsed("   ")
	d.Compare()
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		d.View(c)
	}, 800, 500)
	tester.Frame()
	select {
	case fn := <-queued:
		fn()
	case <-time.After(2 * time.Second):
		t.Fatal("whitespace comparison did not run")
	}
	tester.Frame()
	oldText, newText, _ := d.Debug()
	if oldText != "alpha" || newText != "   " {
		t.Fatalf("whitespace comparison = %q / %q", oldText, newText)
	}
}
