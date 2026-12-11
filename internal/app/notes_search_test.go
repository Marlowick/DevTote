package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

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
