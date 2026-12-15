package editor

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	uieditor "github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"
)

func TestSplitScrollBlockMapping(t *testing.T) {
	sync := splitScroll{blocks: []splitBlock{
		{index: 1, startLine: 0, endLine: 4, measured: false},
		{index: 2, startLine: 5, endLine: 5, top: 32, height: 40, measured: true},
		{index: 3, startLine: 7, endLine: 17, top: 100, height: 500, measured: true},
	}}
	if got, ok := sync.previewAt(12); !ok || math.Abs(got-350) > 0.001 {
		t.Fatalf("middle of a tall block maps to %v, %v; want 350, true", got, ok)
	}
	if got, ok := sync.sourceAt(350); !ok || math.Abs(got-12) > 0.001 {
		t.Fatalf("rendered middle maps to line %v, %v; want 12, true", got, ok)
	}
	if got, ok := sync.sourceAt(0); !ok || got != 0 {
		t.Fatalf("top padding maps to line %v, %v; want 0, true", got, ok)
	}
	if got, ok := sync.sourceAt(1000); !ok || got != 17 {
		t.Fatalf("below the last block maps to line %v, %v; want 17, true", got, ok)
	}
}

func TestSplitScrollParsesOneTallCodeBlock(t *testing.T) {
	text := "```go\n" + strings.Repeat("fmt.Println()\n", 20) + "```\n"
	var sync splitScroll
	sync.prepare(text, parser.Default)
	if len(sync.blocks) != 1 {
		t.Fatalf("code document has %d mapped blocks, want 1", len(sync.blocks))
	}
	sync.blocks[0].top = 32
	sync.blocks[0].height = 600
	sync.blocks[0].measured = true
	line := float64(sync.blocks[0].startLine + 10)
	preview, ok := sync.previewAt(line)
	if !ok || preview <= sync.blocks[0].top || preview >= sync.blocks[0].top+sync.blocks[0].height {
		t.Fatalf("line inside one code block maps to %v, %v", preview, ok)
	}
	roundTrip, ok := sync.sourceAt(preview)
	if !ok || math.Abs(roundTrip-line) > 0.001 {
		t.Fatalf("code block round trip = %v, %v; want %v", roundTrip, ok, line)
	}
}

func TestSplitScrollReconcile(t *testing.T) {
	var sync splitScroll
	toPreview := func(source float64) (float64, bool) { return source * 2, true }
	toSource := func(preview float64) (float64, bool) { return preview / 2, true }
	if _, ok := sync.reconcile(0, 0, toPreview, toSource); ok {
		t.Fatal("initial observation moved a pane")
	}
	assertMove := func(source, preview float64, pane scrollPane, offset float64) {
		t.Helper()
		move, ok := sync.reconcile(source, preview, toPreview, toSource)
		if !ok || move.pane != pane || move.offset != offset {
			t.Fatalf("reconcile(%v, %v) = %+v, %v; want pane %v at %v", source, preview, move, ok, pane, offset)
		}
	}
	assertSettled := func(source, preview float64) {
		t.Helper()
		if move, ok := sync.reconcile(source, preview, toPreview, toSource); ok {
			t.Fatalf("reconcile(%v, %v) unexpectedly moved %+v", source, preview, move)
		}
	}

	assertMove(120, 0, previewPane, 240)
	assertSettled(120, 240) // The programmatic preview move is an echo.
	assertMove(120, 400, sourcePane, 200)
	assertSettled(200, 400) // The programmatic source move is an echo too.
	assertMove(240, 500, previewPane, 480)
	assertSettled(240, 480) // Source wins simultaneous changes.

	assertMove(240, 600, sourcePane, 300)
	// SetScrollY reports its clamped value to the production echo tracker.
	sync.sourceEchoOffset = 220
	assertSettled(220, 600) // A clamped source echo must not scroll preview back.
	for range 10 {
		assertSettled(220, 600)
	}
}

