package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

func TestRankedCommandsKeepsOrderWithoutQuery(t *testing.T) {
	items := []command.Item{{ID: "one", Title: "One"}, {ID: "two", Title: "Two"}}
	got := rankedCommands(items, "")
	if len(got) != 2 || got[0].ID != "one" || got[1].ID != "two" {
		t.Fatalf("ranked commands = %+v", got)
	}
}

func TestRankedCommandsFindsTitleAndKeywords(t *testing.T) {
	items := []command.Item{
		{ID: "file", Title: "Files: Open file", Keywords: "open"},
		{ID: "mode", Title: "Editor: Change language mode…", Keywords: "language mode"},
		{ID: "font", Title: "Application: Choose interface font…", Keywords: "typeface"},
	}
	for _, test := range []struct {
		query string
		want  string
	}{
		{query: "language", want: "mode"},
		{query: "typeface", want: "font"},
		{query: "open", want: "file"},
	} {
		got := rankedCommands(items, test.query)
		if len(got) == 0 || got[0].ID != test.want {
			t.Errorf("query %q ranked %+v, want %q first", test.query, got, test.want)
		}
	}
}

func TestCommandStepSkipsDisabledRows(t *testing.T) {
	m := commandMenu{matches: []command.Item{
		{ID: "disabled", Disabled: true},
		{ID: "enabled"},
	}}
	m.step(1)
	if m.selected != 1 {
		t.Fatalf("selected = %d, want the enabled row", m.selected)
	}
}

func TestCommandMenuEnsureVisible(t *testing.T) {
	m := commandMenu{selected: 20, matches: make([]command.Item, 30)}
	m.ensureVisible(commandListHeight)
	want := float32(20)*commandRowHeight + commandRowHeight - commandListHeight
	if m.scroll.Y != want {
		t.Fatalf("scroll = %v, want %v", m.scroll.Y, want)
	}
	m.selected, m.scroll.Y = 2, 1000
	m.ensureVisible(commandListHeight)
	if want := float32(2) * commandRowHeight; m.scroll.Y != want {
		t.Fatalf("scroll after Home = %v, want %v", m.scroll.Y, want)
	}
}

func TestCommandMenuQueryResetsSelection(t *testing.T) {
	m := commandMenu{queryAt: "old", selected: 5, scroll: ui.ScrollState{Y: 200}}
	m.refresh([]command.Item{{ID: "one", Title: "One"}, {ID: "two", Title: "Two"}})
	if m.selected != 0 || m.scroll.Y != 0 {
		t.Fatalf("query reset selected=%d scroll=%v", m.selected, m.scroll.Y)
	}
}
