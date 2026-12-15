package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/tools/notes"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestNotesDirectorySettingIsAppliedAndPersisted(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	path := filepath.Join(t.TempDir(), "settings.json")
	a.store = settings.Open(path)
	dir := filepath.Join(t.TempDir(), "notes")
	if !a.setNotesDir(dir, true) {
		t.Fatal("the notes folder was not set")
	}
	readNotes(t, a)
	if a.notesDir() != dir {
		t.Fatalf("notesDir = %q, want %q", a.notesDir(), dir)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal(err)
	}
	if got := a.store.Data().NotesDir; got != dir {
		t.Fatalf("stored notesDir = %q, want %q", got, dir)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(string(data), `"notesDir"`) {
		t.Fatalf("settings = %q, want notesDir", data)
	}
}

func TestNotesDirectorySwitchDoesNotMoveOldFiles(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	a.open(notebookTool)
	nb, ok := a.ws.Current().(*notes.Notebook)
	if !ok {
		t.Fatal("the notebook did not open")
	}
	oldDir, newDir := t.TempDir(), t.TempDir()
	nb.SetNotesDir(oldDir)
	path := filepath.Join(oldDir, "one.md")
	if err := os.WriteFile(path, []byte("# One\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nb.Append(notes.Note{Path: path, Title: "One", Text: "# One\n"})
	if !a.setNotesDir(newDir, false) {
		t.Fatal("the notes directory did not switch")
	}
	if nb.Len() != 0 {
		t.Fatal("the old notebook cards followed the directory switch")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the old note was moved: %v", err)
	}
}

func contains(s, part string) bool {
	return strings.Contains(s, part)
}

// storedNotesDir reads the notes folder from settings.json after decoding,
// so a Windows path (whose backslashes JSON escapes) is compared as the
// path it represents rather than as raw JSON text.
func storedNotesDir(path string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	var dataSettings settings.Settings
	if err := json.Unmarshal(data, &dataSettings); err != nil || dataSettings.NotesDir == "" {
		return "", false
	}
	return dataSettings.NotesDir, true
}

func TestFirstNotesUseAsksForAFolderAndRemembersIt(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	dir := t.TempDir()
	a.store = settings.Open(filepath.Join(dir, "settings.json"))
	chosen := filepath.Join(dir, "my-notes")

	asked := make(chan struct{}, 1)
	// The answer comes back through a window update; a test has no window,
	// so it is carried out where it lands.
	a.reloadInline = true
	a.openDialog = func(opts mygo.OpenDialogOptions) ([]string, error) {
		if !opts.Directory {
			t.Errorf("the chooser does not ask for a folder")
		}
		asked <- struct{}{}
		return []string{chosen}, nil
	}

	// A first run has no folder in the settings: reading the notes asks for
	// one instead.
	a.open(notebookTool)
	a.loadNotes()
	select {
	case <-asked:
	case <-time.After(2 * time.Second):
		t.Fatal("the first use of notes did not ask for a folder")
	}
	// The chooser answers through the app's reload, which this test carries
	// out where it lands; what it did is read where the answer wrote it,
	// and the tabs are closed by the answer's own goroutine rather than by
	// a cleanup that could run while it is still there.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		a.reload(func() {})
		if _, err := os.Stat(chosen); err == nil {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, err := os.Stat(chosen); err != nil {
		t.Fatalf("the chosen folder was not made: %v", err)
	}
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if got, ok := storedNotesDir(filepath.Join(dir, "settings.json")); ok && sameDir(got, chosen) {
			// The answer's goroutine finishes once it has drawn: everything
			// a test shares with it is left alone from here.
			time.Sleep(200 * time.Millisecond)
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	t.Fatalf("stored settings = %s (%v), want %q", data, err, chosen)
}

func TestFirstNewNoteWaitsForTheFolderItNeeds(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	settingsPath := filepath.Join(t.TempDir(), "settings.json")
	a.store = settings.Open(settingsPath)
	a.bar = workspace.NewBarState()
	// The answer comes back through a window update; a test has no window,
	// so it is carried out where it lands.
	a.reloadInline = true

	dir := filepath.Join(t.TempDir(), "notes")
	asked := 0
	answered := make(chan struct{}, 1)
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) {
		asked++
		answered <- struct{}{}
		return []string{dir}, nil
	}

	// No folder yet: the press asks. What it waits for is not read here —
	// the answer's goroutine is already on its way — only what the dialog
	// was asked, which is the folder itself.
	a.newNote()
	// The answer comes back from the dialog's goroutine and is carried out
	// at once, as Window.Update does without a view to defer to. The
	// channels are what the test reads instead of the app's fields, which
	// that goroutine writes.
	select {
	case <-answered:
	case <-time.After(5 * time.Second):
		t.Fatal("the answer never came back")
	}
	// The dialog's goroutine carries the answer out — it makes the folder
	// and applies it to the settings — and then makes the note. A test
	// shares no state with that goroutine, so what it did is read here from
	// the settings file and the folder it named, and the note it opened is
	// left to the end of the run.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("the chosen folder was not made: %v", err)
	}
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if got, ok := storedNotesDir(settingsPath); ok && sameDir(got, dir) {
			// The answer's goroutine finishes once it has made the note and
			// drawn: the tabs are left to it from here.
			time.Sleep(200 * time.Millisecond)
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	data, err := os.ReadFile(settingsPath)
	t.Errorf("stored settings = %s (%v), want the chosen folder %q", data, err, dir)
}

func TestNotesDirFromSettingsLoadsAfterRestart(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })

	dir := t.TempDir()
	notesDir := filepath.Join(dir, "notes")
	if err := os.MkdirAll(notesDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(notesDir, "saved.md"), []byte("# Saved\n\nSaved prose.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(dir, "settings.json")
	store := settings.Open(settingsPath)
	if err := store.SetNotesDir(notesDir); err != nil {
		t.Fatal(err)
	}
	a.opts.SettingsPath = settingsPath
	a.loadSettings()

	a.loadNotes()
	readNotes(t, a)
	if a.notes == nil {
		t.Fatal("notes folder from settings was never read")
	}
	a.openNotesSearch()
	found := false
	for _, item := range a.noteItems {
		if item.Title == "Saved" {
			found = true
		}
	}
	if !found {
		t.Fatalf("search items after restart = %+v, want Saved", a.noteItems)
	}

	a.noteSearch.Open = false
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return nil, nil }
	a.newNote()
	nb := a.notebookTab()
	if nb == nil || nb.Len() != 1 {
		t.Fatalf("new note after restart: notebook=%v len=%d", nb != nil, func() int {
			if nb == nil {
				return -1
			}
			return nb.Len()
		}())
	}
}

func TestNotesSearchWithoutFolderShowsChooseAction(t *testing.T) {
	a, _ := commandTestApp(t, "en")
	a.bar = workspace.NewBarState()
	a.reloadInline = true
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return nil, nil }
	a.openNotesSearch()
	time.Sleep(30 * time.Millisecond)
	a.reload(func() {})
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.notesSearchView(c)
	}, 700, 500)
	tester.Frame()
	if !tester.HasText(l10nText("notes.noFolderTitle")) || !tester.HasText(l10nText("notes.chooseFolder")) {
		t.Fatalf("no-folder notes palette = %q, want a choose-folder state", tester.Texts())
	}
}

