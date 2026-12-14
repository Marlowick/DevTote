package diagramblock

import (
	"context"
	"testing"
	"time"

	"github.com/Marlowick/DevTote/internal/core/diagram"
)

func TestDiagramRunStartsTheRenderer(t *testing.T) {
	old := diagram.Commands[diagram.Mermaid]
	diagram.Commands[diagram.Mermaid] = "program-that-must-not-start"
	t.Cleanup(func() { diagram.Commands[diagram.Mermaid] = old })

	var blocks Blocks
	// The note was allowed: a renderer runs only for a document whose
	// reader said its diagrams may be drawn.
	blocks.Trust(true)
	d := blocks.block(diagram.Mermaid, "graph TD; A-->B")
	if d.approved || d.drawing || len(d.results) != 0 {
		t.Fatalf("merely caching a block started rendering: %+v", d)
	}

	finished := make(chan struct{})
	blocks.run(context.Background(), diagramKey(d.lang, d.source), d, diagram.Style{}, func(fn func()) {
		fn()
		close(finished)
	})
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("explicit renderer did not finish")
	}
	if !d.approved || d.result(diagram.Style{}).err == nil {
		t.Fatalf("explicit run did not report the missing renderer: %+v", d)
	}
}
func TestDiagramCacheIsBounded(t *testing.T) {
	var blocks Blocks
	for i := 0; i < maxDiagramCache+5; i++ {
		blocks.block(diagram.Mermaid, string(rune('a'+i)))
	}
	if got := len(blocks.entries); got != maxDiagramCache {
		t.Fatalf("cache entries = %d, want %d", got, maxDiagramCache)
	}
	if _, ok := blocks.entries[diagramKey(diagram.Mermaid, "a")]; ok {
		t.Fatal("least recently used entry was not evicted")
	}
}
func TestDiagramEvictionCancelsActiveWorkAndSourceNeedsNewApproval(t *testing.T) {
	var blocks Blocks
	first := blocks.block(diagram.Mermaid, "first")
	ctx, cancel := context.WithCancel(context.Background())
	first.cancel = cancel
	first.drawing = true
	first.approved = true
	for i := 0; i < maxDiagramCache; i++ {
		blocks.block(diagram.Mermaid, string(rune('a'+i)))
	}
	select {
	case <-ctx.Done():
	default:
		t.Fatal("evicting active rendering did not cancel it")
	}
	if _, ok := blocks.entries[diagramKey(diagram.Mermaid, "first")]; ok {
		t.Fatal("active least-recently-used entry was not evicted")
	}
	if edited := blocks.block(diagram.Mermaid, "edited"); edited.approved || edited.drawing {
		t.Fatal("new source inherited rendering approval")
	}
}
func TestDiagramCompletionAfterEvictionIsIgnored(t *testing.T) {
	old := diagram.Commands[diagram.Mermaid]
	diagram.Commands[diagram.Mermaid] = "program-that-must-not-start"
	t.Cleanup(func() { diagram.Commands[diagram.Mermaid] = old })

	var blocks Blocks
	d := blocks.block(diagram.Mermaid, "source")
	k := diagramKey(d.lang, d.source)
	queued := make(chan func(), 1)
	blocks.Trust(true)
	blocks.run(context.Background(), k, d, diagram.Style{}, func(fn func()) { queued <- fn })
	var apply func()
	select {
	case apply = <-queued:
	case <-time.After(2 * time.Second):
		t.Fatal("renderer completion was not dispatched")
	}
	delete(blocks.entries, k)
	apply()
	result := d.result(diagram.Style{})
	if result.data != nil || result.err != nil || !d.drawing {
		t.Fatal("an evicted diagram applied its late result")
	}
}
func TestDiagramStyleCacheKeepsSourceApproval(t *testing.T) {
	old := Draw
	Draw = func(_ context.Context, _ diagram.Language, _ string, style diagram.Style) ([]byte, error) {
		return []byte(style.Theme), nil
	}
	t.Cleanup(func() { Draw = old })

	light := diagram.Style{Theme: "neutral", Background: "#ffffff", PlantUSVG: true}
	dark := diagram.Style{Theme: "dark", Background: "#202020", PlantUSVG: true}
	var blocks Blocks
	// The note was allowed: a renderer runs only for a document whose
	// reader said its diagrams may be drawn.
	blocks.Trust(true)
	d := blocks.block(diagram.Mermaid, "graph TD; A-->B")
	if d.needsRender(light) {
		t.Fatal("an unapproved diagram would render automatically")
	}
	runTestDiagram(t, &blocks, d, light, nil)
	if d.needsRender(light) || !d.needsRender(dark) {
		t.Fatal("completed light render did not make exactly the dark render necessary")
	}
	runTestDiagram(t, &blocks, d, dark, nil)
	if d.needsRender(light) || d.needsRender(dark) {
		t.Fatal("a cached appearance was asked to render again")
	}
	if got := string(d.result(light).data); got != "neutral" {
		t.Fatalf("cached light render = %q", got)
	}
	if got := string(d.result(dark).data); got != "dark" {
		t.Fatalf("cached dark render = %q", got)
	}
	if edited := blocks.block(diagram.Mermaid, "graph TD; A-->C"); edited.approved || edited.needsRender(dark) {
		t.Fatal("edited source inherited the old source's approval")
	}
}
func TestDiagramStyleChangeCancelsObsoleteRun(t *testing.T) {
	old := Draw
	started := make(chan struct{})
	Draw = func(ctx context.Context, _ diagram.Language, _ string, style diagram.Style) ([]byte, error) {
		if style.Theme == "neutral" {
			close(started)
			<-ctx.Done()
			return nil, ctx.Err()
		}
		return []byte(style.Theme), nil
	}
	t.Cleanup(func() { Draw = old })

	light := diagram.Style{Theme: "neutral"}
	dark := diagram.Style{Theme: "dark"}
	var blocks Blocks
	// The note was allowed: a renderer runs only for a document whose
	// reader said its diagrams may be drawn.
	blocks.Trust(true)
	d := blocks.block(diagram.Mermaid, "graph TD; A-->B")
	queued := make(chan func(), 1)
	blocks.Trust(true)
	blocks.run(context.Background(), diagramKey(d.lang, d.source), d, light, func(fn func()) { queued <- fn })
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("light renderer did not start")
	}
	runTestDiagram(t, &blocks, d, dark, nil)
	select {
	case applyLight := <-queued:
		applyLight()
	case <-time.After(2 * time.Second):
		t.Fatal("canceled light renderer did not finish")
	}
	if d.drawing || d.style != dark || string(d.result(dark).data) != "dark" {
		t.Fatalf("obsolete light completion replaced dark state: %+v", d)
	}
	if !d.needsRender(light) {
		t.Fatal("returning to the canceled appearance did not request a fresh render")
	}
}
func runTestDiagram(t *testing.T, blocks *Blocks, d *diagramBlock, style diagram.Style, reload func(func())) {
	t.Helper()
	if reload == nil {
		reload = func(fn func()) { fn() }
	}
	finished := make(chan struct{})
	blocks.Trust(true)
	blocks.run(context.Background(), diagramKey(d.lang, d.source), d, style, func(fn func()) {
		reload(fn)
		close(finished)
	})
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("diagram renderer did not finish")
	}
}
