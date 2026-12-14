package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/tools/notes"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestTutorialsFollowTheInterfaceLanguage(t *testing.T) {
	for _, test := range []struct {
		locale string
		want   string
	}{{"en", "Notebook guide"}, {"zh-Hans", "笔记指南"}} {
		t.Run(test.locale, func(t *testing.T) {
			t.Setenv("MYGO_LOCALE", test.locale)
			a, factories := commandTestApp(t, test.locale)
			a.tools.Bind(a.ws.Registry(), factories)
			t.Cleanup(func() { _ = a.ws.CloseAll() })
			dir := t.TempDir()
			a.store = settings.Open(filepath.Join(dir, "settings.json"))
			a.setNotesDir(dir, true)
			// The read the folder started lands before the notebook opens,
			// so that one answer does not arrive over another.
			readNotes(t, a)
			a.openGuides()
			readNotes(t, a)

			nb, ok := a.ws.Current().(*notes.Notebook)
			if !ok {
				t.Fatalf("the tutorials opened %T", a.ws.Current())
			}
			if nb.Len() == 0 {
				t.Fatal("no tutorial opened")
			}
			var found bool
			for _, e := range nb.Editors() {
				if strings.Contains(e.Title(), test.want) {
					found = true
				}
			}
			if !found {
				t.Errorf("no tutorial titled %q", test.want)
			}
			// Nothing was written into the notes folder: the settings file
			// beside it is the app's own, not a tutorial.
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range entries {
				if strings.HasSuffix(entry.Name(), ".md") {
					t.Errorf("the notes folder holds a tutorial: %s", entry.Name())
				}
			}
		})
	}
}

func TestGuidesAreSearchableByPinyin(t *testing.T) {
	t.Setenv("MYGO_LOCALE", "zh-Hans")
	a, factories := commandTestApp(t, "zh-Hans")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))
	a.setNotesDir(dir, true)
	readNotes(t, a)
	a.openGuides()
	readNotes(t, a)

	for _, query := range []string{"biji", "bj", "zhinan", "笔记"} {
		a.openNotesSearch()
		a.noteSearch.Query = query
		a.lastNoteQuery = ""
		tester := ui.NewTester(func(c *ui.Context) {
			c.DisableAnimations()
			a.notesSearchView(c)
		}, 700, 520)
		tester.Frame()
		if len(a.noteItems) == 0 {
			t.Errorf("%q found no guide", query)
			continue
		}
		// The folder's own notes rank above the guides, so the test asks
		// that a guide is found, and that the Chinese one is among them.
		found := false
		for _, item := range a.noteItems {
			if item.Title == "笔记指南" {
				found = true
			}
		}
		if !found {
			t.Errorf("%q did not find 笔记指南 among %d guides", query, len(a.noteItems))
		}
	}
}

func TestStartupDoesNotTouchTheNotesFolder(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))
	a.bar = workspace.NewBarState()

	// What the window does as it starts: the first tab, the settings, the
	// icons and the listeners — and no notes.
	a.open(a.defaultTool)
	a.applySettings()
	if a.notes != nil {
		t.Fatal("the notes folder was read as the window started")
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("the settings folder changed: %v", err)
	}
	// Opening the notebook with no folder chosen asks for one rather than
	// reading a folder nobody chose.
	a.open(notebookTool)
	a.loadNotes()
	if a.notes != nil {
		t.Fatal("the notebook read a folder this run never chose")
	}
	// A chosen folder is read, once.
	if !a.setNotesDir(t.TempDir(), true) {
		t.Fatal("the notes folder was not set")
	}
	a.loadNotes()
	readNotes(t, a)
	if a.notes == nil {
		t.Fatal("the chosen notes folder was not read")
	}
}
