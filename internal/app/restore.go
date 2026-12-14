package app

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	"github.com/Marlowick/DevTote/internal/core/fileio"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// workspaceSnapshot is what the app remembers of the open tabs so that a
// restart lands where the last run left off. It holds paths and state, never
// text: an unsaved document is restored as a draft, not as a tab that looks
// saved.
type workspaceSnapshot struct {
	// Version is the shape of the snapshot. A file of another version is
	// ignored rather than half read.
	Version int `json:"version"`
	// Tabs are the files that were open, in tab-bar order.
	Tabs []tabSnapshot `json:"tabs,omitempty"`
	// Active is the place of the tab shown. It counts the files of the
	// snapshot, not the tabs a restore opens: a file that has gone, or one
	// that shares a tab with its draft, would otherwise move it.
	Active int `json:"active"`
}

// tabSnapshot is one open file and how it was shown.
type tabSnapshot struct {
	// Tool is the stable name of the tab's tool.
	Tool string `json:"tool"`
	// Path is the file, empty for a tab that never had one.
	Path string `json:"path,omitempty"`
	// Mode is the editor's language mode, for a tab that is an editor.
	Mode string `json:"mode,omitempty"`
}

// workspaceVersion is the snapshot's shape. It changes only with a reader
// that understands the new shape.
const workspaceVersion = 1

// snapshotPath returns where the snapshot lives, beside the settings.
func (a *App) snapshotPath() string {
	if a.store == nil {
		return ""
	}
	dir := filepath.Dir(a.store.Path())
	if dir == "" || dir == "." {
		return ""
	}
	return filepath.Join(dir, "workspace.json")
}

// saveWorkspace writes what is open, atomically: a crash while writing
// leaves the snapshot before it. It never stores text, so a document is
// never restored as though it had been saved.
func (a *App) saveWorkspace() {
	path := a.snapshotPath()
	if path == "" {
		return
	}
	snap := workspaceSnapshot{Version: workspaceVersion, Active: -1}
	for i, tab := range a.ws.Tabs() {
		entry := tabSnapshot{Tool: tabToolName(tab)}
		if entry.Tool == "" {
			continue
		}
		if saver, ok := tab.(workspace.Saver); ok {
			entry.Path = saver.Location()
		}
		if e, ok := tab.(*editorTool.Tab); ok {
			entry.Mode = string(e.Mode())
		}
		// A tab with neither a path nor a tool worth reopening is not
		// remembered: an empty editor is what a restart opens anyway.
		if entry.Path == "" {
			continue
		}
		if i == a.ws.Active() {
			// The tab shown, by the place it takes among the files
			// remembered rather than among the tabs.
			snap.Active = len(snap.Tabs)
		}
		snap.Tabs = append(snap.Tabs, entry)
	}
	if len(snap.Tabs) == 0 {
		_ = os.Remove(path)
		return
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		log.Printf("app: workspace snapshot: %v", err)
		return
	}
	if err := fileio.WriteFileAtomic(path, append(data, '\n'), 0o600); err != nil {
		log.Printf("app: write workspace snapshot: %v", err)
	}
}

