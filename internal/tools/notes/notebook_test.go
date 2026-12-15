package notes

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/Marlowick/DevTote/internal/workspace"
	"github.com/egoist/mygo/ui"
)

func TestNotebookContentsShowThePlace(t *testing.T) {
	dir := t.TempDir()
	n := NewNotebook(workspace.TabID(1), dir, nil)
	n.Append(Note{
		Path:  filepath.Join(dir, "first.md"),
		Title: "First Note",
		Text:  "# First Note\n\n## Setup\n\n## Details\n",
	})
	n.Append(Note{
		Path:  filepath.Join(dir, "second.md"),
		Title: "Second Note",
		Text:  "# Second Note\n\n## Usage\n",
	})
	// No window asked for the last appended note to be revealed, which the
	// app's own frames would do before this test makes any.
	n.revealAt = -1
	// The note being read is the first one, and its outline is read before
	// the heading is chosen, so that the heading names the place.
	first := n.Editors()[0]
	first.Outline()
	first.Show("setup")

	tester := ui.NewTester(n.View, 800, 600)
	note, ok := tester.Access("First Note")
	if !ok {
		t.Fatal("the note being read is missing from the contents")
	}
	if note.Role != ui.RoleButton || !note.Expanded || note.Current != ui.CurrentLocation {
		t.Errorf("first note = %+v, want an expanded note that is the place", note)
	}
	heading, ok := tester.Access("Setup")
	if !ok {
		t.Fatal("the heading being read is missing from the contents")
	}
	if heading.Role != ui.RoleButton || heading.Current != ui.CurrentLocation {
		t.Errorf("heading = %+v, want the place being read", heading)
	}
	other, ok := tester.Access("Second Note")
	if !ok {
		t.Fatal("the other note is missing from the contents")
	}
	if other.Expanded || other.Current != ui.CurrentNone {
		t.Errorf("second note = %+v, want a closed note that is not the place", other)
	}
	for _, item := range tester.AccessAll() {
		if item.Role == ui.RoleButton && item.Name == "Usage" {
			t.Error("a closed note shows the headings under it")
		}
	}

	// The contents take the keyboard: Tab moves through the rows, and Enter
	// chooses the heading it is on, as a click does.
	tester.Key(0, ui.KeyTab) // The first note.
	tester.Key(0, ui.KeyTab) // Setup.
	tester.Key(0, ui.KeyTab) // Details.
	if !tester.Focused("Details") {
		t.Fatal("the third Tab did not reach the second heading")
	}
	tester.Key(0, ui.KeyEnter)
	if got := first.Section(); got != "details" {
		t.Errorf("Enter chose section %q, want %q", got, "details")
	}
}

func TestSideHeadings(t *testing.T) {
	tests := []struct {
		name  string
		title string
		text  string
		want  []string
		base  int
	}{
		{
			name:  "the title is not repeated",
			title: "Welcome",
			text:  "# Welcome\n\n## Find a note\n\n### Keys\n",
			want:  []string{"Find a note", "Keys"},
			base:  2,
		},
		{
			name:  "a front matter title repeated by the first heading",
			title: "Welcome",
			text:  "---\ntitle: Welcome\n---\n\n# Welcome\n\n## Find a note\n",
			want:  []string{"Find a note"},
			base:  2,
		},
		{
			name:  "a first heading that is not the title",
			title: "Welcome",
			text:  "# Introduction\n\n## Find a note\n",
			want:  []string{"Introduction", "Find a note"},
			base:  1,
		},
		{
			name:  "the shallowest level, not the first",
			title: "Welcome",
			text:  "### Deep\n\n## Shallow\n",
			want:  []string{"Deep", "Shallow"},
			base:  2,
		},
		{
			name:  "no headings",
			title: "Welcome",
			text:  "Just prose.\n",
			want:  nil,
			base:  1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := NewEditor(Note{Path: "note.md", Title: tt.title, Text: tt.text}, nil)
			heads, base := sideHeadings(e)
			if base != tt.base {
				t.Errorf("base level = %d, want %d", base, tt.base)
			}
			if len(heads) != len(tt.want) {
				t.Fatalf("headings = %v, want %v", heads, tt.want)
			}
			for i, h := range heads {
				if h.Text != tt.want[i] {
					t.Errorf("heading %d = %q, want %q", i, h.Text, tt.want[i])
				}
			}
		})
	}
}

