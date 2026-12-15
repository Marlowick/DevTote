package editor

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func newPanelTab(t *testing.T, text string) *Tab {
	t.Helper()
	owner := workspace.New(workspace.NewRegistry())
	made, err := New(Plain, owner)(1)
	if err != nil {
		t.Fatal(err)
	}
	tab := made.(*Tab)
	t.Cleanup(func() { _ = tab.Close() })
	tab.SetText(text)
	return tab
}

func TestPanelCommandsGatherTheirTriggers(t *testing.T) {
	tab := newPanelTab(t, "alpha beta gamma")
	panels := tab.Panels()
	if len(panels) == 0 {
		t.Fatal("the editor offers no half-screen tools")
	}
	for _, panel := range panels {
		if panel.Triggers&TriggerPalette == 0 {
			t.Errorf("%s has no palette trigger", panel.Name)
		}
		if panel.Triggers&TriggerContextMenu == 0 {
			t.Errorf("%s has no context-menu trigger", panel.Name)
		}
		if panel.Title == "" || panel.Detail == "" {
			t.Errorf("%s has no title or detail: %+v", panel.Name, panel)
		}
	}
	if got, want := len(tab.panelsFor(TriggerContextMenu)), len(panels); got != want {
		t.Fatalf("context-menu tools = %d, palette tools = %d", got, want)
	}
}

func TestPalettePanelReadsTheWholeEditor(t *testing.T) {
	const text = "alpha beta gamma"
	tab := newPanelTab(t, text)
	tab.state.Select(6, 10) // beta
	tab.OpenPanel("regex")
	if tab.panel != panelRegex {
		t.Fatalf("panel = %v, want regex", tab.panel)
	}
	if tab.panelInput.source != inputEditor {
		t.Fatalf("palette input = %v, want the whole editor", tab.panelInput.source)
	}
	if got := tab.panelText(); got != text {
		t.Fatalf("palette input text = %q, want %q", got, text)
	}
}

func TestContextMenuPanelReadsTheSelection(t *testing.T) {
	const text = "alpha beta gamma"
	tab := newPanelTab(t, text)
	tab.state.Select(6, 10) // beta
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 900, 600)
	tester.RightClickAt(150, 20)
	if menu := tester.Menu(); !slices.Contains(menu, l10n.T("panel.tools")) {
		t.Fatalf("context menu = %q, want a Tools submenu", menu)
	}
	if err := tester.ChooseMenuItem(l10n.T("panel.tools"), l10n.T("panel.regex.title")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if tab.panel != panelRegex {
		t.Fatalf("panel = %v, want regex", tab.panel)
	}
	if tab.panelInput.source != inputSelection {
		t.Fatalf("context input = %v, want the selection", tab.panelInput.source)
	}
	if got := tab.panelText(); got != "beta" {
		t.Fatalf("context input text = %q, want beta", got)
	}
	if label := tab.panelInput.label(); label != l10n.Tf("panel.source.label", map[string]any{"source": l10n.T("panel.source.selection")}) {
		t.Fatalf("input label = %q", label)
	}
	if !tester.HasText(tab.panelInput.label()) {
		t.Errorf("the panel does not show the input source %q", tab.panelInput.label())
	}
}

func TestContextMenuWithoutSelectionReadsTheEditor(t *testing.T) {
	const text = "alpha beta gamma"
	tab := newPanelTab(t, text)
	tab.state.Select(0, 0)
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 900, 600)
	tester.RightClickAt(150, 20)
	if err := tester.ChooseMenuItem(l10n.T("panel.tools"), l10n.T("panel.regex.title")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if tab.panelInput.source != inputEditor {
		t.Fatalf("context input without a selection = %v, want the editor", tab.panelInput.source)
	}
	if got := tab.panelText(); got != text {
		t.Fatalf("context input text = %q, want %q", got, text)
	}
}

func TestPanelTitleNamesTheEditorSource(t *testing.T) {
	tab := newPanelTab(t, "alpha beta")
	tab.OpenPanel("regex")
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 900, 600)
	label := l10n.Tf("panel.source.label", map[string]any{"source": l10n.T("panel.source.editor")})
	if !tester.HasText(label) {
		t.Errorf("the panel does not show the input source %q", label)
	}
}

