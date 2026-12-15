package editor

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/editor/imagepanel"
)

// panelKind names the panels a tab can show beside its text: one at a time,
// since a tab has one right half.
type panelKind int

const (
	panelNone panelKind = iota
	panelJQ
	panelRegex
	panelURL
	panelQR
	panelCodec
	panelConvert
	panelMermaid
	panelPlantUML
	panelCurl
)

// Trigger says where a tool's command appears. A tool lists its own entry
// points, so that a command can live in the palette, in the editor's
// context menu, or in both.
type Trigger uint8

const (
	// TriggerPalette lists the tool in the command palette, opened by the
	// editor's whole document.
	TriggerPalette Trigger = 1 << iota
	// TriggerContextMenu lists the tool in the editor's context menu,
	// opened by the selection when one exists and the document otherwise.
	TriggerContextMenu
)

// allTriggers is both entry points, which the text tools offer.
const allTriggers = TriggerPalette | TriggerContextMenu

// panelSpec is one tool's command entry, in one place: its stable name, the
// modes it is available in, and where it can be opened from. The palette,
// the context menu and the restored panel all read this table instead of
// keeping their own lists.
type panelSpec struct {
	kind     panelKind
	name     string
	triggers Trigger
	// needs is what the mode's text must be for the tool to read it. A
	// mode that adds a capability takes the tools that need it, without
	// either side knowing the other's name.
	needs Needs
}

// panelSpecs is the half-screen tools in the order their commands are
// listed. A mode that is not Calc has a document for a tool to read; jq
// reads JSON, the diagram tools read Markdown and plain text, and curl reads
// plain text. A tool that can read any text reads a selection too.
var panelSpecs = []panelSpec{
	{kind: panelURL, name: "url", triggers: allTriggers, needs: CapabilityText},
	{kind: panelCodec, name: "base64", triggers: allTriggers, needs: CapabilityText},
	{kind: panelConvert, name: "convert", triggers: allTriggers, needs: CapabilityText},
	{kind: panelRegex, name: "regex", triggers: allTriggers, needs: CapabilityText},
	{kind: panelJQ, name: "jq", triggers: allTriggers, needs: CapabilityJSON},
	{kind: panelMermaid, name: "mermaid", triggers: allTriggers, needs: CapabilityDiagrams},
	{kind: panelPlantUML, name: "plantuml", triggers: allTriggers, needs: CapabilityDiagrams},
	{kind: panelQR, name: "qr", triggers: allTriggers, needs: CapabilityText},
	{kind: panelCurl, name: "curl", triggers: allTriggers, needs: CapabilityText},
}

// specFor returns the spec of a panel kind.
func specFor(k panelKind) (panelSpec, bool) {
	for _, spec := range panelSpecs {
		if spec.kind == k {
			return spec, true
		}
	}
	return panelSpec{}, false
}

// specNamed returns the spec a stable panel name names.
func specNamed(name string) (panelSpec, bool) {
	for _, spec := range panelSpecs {
		if spec.name == name {
			return spec, true
		}
	}
	return panelSpec{}, false
}

// title returns the localized command title of a tool.
func (s panelSpec) title() string { return l10n.T("panel." + s.name + ".title") }

// detail says what a tool does, as a command's second line.
func (s panelSpec) detail() string { return l10n.T("panel." + s.name + ".detail") }

// name returns the stable panel ID used by commands and tests.
func (k panelKind) name() string {
	spec, ok := specFor(k)
	if !ok {
		return ""
	}
	return spec.name
}

// title returns the localized panel name without changing its stable ID.
func (k panelKind) title() string {
	spec, ok := specFor(k)
	if !ok {
		return ""
	}
	return spec.title()
}

// togglePanel shows the panel with the editor's whole text, or hides it
// when it was the one shown. The palette and the status bar use this: their
// command reads the current tab's editor.
func (t *Tab) togglePanel(k panelKind) {
	if k == panelNone {
		return
	}
	if t.panel == k {
		t.closePanel()
		return
	}
	t.openPanel(k, panelInput{source: inputEditor})
}

// openPanel shows the tool k with input. Reopening the same tool with a new
// input changes what it reads rather than closing it, as a context-menu
// command does when the panel is already open.
func (t *Tab) openPanel(k panelKind, input panelInput) {
	if k == panelNone {
		return
	}
	t.panel = k
	t.panelInput = input
	if k != panelJQ {
		t.jq.Stop()
	}
}

// closePanel puts the tool away and gives the document the whole tab again.
func (t *Tab) closePanel() {
	t.panel = panelNone
	t.panelInput = panelInput{source: inputEditor}
	t.jq.Stop()
}

// panelInputSource says what a tool reads: the whole editor, or the text
// selected in it when the tool was opened.
type panelInputSource uint8

