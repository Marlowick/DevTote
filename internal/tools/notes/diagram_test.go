package notes

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/diagram"
	"github.com/Marlowick/DevTote/internal/tools/diagramblock"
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
	t.Cleanup(e.close)
	ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		e.View(c)
	}, 900, 600)
	select {
	case <-called:
	case <-time.After(2 * time.Second):
		t.Fatal("the note's visible mermaid block did not render")
	}
}
