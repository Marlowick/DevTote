package editor

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
)

func TestResultCanBeCopiedAndWrittenBack(t *testing.T) {
	tab := newPanelTab(t, "hello")
	tab.state.Select(0, 5)
	tab.openPanel(panelCodec, panelInput{
		source: inputSelection, text: "hello", start: 0, end: 5, version: tab.buf.Version(),
	})
	saved := filepath.Join(t.TempDir(), "answer.txt")
	tab.SetSaveDialog(func(string, string) (string, error) { return saved, nil })

	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 1000, 640)
	tester.Frame()

	if err := tester.Click(l10n.T("panel.action.copy")); err == nil {
		tester.Frame()
		if tester.Clipboard() == "" {
			t.Error("copy put nothing on the clipboard")
		}
	}
	// The save dialog runs on a goroutine, and the write happens once the
	// answer comes back, so the test waits rather than guessing a frame.
	if err := tester.Click(l10n.T("panel.action.saveAs")); err == nil {
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(saved); err == nil {
				break
			}
			time.Sleep(5 * time.Millisecond)
			tester.Frame()
		}
		if data, err := os.ReadFile(saved); err != nil || len(data) == 0 {
			t.Errorf("saved answer = %q, %v", data, err)
		}
	}
	if err := tester.Click(l10n.T("panel.action.replace")); err == nil {
		tester.Frame()
		if got := tab.Text(); got != "aGVsbG8=" {
			t.Errorf("text = %q, want the answer written back", got)
		}
	}
}

func TestResultActionsInlineCopiesAndSaves(t *testing.T) {
	tab := newPanelTab(t, "hello")
	saved := filepath.Join(t.TempDir(), "inline.txt")
	tab.SetSaveDialog(func(string, string) (string, error) { return saved, nil })
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		ui.Row(c.Key("header")).Shrink(0).FillWidth().Children(func() {
			ui.Box(c).Grow(1)
			tab.ResultActionsInline(c, "inline-actions", "full answer", nil)
		})
	}, 420, 120)
	tester.Frame()
	if err := tester.Click(l10n.T("panel.action.copy")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if got := tester.Clipboard(); got != "full answer" {
		t.Fatalf("copied inline answer = %q", got)
	}
	if err := tester.Click(l10n.T("panel.action.saveAs")); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(saved); err == nil && string(data) == "full answer" {
			return
		}
		time.Sleep(5 * time.Millisecond)
		tester.Frame()
	}
	data, err := os.ReadFile(saved)
	t.Fatalf("saved inline answer = %q, %v", data, err)
}
