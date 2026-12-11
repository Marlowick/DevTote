package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Marlowick/DevTote/internal/core/fileio"
	"github.com/Marlowick/DevTote/internal/side"
	"github.com/Marlowick/DevTote/internal/tools/diff"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
)

func TestDiffFileReadIsBoundedAndRejectsBinary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "side.txt")
	if err := os.WriteFile(path, []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	if text, err := readTextFileLimit(path, 5); err != nil || text != "12345" {
		t.Fatalf("exact-limit read = %q, %v", text, err)
	}
	if _, err := readTextFileLimit(path, 4); !errors.Is(err, fileio.ErrTooLarge) {
		t.Fatalf("oversize error = %v", err)
	}
	if err := os.WriteFile(path, []byte{'a', 0, 'b'}, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readTextFileLimit(path, 5); err == nil {
		t.Fatal("binary comparison input was accepted")
	} else {
		var notText *notTextError
		if !errors.As(err, &notText) {
			t.Fatalf("binary error = %T, %v", err, err)
		}
	}
}

func TestOpeningDiffSeedsAAndShowsThePage(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })

	tab, err := a.ws.Open(editorToolName)
	if err != nil {
		t.Fatal(err)
	}
	ed, ok := tab.(*editorTool.Tab)
	if !ok {
		t.Fatal("the plain tool did not make an editor")
	}
	const text = "alpha\nbeta"
	ed.SetText(text)

	a.open(diffTool)
	d, ok := a.ws.Current().(*diff.Tab)
	if !ok {
		t.Fatal("the diff tool did not open")
	}
	if got := d.Old().Text; got != text {
		t.Errorf("A text = %q, want %q", got, text)
	}
	if got := d.New().Text; got != "" {
		t.Errorf("B text = %q, want it empty", got)
	}
	if d.Old().IsOpen() || d.New().IsOpen() {
		t.Errorf("a side opened its editor: old=%v new=%v", d.Old().IsOpen(), d.New().IsOpen())
	}
	if d.Old().Source != side.FromText {
		t.Errorf("A source = %v, want typed text", d.Old().Source)
	}
}
