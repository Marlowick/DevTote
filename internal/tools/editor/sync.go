package editor

import (
	"math"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// splitScroll maps the two panes by document position. The parser supplies
// source lines, and a rendered block can carry its measured place; when no
// block is measured, the panes follow their fraction of the document.
type splitScroll struct {
	text   string
	blocks []splitBlock

	ready                               bool
	lastSource, lastPreview             float64
	echoSource, echoPreview             bool
	sourceEchoOffset, previewEchoOffset float64

	// The preview measurements are read one frame behind the layout, from
	// zero-size markers placed at each top-level block. frameTop and
	// frameScroll are the viewport top and scroll offset that laid those
	// markers out; frameBottom is the content's end in content coordinates.
	measuring   bool
	frameTop    float64
	frameScroll float64
	frameBottom float64
	lastScroll  float64
	tops        map[int]float64
}

type splitBlock struct {
	index              int
	startLine, endLine int
	top, height        float64
	measured           bool
}

type scrollPane uint8

const (
	sourcePane scrollPane = iota
	previewPane
)

type scrollMove struct {
	pane   scrollPane
	offset float64
}

// prepare reads top-level blocks when the text changes. Hidden front matter
// and footnote definitions have no layout of their own and are skipped by the
// measured-block mapping rather than treated as rendered paragraphs.
func (s *splitScroll) prepare(text string, extensions parser.Extensions) {
	if text == s.text {
		return
	}
	if extensions == 0 {
		extensions = parser.Default
	}
	d := parser.New(extensions)
	d.Set(text)
	src := d.Source()
	s.text = text
	s.blocks = nil
	for i := 1; i < d.Len(); i++ {
		b := d.Block(i)
		if b.Parent != 0 || b.Kind == parser.FootnoteDefinition || b.Start < 0 || b.Start > len(src) {
			continue
		}
		end := max(b.Start, min(b.End, len(src)))
		block := splitBlock{
			index:     i,
			startLine: strings.Count(src[:b.Start], "\n"),
			endLine:   strings.Count(src[:end], "\n"),
		}
		s.blocks = append(s.blocks, block)
	}
}

// beginFrame prepares a measurement pass for the preview laid out in the
// previous frame. viewport is the scroll container's bounds from that frame,
// scroll is the offset its markers were laid out with, and contentBottom is
// the scrollable content's end.
func (s *splitScroll) beginFrame(viewportTop, viewportHeight, scroll, maxY float64) {
	s.measuring = viewportHeight > 0 && len(s.blocks) > 0
	if !s.measuring {
		return
	}
	s.frameTop = viewportTop
	s.frameScroll = scroll
	s.frameBottom = maxY + viewportHeight
	if s.tops == nil {
		s.tops = make(map[int]float64, len(s.blocks))
	} else {
		clear(s.tops)
	}
}

// observe records the window position of the marker of top-level block i.
func (s *splitScroll) observe(index int, markerTop float64) {
	if !s.measuring {
		return
	}
	s.tops[index] = markerTop - s.frameTop + s.frameScroll
}

// finishFrame turns the marker positions of this pass into block tops and
// heights. A block's height runs to the next measured block, or to the end
// of the content for the last one. It reports whether any block moved or
// changed height, which means the preview geometry changed after an image or
// diagram loaded or the pane was resized.
func (s *splitScroll) finishFrame() bool {
	if !s.measuring {
		return false
	}
	var measured []*splitBlock
	oldTop := make(map[int]float64, len(s.blocks))
	oldHeight := make(map[int]float64, len(s.blocks))
	oldMeasured := make(map[int]bool, len(s.blocks))
	for i := range s.blocks {
		block := &s.blocks[i]
		oldTop[block.index], oldHeight[block.index], oldMeasured[block.index] = block.top, block.height, block.measured
		if top, ok := s.tops[block.index]; ok {
			block.top = top
			block.measured = true
			measured = append(measured, block)
		} else {
			block.measured = false
		}
	}
	// Content coordinates start at the first block rather than at the
	// scroll content's top padding, so scrolling from the very top maps to
	// offset zero instead of jumping by the padding on the first wheel step.
	if len(measured) > 0 {
		origin := measured[0].top
		for _, block := range measured {
			block.top -= origin
		}
		s.frameBottom -= origin
	}
	for i, block := range measured {
		var next float64
		if i+1 < len(measured) {
			next = measured[i+1].top
		} else {
			next = s.frameBottom
		}
		block.height = max(0, next-block.top)
	}
	for _, block := range s.blocks {
		if block.measured != oldMeasured[block.index] ||
			math.Abs(block.top-oldTop[block.index]) > 0.5 ||
			math.Abs(block.height-oldHeight[block.index]) > 0.5 {
			return true
		}
	}
	return false
}

// reconcile chooses one driving pane. Source wins simultaneous changes, which
// makes editing and an accidental preview wheel in the same frame deterministic.
// A programmatic move is consumed as an echo only at its expected offset.
// A different offset is a newer user move, which takes over instead of being
// swallowed. The source echo is recorded after the editor clamps its target.
func (s *splitScroll) reconcile(
	source, preview float64,
	toPreview, toSource func(float64) (float64, bool),
) (scrollMove, bool) {
	if !s.ready {
		s.ready = true
		s.lastSource, s.lastPreview = source, preview
		return scrollMove{}, false
	}
	sourceChanged := math.Abs(source-s.lastSource) > 0.5
	previewChanged := math.Abs(preview-s.lastPreview) > 0.5
	if s.echoSource {
		s.echoSource = false
		if math.Abs(source-s.sourceEchoOffset) <= 0.5 {
			s.lastSource = source
			sourceChanged = false
		}
	}
	if s.echoPreview {
		s.echoPreview = false
		if math.Abs(preview-s.previewEchoOffset) <= 0.5 {
			s.lastPreview = preview
			previewChanged = false
		}
	}
	if !sourceChanged && !previewChanged {
		return scrollMove{}, false
	}

	if sourceChanged {
		s.lastSource = source
		offset, ok := toPreview(source)
		if !ok {
			return scrollMove{}, false
		}
		s.echoPreview = true
		s.previewEchoOffset = offset
		return scrollMove{pane: previewPane, offset: offset}, true
	}
	s.lastPreview = preview
	offset, ok := toSource(preview)
	if !ok {
		return scrollMove{}, false
	}
	s.echoSource = true
	s.sourceEchoOffset = offset
	return scrollMove{pane: sourcePane, offset: offset}, true
}

// previewAt maps a fractional source line into a rendered content offset.
// Interpolation matters for one tall paragraph, list, table or fenced block:
// aligning only block starts would leave most of such a document unsynchronized.
func (s *splitScroll) previewAt(line float64) (float64, bool) {
	measured := make([]*splitBlock, 0, len(s.blocks))
	for i := range s.blocks {
		if s.blocks[i].measured {
			measured = append(measured, &s.blocks[i])
		}
	}
	if len(measured) == 0 {
		return 0, false
	}
	if line <= float64(measured[0].startLine) {
		return measured[0].top, true
	}
	for i, block := range measured {
		start := float64(block.startLine)
		end := blockEndLine(block)
		nextStart := math.Inf(1)
		if i+1 < len(measured) {
			nextStart = float64(measured[i+1].startLine)
		}
		if line < start {
			return block.top, true
		}
		if line <= end || line < nextStart {
			ratio := clamp((line-start)/(end-start), 0, 1)
			return block.top + ratio*block.height, true
		}
	}
	last := measured[len(measured)-1]
	return last.top + last.height, true
}

// blockEndLine returns where a block's source span ends for interpolation.
// A single-line block covers one source line, even when its rendered form
// wraps onto several rows or is a tall code fence.
func blockEndLine(block *splitBlock) float64 {
	if block.endLine > block.startLine {
		return float64(block.endLine)
	}
	return float64(block.startLine) + 1
}

// sourceAt maps a rendered content offset back to a fractional source line.
func (s *splitScroll) sourceAt(offset float64) (float64, bool) {
	var at *splitBlock
	found := false
	for i := range s.blocks {
		block := &s.blocks[i]
		if !block.measured {
			continue
		}
		found = true
		if at == nil && offset < block.top {
			// Before the first block, including the content padding above
			// it: the start of the document.
			return 0, true
		}
		if block.top > offset {
			break
		}
		at = block
	}
	if !found {
		return 0, false
	}
	if at == nil {
		return 0, true
	}
	ratio := 0.0
	if at.height > 0 {
		ratio = clamp((offset-at.top)/at.height, 0, 1)
	}
	return float64(at.startLine) + ratio*(blockEndLine(at)-float64(at.startLine)), true
}

func (t *Tab) syncSplitScroll() {
	lines := max(t.state.Buffer.LineCount(), 1)
	sourceMax := max(0, t.state.LineTop(lines)-t.state.ViewportHeight())
	previewMax := float64(t.previewScroll.MaxY)
	move, ok := t.splitSync.reconcile(
		t.state.ScrollY(),
		float64(t.previewScroll.Y),
		func(source float64) (float64, bool) {
			line := t.sourceLine(source)
			if offset, ok := t.splitSync.previewAt(line); ok {
				return clamp(offset, 0, previewMax), true
			}
			// The rendering has no measured blocks yet: keep the panes
			// together by their fraction of the document until it has.
			frac := 0.0
			if lines > 1 {
				frac = clamp(line/float64(lines-1), 0, 1)
			}
			return frac * previewMax, true
		},
		func(preview float64) (float64, bool) {
			if line, ok := t.splitSync.sourceAt(preview); ok {
				return t.sourceOffset(line), true
			}
			frac := 0.0
			if previewMax > 0 {
				frac = clamp(preview/previewMax, 0, 1)
			}
			return frac * sourceMax, true
		},
	)
	if !ok {
		return
	}
	if move.pane == previewPane {
		t.previewScroll.Y = float32(move.offset)
		return
	}
	t.state.SetScrollY(move.offset)
	// SetScrollY clamps immediately. Recording the actual offset keeps a
	// short editor from mistaking its own clamped echo for a user scroll.
	t.splitSync.sourceEchoOffset = t.state.ScrollY()
}

// syncPreviewFromSource realigns the preview to the source after its block
// geometry changed on its own — an image or diagram loading, or a resize —
// without waiting for the user to scroll again. Source is the stable anchor
// because a preview scroll has already moved the source to its document line.
func (t *Tab) syncPreviewFromSource() {
	line := t.sourceLine(t.state.ScrollY())
	offset, ok := t.splitSync.previewAt(line)
	if !ok {
		return
	}
	target := clamp(offset, 0, float64(t.previewScroll.MaxY))
	t.previewScroll.Y = float32(target)
	t.splitSync.lastSource = t.state.ScrollY()
	t.splitSync.lastPreview = target
	t.splitSync.echoPreview = false
	t.splitSync.echoSource = false
}

// sourceLine returns the visual line at an editor offset, including a
// fraction within a soft-wrapped line so small wheel moves are not lost.
func (t *Tab) sourceLine(offset float64) float64 {
	lines := t.buf.LineCount()
	if lines <= 1 {
		return 0
	}
	line := sort.Search(lines, func(i int) bool {
		return t.state.LineTop(i+1) > offset
	})
	line = min(line, lines-1)
	top := t.state.LineTop(line)
	next := t.state.LineTop(line + 1)
	if next <= top {
		return float64(line)
	}
	return float64(line) + clamp((offset-top)/(next-top), 0, 1)
}

func (t *Tab) sourceOffset(line float64) float64 {
	lines := t.buf.LineCount()
	if lines <= 1 {
		return 0
	}
	whole := int(math.Floor(line))
	whole = max(0, min(whole, lines-1))
	fraction := clamp(line-float64(whole), 0, 1)
	top := t.state.LineTop(whole)
	return top + fraction*(t.state.LineTop(whole+1)-top)
}

func clamp(value, low, high float64) float64 {
	return max(low, min(value, high))
}