func TestSplitScrollUserScrollOverridesPendingEcho(t *testing.T) {
	var sync splitScroll
	toPreview := func(source float64) (float64, bool) { return source * 2, true }
	toSource := func(preview float64) (float64, bool) { return preview / 2, true }
	sync.reconcile(0, 0, toPreview, toSource)

	move, ok := sync.reconcile(120, 0, toPreview, toSource)
	if !ok || move.pane != previewPane || move.offset != 240 {
		t.Fatalf("source move = %+v, %v", move, ok)
	}
	// Before the expected 240 echo is observed, the user wheels preview to
	// 300. That is a new driving move, not an echo to discard.
	move, ok = sync.reconcile(120, 300, toPreview, toSource)
	if !ok || move.pane != sourcePane || move.offset != 150 {
		t.Fatalf("preview user move during echo = %+v, %v; want source at 150", move, ok)
	}
	if move, ok := sync.reconcile(150, 300, toPreview, toSource); ok {
		t.Fatalf("settled panes moved again: %+v", move)
	}

	move, ok = sync.reconcile(150, 360, toPreview, toSource)
	if !ok || move.pane != sourcePane || move.offset != 180 {
		t.Fatalf("preview move = %+v, %v", move, ok)
	}
	// The inverse race holds too: a newer source wheel supersedes the
	// programmatic source target before its echo arrives.
	move, ok = sync.reconcile(200, 360, toPreview, toSource)
	if !ok || move.pane != previewPane || move.offset != 400 {
		t.Fatalf("source user move during echo = %+v, %v; want preview at 400", move, ok)
	}
	if move, ok := sync.reconcile(200, 400, toPreview, toSource); ok {
		t.Fatalf("final panes oscillated: %+v", move)
	}
}

func TestSplitViewScrollsBothWays(t *testing.T) {
	var source strings.Builder
	for i := range 60 {
		source.WriteString("## Section ")
		source.WriteString(string(rune('A' + i%26)))
		source.WriteString("\n\nA paragraph with enough words to wrap in the preview and give both panes room to scroll.\n\n")
	}
	buf := uieditor.NewBuffer(source.String())
	buf.SetLanguage(uieditor.LanguageNamed("markdown"))
	tab := &Tab{
		mode:  Markdown,
		buf:   buf,
		state: &uieditor.State{Buffer: buf, SoftWrap: true},
		split: true,
	}
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.viewSplit(c)
	}, 1000, 500)
	if tab.previewScroll.MaxY <= 0 {
		t.Fatalf("preview does not scroll: %+v", tab.previewScroll)
	}

	tester.Move(180, 250)
	tester.Scroll(180, 250, 0, 600)
	tester.Frame()
	if tab.state.ScrollY() <= 0 || tab.previewScroll.Y <= 0 {
		t.Fatalf("source wheel did not move preview: source=%v preview=%+v", tab.state.ScrollY(), tab.previewScroll)
	}
	previewAt := tab.previewScroll.Y
	sourceAt := tab.state.ScrollY()
	tester.Frame()
	if tab.previewScroll.Y != previewAt || tab.state.ScrollY() != sourceAt {
		t.Fatalf("source synchronization oscillated: source %v→%v, preview %v→%v", sourceAt, tab.state.ScrollY(), previewAt, tab.previewScroll.Y)
	}

	tester.Move(800, 250)
	tester.Scroll(800, 250, 0, 500)
	tester.Frame()
	if tab.previewScroll.Y <= previewAt || tab.state.ScrollY() <= sourceAt {
		t.Fatalf("preview wheel did not move source: source %v→%v, preview %v→%v", sourceAt, tab.state.ScrollY(), previewAt, tab.previewScroll.Y)
	}
	previewAt = tab.previewScroll.Y
	sourceAt = tab.state.ScrollY()
	for range 5 {
		tester.Frame()
		if tab.previewScroll.Y != previewAt || tab.state.ScrollY() != sourceAt {
			t.Fatalf("preview synchronization oscillated: source %v→%v, preview %v→%v", sourceAt, tab.state.ScrollY(), previewAt, tab.previewScroll.Y)
		}
	}
}

