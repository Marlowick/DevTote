package diagramblock

import (
	"context"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/Marlowick/DevTote/internal/core/diagram"
	"github.com/Marlowick/DevTote/internal/l10n"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
)

const maxDiagramCache = 16

// drawDiagram is the bounded external renderer. Tests replace it to observe
// approval and theme changes without starting a program.
var Draw = diagram.DrawStyled

// diagramBlock is one rendering of a fenced diagram. It is started when the
// block scrolls into view, not when the document opens.
type diagramBlock struct {
	lang   diagram.Language
	source string

	approved   bool
	results    map[diagram.Style]*diagramResult
	drawing    bool
	style      diagram.Style
	cancel     context.CancelFunc
	generation uint64
}

// diagramResult is one source rendered in one appearance. Keeping both
// appearances makes a light/dark round trip a cache lookup, not two more
// external processes. Approval belongs to diagramBlock, not to a style.
type diagramResult struct {
	data      []byte
	err       error
	attempted bool
	image     ui.ImageSource
	from      []byte
}

func (d *diagramBlock) result(style diagram.Style) *diagramResult {
	if d.results == nil {
		d.results = make(map[diagram.Style]*diagramResult)
	}
	result := d.results[style]
	if result == nil {
		result = &diagramResult{}
		d.results[style] = result
	}
	return result
}

// Blocks is a small, document-owned LRU. Both source and rendered bytes are
// bounded by core/diagram; bounding entry count prevents a long-lived tab from
// retaining every historical diagram edit.
type Blocks struct {
	entries map[string]*diagramBlock
	order   []string
	// ctx is the lifetime of the owner, and reload asks its window for a
	// frame when a renderer finishes.
	ctx    context.Context
	reload func(func())
}

// New returns a cache owned by ctx. reload asks the owner's window to draw
// again when a renderer finishes; nil runs the callback directly.
func New(ctx context.Context, reload func(func())) *Blocks {
	if ctx == nil {
		ctx = context.Background()
	}
	if reload == nil {
		reload = func(fn func()) { fn() }
	}
	return &Blocks{ctx: ctx, reload: reload}
}

func diagramKey(lang diagram.Language, source string) string {
	return string(lang) + "\x00" + source
}

// block returns the cached state without starting any external process.
func (b *Blocks) block(lang diagram.Language, source string) *diagramBlock {
	if b.entries == nil {
		b.entries = make(map[string]*diagramBlock)
	}
	k := diagramKey(lang, source)
	if d, ok := b.entries[k]; ok {
		b.touch(k)
		return d
	}
	d := &diagramBlock{lang: lang, source: source}
	b.entries[k] = d
	b.order = append(b.order, k)
	b.evict()
	return d
}

func (b *Blocks) touch(k string) {
	for i, candidate := range b.order {
		if candidate != k {
			continue
		}
		copy(b.order[i:], b.order[i+1:])
		b.order[len(b.order)-1] = k
		return
	}
}

func (b *Blocks) evict() {
	for len(b.entries) > maxDiagramCache && len(b.order) > 0 {
		k := b.order[0]
		b.order = b.order[1:]
		if d := b.entries[k]; d != nil && d.cancel != nil {
			d.cancel()
		}
		delete(b.entries, k)
	}
}

func (b *Blocks) Close() {
	for _, d := range b.entries {
		if d.cancel != nil {
			d.cancel()
		}
	}
	b.entries = nil
	b.order = nil
}

// run starts one source's renderer. A style change
// cancels the obsolete appearance; its late completion cannot overwrite the
// newer one. The source key still guards against rendering an edited block.
func (b *Blocks) run(ctx context.Context, k string, d *diagramBlock, style diagram.Style, reload func(func())) {
	if d.drawing && d.style == style {
		return
	}
	if d.drawing {
		// A canceled appearance may be selected again before its completion
		// arrives, so leave it eligible for a fresh run.
		d.result(d.style).attempted = false
		d.cancel()
	}
	d.generation++
	generation := d.generation
	d.approved = true
	d.drawing = true
	d.style = style
	result := d.result(style)
	result.attempted = true
	result.err = nil
	runCtx, cancel := context.WithCancel(ctx)
	d.cancel = cancel
	go func() {
		data, err := Draw(runCtx, d.lang, d.source, style)
		reload(func() {
			// An LRU eviction or a newer appearance makes this completion obsolete.
			if b.entries[k] != d || d.generation != generation {
				return
			}
			result.data, result.err, d.drawing = data, err, false
			d.cancel = nil
			cancel()
		})
	}()
}

func (d *diagramBlock) needsRender(style diagram.Style) bool {
	return d.approved && !d.result(style).attempted && (!d.drawing || d.style != style)
}

