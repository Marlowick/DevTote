package app

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/notes"
)

func noteSearchTestApp(t *testing.T, query string) *App {
	t.Helper()
	t.Setenv("MYGO_LOCALE", "en")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "guide.md"), []byte("---\ntitle: Markdown guide\ntags: [guide, markdown]\n---\n\n# Markdown guide\n\nStatus: open.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other.md"), []byte("# Another note\n\nalpha beta.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ix, err := notes.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{notes: ix, notePaths: make(map[string]notes.Note)}
	a.noteSearch = noteSearchState{Open: true, Query: query}
	a.lastNoteQuery = query
	a.refreshNoteItems(query)
	return a
}

func TestNoteSearchPaletteShowsAdvancedQueries(t *testing.T) {
	for _, query := range []string{"tag:guide", "title:another", `body:"alpha beta"`, `/status:\s*open/`} {
		t.Run(query, func(t *testing.T) {
			a := noteSearchTestApp(t, query)
			if len(a.noteItems) == 0 {
				t.Fatalf("%q found no notes before the palette", query)
			}
			tester := ui.NewTesterWith(func(c *ui.Context) {
				a.notesSearchView(c)
			}, 700, 500, ui.TesterOptions{})
			tester.Frame()
			if !tester.HasText(l10n.T("notes.search.syntaxHint")) {
				t.Errorf("notes search palette does not show the query syntax hint: %q", tester.Texts())
			}
			options := 0
			for _, item := range tester.AccessAll() {
				if item.Role == ui.RoleOption {
					options++
				}
			}
			if options == 0 {
				t.Errorf("%q has notes but the palette shows no option", query)
			}
		})
	}
}

func TestNoteSearchPaletteSitsAtTheTop(t *testing.T) {
	a := noteSearchTestApp(t, "")
	tester := ui.NewTesterWith(func(c *ui.Context) {
		a.notesSearchView(c)
	}, 700, 500, ui.TesterOptions{})
	tester.Frame()
	for _, item := range tester.AccessAll() {
		if item.Role != ui.RoleComboBox {
			continue
		}
		if item.Bounds.Y > 40 {
			t.Fatalf("search field top = %v, want it at the window's top", item.Bounds.Y)
		}
		return
	}
	t.Fatal("the palette has no search field")
}

func TestNotesSearchResultsScrollWithPointer(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "en")
	dir := t.TempDir()
	for i := 0; i < 12; i++ {
		path := filepath.Join(dir, fmt.Sprintf("note%02d.md", i))
		text := fmt.Sprintf("---\ntitle: Note %02d\n---\n\n# Note %02d\n\nProse %d.\n", i, i, i)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ix, err := notes.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{notes: ix, notePaths: make(map[string]notes.Note)}
	a.noteSearch = noteSearchState{Open: true}
	a.refreshNoteItems("")
	tester := ui.NewTesterWith(func(c *ui.Context) {
		a.notesSearchView(c)
	}, 700, 500, ui.TesterOptions{})
	tester.Frame()
	if a.noteSearch.scroll.MaxY <= 0 {
		t.Fatalf("list is not scrollable: %+v", a.noteSearch.scroll)
	}
	list, ok := tester.AccessByRole(ui.RoleListBox, l10n.T("notes.search.label"))
	if !ok {
		t.Fatal("notes list is not in the accessibility tree")
	}
	r := list.Bounds
	tester.Scroll(r.X+r.W/2, r.Y+r.H/2, 0, 120)
	tester.Frame()
	if got := a.noteSearch.scroll.Y; got <= 0 {
		t.Fatalf("wheel did not scroll the notes list: %+v", a.noteSearch.scroll)
	}
	before := a.noteSearch.scroll.Y
	tester.Frame()
	if got := a.noteSearch.scroll.Y; got != before {
		t.Fatalf("scroll position changed after the frame: %.1f -> %.1f", before, got)
	}
	// A mouse wheel's notched glide scrolls too and is not pulled back.
	a.noteSearch.scroll.Y = 0
	tester.Frame()
	tester.Wheel(r.X+r.W/2, r.Y+r.H/2, 0, 120)
	tester.Advance(300 * time.Millisecond)
	tester.Frame()
	if got := a.noteSearch.scroll.Y; got <= 0 {
		t.Fatalf("wheel did not scroll the notes list: %+v", a.noteSearch.scroll)
	}

	// Moving the keyboard choice brings the chosen row back into view.
	a.noteSearch.scroll.Y = 120
	tester.Frame()
	tester.Key(0, ui.KeyDown)
	tester.Frame()
	if got := a.noteSearch.scroll.Y; got >= 120 {
		t.Fatalf("Down did not move the list to the chosen row: %.1f", got)
	}
}
