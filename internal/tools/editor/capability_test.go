package editor

import (
	"testing"

	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestModesDeclareCapabilities(t *testing.T) {
	if !Plain.Has(CapabilityText) || Plain.Has(CapabilityJSON) {
		t.Errorf("plain = %b, want text only", Plain.Capabilities())
	}
	if !JSON.Has(CapabilityJSON) || !JSON.Has(CapabilityStructured) {
		t.Errorf("json = %b, want json and structured", JSON.Capabilities())
	}
	if !Markdown.Has(CapabilityPreview) || !Markdown.Has(CapabilityDiagrams) {
		t.Errorf("markdown = %b, want preview and diagrams", Markdown.Capabilities())
	}
	if !Calc.Has(CapabilityCalculation) || Calc.Has(CapabilityJSON) {
		t.Errorf("calc = %b, want calculation only", Calc.Capabilities())
	}
	for _, mode := range Modes() {
		if !mode.Has(CapabilityText) {
			t.Errorf("%s is not text", mode)
		}
	}
}

func TestToolsMatchModesByCapability(t *testing.T) {
	// A mode with JSON takes jq and leaves the diagram tools; a mode with
	// text alone takes the text tools; Calc takes none of them.
	json := newPanelTabMode(t, JSON)
	if !hasPanel(json, "jq") {
		t.Error("JSON does not offer jq")
	}
	if hasPanel(json, "mermaid") {
		t.Error("JSON offers a diagram tool")
	}
	plain := newPanelTabMode(t, Plain)
	if !hasPanel(plain, "qr") || !hasPanel(plain, "curl") {
		t.Error("plain text does not offer the text tools")
	}
	calc := newPanelTabMode(t, Calc)
	if len(calc.Panels()) != 0 {
		t.Errorf("calc offers %d tools, want none", len(calc.Panels()))
	}
}

// newPanelTabMode makes an editor tab in mode m.
func newPanelTabMode(t *testing.T, m Mode) *Tab {
	t.Helper()
	owner := workspace.New(workspace.NewRegistry())
	made, err := New(m, owner)(1)
	if err != nil {
		t.Fatal(err)
	}
	tab := made.(*Tab)
	t.Cleanup(func() { _ = tab.Close() })
	return tab
}

// hasPanel reports whether the tab offers the tool named name.
func hasPanel(tab *Tab, name string) bool {
	for _, panel := range tab.Panels() {
		if panel.Name == name {
			return true
		}
	}
	return false
}

func TestStatusBarOffersOnlyTheJSONAndMarkdownActions(t *testing.T) {
	// The status bar keeps what a document is read through: the three actions
	// of JSON, and the two views of Markdown. Every other mode leaves the
	// corner empty, so the bar stays quiet and the palette keeps the rest.
	for _, mode := range Modes() {
		tab := newPanelTabMode(t, mode)
		var actions []string
		for _, item := range tab.StatusItems() {
			if item.Kind == workspace.StatusAction {
				actions = append(actions, item.ID)
			}
		}
		want := []string{"format", "minify", "jq"}
		if mode == Markdown {
			want = []string{"preview", "split"}
		}
		if mode == JSON || mode == Markdown {
			if len(actions) != len(want) {
				t.Fatalf("%s actions = %v, want %v", mode, actions, want)
			}
			for i := range want {
				if actions[i] != want[i] {
					t.Fatalf("%s actions = %v, want %v", mode, actions, want)
				}
			}
			continue
		}
		if len(actions) != 0 {
			t.Errorf("%s offers %v in the status bar, want none", mode, actions)
		}
	}
}
