package app

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestToastIsVisibleAndExpiresWithoutOpeningThePalette(t *testing.T) {
	a := &App{}
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.toastView(c)
	}, 800, 600)
	tester.UseScreenReader()
	a.toast("Saved")
	tester.Frame()

	if !tester.HasText("Saved") {
		t.Fatalf("toast is not visible: %q", tester.Texts())
	}
	if a.palette.EmptyText != "" {
		t.Error("feedback was hidden in the closed command palette")
	}
	if got := tester.Announcements(); !slices.Contains(got, "Saved") {
		t.Errorf("screen reader announcements = %q, want Saved", got)
	}
	tester.Advance(5 * time.Second)
	if tester.HasText("Saved") {
		t.Error("an ordinary toast did not expire")
	}
}

func TestErrorToastStaysUntilClosed(t *testing.T) {
	a := &App{}
	a.toastError("Cannot save the file")
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.toastView(c)
	}, 800, 600)
	tester.Frame()
	tester.Advance(5 * time.Second)

	if !tester.HasText("Cannot save the file") {
		t.Fatalf("error toast expired: %q", tester.Texts())
	}
	if err := tester.Click("Close"); err != nil {
		t.Fatal(err)
	}
	if tester.HasText("Cannot save the file") {
		t.Error("closing the error toast did not dismiss it")
	}
}