const (
	inputEditor panelInputSource = iota
	inputSelection
)

// panelInput is a tool's input. The editor's text is read live, since the
// panel sits beside what is being edited; a selection is a snapshot, with
// the range it covered, so that a tool that writes back can put its answer
// where the text came from.
type panelInput struct {
	source     panelInputSource
	text       string
	start, end int
	// The source lines make the snapshot visible after the editor's
	// selection has moved somewhere else.
	startLine, endLine int
	// version is the buffer's version when the selection was captured. It
	// is what a write-back checks: an unchanged document means the offsets
	// still name the range, and a changed one means they may not.
	version uint64
}

// label names the input for the panel's heading.
func (input panelInput) label() string {
	key := "panel.source.editor"
	if input.source == inputSelection {
		key = "panel.source.selection"
	}
	return l10n.Tf("panel.source.label", map[string]any{"source": l10n.T(key)})
}

// description shows the captured selection's content and location, not
// merely the word "selection": a later selection in the editor must not
// make it look as though the tool is reading that new range.
func (input panelInput) description() string {
	if input.source != inputSelection || input.text == "" {
		return ""
	}
	text := strings.ReplaceAll(input.text, "\r", `\r`)
	text = strings.ReplaceAll(text, "\n", `\n`)
	text = strings.ReplaceAll(text, "\t", `\t`)
	if utf8.RuneCountInString(text) > 160 {
		runes := []rune(text)
		text = string(runes[:160]) + "…"
	}
	return l10n.Tf("panel.source.selectionDetail", map[string]any{
		"text":  text,
		"count": utf8.RuneCountInString(input.text),
		"lines": l10n.Tf("panel.source.lines", map[string]any{"start": input.startLine, "end": input.endLine}),
	})
}

// panelText returns what the open tool reads.
func (t *Tab) panelText() string {
	if t.panelInput.source == inputSelection {
		return t.panelInput.text
	}
	return t.buf.String()
}

// selectedInput returns the newest selection as a tool input, if it has
// text. The selection is the unit a context-menu command reads: the
// document when there is nothing selected.
func (t *Tab) selectedInput() (panelInput, bool) {
	sel := t.state.Selection()
	if sel.Empty() {
		return panelInput{}, false
	}
	text := t.buf.String()
	start, end := max(0, sel.Start()), min(len(text), sel.End())
	if start >= end {
		return panelInput{}, false
	}
	return panelInput{
		source:    inputSelection,
		text:      text[start:end],
		start:     start,
		end:       end,
		startLine: strings.Count(text[:start], "\n") + 1,
		endLine:   strings.Count(text[:end], "\n") + 1,
		// The version is what tells a write-back that the offsets still
		// name this range; a selection captured without it could only be
		// found again by its text, which is ambiguous wherever the text
		// repeats — even though the document has not moved at all.
		version: t.buf.Version(),
	}, true
}

// contextInput is what a context-menu command reads: the selected text
// when there is a selection, and the current editor otherwise.
func (t *Tab) contextInput() panelInput {
	if selected, ok := t.selectedInput(); ok {
		return selected
	}
	return panelInput{source: inputEditor}
}

// viewPanel builds the text and the panel shown beside it.
//
// With no panel the text has the tab: a tool closes rather than leaving an
// empty half.
func (t *Tab) viewPanel(c *ui.Context) {
	if t.panel == panelNone {
		t.editorView(c, "source").Fill()
		return
	}
	sideBySide(c, "panel-split", &t.share,
		func() {
			t.editorView(c, "source").Fill()
		},
		func() {
			ui.Column(c.Key("panel")).Fill().Children(func() {
				toolTitle(c, t.panel.title(), t.panelInput.label(), t.panelInput.description(), func() { t.closePanel() })
				t.panelBody(c)
			})
		},
	)
}

// panelBody builds what the panel shows, from the input the tool was opened
// with.
func (t *Tab) panelBody(c *ui.Context) {
	document := t.panelText()
	reload := t.dispatch
	switch t.panel {
	case panelJQ:
		t.jq.SetResultActions(t.ResultActions)
		t.jq.View(c, reload)
	case panelRegex:
		t.regex.SetResultActions(t.ResultActions)
		t.regex.View(c, document)
	case panelURL:
		if save, ok := t.url.View(c, document); ok {
			t.applyURL(save)
		}
	case panelQR:
		img := t.qr.View(c, document, t.qrBusy)
		t.runPicture(img, &t.qrBusy, func(done func(func())) {
			t.qr.RunContext(t.lifetime, document, done)
		}, reload)
	case panelMermaid:
		img := t.mermaid.View(c, document)
		t.runPicture(img, &t.mermaidBusy, func(done func(func())) {
			t.mermaid.RunContext(t.lifetime, document, done)
		}, reload)
	case panelPlantUML:
		img := t.plantuml.View(c, document)
		t.runPicture(img, &t.plantumlBusy, func(done func(func())) {
			t.plantuml.RunContext(t.lifetime, document, done)
		}, reload)
	case panelCodec:
		t.codec.SetResultActions(t.ResultActions)
		t.codec.SetReplace(func(result string) { t.applyURL(result) })
		t.codec.View(c, document)
	case panelConvert:
		t.conv.SetResultActions(t.ResultActions)
		t.conv.View(c, document)
	case panelCurl:
		t.curl.SetResultActions(t.ResultActionsInline)
		t.curl.ViewContext(t.lifetime, c, document, reload)
	}
}

