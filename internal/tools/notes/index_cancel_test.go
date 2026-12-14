package notes

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadContextStopsWhenAsked(t *testing.T) {
	dir := t.TempDir()
	for i := range 20 {
		path := filepath.Join(dir, string(rune('a'+i))+".md")
		if err := os.WriteFile(path, []byte("# note\n\nText.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A context already done stops the walk before the first note.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ix, err := LoadContext(ctx, dir)
	if err == nil {
		t.Fatal("a stopped read reported no error")
	}
	// What it read is still an index, and the read without a stop gets
	// every note.
	if ix == nil {
		t.Fatal("a stopped read gave no index at all")
	}
	whole, err := LoadContext(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if whole.Len() != 20 {
		t.Fatalf("notes = %d, want 20", whole.Len())
	}
}
