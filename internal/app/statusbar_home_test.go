package app

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/settings"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestStatusLineCarriesNoShortcutOfItsOwn(t *testing.T) {
	// The tab bar carries the shortcuts; the status line describes the text
	// and reports a fault. A run of buttons appearing here is a regression.
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	a.open(string(editorTool.JSON))

	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.statusBar(c)
	}, 900, 40)
	tester.Frame()
	for _, text := range tester.Texts() {
		if text == "jq" {
			t.Errorf("the status line shows the jq shortcut: %q", tester.Texts())
		}
	}
	for _, info := range tester.AccessAll() {
		if info.Role == ui.RoleButton && (info.Name == "Format" || info.Name == "Minify") {
			t.Errorf("the status line shows the %q action", info.Name)
		}
	}
}

func TestRestingOnAFaultShowsAllOfIt(t *testing.T) {
	// The status line cuts a long message where it is drawn. Resting on it
	// shows the whole of it, as rests on any clipped text.
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	a.open(string(editorTool.JSON))
	tab := a.ws.Current().(*editorTool.Tab)
	tab.SetText(`{"name": "DevTote", "tags": ["a"], "size": 3 34}`)
	tab.RunAction("format")

	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.statusBar(c)
	}, 900, 120)
	tester.Frame()
	var fault ui.Rect
	for _, info := range tester.AccessAll() {
		if strings.HasPrefix(info.Name, "Invalid JSON") {
			fault = info.Bounds
		}
	}
	if fault.W == 0 {
		t.Fatal("the status line shows no fault to rest on")
	}
	tester.Move(fault.X+fault.W/2, fault.Y+fault.H/2)
	// The pointer rests there long enough for a tip to come.
	var tips []string
	for range 5 {
		tester.Advance(300 * time.Millisecond)
		tester.Frame()
		for _, info := range tester.AccessAll() {
			if info.Role == ui.RoleTooltip {
				tips = append(tips, info.Name)
			}
		}
	}
	// The message a decoder writes, which the line has no room for.
	var err error
	var v any
	if err = json.Unmarshal([]byte(tab.Text()), &v); err == nil {
		t.Fatal("the text parses, so there is no fault to show")
	}
	want := err.Error()
	if len(tips) == 0 || tips[len(tips)-1] != want {
		t.Fatalf("the tip shows %q, want the whole message %q", tips, want)
	}
}
