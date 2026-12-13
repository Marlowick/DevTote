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
	// Active is the place of the tab shown.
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
	snap := workspaceSnapshot{Version: workspaceVersion, Active: a.ws.Active()}
	for _, tab := range a.ws.Tabs() {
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

// restoreWorkspace opens the files the last run had open, after the first
// tab. A file that has gone is skipped rather than reported: a restart is
// not the place to complain about a deleted file.
func (a *App) restoreWorkspace() {
	snap, ok := a.readWorkspace()
	if !ok || len(snap.Tabs) == 0 {
		return
	}
	opened := 0
	for _, entry := range snap.Tabs {
		if entry.Path == "" {
			continue
		}
		if _, err := os.Stat(entry.Path); err != nil {
			continue
		}
		if a.openPathQuietly(entry.Path, entry.Mode) {
			opened++
		}
	}
	if opened > 0 && snap.Active >= 0 && snap.Active < a.ws.Len() {
		a.ws.SetActive(snap.Active)
	}
	if opened > 0 {
		a.draw()
	}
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
