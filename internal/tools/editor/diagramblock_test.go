package editor

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/diagram"
	"github.com/Marlowick/DevTote/internal/tools/diagramblock"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestClosedTabDropsQueuedBackgroundResult(t *testing.T) {
	var queued func()
	tab := &Tab{reload: func(fn func()) { queued = fn }}
	called := false
	tab.dispatch(func() { called = true })
	if queued == nil {
		t.Fatal("result was not queued")
	}
	if err := tab.Close(); err != nil {
		t.Fatal(err)
	}
	queued()
	if called {
		t.Fatal("closed tab applied a late background result")
	}
}

// This replaces the package-level renderer; it must not run in parallel.
func TestMarkdownDiagramRunsWhenInView(t *testing.T) {
	old := diagramblock.Draw
	styles := make(chan diagram.Style, 4)
	diagramblock.Draw = func(_ context.Context, _ diagram.Language, _ string, style diagram.Style) ([]byte, error) {
		styles <- style
		return []byte(style.Theme), nil
	}
	t.Cleanup(func() { diagramblock.Draw = old })

	owner := workspace.New(workspace.NewRegistry())
	made, err := New(Markdown, owner)(1)
	if err != nil {
		t.Fatal(err)
	}
	tab := made.(*Tab)
	t.Cleanup(func() { _ = tab.Close() })
	tab.SetText("```mermaid\ngraph TD; A-->B\n```\n")
	tab.TogglePreview()
	queued := make(chan func(), 4)
	tab.reload = func(fn func()) { queued <- fn }
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 600, 400)
	applyRender := func(want string) {
		t.Helper()
		select {
		case style := <-styles:
			if style.Theme != want {
				t.Fatalf("rendered Mermaid theme = %q, want %q", style.Theme, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%s renderer did not start", want)
		}
		select {
		case apply := <-queued:
			apply()
		case <-time.After(2 * time.Second):
			t.Fatal("renderer result was not dispatched")
		}
		tester.Frame()
	}

	// The diagram is at the top of the view, so opening it renders it.
	applyRender("neutral")
	tester.SetDark(true)
	applyRender("dark")
	tester.SetDark(false)
	select {
	case style := <-styles:
		t.Fatalf("returning to the cached light theme rendered again: %+v", style)
	default:
	}

	tab.SetText("```mermaid\ngraph TD; A-->C\n```\n")
	tester.Frame()
	// The edited source is a new block, in view: it renders too, without
	// asking for a Run.
	applyRender("neutral")
}