// applyURL writes an edited URL into the buffer, as a tool's write-back.
//
// A tool opened on a whole document writes the document. A tool opened on a
// selection writes that range, and only where the range still is what it
// was: the panel is open while the person may keep editing, and a stale
// offset would replace text the answer never came from. The guard, in
// order:
//
//   - the buffer still holds the captured version: replace in place;
//   - the captured text still occurs exactly once: replace there, and tell
//     the user where;
//   - otherwise refuse, and say the answer is in the panel to copy.
func (t *Tab) applyURL(save string) {
	if t.panelInput.source != inputSelection {
		if save != t.buf.String() {
			t.buf.Set(save)
		}
		return
	}
	in := &t.panelInput
	text := t.buf.String()
	if in.version == 0 || in.version != t.buf.Version() {
		// The document moved on since the range was captured: which
		// occurrence it means is no longer certain, unless exactly one of
		// them is left.
		in.version = 0
		start, end := in.rangeIn(text)
		if start < 0 {
			t.writeBackRefused = true
			t.toast(l10n.T("panel.writeBackRefused"))
			return
		}
		next := text[:start] + save + text[end:]
		if next == text {
			return
		}
		t.writeBackMoved = true
		t.toast(l10n.Tf("panel.writeBackMoved", map[string]any{
			"line": strings.Count(text[:start], "\n") + 1,
		}))
		t.buf.Set(next)
		in.start = start
		in.end = start + len(save)
		in.text = save
		in.version = t.buf.Version()
		return
	}
	// The text is the one the range was captured from, so the offsets still
	// name it: they are used as they are, without looking for the text
	// again — a document with the same words twice cannot tell a search
	// which of them the answer belongs to.
	start, end := in.start, in.end
	if start < 0 || start > end || end > len(text) || text[start:end] != in.text {
		// A version that did not move but a range that does not hold the
		// captured text: the panel's own bookkeeping, not the editor's.
		// Fall back on the text rather than write over unknown words.
		start, end = in.rangeIn(text)
		if start < 0 {
			t.writeBackRefused = true
			t.toast(l10n.T("panel.writeBackRefused"))
			return
		}
	}
	next := text[:start] + save + text[end:]
	if next == text {
		return
	}
	t.buf.Set(next)
	// The panel keeps reading the range it wrote, so a second edit lands
	// on the same answer rather than on the original selection.
	in.start = start
	in.end = start + len(save)
	in.text = save
	in.version = t.buf.Version()
	in.startLine = strings.Count(next[:start], "\n") + 1
	in.endLine = strings.Count(next[:start+len(save)], "\n") + 1
}

// rangeIn returns where the panel's captured range now is, or -1 when it
// cannot be told. It accounts for the text a previous write-back replaced
// before the range, which moved the rest of the document.
func (input panelInput) rangeIn(text string) (int, int) {
	// The document moved on, so the range no longer holds what was captured
	// there: which occurrence was meant is uncertain. Only a single
	// remaining occurrence settles it; anything else is refused rather than
	// guessed, which is what keeps a stale offset from replacing the wrong
	// text.
	if input.text == "" {
		return -1, -1
	}
	first := strings.Index(text, input.text)
	if first < 0 || strings.Contains(text[first+1:], input.text) {
		return -1, -1
	}
	return first, first + len(input.text)
}

// toolContextMenu adds the tools that opt into the context menu as one
// submenu: every command entry a tool has is gathered here, under its own
// name, rather than repeated among the editor's editing commands.
func (t *Tab) toolContextMenu(m *ui.Menu) {
	tools := t.panelsFor(TriggerContextMenu)
	if len(tools) == 0 {
		return
	}
	input := t.menuInput
	if _, ok := t.selectedInput(); ok {
		// The keyboard's context menu, or a platform that keeps the
		// selection through the secondary press: the current selection is
		// as good as the captured one.
		input = t.contextInput()
	}
	if input.source == inputSelection && input.text == "" {
		input = panelInput{source: inputEditor}
	}
	m.Submenu(l10n.T("panel.tools"), func(m *ui.Menu) {
		for _, p := range tools {
			item := m.Item(p.Title).Checked(t.panel == panelFor(p.Name))
			if p.Detail != "" {
				item.Tooltip(p.Detail)
			}
			if item.Chosen() {
				t.openPanel(panelFor(p.Name), input)
				t.menuInput = panelInput{}
			}
		}
	})
}

