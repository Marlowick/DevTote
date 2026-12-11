package notes

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Marlowick/DevTote/internal/workspace"
	"github.com/egoist/mygo/ui"
)

func TestFocusedSplitFollowsSourceScroll(t *testing.T) {
	dir := t.TempDir()
	n := NewNotebook(workspace.TabID(1), dir, nil)
	text := ""
	for i := 0; i < 30; i++ {
		text += fmt.Sprintf("## Section %d\n\nParagraph %d with some text.\n\n", i, i)
	}
	n.Append(Note{Path: filepath.Join(dir, "a.md"), Title: "Sync", Text: text})
	n.revealAt = -1
	e := n.Editors()[0]
	e.Toggle() // source beside its rendering
	tt := ui.NewTester(n.View, 1000, 700)
	tt.Frame()
	if _, preview, max := e.SyncState(); preview != 0 || max <= 0 {
		t.Fatalf("before scrolling preview = %v, max = %v; want 0, > 0", preview, max)
	}
	e.ScrollSource(700)
	tt.Frame()
	tt.Frame()
	source, preview, max := e.SyncState()
	if source == 0 {
		t.Fatal("the source did not scroll")
	}
	if preview == 0 {
		t.Fatalf("source at %v, preview still at 0 (max %v): the rendering did not follow", source, max)
	}
	if preview > max {
		t.Fatalf("preview at %v, past its end %v", preview, max)
	}

	// Scrolling the rendering alone brings the source with it, in reverse.
	e.previewScroll.Y = 1200
	tt.Frame()
	tt.Frame()
	sourceBack, previewBack, _ := e.SyncState()
	if sourceBack <= source {
		t.Fatalf("preview at %v did not move the source past %v", previewBack, source)
	}
}