func TestURLSelectionIsReplacedInPlace(t *testing.T) {
	const text = "before https://example.com/?a=1 after"
	const oldURL = "https://example.com/?a=1"
	tab := newPanelTab(t, text)
	start := strings.Index(text, oldURL)
	tab.openPanel(panelURL, panelInput{
		source: inputSelection,
		text:   oldURL,
		start:  start,
		end:    start + len(oldURL),
	})
	tab.applyURL("https://example.com/?a=2")
	want := "before https://example.com/?a=2 after"
	if got := tab.Text(); got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
	if tab.panelInput.text != "https://example.com/?a=2" {
		t.Fatalf("input text = %q after the write", tab.panelInput.text)
	}
}

func TestPaletteMovesASelectedToolToTheWholeEditor(t *testing.T) {
	const text = "alpha beta"
	tab := newPanelTab(t, text)
	tab.state.Select(0, 5)
	tab.openPanel(panelRegex, panelInput{source: inputSelection, text: "alpha", start: 0, end: 5})
	tab.OpenPanel("regex")
	if tab.panel != panelRegex {
		t.Fatalf("panel = %v after the palette command, want regex", tab.panel)
	}
	if tab.panelInput.source != inputEditor || tab.panelText() != text {
		t.Fatalf("palette did not move the tool to the editor: %+v", tab.panelInput)
	}
	tab.OpenPanel("regex")
	if tab.panel != panelNone {
		t.Fatalf("a second palette command left panel %v, want it closed", tab.panel)
	}
}

func TestQRPanelIsOfferedInEveryTextMode(t *testing.T) {
	for _, mode := range []Mode{Plain, JSON, Markdown} {
		owner := workspace.New(workspace.NewRegistry())
		made, err := New(mode, owner)(1)
		if err != nil {
			t.Fatal(err)
		}
		tab := made.(*Tab)
		t.Cleanup(func() { _ = tab.Close() })
		panels := tab.Panels()
		var found *Panel
		for i := range panels {
			if panels[i].Name == "qr" {
				found = &panels[i]
				break
			}
		}
		if found == nil {
			t.Errorf("%s does not offer the QR panel", mode)
			continue
		}
		if found.Triggers&TriggerPalette == 0 || found.Triggers&TriggerContextMenu == 0 {
			t.Errorf("%s QR triggers = %v, want palette and context menu", mode, found.Triggers)
		}
	}
}

func TestPanelShowsTheCapturedSelection(t *testing.T) {
	const text = "alpha beta\ngamma"
	tab := newPanelTab(t, text)
	tab.state.Select(6, 10)
	tab.openPanel(panelRegex, panelInput{source: inputSelection, text: "beta", start: 6, end: 10, startLine: 1, endLine: 1})
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 900, 600)
	detail := tab.panelInput.description()
	if !tester.HasText(detail) {
		t.Errorf("the panel does not describe the captured selection %q", detail)
	}
	if !strings.Contains(detail, "beta") {
		t.Errorf("selection description = %q, want the captured text", detail)
	}
}

func TestWriteBackFollowsAnEditBeforeTheSelection(t *testing.T) {
	const text = "before https://example.com/?a=1 after"
	const oldURL = "https://example.com/?a=1"
	tab := newPanelTab(t, text)
	start := strings.Index(text, oldURL)
	tab.openPanel(panelURL, panelInput{
		source: inputSelection, text: oldURL,
		start: start, end: start + len(oldURL), version: tab.buf.Version(),
	})
	// The person keeps typing above the selection while the panel is open.
	tab.SetText("typed first\n" + text)
	tab.applyURL("https://example.com/?a=2")
	want := "typed first\nbefore https://example.com/?a=2 after"
	if got := tab.Text(); got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
	if tab.writeBackRefused {
		t.Error("a selection that was still unique was refused")
	}
	if !tab.writeBackMoved {
		t.Error("a write-back that moved was not reported")
	}
}

