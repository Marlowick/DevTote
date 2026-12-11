package diff

import (
	"testing"

	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestNewDiffStartsAsAPageWithoutEditors(t *testing.T) {
	owner := workspace.New(workspace.NewRegistry())
	made, err := New(owner, NewDiff)(1)
	if err != nil {
		t.Fatal(err)
	}
	tab := made.(*Tab)
	if tab.Old().IsOpen() || tab.New().IsOpen() {
		t.Fatalf("a side opened its editor: old=%v new=%v", tab.Old().IsOpen(), tab.New().IsOpen())
	}
	tab.SeedOld("alpha")
	if got := tab.Old().Text; got != "alpha" {
		t.Errorf("A text = %q", got)
	}
	if got := tab.New().Text; got != "" {
		t.Errorf("B text = %q, want it empty", got)
	}
	if tab.Old().IsOpen() || tab.New().IsOpen() {
		t.Errorf("seeding opened an editor: old=%v new=%v", tab.Old().IsOpen(), tab.New().IsOpen())
	}
}
