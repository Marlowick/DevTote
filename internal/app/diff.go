package app

import (
	"bytes"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/core/fileio"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/side"
	"github.com/Marlowick/DevTote/internal/tool"
	"github.com/Marlowick/DevTote/internal/tools/diff"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/tools/notes"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// diffTool is the registry key of the diff tool.
const (
	diffTool = tool.Diff
	// maxCompareFileSize matches editor and CLI document limits. The limited
	// read, rather than a post-read size check, is the allocation boundary.
	maxCompareFileSize = 32 << 20
)

// bindDiff gives a diff tab what it reads other tabs and files with, so
// that a side can take its text from them.
func (a *App) bindDiff(tab workspace.Tab) {
	d, ok := tab.(*diff.Tab)
	if !ok {
		return
	}
	d.SetReader(
		func() []workspace.Tab { return a.ws.Tabs() },
		a.textOfTab,
		readTextFile,
	)
	d.SetPicker(a.pickFileFor)
}

// pickFileFor asks where a file is for a side of the diff, and puts the
// path there. The system's dialog blocks, so it runs on a goroutine of its
// own, and the side is set on the UI thread once it answers.
func (a *App) pickFileFor(s *side.Side) {
	win := a.win
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  win,
			Title:   l10n.T("diff.chooseFile"),
			Filters: []mygo.FileFilter{{Name: l10n.T("file.filter.all"), Extensions: []string{"*"}}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		path := paths[0]
		a.reload(func() {
			s.Source = side.FromFile
			s.Path = path
		})
	}()
}

// textOfTab returns the text of the tab with title, and whether a tab with
// it is open and holds text the tool can compare.
//
// Every tab that holds text answers: the editor's, the notebook's notes
// joined, and a note open in the notebook. A diff does not read another
// diff, whose text is the comparison rather than a document.
func (a *App) textOfTab(title string) (string, bool) {
	for _, tab := range a.ws.Tabs() {
		if plainTitle(tab.Title()) != plainTitle(title) {
			continue
		}
		switch t := tab.(type) {
		case *editorTool.Tab:
			return t.Text(), true
		case *notes.Notebook:
			var b strings.Builder
			for i, e := range t.Editors() {
				if i > 0 {
					b.WriteString("\n\n")
				}
				b.WriteString(e.Text())
			}
			return b.String(), true
		case *diff.Tab:
			// The comparison is not a document of its own.
			return "", false
		}
	}
	return "", false
}

// plainTitle returns a tab's title without the mark of its unsaved
// changes: a side reads a tab by the name it keeps as it is edited, not by
// the one that changes with every keystroke.
func plainTitle(title string) string {
	return strings.TrimSuffix(title, " •")
}

// diffSeedText returns the text of the tab shown, which a new comparison
// starts with on its A side. A comparison does not seed from another
// comparison: its text is the result of one, not a document.
func (a *App) diffSeedText() string {
	cur := a.ws.Current()
	if cur == nil {
		return ""
	}
	if _, ok := cur.(*diff.Tab); ok {
		return ""
	}
	text, ok := a.textOfTab(cur.Title())
	if !ok {
		return ""
	}
	return text
}

// compareWithTab opens a comparison of the tab shown with another tab,
// which the palette asks for: the quickest way to ask what changed between
// two documents already open.
func (a *App) compareWithTab(title string) {
	text, ok := a.textOfTab(title)
	if !ok {
		a.toast(l10n.T("diff.noText"))
		return
	}
	current, currentOK := a.textOfTab(a.ws.Current().Title())
	tab, err := a.ws.Open(diffTool)
	if err != nil {
		a.toast(l10n.Tf("diff.cannotOpen", map[string]any{"error": err.Error()}))
		return
	}
	d, ok := tab.(*diff.Tab)
	if !ok {
		return
	}
	a.bindDiff(d)
	if currentOK {
		old := d.Old()
		old.Source, old.Text = 0, current
	}
	nw := d.New()
	nw.Source, nw.Tab = 1, title
	_ = text
	a.defaultTool = diffTool
	a.draw()
}

// readTextFile reads a file as text, refusing one that is not: a diff of a
// binary file shows noise rather than changes.
func readTextFile(path string) (string, error) {
	return readTextFileLimit(path, maxCompareFileSize)
}

func readTextFileLimit(path string, limit int64) (string, error) {
	data, err := fileio.ReadFileLimited(path, limit)
	if err != nil {
		return "", err
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return "", &notTextError{path: path}
	}
	return string(data), nil
}

// notTextError says a file was not compared because it is not text.
type notTextError struct{ path string }

func (e *notTextError) Error() string {
	name := e.path
	if i := strings.LastIndexAny(e.path, `/\`); i >= 0 {
		name = e.path[i+1:]
	}
	return l10n.Tf("file.notText", map[string]any{"name": name})
}

// canCompare reports whether the tab shown holds text another tab can be
// compared with, which the command needs.
func (a *App) canCompare() bool {
	cur := a.ws.Current()
	if cur == nil {
		return false
	}
	if _, ok := cur.(*diff.Tab); ok {
		return false
	}
	_, ok := a.textOfTab(cur.Title())
	return ok
}

// chooseTabToCompare opens the palette that chooses the tab to compare the
// tab shown with.
func (a *App) chooseTabToCompare() {
	cur := a.ws.Current()
	if cur == nil {
		return
	}
	items := make([]command.Item, 0, len(a.ws.Tabs()))
	titles := make(map[string]string, len(a.ws.Tabs()))
	for i, tab := range a.ws.Tabs() {
		if tab == cur {
			continue
		}
		if _, ok := tab.(*diff.Tab); ok {
			continue
		}
		if _, ok := a.textOfTab(tab.Title()); !ok {
			continue
		}
		id := "tab:" + itoa(i)
		titles[id] = tab.Title()
		items = append(items, command.Item{ID: id, Title: tab.Title()})
	}
	if len(items) == 0 {
		a.toast(l10n.T("diff.noOtherText"))
		return
	}
	a.tabItems, a.tabTitles = items, titles
	a.tabPick = commandMenu{
		Open:        true,
		Label:       l10n.T("diff.compareWith"),
		Placeholder: l10n.T("diff.chooseTab"),
		EmptyText:   l10n.T("diff.noTabMatches"),
	}
}

// tabPickView builds the palette that chooses a tab, and opens the
// comparison it names.
func (a *App) tabPickView(c *ui.Context) {
	a.showCommandMenu(c, &a.tabPick, a.tabItems, func(id string) {
		title, ok := a.tabTitles[id]
		if !ok {
			return
		}
		a.compareWithTab(title)
	})
}

// itoa writes i in decimal.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte('0' + i%10)
		i /= 10
	}
	return string(b[p:])
}
