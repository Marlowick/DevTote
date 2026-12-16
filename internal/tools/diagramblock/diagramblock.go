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
//
// Nothing is drawn until the document is trusted: a fenced diagram runs a
// program on a computer, on text that may have been sent by someone else, so
// the person who opened the note says once whether these diagrams may draw.
// Trust belongs to the document (the Blocks of one tab), not to a block or an
// appearance, and a block that changes — because the note was edited, or
// because a renderer failed — is not drawn again without a fresh answer.
//
// A document read from the notes folder is trusted as it opens: those are the
// person's own words, written and kept here, and being asked about each of
// them as it is opened would be a question about their own work. A note from
// anywhere else — a file opened by name, a draft, a tutorial read from the
// program — is asked about.
type Blocks struct {
	entries map[string]*diagramBlock
	order   []string
	// ctx is the lifetime of the owner, and reload asks its window for a
	// frame when a renderer finishes.
	ctx    context.Context
	reload func(func())
	// trusted is the person's answer for this document, and settled says
	// one was given: a document asks once, not once per diagram. own says
	// the document is the person's own, read from their notes folder, and
	// needs no answer at all.
	trusted bool
	settled bool
	own     bool
	// trustPrompt is asked to show the question for this document, and is
	// given the answer. The editor supplies it; without one nothing draws.
	trustPrompt func(ask func(trusted bool))
	// trustedChanged is called when the answer changes what is drawn, so
	// that the document is laid out again.
	trustedChanged func()
	// askedLang is the diagram language the question names, so that it says
	// what would run rather than "a diagram".
	askedLang diagram.Language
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

// SetTrustPrompt gives the blocks the way to ask whether this document's
// diagrams may be drawn, and the way to say that the answer changed.
func (b *Blocks) SetTrustPrompt(prompt func(ask func(trusted bool)), changed func()) {
	b.trustPrompt = prompt
	b.trustedChanged = changed
}

// Trusted reports whether this document's diagrams may be drawn.
func (b *Blocks) Trusted() bool { return b.trusted }

// Trust records the answer for this document.
func (b *Blocks) Trust(yes bool) {
	b.trusted, b.settled = yes, true
	if b.trustedChanged != nil {
		b.trustedChanged()
	}
}

// TrustOwn marks the document as the person's own — read from their notes
// folder — which is drawn without asking: the diagrams of one's own notes run
// only one's own text.
func (b *Blocks) TrustOwn() {
	if b.own {
		return
	}
	b.own, b.trusted, b.settled = true, true, true
	if b.trustedChanged != nil {
		b.trustedChanged()
	}
}

// Own reports whether the document is drawn without asking.
func (b *Blocks) Own() bool { return b.own }

// Revoke draws no more of this document's diagrams: its text changed, so the
// answer it had was about other words.
func (b *Blocks) Revoke() {
	if !b.trusted || b.own {
		// A document of one's own keeps its trust: its words changing is
		// what writing is, and there is nobody to ask anyway.
		return
	}
	for _, d := range b.entries {
		if d.cancel != nil {
			d.cancel()
			d.cancel = nil
		}
		d.drawing, d.approved = false, false
		d.results = nil
	}
	b.trusted = false
	if b.trustedChanged != nil {
		b.trustedChanged()
	}
}

// Reset forgets what was drawn for a text that is gone: the pictures were of
// other words, and a block keyed by the old source must not answer for the
// new one.
func (b *Blocks) Reset() {
	for _, d := range b.entries {
		if d.cancel != nil {
			d.cancel()
		}
	}
	b.entries = nil
	b.order = nil
	b.settled = false
}

// ask shows the question once per document: a second diagram that is in view
// before the answer arrives waits for it rather than opening another dialog.
func (b *Blocks) ask(lang diagram.Language) {
	if b.own || (b.settled && !b.trusted) {
		return
	}
	if b.trustPrompt == nil {
		return
	}
	b.settled = true
	b.askedLang = lang
	b.trustPrompt(b.Trust)
}

// AskedLanguage names the diagram the question is about.
func (b *Blocks) AskedLanguage() diagram.Language { return b.askedLang }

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
	// A document nobody trusted starts nothing: the block stays source.
	if !b.trusted {
		b.ask(d.lang)
		return
	}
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
	// Snapshot the program and source before the task starts: settings can
	// change while it runs, and its result belongs to the choice made when
	// it was scheduled.
	lang, source := d.lang, d.source
	command := diagram.Commands[lang]
	draw := Draw
	taskCtx := diagram.WithCommand(runCtx, lang, command)
	go func() {
		data, err := draw(taskCtx, lang, source, style)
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
func (d *diagramBlock) view(c *ui.Context, block *markdown.CodeBlockView, style diagram.Style, run func(), trusted bool) {
	t := c.Theme()
	result := d.result(style)
	if trusted && d.needsRender(style) {
		run()
	}
	if !trusted || !d.approved || d.needsRender(style) {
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
			ui.Text(c, result.err.Error()).FontSize(uitheme.TextSmall).TextColor(t.Danger).Wrap()
			button := ui.Button(c.Key("retry"), l10n.T("command.run.title"))
			if button.Clicked() {
				run()
			}
		})
	default:
		src := result.decoded()
		if src == nil {
			ui.Text(c, l10n.Tf("picture.decodeFailed", map[string]any{"error": "invalid image"})).FontSize(uitheme.TextSmall).TextColor(t.Danger)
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
			run := func() {
				// Trust is asked in the block's own place, where the person
				// is looking, rather than when the note opens.
				if !b.trusted {
					if box.InViewMargin(200) {
						b.ask(lang)
					}
					return
				}
				b.run(b.ctx, k, d, style, b.reload)
			}
			// The block is drawn when the reader scrolls it into view, not
			// when the document opens: a note with twenty diagrams starts
			// no renderer until one is looked at.
			if box.InViewMargin(200) && (!d.approved || d.needsRender(style)) {
				run()
			}
			d.view(c, source, style, run, b.trusted)
		})
	}
}