func TestNotePreviewShowsItsLastLineAtTheEnd(t *testing.T) {
	dir := t.TempDir()
	var b strings.Builder
	b.WriteString("# Long note\n\n")
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(&b, "## Section %02d\n\nParagraph %02d with enough words to wrap in the reading column and give the preview something to scroll.\n\n", i, i)
	}
	b.WriteString("THE VERY LAST LINE OF THE NOTE.\n")
	n := NewNotebook(workspace.TabID(1), dir, nil)
	n.Append(Note{Path: filepath.Join(dir, "long.md"), Title: "Long note", Text: b.String()})
	n.revealAt = -1
	ed := n.Editors()[0]
	ed.Toggle()

	tester := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Light())
		n.View(c)
	}, 980, 720, ui.TesterOptions{})
	// The preview measures what it holds across a frame; scroll to its end
	// once it has, as a reader reaches it.
	ed.previewScroll.Y = math.MaxFloat32
	tester.Frame()
	ed.previewScroll.Y = math.MaxFloat32
	tester.Frame()
	last, ok := tester.Access("THE VERY LAST LINE OF THE NOTE.")
	if !ok {
		t.Fatal("the last line is missing from the preview")
	}
	if last.Offscreen {
		t.Fatalf("the last line is offscreen at the end: %+v", last.Bounds)
	}
	if bottom := last.Bounds.Y + last.Bounds.H; bottom > 720-6 {
		t.Fatalf("the last line ends at %v, within 6 DIPs of the window's edge", bottom)
	}
}

func TestNoteFooterShowsTagsReferrersAndClose(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("# A\n\n[To B](note:b.md)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.md"), []byte("---\ntitle: B\ntags: [guide, notes]\n---\n\n# B\n\nText.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ix, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	n := NewNotebook(workspace.TabID(1), dir, nil)
	n.SetIndex(func() *Index { return ix })
	a, _ := ix.Find(filepath.Join(dir, "a.md"))
	b, _ := ix.Find(filepath.Join(dir, "b.md"))
	n.Append(a)
	n.Append(b)
	n.revealAt = -1
	tester := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Light())
		n.View(c)
	}, 980, 720, ui.TesterOptions{})

	if _, ok := tester.Access("Referenced by"); !ok {
		t.Error("the footer does not name its referrers")
	}
	if _, ok := tester.AccessByRole(ui.RoleButton, "A"); !ok {
		t.Error("the footer does not link to the note that refers here")
	}
	tags, ok := tester.Access("#guide")
	if !ok || tags.Role != ui.RoleText {
		t.Errorf("tag = %+v, %v; want the guide tag as text", tags, ok)
	}
	closeButtons := 0
	for _, item := range tester.AccessAll() {
		if item.Role == ui.RoleButton && item.Name == "Close note" {
			closeButtons++
		}
	}
	if closeButtons != 2 {
		t.Fatalf("close buttons = %d, want one per card", closeButtons)
	}
	if err := tester.Click("Close note"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if n.Len() != 1 {
		t.Fatalf("notebook holds %d notes after closing one, want 1", n.Len())
	}
}

