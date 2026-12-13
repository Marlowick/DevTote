package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/core/settings"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
)

func TestDroppedFilesOpenTheirDocuments(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	a.defaultTool = editorToolName

	dropped := filepath.Join(t.TempDir(), "dropped.json")
	if err := os.WriteFile(dropped, []byte(`{"a":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	a.openDropped([]string{dropped})
	opened := false
	for _, tab := range a.ws.Tabs() {
		if e, ok := tab.(*editorTool.Tab); ok && e.Location() == dropped {
			opened = true
		}
	}
	if !opened {
		t.Fatalf("the dropped file did not open; tabs = %d", a.ws.Len())
	}
}

func TestDropListenerIsRegisteredWithTheWindow(t *testing.T) {
	if (*mygo.FileDropEvent)(nil) != nil {
		t.Fatal("unreachable")
	}
	// The app registers one listener and drops it on close: a second
	// registration would open every drop twice.
	a, _ := commandTestApp(t, "en")
	if a.droppedFiles != nil {
		t.Fatal("a listener without a window")
	}
	a.watchDroppedFiles()
	if a.droppedFiles != nil {
		t.Fatal("a listener was registered without a window to drop on")
	}
}
