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
