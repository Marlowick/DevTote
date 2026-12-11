package workspace

import "testing"

func TestOpenUnknownToolLeavesTheWorkspaceAlone(t *testing.T) {
	ws := New(NewRegistry())
	tab, err := ws.Open("missing")
	if err == nil {
		t.Fatalf("opening an unregistered tool made %+v", tab)
	}
	if ws.Len() != 0 || ws.Current() != nil {
		t.Fatalf("a failed open changed the workspace: %d tabs, current %+v", ws.Len(), ws.Current())
	}
}