func TestSplitViewSyncsMeasuredBlocks(t *testing.T) {
	var source strings.Builder
	for i := 0; i < 10; i++ {
		fmt.Fprintf(&source, "## Section %d\n\nParagraph %d with enough words to wrap onto several lines in a narrow preview pane and give the block a height that is not just a single source line.\n\n", i, i)
		if i%2 == 0 {
			fmt.Fprintf(&source, "```go\nfunc f%d() {\n\tprintln(%q)\n}\n```\n\n", i, fmt.Sprint(i))
		}
	}
	text := source.String()
	buf := uieditor.NewBuffer(text)
	buf.SetLanguage(uieditor.LanguageNamed("markdown"))
	tab := &Tab{
		mode:  Markdown,
		buf:   buf,
		state: &uieditor.State{Buffer: buf, SoftWrap: true},
		split: true,
	}
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.viewSplit(c)
	}, 1000, 500)
	for range 4 {
		tester.Frame()
	}
	measured := 0
	for _, block := range tab.splitSync.blocks {
		if block.measured && block.height > 0 {
			measured++
		}
	}
	if measured == 0 || measured != len(tab.splitSync.blocks) {
		t.Fatalf("measured blocks = %d of %d: %+v", measured, len(tab.splitSync.blocks), tab.splitSync.blocks)
	}

	// Scrolling the source to a heading puts that heading's block at the
	// top of the preview rather than following document fractions.
	const marker = "## Section 4"
	at := strings.Index(text, marker)
	if at < 0 {
		t.Fatal("test source lacks the target heading")
	}
	line := float64(strings.Count(text[:at], "\n"))
	tab.state.SetScrollY(float64(tab.state.LineTop(int(line))))
	tester.Frame()
	want, ok := tab.splitSync.previewAt(line)
	if !ok {
		t.Fatal("previewAt has no measured block for the heading")
	}
	want = math.Min(want, float64(tab.previewScroll.MaxY))
	if got := float64(tab.previewScroll.Y); math.Abs(got-want) > 1 {
		t.Fatalf("source scroll put preview at %.1f, want block top %.1f", got, want)
	}

	// Let the echo settle, then scroll the preview to another block and
	// confirm the source follows to that block's first line.
	tester.Frame()
	var target splitBlock
	for _, block := range tab.splitSync.blocks {
		if block.startLine > int(line)+10 && block.top < float64(tab.previewScroll.MaxY)-40 {
			target = block
			break
		}
	}
	if !target.measured {
		t.Fatal("no measured block below the target heading")
	}
	tab.previewScroll.Y = float32(target.top)
	tester.Frame()
	wantSource := float64(tab.state.LineTop(target.startLine))
	if got := tab.state.ScrollY(); math.Abs(got-wantSource) > 2 {
		t.Fatalf("preview scroll put source at %.1f, want heading line top %.1f", got, wantSource)
	}
}

func TestSplitScrollMapsGapsAndWrappedBlocks(t *testing.T) {
	s := &splitScroll{blocks: []splitBlock{
		{index: 1, startLine: 0, endLine: 0, top: 0, height: 40, measured: true},
		{index: 2, startLine: 2, endLine: 4, top: 40, height: 60, measured: true},
	}}
	// Start maps to zero, a single-line block spans its height, and the
	// gap before the next block reaches that block's top continuously.
	if got, _ := s.previewAt(0); got != 0 {
		t.Errorf("line 0 maps to %v, want 0", got)
	}
	if got, _ := s.previewAt(0.5); got != 20 {
		t.Errorf("halfway through a wrapped single line maps to %v, want 20", got)
	}
	if got, _ := s.previewAt(1); got != 40 {
		t.Errorf("end of first block maps to %v, want 40", got)
	}
	if got, _ := s.previewAt(3); got != 70 {
		t.Errorf("middle of multi-line block maps to %v, want 70", got)
	}
	if line, ok := s.sourceAt(20); !ok || math.Abs(line-0.5) > 0.001 {
		t.Errorf("offset 20 maps to line %v, want 0.5", line)
	}
	if line, ok := s.sourceAt(70); !ok || math.Abs(line-3) > 0.001 {
		t.Errorf("offset 70 maps to line %v, want 3", line)
	}
}

func TestSplitViewRealignsAfterPreviewGeometryChanges(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 12; i++ {
		fmt.Fprintf(&b, "## Section %d\n\nShort paragraph %d about sync layouts.\n\n", i, i)
	}
	text := b.String()
	buf := uieditor.NewBuffer(text)
	buf.SetLanguage(uieditor.LanguageNamed("markdown"))
	tab := &Tab{
		mode:  Markdown,
		buf:   buf,
		state: &uieditor.State{Buffer: buf, SoftWrap: true},
		split: true,
	}
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.viewSplit(c)
	}, 1000, 500)
	for range 4 {
		tester.Frame()
	}
	line := strings.Index(text, "Short paragraph 7")
	if line < 0 {
		t.Fatal("test source lacks the target paragraph")
	}
	lineNo := strings.Count(text[:line], "\n")
	tab.state.SetScrollY(float64(tab.state.LineTop(lineNo)))
	for range 2 {
		tester.Frame()
	}
	before := tab.previewScroll.Y

	// Narrowing the window changes how the preview wraps its paragraphs,
	// so blocks below the heading move even though the source was not
	// scrolled. The preview must follow the source line again.
	tester.SetSize(600, 500)
	for range 4 {
		tester.Frame()
	}
	sourceLine := tab.sourceLine(tab.state.ScrollY())
	want, ok := tab.splitSync.previewAt(sourceLine)
	if !ok {
		t.Fatal("no measured mapping after resize")
	}
	want = math.Min(want, float64(tab.previewScroll.MaxY))
	if got := float64(tab.previewScroll.Y); math.Abs(got-want) > 2 {
		t.Fatalf("preview after resize = %.1f, want %.1f (before %.1f)", got, want, before)
	}
}
