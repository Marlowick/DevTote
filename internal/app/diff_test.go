package app

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Marlowick/DevTote/internal/core/fileio"
	"github.com/Marlowick/DevTote/internal/side"
	"github.com/Marlowick/DevTote/internal/tools/diff"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
)

func TestDiffReadsCommonLargeFileSizes(t *testing.T) {
	dir := t.TempDir()
	for _, size := range []int{1 << 20, 8 << 20, 32 << 20} {
		path := filepath.Join(dir, fmt.Sprintf("%d.txt", size))
		if err := os.WriteFile(path, bytes.Repeat([]byte{'a'}, size), 0o600); err != nil {
			t.Fatal(err)
		}
		text, err := readTextFile(path)
		if err != nil {
			t.Fatalf("%d-byte file: %v", size, err)
		}
		if len(text) != size {
			t.Fatalf("%d-byte file read as %d bytes", size, len(text))
		}
	}
}

func TestDiffSeedsDuplicateTitlesFromTheShownTabByID(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })

	firstDir, secondDir := t.TempDir(), t.TempDir()
	first := filepath.Join(firstDir, "same.txt")
	second := filepath.Join(secondDir, "same.txt")
	if err := os.WriteFile(first, []byte("first\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte("second\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !a.openPathQuietly(first, string(editorTool.Plain)) {
		t.Fatal("first file did not open")
	}
	firstTab := a.ws.Current()
	if !a.openPathQuietly(second, string(editorTool.Plain)) {
		t.Fatal("second file did not open")
	}
	secondTab := a.ws.Current()
	if firstTab.Title() != secondTab.Title() {
		t.Fatalf("test setup titles differ: %q vs %q", firstTab.Title(), secondTab.Title())
	}
	if got := a.diffSeedText(); got != "second\n" {
		t.Fatalf("diff seed = %q, want the shown tab's text", got)
	}

	a.chooseTabToCompare()
	if len(a.tabItems) != 1 {
		t.Fatalf("compare choices = %+v, want only the other tab", a.tabItems)
	}
	option := side.TabOptions(a.ws.Tabs())
	if len(option) != 2 || option[0].Label == option[1].Label {
		t.Fatalf("tab options are not distinct: %+v", option)
	}
	id := a.tabIDs[a.tabItems[0].ID]
	if id != firstTab.ID() {
		t.Fatalf("compare choice ID = %d, want %d", id, firstTab.ID())
	}
	a.compareWithTab(id)
	d, ok := a.ws.Current().(*diff.Tab)
	if !ok {
		t.Fatal("compare with tab did not open a diff")
	}
	if d.Old().Text != "second\n" {
		t.Fatalf("diff old text = %q, want current tab text", d.Old().Text)
	}
	if d.New().Source != side.FromTab || d.New().Tab != firstTab.ID() {
		t.Fatalf("diff new side = source %v tab %d, want tab %d", d.New().Source, d.New().Tab, firstTab.ID())
	}
	if got, ok := a.textOfTabID(d.New().Tab); !ok || got != "first\n" {
		t.Fatalf("resolved new side = %q (%v), want first tab", got, ok)
	}
}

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
