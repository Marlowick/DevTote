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
	var first, at *splitBlock
	for i := range s.blocks {
		block := &s.blocks[i]
		if !block.measured {
			continue
		}
		if first == nil {
			first = block
		}
		if float64(block.startLine) > line {
			break
		}
		at = block
	}
	if at == nil {
		at = first
	}
	if at == nil {
		return 0, false
	}
	ratio := 0.0
	if at.endLine > at.startLine {
		ratio = clamp((line-float64(at.startLine))/float64(at.endLine-at.startLine), 0, 1)
	}
	return at.top + ratio*at.height, true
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
		if block.top > offset {
			break
		}
		at = block
	}
	if !found {
		return 0, false
	}
	if at == nil {
		// Padding and any hidden source before the first visible block are
		// the start of the document, not a reason to jump to its first heading.
		return 0, true
	}
	ratio := clamp((offset-at.top)/at.height, 0, 1)
	return float64(at.startLine) + ratio*float64(at.endLine-at.startLine), true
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
