package notes

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/diagram"
	"github.com/Marlowick/DevTote/internal/tools/diagramblock"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestNoteRendersDiagramsWhenInView(t *testing.T) {
	old := diagramblock.Draw
	called := make(chan diagram.Style, 1)
	diagramblock.Draw = func(_ context.Context, _ diagram.Language, _ string, style diagram.Style) ([]byte, error) {
		called <- style
		return nil, errors.New("no renderer in this test")
	}
	t.Cleanup(func() { diagramblock.Draw = old })

	e := NewEditor(Note{Path: "note.md", Title: "Diagrams", Text: "# Diagrams\n\n```mermaid\ngraph TD; A-->B\n```\n"}, nil)
	// The renderer's completion belongs to the window's UI thread; this
	// test only observes that it started.
	e.SetAfter(func(func()) {})
	// The note's diagrams draw once its reader allowed them, which is the
	// question the app puts up; here the answer comes at once.
	e.SetTrustPrompt(func(answer func(bool), _ []string) { answer(true) }, func() {})
	t.Cleanup(e.close)
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		e.View(c)
	}, 900, 600)
	// The first frame asks, and the answer arrives for the next.
	tester.Frame()
	tester.Frame()
	select {
	case <-called:
	case <-time.After(2 * time.Second):
		t.Fatal("the note's visible mermaid block did not render")
	}
}

func TestANoteInTheFolderIsDrawnWithoutAsking(t *testing.T) {
	old := diagramblock.Draw
	drawn := make(chan struct{}, 1)
	diagramblock.Draw = func(_ context.Context, _ diagram.Language, _ string, _ diagram.Style) ([]byte, error) {
		select {
		case drawn <- struct{}{}:
		default:
		}
		return nil, errors.New("no renderer in this test")
	}
	t.Cleanup(func() { diagramblock.Draw = old })

	dir := t.TempDir()
	text := "# Diagrams\n\n```mermaid\ngraph TD; A-->B\n```\n"
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	nb := NewNotebook(workspace.TabID(1), dir, nil)
	// The renderer's answer comes to the window's next frame, as the app
	// takes it, rather than from the goroutine that ran it.
	queued := make(chan func(), 8)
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
	asked := 0
	nb.SetCardTrust(func(e *Editor) {
		e.SetTrustPrompt(func(func(bool), []string) { asked++ }, func() {})
	})
	nb.Append(Note{Path: path, Title: "Diagrams", Text: text})
	e := nb.Editors()[0]
	e.SetAfter(func(fn func()) { queued <- fn })
	t.Cleanup(e.close)

	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		e.View(c)
	}, 900, 600)
	tester.Frame()
	select {
	case <-drawn:
	case <-time.After(2 * time.Second):
		t.Fatal("a note of the folder did not draw")
	}
	drain()
	tester.Frame()
	if asked != 0 {
		t.Fatalf("a note of the folder was asked about (%d times)", asked)
	}
}

func TestATutorialIsAskedAbout(t *testing.T) {
	old := diagramblock.Draw
	diagramblock.Draw = func(_ context.Context, _ diagram.Language, _ string, _ diagram.Style) ([]byte, error) {
		return nil, errors.New("no renderer in this test")
	}
	t.Cleanup(func() { diagramblock.Draw = old })

	// A guide is a note read from the program, not a file in the folder.
	nb := NewNotebook(workspace.TabID(1), t.TempDir(), nil)
	nb.SetReload(func(fn func()) { fn() })
	asked := 0
	nb.SetCardTrust(func(e *Editor) {
		e.SetTrustPrompt(func(answer func(bool), _ []string) { asked++ }, func() {})
	})
	nb.Append(Note{Path: "guide:mermaid-guide.md", Title: "Mermaid guide", Text: "# Guide\n\n```mermaid\ngraph TD; A-->B\n```\n"})
	e := nb.Editors()[0]
	t.Cleanup(e.close)

	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		e.View(c)
	}, 900, 600)
	tester.Frame()
	if asked == 0 {
		t.Fatal("a note from the program drew without asking")
	}
}
