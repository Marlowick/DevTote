package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Marlowick/DevTote/internal/core/diagram"
	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/editor/merMarkdown"
	"github.com/Marlowick/DevTote/internal/tools/editor/plantuml"
	"github.com/Marlowick/DevTote/internal/tools/editor/qr"
	"github.com/Marlowick/DevTote/internal/tools/notes"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// reloadTestApp opens a notebook with one edited card in a remembered notes
// folder, ready for a settings reload or helper check to run against it.
func reloadTestApp(t *testing.T) (*App, string, string, *notes.Notebook, *notes.Editor) {
	t.Helper()
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.bar = workspace.NewBarState()

	oldQR, oldMermaid, oldPlantUML := qr.Command, merMarkdown.Command, plantuml.Command
	oldCommands := map[diagram.Language]string{}
	for lang, command := range diagram.Commands {
		oldCommands[lang] = command
	}
	t.Cleanup(func() {
		qr.Command, merMarkdown.Command, plantuml.Command = oldQR, oldMermaid, oldPlantUML
		for lang, command := range oldCommands {
			diagram.Commands[lang] = command
		}
	})

	settingsPath := filepath.Join(t.TempDir(), "settings.json")
	a.store = settings.Open(settingsPath)
	// Keep helper checks instant: none of the optional programs need to
	// start for a note reload test.
	missingHelper := filepath.Join(t.TempDir(), "missing-helper")
	for _, key := range []string{"mermaid", "plantuml", "qr"} {
		if err := a.store.SetCommand(key, missingHelper); err != nil {
			t.Fatal(err)
		}
	}
	oldDir := t.TempDir()
	if !a.setNotesDir(oldDir, true) {
		t.Fatal("the notes folder was not set")
	}
	readNotes(t, a)

	a.open(notebookTool)
	nb := a.notebookTab()
	if nb == nil {
		t.Fatal("the notebook did not open")
	}
	path := filepath.Join(oldDir, "note.md")
	if err := os.WriteFile(path, []byte("# Note\n\nOld.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nb.Append(notes.Note{Path: path, Title: "Note", Text: "# Note\n\nOld.\n"})
	ed := nb.Editors()[0]
	ed.SetText("# Note\n\nUnsaved edit.\n")
	return a, settingsPath, oldDir, nb, ed
}

// writeNotesDirSetting edits the settings file as an outside change, without
// touching the app's open store.
func writeNotesDirSetting(t *testing.T, path, dir string) {
	t.Helper()
	store := settings.Open(path)
	if err := store.SetNotesDir(dir); err != nil {
		t.Fatal(err)
	}
}

func waitHelperProbes(t *testing.T, a *App) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		probed, probing := a.helpersState()
		if probed && !probing {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("helper probes did not finish")
}

func hasErrorToast(a *App, title string) bool {
	for _, toast := range a.toasts {
		if toast.Type == "error" && toast.Title == title {
			return true
		}
	}
	return false
}

var settingsReloadActions = []struct {
	name string
	run  func(*testing.T, *App)
}{
	{name: "reload settings", run: func(_ *testing.T, a *App) { a.reloadSettings() }},
	{name: "check helpers again", run: func(t *testing.T, a *App) {
		a.checkHelpersAgain()
		waitHelperProbes(t, a)
	}},
}

func TestReloadUnchangedNotesDirKeepsNotebookCards(t *testing.T) {
	for _, action := range settingsReloadActions {
		t.Run(action.name, func(t *testing.T) {
			a, _, oldDir, nb, ed := reloadTestApp(t)
			action.run(t, a)

			if nb.Len() != 1 || nb.Editors()[0] != ed {
				t.Fatalf("notebook cards after reload = %d, want the edited card kept", nb.Len())
			}
			if got := ed.Text(); got != "# Note\n\nUnsaved edit.\n" {
				t.Fatalf("edited note text after reload = %q, want it preserved", got)
			}
			if got := a.notesDir(); !sameDir(got, oldDir) {
				t.Fatalf("notes dir after reload = %q, want %q", got, oldDir)
			}
			if hasErrorToast(a, l10n.T("notes.switchWhileEditing")) {
				t.Fatalf("unchanged reload reported a folder switch: %+v", a.toasts)
			}
		})
	}
}

func TestReloadChangedNotesDirWaitsForUnsavedNotes(t *testing.T) {
	for _, action := range settingsReloadActions {
		t.Run(action.name+"/edited", func(t *testing.T) {
			a, settingsPath, oldDir, nb, ed := reloadTestApp(t)
			newDir := t.TempDir()
			writeNotesDirSetting(t, settingsPath, newDir)
			action.run(t, a)

			if got := ed.Text(); got != "# Note\n\nUnsaved edit.\n" {
				t.Fatalf("edited note text = %q, want unsaved edit preserved", got)
			}
			if nb.Len() != 1 || nb.Editors()[0] != ed {
				t.Fatalf("notebook cards = %d, want the edited card kept", nb.Len())
			}
			if got := nb.Dir(); !sameDir(got, oldDir) {
				t.Fatalf("notebook dir = %q, want old %q", got, oldDir)
			}
			if got := a.opts.NotesDir; !sameDir(got, oldDir) {
				t.Fatalf("applied notes dir = %q, want old %q", got, oldDir)
			}
			if !hasErrorToast(a, l10n.T("notes.switchWhileEditing")) {
				t.Fatalf("toasts = %+v, want switch-while-editing refusal", a.toasts)
			}

			// Once the edit is written, the same changed setting reloads.
			if err := ed.Save(); err != nil {
				t.Fatal(err)
			}
			action.run(t, a)
			if nb.Len() != 0 {
				t.Fatalf("notebook kept %d old cards after a clean folder switch", nb.Len())
			}
			if got := nb.Dir(); !sameDir(got, newDir) {
				t.Fatalf("notebook dir after clean switch = %q, want %q", got, newDir)
			}
			if got := a.opts.NotesDir; !sameDir(got, newDir) {
				t.Fatalf("applied notes dir after clean switch = %q, want %q", got, newDir)
			}
			readNotes(t, a)
		})

		t.Run(action.name+"/new", func(t *testing.T) {
			a, settingsPath, oldDir, nb, _ := reloadTestApp(t)
			// A new note waits for its first save; a folder switch must not
			// clear it away either.
			nb.Remove(0)
			if _, err := nb.NewNote(); err != nil {
				t.Fatal(err)
			}
			newDir := t.TempDir()
			writeNotesDirSetting(t, settingsPath, newDir)
			action.run(t, a)

			if nb.Len() != 1 {
				t.Fatalf("notebook holds %d cards, want the new note kept", nb.Len())
			}
			newNote := nb.Editors()[0]
			if !newNote.IsNew() {
				t.Fatal("the unsaved new note lost its new-note state")
			}
			if got := nb.Dir(); !sameDir(got, oldDir) {
				t.Fatalf("notebook dir = %q, want old %q", got, oldDir)
			}
			if !hasErrorToast(a, l10n.T("notes.switchWhileEditing")) {
				t.Fatalf("toasts = %+v, want switch-while-editing refusal", a.toasts)
			}
		})
	}
}
