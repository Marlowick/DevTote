package workspace

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
)

type closeTab struct {
	id     TabID
	closed bool
	err    error
}

func (t *closeTab) ID() TabID        { return t.id }
func (t *closeTab) Title() string    { return "Tab" }
func (t *closeTab) Kind() Kind       { return KindTool }
func (t *closeTab) View(*ui.Context) {}
func (t *closeTab) Close() error {
	t.closed = true
	return t.err
}

func TestCloseKeepsTabWhenCleanupFails(t *testing.T) {
	ws := New(NewRegistry())
	tab := &closeTab{id: 1, err: errors.New("save failed")}
	if err := ws.Add(tab); err != nil {
		t.Fatal(err)
	}
	if err := ws.Close(0); err == nil {
		t.Fatal("Close hid a cleanup error")
	}
	if ws.Len() != 1 || ws.Current() != tab || ws.Find(tab.id) != 0 {
		t.Fatalf("failed Close removed the tab: len=%d current=%v", ws.Len(), ws.Current() != nil)
	}
	if !tab.closed {
		t.Fatal("Close did not attempt cleanup")
	}

	tab.err = nil
	tab.closed = false
	if err := ws.Close(0); err != nil {
		t.Fatal(err)
	}
	if ws.Len() != 0 || ws.Current() != nil || !tab.closed {
		t.Fatal("successful retry did not remove the tab")
	}
}