func TestWriteBackRefusesAnAmbiguousSelection(t *testing.T) {
	const text = "a=1 then a=1"
	tab := newPanelTab(t, text)
	tab.openPanel(panelURL, panelInput{
		source: inputSelection, text: "a=1",
		start: 0, end: 3, version: tab.buf.Version(),
	})
	tab.SetText("a=1 then a=1 and a=1")
	tab.applyURL("a=2")
	if got := tab.Text(); got != "a=1 then a=1 and a=1" {
		t.Fatalf("an ambiguous write-back changed the text: %q", got)
	}
	if !tab.writeBackRefused {
		t.Error("an ambiguous write-back was not refused")
	}
}

func TestWriteBackKeepsItsPlaceAcrossTwoEdits(t *testing.T) {
	const text = "x https://e.com/?a=1 y"
	const oldURL = "https://e.com/?a=1"
	tab := newPanelTab(t, text)
	start := strings.Index(text, oldURL)
	tab.openPanel(panelURL, panelInput{
		source: inputSelection, text: oldURL,
		start: start, end: start + len(oldURL), version: tab.buf.Version(),
	})
	tab.applyURL("https://e.com/?a=22")
	tab.applyURL("https://e.com/?a=333")
	want := "x https://e.com/?a=333 y"
	if got := tab.Text(); got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
}

func TestSplitHasAHeadingPerPaneAndAWayOut(t *testing.T) {
	owner := workspace.New(workspace.NewRegistry())
	made, err := New(Markdown, owner)(1)
	if err != nil {
		t.Fatal(err)
	}
	tab := made.(*Tab)
	t.Cleanup(func() { _ = tab.Close() })
	tab.SetText("# Title\n\nText.\n")
	tab.ToggleSplit()
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 900, 420)
	tester.Frame()

	// Both panes carry the same bar: their own title on the left, and the
	// ways out on the right, so the two read as one row.
	for _, want := range []string{
		l10n.T("editor.paneSource"), l10n.T("editor.panePreview"),
	} {
		if !tester.HasText(want) {
			t.Errorf("the split has no %q heading", want)
		}
	}
	// The × above the rendering closes the split, and puts the source back:
	// the editing is what closing a view returns to.
	count := 0
	for _, info := range tester.AccessAll() {
		if info.Role == ui.RoleButton {
			count++
		}
	}
	if err := tester.Click(l10n.T("editor.splitClose")); err != nil {
		t.Fatalf("the rendering has no close button: %v", err)
	}
	tester.Frame()
	if tab.Split() {
		t.Error("the close button left the split open")
	}
	if tab.Preview() {
		t.Error("closing the split left the rendering on")
	}
	after := 0
	for _, info := range tester.AccessAll() {
		if info.Role == ui.RoleButton {
			after++
		}
	}
	if after >= count {
		t.Errorf("the buttons did not go away: %d before, %d after", count, after)
	}
}

func TestRenderedViewCanGoBackToTheSource(t *testing.T) {
	owner := workspace.New(workspace.NewRegistry())
	made, err := New(Markdown, owner)(1)
	if err != nil {
		t.Fatal(err)
	}
	tab := made.(*Tab)
	t.Cleanup(func() { _ = tab.Close() })
	tab.SetText("# Title\n")
	tab.TogglePreview()
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 900, 420)
	tester.Frame()
	if err := tester.Click(l10n.T("editor.splitClose")); err != nil {
		t.Fatalf("the rendered view has no close button: %v", err)
	}
	tester.Frame()
	if tab.Preview() {
		t.Error("the close button left the rendered view on")
	}
}

func TestFindTakesTheFocusIntoItsQuery(t *testing.T) {
	tab := newPanelTab(t, "alpha beta\n")
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 900, 600)
	tester.Frame()
	tester.ClickAt(300, 60) // the text, as a click does before Cmd+F
	tester.Frame()

	tab.OpenFind()
	for range 3 {
		tester.Frame()
	}
	focused := ""
	for _, info := range tester.AccessAll() {
		if info.Focused {
			focused = info.Name
		}
	}
	if focused == "" || focused == l10n.T("mode.plain") {
		t.Fatalf("the focus stayed on %q, want the find field", focused)
	}
}

