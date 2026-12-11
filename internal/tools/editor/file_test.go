package editor

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	uieditor "github.com/egoist/mygo/ui/editor"
)

func TestReadTextFileBoundsAndRejectsBinary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "large.txt")
	if err := os.WriteFile(path, []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readTextFile(path, 4); err == nil {
		t.Fatal("oversize file was accepted")
	} else {
		var tooLarge *TooLargeError
		if !errors.As(err, &tooLarge) || tooLarge.Size != 5 {
			t.Fatalf("oversize error = %#v", err)
		}
	}
	if err := os.WriteFile(path, []byte{'a', 0, 'b'}, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readTextFile(path, 4); err == nil {
		t.Fatal("binary file was accepted")
	} else {
		var binary *BinaryError
		if !errors.As(err, &binary) {
			t.Fatalf("binary error = %T, %v", err, err)
		}
	}
}

func TestApplyURLIsAnUnsavedEdit(t *testing.T) {
	buf := uieditor.NewBuffer("https://example.com/?a=1")
	buf.MarkSaved()
	tab := &Tab{buf: buf}
	tab.applyURL("https://example.com/?a=2")
	if !buf.Modified() {
		t.Fatal("applying a URL marked an unwritten document saved")
	}
	if got := buf.String(); got != "https://example.com/?a=2" {
		t.Fatalf("buffer = %q", got)
	}
}

func TestApplyURLSupportsEmptyResultAndNoOp(t *testing.T) {
	buf := uieditor.NewBuffer("?a=1")
	tab := &Tab{buf: buf}
	tab.applyURL("")
	if got := buf.String(); got != "" || !buf.Modified() {
		t.Fatalf("empty URL result: buffer %q, modified %v", got, buf.Modified())
	}
	buf.MarkSaved()
	tab.applyURL("")
	if buf.Modified() {
		t.Fatal("an unchanged URL dirtied the buffer")
	}
}

func TestWriteToPreservesPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not expose Unix permission bits")
	}
	path := filepath.Join(t.TempDir(), "script.sh")
	if err := os.WriteFile(path, []byte("old"), 0o750); err != nil {
		t.Fatal(err)
	}
	buf := uieditor.NewBuffer("old")
	buf.Set("new")
	tab := &Tab{buf: buf}
	if err := tab.writeTo(path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o750 {
		t.Fatalf("mode = %o, want 750", got)
	}
	if buf.Modified() {
		t.Fatal("successful save left the buffer dirty")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "new" {
		t.Fatalf("saved data = %q, err = %v", data, err)
	}
}

func TestFailedSaveKeepsBufferDirty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "file.txt")
	buf := uieditor.NewBuffer("old")
	buf.Set("new")
	tab := &Tab{buf: buf}
	if err := tab.writeTo(path); err == nil {
		t.Fatal("save unexpectedly succeeded")
	}
	if !buf.Modified() {
		t.Fatal("failed save marked the buffer saved")
	}
}
