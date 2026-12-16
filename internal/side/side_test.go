package side

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/workspace"
)

type fakeTab struct {
	id    workspace.TabID
	title string
	loc   string
	text  string
}

func (t *fakeTab) ID() workspace.TabID          { return t.id }
func (t *fakeTab) Title() string                { return t.title }
func (t *fakeTab) Kind() workspace.Kind         { return workspace.KindEditor }
func (t *fakeTab) View(*ui.Context)             {}
func (t *fakeTab) Close() error                 { return nil }
func (t *fakeTab) DocumentText() (string, bool) { return t.text, true }
func (t *fakeTab) Location() string             { return t.loc }

func TestTabOptionsKeepSameTitledTabsDistinct(t *testing.T) {
	tabs := []workspace.Tab{
		&fakeTab{id: 1, title: "note.md", loc: "/a/note.md"},
		&fakeTab{id: 2, title: "note.md", loc: "/b/note.md"},
		&fakeTab{id: 3, title: "note.md", loc: "/a/note.md"},
		&fakeTab{id: 4, title: "time", loc: ""},
		&fakeTab{id: 5, title: "time", loc: ""},
	}
	options := TabOptions(tabs)
	if len(options) != len(tabs) {
		t.Fatalf("options = %+v, want %d", options, len(tabs))
	}
	seenLabels := map[string]bool{}
	seenIDs := map[workspace.TabID]bool{}
	for _, opt := range options {
		if opt.Label == "" || seenLabels[opt.Label] {
			t.Errorf("duplicate or empty label %q in %+v", opt.Label, options)
		}
		if opt.ID == 0 || seenIDs[opt.ID] {
			t.Errorf("duplicate or zero ID %d in %+v", opt.ID, options)
		}
		seenLabels[opt.Label] = true
		seenIDs[opt.ID] = true
	}
}

func TestFilledDistinguishesProvidedEmptyAndWhitespaceText(t *testing.T) {
	var empty Side
	if empty.Filled() {
		t.Fatal("an untouched side reported filled")
	}
	empty.Set("")
	if !empty.Filled() {
		t.Fatal("an explicitly provided empty text was treated as missing")
	}
	empty.SetCollapsed("   \t\n")
	if !empty.Filled() {
		t.Fatal("whitespace-only text was treated as missing")
	}
	tab := Side{Source: FromTab}
	if tab.Filled() {
		t.Fatal("a tab side with no tab reported filled")
	}
	tab.SetTab(3, "note")
	if !tab.Filled() {
		t.Fatal("a chosen tab was not filled")
	}
}