func TestFormattingBrokenJSONSaysSo(t *testing.T) {
	tab := newPanelTab(t, "{oops")
	tab.SetMode(JSON)
	var said string
	tab.SetNotice(func(msg string) { said = msg })
	tab.RunAction("format")
	if said == "" {
		t.Fatal("formatting broken JSON said nothing")
	}
	// The bar carries it too, so the fault is visible after the message goes.
	found := false
	for _, it := range tab.StatusItems() {
		if it.ID == "format-error" {
			found = true
		}
	}
	if !found {
		t.Error("the status line does not carry the formatting error")
	}
	// A rewrite that works clears it.
	tab.SetText(`{"a": 1}`)
	tab.RunAction("format")
	for _, it := range tab.StatusItems() {
		if it.ID == "format-error" {
			t.Error("a successful format left the error behind")
		}
	}
}

func TestJSONTabMarksWhereItStopsBeingJSON(t *testing.T) {
	tab := newPanelTab(t, "{\"a\": 1,}\n")
	tab.SetMode(JSON)
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 900, 600)
	tester.Frame()

	diags := tab.state.Diagnostics()
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want the one syntax error", len(diags))
	}
	// The byte that stopped the decoder, and nothing before it.
	text := tab.Text()
	at := diags[0].Start
	if at < len(text)-3 || at > len(text)-1 {
		t.Errorf("the error marks %d of %d, want the stray character", at, len(text))
	}
	if diags[0].End <= diags[0].Start {
		t.Errorf("the error marks no character at %d", diags[0].Start)
	}

	// Typing the document into shape clears the mark, without a rewrite.
	tab.SetText("{\"a\": 1}\n")
	tester.Frame()
	if diags := tab.state.Diagnostics(); len(diags) != 0 {
		t.Fatalf("valid JSON kept %d diagnostics", len(diags))
	}

	// Empty text is not a fault: a new tab asks for a keystroke, not for
	// a repair.
	tab.SetText("")
	tester.Frame()
	if diags := tab.state.Diagnostics(); len(diags) != 0 {
		t.Fatalf("an empty document showed %d diagnostics", len(diags))
	}
}

func TestOnlyTheJSONModeIsChecked(t *testing.T) {
	tab := newPanelTab(t, "{oops")
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tab.View(c)
	}, 900, 600)
	tester.Frame()
	if diags := tab.state.Diagnostics(); len(diags) != 0 {
		t.Fatalf("plain text showed %d diagnostics", len(diags))
	}
	tab.SetMode(JSON)
	tester.Frame()
	if diags := tab.state.Diagnostics(); len(diags) != 1 {
		t.Fatalf("switching to JSON showed %d diagnostics, want 1", len(diags))
	}
	tab.SetMode(Plain)
	tester.Frame()
	if diags := tab.state.Diagnostics(); len(diags) != 0 {
		t.Fatalf("leaving JSON kept %d diagnostics", len(diags))
	}
}

func TestWriteBackUsesTheRealSelectionDespiteRepeatedText(t *testing.T) {
	// The selection came from the editor itself, so its version is the
	// buffer's: the same words elsewhere in the document are no reason to
	// refuse a write-back into a document that has not moved.
	const before = "key=a=1\n"
	const picked = "a=1"
	const after = "\nagain a=1\n"
	tab := newPanelTab(t, before+picked+after)
	start := len(before)
	tab.state.Select(start, start+len(picked))

	input, ok := tab.selectedInput()
	if !ok {
		t.Fatal("the selection was not read")
	}
	if input.text != picked {
		t.Fatalf("captured %q, want %q", input.text, picked)
	}
	tab.openPanel(panelURL, input)
	tab.applyURL("a=2")

	want := before + "a=2" + after
	if got := tab.Text(); got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
	if tab.writeBackRefused {
		t.Error("a write-back into the selection it came from was refused")
	}
}

func TestMarkdownPreviewWrapsCodeBlocks(t *testing.T) {
	tab := newPanelTabMode(t, Markdown)
	if !tab.md.WrapCode {
		t.Fatal("Markdown preview keeps long code lines behind horizontal scrolling")
	}
}