// runPicture starts the program that draws a picture when the panel asked
// for one, and holds the flag that says one is running: the loader shows in
// the frame that asked, and the picture in the one after the answer.
func (t *Tab) runPicture(img *imagepanel.State, busy *bool, run func(done func(func())), reload func(func())) {
	if img.Pending() {
		img.ClearPending()
		if *busy || t.closed {
			return
		}
		*busy = true
		run(func(fn func()) {
			reload(func() {
				fn()
				*busy = false
			})
		})
	}
}

// Panels returns the tools whose commands are in the palette for a tab of
// this mode. A tool's command entry is one Panel: its stable name, its
// title, its detail and the entry points it opts into.
func (t *Tab) Panels() []Panel { return t.panelsFor(TriggerPalette) }

// panelsFor returns the tools available in this mode at one entry point.
func (t *Tab) panelsFor(trigger Trigger) []Panel {
	out := make([]Panel, 0, len(panelSpecs))
	for _, spec := range panelSpecs {
		if spec.triggers&trigger == 0 {
			continue
		}
		if !t.readableBy(spec.needs) {
			continue
		}
		out = append(out, Panel{
			Name:     spec.name,
			Title:    spec.title(),
			Detail:   spec.detail(),
			Triggers: spec.triggers,
		})
	}
	return out
}

// readableBy reports whether the mode's text is what a tool needs. A sheet of
// calculation is text, but not a document a tool reads.
func (t *Tab) readableBy(needs Needs) bool {
	if t.mode.Has(CapabilityCalculation) {
		return false
	}
	return t.mode.Has(needs)
}

// Panel is a tool a tab can open, as the app lists it: one command entry,
// with every trigger it offers.
type Panel struct {
	// Name is the stable command ID suffix.
	Name string
	// Title is the localized name shown in the palette and panel title.
	Title string
	// Detail says what it does.
	Detail string
	// Triggers are where its command appears.
	Triggers Trigger
}

// OpenPanel opens the tool named name beside the text, which the palette
// does when its command is chosen. A palette command reads the current
// tab's editor: when the tool is already open on a selection, choosing it
// here moves it to the whole editor rather than closing it. Choosing a tool
// already reading the editor puts it away, as the palette toggles tools.
func (t *Tab) OpenPanel(name string) {
	spec, ok := specNamed(name)
	if !ok || !t.readableBy(spec.needs) {
		return
	}
	kind := spec.kind
	if t.panel == kind && t.panelInput.source != inputSelection {
		t.closePanel()
		return
	}
	t.openPanel(kind, panelInput{source: inputEditor})
}

// panelFor returns the panel a status bar entry opens, by its name.
func panelFor(name string) panelKind {
	if spec, ok := specNamed(name); ok {
		return spec.kind
	}
	return panelNone
}

// panelDetail says what a panel does, for its status bar entry's tip.
func panelDetail(k panelKind) string {
	if spec, ok := specFor(k); ok {
		return spec.detail()
	}
	return ""
}

// PanelName returns the panel shown, for tests.
func (t *Tab) PanelName() string { return t.panel.name() }

// MermaidBytes returns the picture the mermaid panel holds, for tests.
func (t *Tab) MermaidBytes() int { return len(t.mermaid.Picture()) }

// MermaidZoom returns the zoom the mermaid picture shows at, for tests.
func (t *Tab) MermaidZoom() float32 { return t.mermaid.Zoom() }

// ConvertOutput and ConvertErr report the convert panel, for tests.
func (t *Tab) ConvertOutput() string { return t.conv.Output() }
func (t *Tab) ConvertErr() error     { return t.conv.Err() }

// CodecOutput and CodecErr report the base64 panel, for tests.
func (t *Tab) CodecOutput() string { return t.codec.Output() }
func (t *Tab) CodecErr() error     { return t.codec.Err() }

// SetCodecDecode makes the base64 panel decode, for tests.
func (t *Tab) SetCodecDecode(on bool) { t.codec.SetDecode(on) }

// SetConvertDir makes the convert panel read the given way, for tests:
// 0 reads TOML, 1 reads JSON.
func (t *Tab) SetConvertDir(dir int) { t.conv.SetDir(dir) }