// view builds the source, progress, diagnostic, or rendered picture. A
// source is drawn when the block is in view, including when its appearance
// changes.
func (d *diagramBlock) view(c *ui.Context, block *markdown.CodeBlockView, style diagram.Style, run func()) {
	t := c.Theme()
	result := d.result(style)
	if d.needsRender(style) {
		run()
	}
	if !d.approved || d.needsRender(style) {
		// Out of view, or waiting for the next style: the source is the
		// block's own content, and the same height it had before.
		markdown.DefaultCodeBlock(c, block)
		return
	}
	switch {
	case d.drawing && d.style == style:
		ui.Row(c.Key("drawing")).Shrink(0).Padding(8, 10).Gap(8).
			AlignItems(ui.Center).Children(func() {
			ui.Spinner(c.Key("spinner")).Label(l10n.Tf("diagram.drawing", map[string]any{"language": d.lang}))
			ui.Text(c, l10n.Tf("diagram.drawing", map[string]any{"language": d.lang})).FontSize(11).TextColor(t.TextMuted)
		})
	case result.err != nil:
		ui.Column(c.Key("error")).Shrink(0).Padding(6, 10).Gap(6).Children(func() {
			ui.Text(c, result.err.Error()).FontSize(11).TextColor(t.TextMuted).Wrap()
			button := ui.Button(c.Key("retry"), l10n.T("command.run.title"))
			if button.Clicked() {
				run()
			}
		})
	default:
		src := result.decoded()
		if src == nil {
			ui.Text(c, l10n.Tf("picture.decodeFailed", map[string]any{"error": "invalid image"})).FontSize(11).TextColor(t.TextMuted)
			return
		}
		ui.Row(c.Key("picture")).Shrink(0).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			w, h := ui.ImageSize(src)
			// Mermaid draws at twice its logical size for sharpness; show
			// it at the logical size, and cap both diagrams so a small one
			// never takes more room than it is worth.
			if d.lang == diagram.Mermaid {
				w, h = w/2, h/2
			}
			const (
				maxWidth  = float32(720)
				maxHeight = float32(420)
			)
			if w > 0 && h > 0 {
				scale := min(1, maxWidth/w, maxHeight/h)
				img := ui.Image(c.Key("img"), src).Width(w * scale).Height(h * scale).
					MaxWidthPercent(100).Fit(ui.ScaleDown)
				img.AspectRatio(w / h)
			} else {
				ui.Image(c.Key("img"), src).MaxWidthPercent(100).Fit(ui.ScaleDown)
			}
		})
	}
}

// The largest a diagram shows at, in DIPs; a taller or wider one is scaled
// down, so a small note keeps its screen.
const (
	maxDiagramWidth  = float32(720)
	maxDiagramHeight = float32(420)
)

// displaySize returns the size a diagram shows at. Mermaid draws at twice
// its logical size for sharpness, so it shows at half of that; both kinds
// are capped so a small diagram does not take a page.
func displaySize(lang diagram.Language, src ui.ImageSource) (w, h float32) {
	w, h = ui.ImageSize(src)
	if lang == diagram.Mermaid {
		w, h = w/2, h/2
	}
	if w > 0 && h > 0 {
		scale := min(1, maxDiagramWidth/w, maxDiagramHeight/h)
		w, h = w*scale, h*scale
	}
	return w, h
}

// decoded returns the picture as an image, decoded once per immutable result.
func (r *diagramResult) decoded() ui.ImageSource {
	if r.image != nil && sameBytes(r.from, r.data) {
		return r.image
	}
	src, err := ui.DecodeImage(r.data)
	if err != nil {
		return nil
	}
	r.image, r.from = src, r.data
	return src
}

func sameBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Builder returns a Markdown code block builder for a language. A closed
// fence renders when it scrolls into view; an open fence remains ordinary
// source.
func (b *Blocks) Builder(lang diagram.Language) func(c *ui.Context, source *markdown.CodeBlockView) {
	return func(c *ui.Context, source *markdown.CodeBlockView) {
		if source.Open {
			markdown.DefaultCodeBlock(c, source)
			return
		}
		text := source.Code()
		k := diagramKey(lang, text)
		d := b.block(lang, text)
		box := ui.Column(c.Key("diagram-" + strconv.Itoa(source.Index)))
		box.Children(func() {
			style := uitheme.DiagramStyle(c.Theme(), lang)
			run := func() { b.run(b.ctx, k, d, style, b.reload) }
			// The block is drawn when the reader scrolls it into view, not
			// when the document opens: a note with twenty diagrams starts
			// no renderer until one is looked at.
			if box.InViewMargin(200) && (!d.approved || d.needsRender(style)) {
				run()
			}
			d.view(c, source, style, run)
		})
	}
}
