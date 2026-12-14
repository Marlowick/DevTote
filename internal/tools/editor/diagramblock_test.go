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
	// The note's diagrams are drawn once its reader allows them. The answer
	// is kept, and given between frames, as the window gives it.
	asked := 0
	var answer func(bool)
	tab.SetTrustPrompt(func(allow func(bool), _ []string) {
		asked++
		answer = allow
	}, func() {})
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

	// The diagram is at the top of the view. The first frame asks whether
	// the note's diagrams may be drawn, without drawing anything.
	tester.Frame()
	if asked == 0 || answer == nil {
		t.Fatal("a note's diagram drew itself without asking")
	}
	answer(true)
	tester.Frame()
	applyRender("neutral")
	tester.SetDark(true)
	applyRender("dark")
	tester.SetDark(false)
	select {
	case style := <-styles:
		t.Fatalf("returning to the cached light theme rendered again: %+v", style)
	default:
	}

	// Allowing was one question for the note. Its words change, so the
	// answer is taken back and asked again: what draws next was allowed.
	tab.SetText("```mermaid\ngraph TD; A-->C\n```\n")
	tester.Frame()
	if asked < 2 || answer == nil {
		t.Fatalf("asking = %d, want the edited note to ask again", asked)
	}
	answer(true)
	tester.Frame()
	applyRender("neutral")
}

// This replaces the package-level renderer; it must not run in parallel.
func TestANoteIsSourceUntilItsDiagramsAreAllowed(t *testing.T) {
	old := diagramblock.Draw
	drawn := make(chan string, 4)
	diagramblock.Draw = func(_ context.Context, _ diagram.Language, source string, style diagram.Style) ([]byte, error) {
		drawn <- source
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

	questions := 0
	var answer func(bool)
	tab.SetTrustPrompt(func(ask func(bool), languages []string) {
		questions++
		answer = ask
		if len(languages) == 0 || languages[0] != "mermaid" {
			t.Errorf("the question names %v, want the diagram's language", languages)
		}
	}, func() {})
	tab.reload = func(fn func()) { fn() }
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 600, 400)

	// The note opens, and nothing runs: the diagram's program waits for a
	// person to say it may.
	tester.Frame()
	tester.Frame()
	select {
	case source := <-drawn:
		t.Fatalf("a note drew %q without being allowed", source)
	default:
	}
	if questions != 1 {
		t.Fatalf("questions = %d, want one for the note", questions)
	}

	// Left as source, it stays source: one question, no drawing.
	if answer == nil {
		t.Fatal("the note asked nothing")
	}
	answer(false)
	tester.Frame()
	tester.Frame()
	select {
	case source := <-drawn:
		t.Fatalf("a note drawn after being left as source: %q", source)
	default:
	}
	if questions != 1 {
		t.Errorf("questions = %d, want the answer to hold for the note", questions)
	}
}

// This replaces the package-level renderer; it must not run in parallel.
func TestANoteOfOnesOwnIsDrawnWithoutAsking(t *testing.T) {
	old := diagramblock.Draw
	drawn := make(chan string, 4)
	diagramblock.Draw = func(_ context.Context, _ diagram.Language, source string, style diagram.Style) ([]byte, error) {
		drawn <- source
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
	// The note lives in the person's notes folder.
	tab.SetNotesFolder("/notes")
	tab.path = "/notes/ideas.md"
	tab.SetText("```mermaid\ngraph TD; A-->B\n```\n")
	tab.TogglePreview()

	asked := 0
	tab.SetTrustPrompt(func(func(bool), []string) { asked++ }, func() {})
	// The renderer's answer comes to the window's next frame, as the app
	// takes it, rather than from the goroutine that ran it.
	queued := make(chan func(), 8)
	tab.reload = func(fn func()) { queued <- fn }
	drain := func() {
		for {
			select {
			case fn := <-queued:
				fn()
			case <-time.After(30 * time.Millisecond):
				return
			}
		}
	}
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 600, 400)

	tester.Frame()
	select {
	case <-drawn:
	case <-time.After(2 * time.Second):
		t.Fatal("a note of one's own did not draw")
	}
	drain()
	tester.Frame()
	if asked != 0 {
		t.Fatalf("a note of one's own was asked about (%d times)", asked)
	}
	// Writing in it keeps its diagrams drawing, without a second question.
	tab.SetText("```mermaid\ngraph TD; A-->C\n```\n")
	tester.Frame()
	select {
	case <-drawn:
	case <-time.After(2 * time.Second):
		t.Fatal("an edited note of one's own stopped drawing")
	}
	drain()
	tester.Frame()
	if asked != 0 {
		t.Fatalf("editing a note of one's own asked %d times", asked)
	}
}
