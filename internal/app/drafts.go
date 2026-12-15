package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/Marlowick/DevTote/internal/core/fileio"
	"github.com/Marlowick/DevTote/internal/l10n"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// draft is the text of a document that was not saved, kept so that a crash
// does not lose it. A draft is only ever offered back: nothing is written to
// the document's own file without the person saving.
type draft struct {
	// Version is the shape of the file, so a newer app can tell.
	Version int `json:"version"`
	// Path is the document the text belongs to, empty for a new one.
	Path string `json:"path,omitempty"`
	// Tool and Mode are how the tab was shown.
	Tool string `json:"tool"`
	Mode string `json:"mode,omitempty"`
	// Text is what was typed; source is the recovery file it was read from.
	Text   string `json:"text"`
	source string
}

// draftsVersion is the draft file's shape.
const draftsVersion = 1

// maxDraftBytes bounds one draft. A document larger than this is a file, not
// a draft, and the cost of keeping it on every change is not worth it.
const maxDraftBytes = 1 << 20

// draftsDir returns the directory drafts are kept in, beside the settings.
func (a *App) draftsDir() string {
	if a.store == nil {
		return ""
	}
	dir := filepath.Dir(a.store.Path())
	if dir == "" || dir == "." {
		return ""
	}
	return filepath.Join(dir, "drafts")
}

// draftKey names a draft's file from the document it belongs to. Untitled
// tabs need separate files because they have no path to distinguish them.
func draftKey(path string, id workspace.TabID) string {
	if path == "" {
		if id == 0 {
			return "untitled"
		}
		return "untitled-" + strconv.Itoa(int(id))
	}
	sum := sha256.Sum256([]byte(path))
	return hex.EncodeToString(sum[:8])
}

// saveDraft keeps the text of a dirty document. It is called as the window
// closes, not on every keystroke: a draft is a recovery copy of what was
// left unsaved, not an autosave.
func (a *App) saveDraft(e *editorTool.Tab) {
	dir := a.draftsDir()
	path, text := e.Location(), e.Text()
	if dir == "" || strings.TrimSpace(text) == "" || len(text) > maxDraftBytes {
		return
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		log.Printf("app: drafts directory: %v", err)
		return
	}
	data, err := json.MarshalIndent(draft{
		Version: draftsVersion,
		Path:    path,
		Tool:    tabToolName(e),
		Mode:    string(e.Mode()),
		Text:    text,
	}, "", "  ")
	if err != nil {
		return
	}
	name := filepath.Join(dir, draftKey(path, e.ID())+".json")
	// A draft holds the words of a document, so it is written readable by
	// its owner only.
	if err := fileio.WriteFileAtomic(name, append(data, '\n'), 0o600); err != nil {
		log.Printf("app: write draft: %v", err)
	}
}

// dropDraft forgets the draft of a file that was saved. An untitled tab
// keeps its own, under the key of its ID: nothing about the save tells whose
// it was, so it stays until the tab closes clean or the draft is spent.
func (a *App) dropDraft(path string) {
	dir := a.draftsDir()
	if dir == "" || path == "" {
		return
	}
	_ = os.Remove(filepath.Join(dir, draftKey(path, 0)+".json"))
}

// dropDraftOf forgets the draft of a tab that was saved: the one of the file
// it now has, the one it had under the name it had before a Save As moved
// it, and an untitled draft under the tab's ID. A tab whose text is still
// unsaved keeps nothing to restore, so an empty document does not keep its
// draft either.
func (a *App) dropDraftOf(e *editorTool.Tab, previousPaths ...string) {
	if e == nil {
		return
	}
	dir := a.draftsDir()
	if dir == "" {
		return
	}
	if path := e.Location(); path != "" {
		_ = os.Remove(filepath.Join(dir, draftKey(path, 0)+".json"))
	}
	for _, path := range previousPaths {
		a.dropDraft(path)
	}
	_ = os.Remove(filepath.Join(dir, draftKey("", e.ID())+".json"))
}

// saveDirtyDrafts writes a draft for every open editor with unsaved
// changes, before the tabs close. The notebook is left out: it writes each
// note a person finished, and a half-written note is not a file of its own
// for the app to put back.
func (a *App) saveDirtyDrafts() {
	for _, tab := range a.ws.Tabs() {
		e, ok := tab.(*editorTool.Tab)
		if !ok {
			continue
		}
		if !e.Dirty() {
			continue
		}
		a.saveDraft(e)
	}
}

// drafts returns the drafts on disk, newest first, for the recovery dialog.
func (a *App) drafts() []draft {
	dir := a.draftsDir()
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	type kept struct {
		draft
		modified int64
	}
	found := make([]kept, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path) //nolint:gosec // The app wrote this file in its own directory.
		if err != nil {
			continue
		}
		var d draft
		if err := json.Unmarshal(data, &d); err != nil || d.Version != draftsVersion || d.Text == "" {
			continue
		}
		d.source = path
		info, err := entry.Info()
		if err != nil {
			continue
		}
		found = append(found, kept{draft: d, modified: info.ModTime().UnixNano()})
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].modified > found[j].modified })
	out := make([]draft, 0, len(found))
	for _, d := range found {
		out = append(out, d.draft)
	}
	return out
}

// restoreDrafts reopens what was left unsaved on its own, without the
// workspace snapshot: a recovery that keeps only the words.
func (a *App) restoreDrafts() { a.restoreSession() }

// restoreUntitledDraft reopens a new document whose words were never saved,
// from the draft it was left in.
func (a *App) restoreUntitledDraft(d draft) bool {
	name := d.Tool
	if name == "" {
		name = string(editorTool.Plain)
	}
	tab, err := a.ws.Open(name)
	if err != nil {
		return false
	}
	e, ok := tab.(*editorTool.Tab)
	if !ok {
		return false
	}
	if d.Mode != "" {
		e.SetMode(editorTool.Mode(d.Mode))
	}
	e.SetText(d.Text)
	return true
}

// draftPrompt tells the person, once, that unsaved work was put back.
func (a *App) draftPrompt(count int) {
	if count <= 0 {
		return
	}
	a.toast(l10n.Tf("app.draftsRestored", map[string]any{"count": count}))
}
