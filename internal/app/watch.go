package app

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/side"
	"github.com/Marlowick/DevTote/internal/tools/diff"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
)

// watchInterval is how often the open files are compared with what is on
// disk. A stat per file is cheap; asking more often would show a change
// before the program that made it finished writing.
const watchInterval = 3 * time.Second

// watchFiles compares the open files with the disk, and asks what to do when
// one changed elsewhere. It runs from the view, which is where a clock lives,
// and asks at most once per interval.
func (a *App) watchFiles(c *ui.Context) {
	now := c.Now()
	if now.Sub(a.watchedAt) < watchInterval {
		return
	}
	a.watchedAt = now
	for _, changed := range a.changedEditors() {
		if a.askingAbout[changed.path] {
			continue
		}
		a.askingAbout[changed.path] = true
		a.askFileChanged(changed.path)
	}
}

// changedEditors returns the tabs whose file changed outside the app.
func (a *App) changedEditors() []*editorTabWithPath {
	out := make([]*editorTabWithPath, 0)
	for _, tab := range a.ws.Tabs() {
		e, ok := tab.(*editorTool.Tab)
		if !ok || !e.Changed() {
			continue
		}
		out = append(out, &editorTabWithPath{tab: e, path: e.Location()})
	}
	return out
}

// editorTabWithPath pairs an editor with the file that changed.
type editorTabWithPath struct {
	tab  *editorTool.Tab
	path string
}

// askFileChanged asks what to do about a file changed elsewhere: read it
// again, keep what the tab holds, or compare the two.
func (a *App) askFileChanged(path string) {
	win := a.win
	go func() {
		result, err := a.message(mygo.MessageOptions{
			Parent:        win,
			Type:          mygo.MessageQuestion,
			Title:         l10n.T("app.fileChangedTitle"),
			Message:       l10n.Tf("app.fileChangedMessage", map[string]any{"path": path}),
			Detail:        l10n.T("app.fileChangedDetail"),
			Buttons:       []string{l10n.T("app.fileChangedReload"), l10n.T("app.fileChangedKeep"), l10n.T("app.fileChangedCompare")},
			DefaultButton: 0,
			CancelButton:  1,
		})
		a.reload(func() {
			delete(a.askingAbout, path)
			if err != nil {
				return
			}
			a.applyFileChoice(path, result.Button)
		})
	}()
}

// applyFileChoice carries out what was answered about a changed file.
func (a *App) applyFileChoice(path string, button int) {
	e := a.editorWithPath(path)
	if e == nil {
		return
	}
	switch button {
	case 0:
		if err := e.Reload(); err != nil {
			a.toastError(l10n.Tf("file.openFailed", map[string]any{"error": err.Error()}))
			return
		}
		a.dropDraft(path)
		a.draw()
	case 2:
		a.openCompareWithDisk(e, path)
	}
	// Keeping the tab's text is the default: nothing to do, and the
	// question is asked again only if the file changes again.
}

// editorWithPath returns the open editor of a file, if it is still open.
func (a *App) editorWithPath(path string) *editorTool.Tab {
	for _, tab := range a.ws.Tabs() {
		if e, ok := tab.(*editorTool.Tab); ok && e.Location() == path {
			return e
		}
	}
	return nil
}

// openCompareWithDisk offers the tab's text and the file's side by side, so
// that a person can decide what a change elsewhere did.
func (a *App) openCompareWithDisk(e *editorTool.Tab, path string) {
	tab, err := a.ws.Open(diffTool)
	if err != nil {
		a.toastError(l10n.Tf("diff.cannotOpen", map[string]any{"error": err.Error()}))
		return
	}
	d, ok := tab.(*diff.Tab)
	if !ok {
		return
	}
	a.bindDiff(d)
	old := d.Old()
	old.Source, old.Text = side.FromText, e.Text()
	nw := d.New()
	nw.Source, nw.Path, nw.Text = side.FromFile, path, ""
	a.defaultTool = diffTool
	a.draw()
}