// restoreSession puts the last run back: the files it had open, and the
// words it left unsaved, in one pass.
//
// The two are read together because they name the same documents. Restoring
// them one after the other opened a file with a draft twice — the version on
// disk, then the draft — and set the active tab by an index that the draft
// had already moved. Here each document is opened once, and the draft is
// laid over it as an unsaved edit.
//
// A file that has gone is skipped rather than reported: a restart is not the
// place to complain about a deleted file.
func (a *App) restoreSession() {
	snap, ok := a.readWorkspace()
	drafts := a.drafts()
	if !ok && len(drafts) == 0 {
		return
	}
	// The drafts of files that are still on disk, by path, newest first: a
	// draft of a file that has gone is dropped rather than restored, since
	// there is no document to save it back into.
	withDraft := make(map[string]draft, len(drafts))
	for _, d := range drafts {
		if d.Path == "" {
			continue
		}
		if _, err := os.Stat(d.Path); err != nil {
			_ = os.Remove(d.source)
			continue
		}
		if _, seen := withDraft[d.Path]; !seen {
			withDraft[d.Path] = d
		}
	}
	active := -1
	opened := 0
	for _, entry := range snap.Tabs {
		if entry.Path == "" {
			continue
		}
		if _, err := os.Stat(entry.Path); err != nil {
			// It went since the draft above was checked.
			continue
		}
		at := a.ws.Len()
		var e *editorTool.Tab
		if d, ok := withDraft[entry.Path]; ok {
			e = a.restoreDrafted(entry.Path, entry.Mode, d)
			delete(withDraft, entry.Path)
		} else if a.openPathQuietly(entry.Path, entry.Mode) {
			e, _ = a.ws.Current().(*editorTool.Tab)
		}
		if e == nil {
			continue
		}
		if opened == snap.Active {
			active = at
		}
		opened++
	}
	// A document with a draft but no tab in the snapshot: its tab was not
	// one a restart remembers, and the words are worth more than the tab's
	// place in the bar.
	for path, d := range withDraft {
		if a.restoreDrafted(path, d.Mode, d) == nil {
			delete(withDraft, path)
			continue
		}
		if active < 0 {
			active = a.ws.Len() - 1
		}
	}
	restored := 0
	for _, d := range drafts {
		if d.Path != "" {
			restored++
			continue
		}
		if !a.restoreUntitledDraft(d) {
			continue
		}
		_ = os.Remove(d.source)
		restored++
	}
	if active >= 0 && active < a.ws.Len() {
		a.ws.SetActive(active)
	}
	a.draftPrompt(restored)
	if opened > 0 || restored > 0 {
		a.draw()
	}
}

// restoreDrafted opens a file with the words a draft kept for it, as a tab
// marked unsaved: the file is read so that its mode and its saved text are
// the ones on disk, and the draft is laid over them as the edit since.
func (a *App) restoreDrafted(path, mode string, d draft) *editorTool.Tab {
	if !a.openPathQuietly(path, mode) {
		return nil
	}
	e, ok := a.ws.Current().(*editorTool.Tab)
	if !ok {
		return nil
	}
	if e.Text() != d.Text {
		e.SetText(d.Text)
	}
	return e
}

// readWorkspace reads the snapshot, reporting whether it could be used.
func (a *App) readWorkspace() (workspaceSnapshot, bool) {
	path := a.snapshotPath()
	if path == "" {
		return workspaceSnapshot{}, false
	}
	data, err := os.ReadFile(path) //nolint:gosec // The app wrote this file in its own data directory.
	if err != nil {
		return workspaceSnapshot{}, false
	}
	var snap workspaceSnapshot
	if err := json.Unmarshal(data, &snap); err != nil || snap.Version != workspaceVersion {
		log.Printf("app: ignoring a workspace snapshot this version cannot read")
		return workspaceSnapshot{}, false
	}
	return snap, true
}

// openPathQuietly opens a file the last run had open, without recording it
// again or reporting what a missing file is not worth reporting. mode names
// the language mode it was read in, which opening the file would otherwise
// choose from its extension.
func (a *App) openPathQuietly(path, mode string) bool {
	tab, err := a.ws.Open(string(editorTool.Plain))
	if err != nil {
		return false
	}
	e, ok := tab.(*editorTool.Tab)
	if !ok {
		return false
	}
	if err := e.Load(path); err != nil {
		if _, cerr := a.ws.CloseTab(tab); cerr != nil {
			log.Printf("app: close the empty tab: %v", cerr)
		}
		return false
	}
	e.Buffer().MarkSaved()
	if mode != "" {
		e.SetMode(editorTool.Mode(mode))
	}
	// The note the file is: a document read from the person's notes folder
	// draws its diagrams without asking. A tab made here was not opened
	// through App.open, which is where the others learn the folder.
	if dir := a.notesDirValue(); dir != "" {
		e.SetNotesFolder(dir)
	}
	return true
}

// tabToolName returns the stable tool a tab belongs to, empty for a tab
// that is not restored.
func tabToolName(tab workspace.Tab) string {
	switch t := tab.(type) {
	case *editorTool.Tab:
		return string(t.Mode())
	default:
		return ""
	}
}