func TestCardMenuCopiesANoteLink(t *testing.T) {
	dir := t.TempDir()
	n := NewNotebook(workspace.TabID(1), dir, nil)
	n.Append(Note{
		Path:  filepath.Join(dir, "my note.md"),
		Title: "My [note]",
		Text:  "# My note\n",
	})
	n.revealAt = -1
	tester := ui.NewTester(n.View, 1000, 700)
	if err := tester.Click("More actions"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if err := tester.Click("Copy link"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if got, want := tester.Clipboard(), `[My \[note\]](note:my%20note.md)`; got != want {
		t.Fatalf("copied link = %q, want %q", got, want)
	}
}

func TestSetNotesDirSwitchesTheNotebookWithoutMovingNotes(t *testing.T) {
	oldDir, newDir := t.TempDir(), t.TempDir()
	n := NewNotebook(workspace.TabID(1), oldDir, nil)
	path := filepath.Join(oldDir, "one.md")
	if err := os.WriteFile(path, []byte("# One\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	n.Append(Note{Path: path, Title: "One", Text: "# One\n"})
	n.SetNotesDir(newDir)
	if got := n.notesDir(); got != newDir {
		t.Fatalf("notesDir = %q, want %q", got, newDir)
	}
	if n.Len() != 0 {
		t.Fatalf("the notebook kept %d notes after switching folders", n.Len())
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("switching folders moved or removed the old note: %v", err)
	}
}

func TestFailedNoteLinkReportsAndShowsFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.md")
	if err := os.WriteFile(path, []byte("# A\n\n[Missing](note:missing.md)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ix, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	n := NewNotebook(workspace.TabID(1), dir, nil)
	n.SetIndex(func() *Index { return ix })
	var reported string
	n.SetLinkError(func(msg string) { reported = msg })
	n.AppendNotes([]Note{{Path: path, Title: "A", Text: "# A\n\n[Missing](note:missing.md)\n"}})
	n.revealAt = -1
	ed := n.Editors()[0]
	ed.follow("note:missing.md")
	if ed.LinkError() == nil {
		t.Fatal("missing note link did not report an error")
	}
	msg := ed.LinkError().Error()
	if !strings.Contains(msg, "missing.md") {
		t.Fatalf("link error = %q, want the target name", msg)
	}
	if reported != msg {
		t.Fatalf("reported link error = %q, want %q", reported, msg)
	}
	if n.Len() != 1 {
		t.Fatalf("notebook holds %d cards after a failed link, want 1", n.Len())
	}
	tester := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Light())
		n.View(c)
	}, 980, 720, ui.TesterOptions{})
	tester.Frame()
	if !tester.HasText(msg) {
		t.Fatalf("card does not show the link failure %q: %v", msg, tester.Texts())
	}
}

func TestInvalidNoteLinkIsRejectedWithMessage(t *testing.T) {
	dir := t.TempDir()
	ix, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	n := NewNotebook(workspace.TabID(1), dir, nil)
	n.SetIndex(func() *Index { return ix })
	n.AppendNotes([]Note{{Path: filepath.Join(dir, "a.md"), Title: "A", Text: "# A\n"}})
	n.revealAt = -1
	ed := n.Editors()[0]
	ed.follow("note:../outside.md")
	if ed.LinkError() == nil || !strings.Contains(ed.LinkError().Error(), "../outside.md") {
		t.Fatalf("invalid link error = %v, want the refused target named", ed.LinkError())
	}
}

func TestGuideNoteLinkOpensBuiltInCard(t *testing.T) {
	notebookGuide := Note{
		Path: "guide:notebook-guide.md", Title: "Notebook guide",
		Text: "# Notebook guide\n\n[Markdown guide](note:markdown-guide.md)\n",
	}
	markdownGuide := Note{
		Path: "guide:markdown-guide.md", Title: "Markdown guide",
		Text: "# Markdown guide\n",
	}
	ix := &Index{Dir: ""}
	ix.notes = []Note{notebookGuide, markdownGuide}
	n := NewNotebook(workspace.TabID(1), "", nil)
	n.SetIndex(func() *Index { return ix })
	n.AppendNotes([]Note{notebookGuide})
	n.revealAt = -1
	ed := n.Editors()[0]
	ed.follow("note:markdown-guide.md")
	if ed.LinkError() != nil {
		t.Fatalf("guide link failed: %v", ed.LinkError())
	}
	if n.Len() != 2 {
		t.Fatalf("notebook holds %d cards after following a guide link, want 2", n.Len())
	}
}
