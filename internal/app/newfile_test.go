package app

import (
	"testing"

	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
)

func TestNewFilePickerOffersEveryEditorMode(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	a.openNewFilePicker()
	if !a.newFilePick.Open {
		t.Fatal("the new-file shortcut did not open the mode chooser")
	}
	if got, want := len(a.newFileItems), len(a.modes); got != want {
		t.Fatalf("new-file modes = %d, want %d", got, want)
	}
	for i, mode := range a.modes {
		item := a.newFileItems[i]
		if item.ID != newFilePrefix+mode.Name || item.Title != mode.Title {
			t.Errorf("new-file item %d = %+v, want %s %q", i, item, mode.Name, mode.Title)
		}
	}
}

func TestNewFileModeOpensThatEditor(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.openNewFilePicker()
	a.openNewFileMode(newFilePrefix + string(editorTool.JSON))
	if got := a.ws.Len(); got != 1 {
		t.Fatalf("tabs = %d, want one", got)
	}
	tab, ok := a.ws.Current().(*editorTool.Tab)
	if !ok || tab.Mode() != editorTool.JSON {
		t.Fatalf("new file = %+v, want a JSON editor", tab)
	}
}

func TestNewPlainFileUsesPlainEditor(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.newPlainFile()
	tab, ok := a.ws.Current().(*editorTool.Tab)
	if !ok || tab.Mode() != editorTool.Plain {
		t.Fatalf("Cmd+N tab = %+v, want a plain editor", tab)
	}
}
