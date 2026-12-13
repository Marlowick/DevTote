package app

import (
	"strings"

	"github.com/egoist/mygo/i18n"

	"github.com/Marlowick/DevTote/internal/app/help"
	"github.com/Marlowick/DevTote/internal/tools/notes"
)

// The tutorials that ship with the app are shown, not installed: a folder of
// one's own notes holds only one's own notes. They are read in the language of
// the interface, and the notebook shows them from memory.

// openGuides opens the tutorials in the notebook, one card each, in the
// interface language.
func (a *App) openGuides() {
	nb := a.notebookTab()
	if nb == nil {
		a.open(notebookTool)
		nb = a.notebookTab()
		if nb == nil {
			return
		}
	}
	nb.SetBuiltinImage(helpImage)
	guides := help.All(i18n.Locale())
	shown := make([]notes.Note, 0, len(guides))
	for _, guide := range guides {
		shown = append(shown, notes.Note{
			Path:  guideName(guide.File),
			Title: guideTitle(guide.Text),
			Text:  guide.Text,
		})
	}
	nb.AppendNotes(shown)
	if i := a.ws.IndexOf(nb); i >= 0 {
		a.ws.SetActive(i)
	}
	// The palette searches the notes folder; the guides are shown beside it,
	// so the index it searches is the folder's plus the guides'.
	a.includeGuides(shown)
	a.draw()
}

// includeGuides makes the guides searchable: the palette searches an index of
// notes, and the guides are notes read from the program rather than files in
// the folder.
func (a *App) includeGuides(guides []notes.Note) {
	dir := ""
	if a.notes != nil {
		dir = a.notes.Dir
	}
	ix := a.readNotes(dir)
	a.notes = ix.With(guides)
	a.refreshNoteItems(a.noteSearch.Query)
}

// guideName is the path a guide is shown under: not a file on disk, and not
// one the notes folder could already hold.
func guideName(file string) string { return "guide:" + file }

// guideTitle reads a guide's title from its front matter, falling back to an
// empty title, which the notebook fills from the first heading.
func guideTitle(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if rest, ok := strings.CutPrefix(line, "title: "); ok {
			return strings.TrimSpace(rest)
		}
	}
	return ""
}

// helpImage returns a picture the program carries, by the relative path a
// guide links to it with.
func helpImage(name string) ([]byte, bool) {
	file, data := help.Drawings()
	if file == "" {
		return nil, false
	}
	if name == file || name == "/"+file {
		return data, true
	}
	return nil, false
}