func TestNewNoteAfterRestartLoadsConfiguredNotesFolder(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()

	dir := t.TempDir()
	notesDir := filepath.Join(dir, "notes")
	if err := os.MkdirAll(notesDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(notesDir, "saved.md"), []byte("# Saved\n\nSaved prose.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(dir, "settings.json")
	store := settings.Open(settingsPath)
	if err := store.SetNotesDir(notesDir); err != nil {
		t.Fatal(err)
	}
	a.opts.SettingsPath = settingsPath
	a.loadSettings()
	if a.notes != nil {
		t.Fatal("startup read the notes folder eagerly")
	}

	// The person goes straight to New note; no search has loaded the index.
	a.newNote()
	readNotes(t, a)
	nb := a.notebookTab()
	if nb == nil || nb.Len() != 1 {
		t.Fatalf("new note after restart: notebook=%v len=%d", nb != nil, func() int {
			if nb == nil {
				return -1
			}
			return nb.Len()
		}())
	}
	if got := filepath.Dir(nb.Editors()[0].Path()); filepath.Clean(got) != filepath.Clean(notesDir) {
		t.Fatalf("new note path = %q, want inside %q", nb.Editors()[0].Path(), notesDir)
	}
	for _, toast := range a.toasts {
		t.Errorf("unexpected toast: %s", toast.Title)
	}
}

func TestGuidesBeforeFirstNewNoteAsksForNotesFolder(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.reloadInline = true

	root := t.TempDir()
	a.store = settings.Open(filepath.Join(root, "settings.json"))
	a.openGuides()
	readNotes(t, a)
	guideNotebook := a.notebookTab()
	if guideNotebook == nil || guideNotebook.Len() == 0 {
		t.Fatal("the tutorials did not open")
	}

	chosen := filepath.Join(root, "my-notes")
	asked := make(chan struct{}, 1)
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) {
		asked <- struct{}{}
		return []string{chosen}, nil
	}
	a.newNote()
	select {
	case <-asked:
	case <-time.After(3 * time.Second):
		t.Fatal("New Note after the tutorials did not ask for a notes folder")
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if guideNotebook.Len() == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if guideNotebook.Len() != 1 {
		t.Fatalf("notebook holds %d notes after choosing a folder, want 1", guideNotebook.Len())
	}
	if got := filepath.Dir(guideNotebook.Editors()[0].Path()); filepath.Clean(got) != filepath.Clean(chosen) {
		t.Fatalf("new note path = %q, want inside chosen folder %q", guideNotebook.Editors()[0].Path(), chosen)
	}
	// New Note ran as the folder read landed; wait for that read and its
	// queued work to finish before closing the tabs.
	readNotes(t, a)
}

func TestNotesSearchAfterGuidesStillAsksForFolder(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()
	a.reloadInline = true
	a.store = settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	a.openGuides()
	readNotes(t, a)
	if a.notes == nil || a.notes.Dir != "" {
		t.Fatalf("guide index = %+v, want guide-only index", a.notes)
	}
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return nil, nil }
	a.openNotesSearch()
	time.Sleep(30 * time.Millisecond)
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		a.notesSearchView(c)
	}, 700, 500)
	tester.Frame()
	if !tester.HasText(l10nText("notes.noFolderTitle")) {
		t.Fatalf("search after tutorials = %q, want a choose-folder state", tester.Texts())
	}
}
