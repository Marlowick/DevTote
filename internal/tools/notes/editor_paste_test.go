package notes

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/Marlowick/DevTote/internal/workspace"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 0x1f, G: 0x66, B: 0xb3, A: 0xff})
	img.Set(1, 1, color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestAttachPNGUsesDatedFolderAndNoteRelativeLink(t *testing.T) {
	root := t.TempDir()
	noteDir := filepath.Join(root, "guides")
	if err := os.MkdirAll(noteDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(noteDir, "start.md")
	e := NewEditor(Note{Path: path, Title: "Start", Text: "# Start\n"}, nil)
	e.SetAttachmentRoot(func() string { return root })
	data := testPNG(t)
	link, err := e.attachPNG(data)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(link, "![Pasted image](../attachments/") || !strings.HasSuffix(link, ".png)") {
		t.Fatalf("link = %q, want a note-relative attachment", link)
	}
	rel := strings.TrimSuffix(strings.TrimPrefix(link, "![Pasted image]("), ")")
	got, err := os.ReadFile(filepath.Join(filepath.Dir(path), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read attachment: %v", err)
	}
	if !bytes.Equal(got, data) {
		t.Fatal("the attachment does not hold the clipboard's bytes")
	}
}

func TestLoadImageConfinesToNotesRoot(t *testing.T) {
	root := t.TempDir()
	noteDir := filepath.Join(root, "guides")
	if err := os.MkdirAll(noteDir, 0o755); err != nil {
		t.Fatal(err)
	}
	data := testPNG(t)
	picDir := filepath.Join(root, "attachments", "2025-01-01")
	if err := os.MkdirAll(picDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pic := filepath.Join(picDir, "a picture.png")
	if err := os.WriteFile(pic, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadImageIn(root, noteDir, "../attachments/2025-01-01/a%20picture.png"); err != nil {
		t.Fatalf("relative image with a space: %v", err)
	}
	outside := filepath.Join(filepath.Dir(root), "outside.png")
	if err := os.WriteFile(outside, data, 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join("..", "..", "outside.png")
	if _, err := loadImageIn(root, noteDir, link); err == nil {
		t.Fatal("an image above the notes folder was read")
	}
	if _, err := loadImageIn(root, noteDir, outside); err == nil {
		t.Fatal("an absolute image outside the notes folder was read")
	}
	// A symlink inside the folder that points outside it is refused too.
	dot := filepath.Join(root, "attachments", "link.png")
	if err := os.Symlink(outside, dot); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := loadImageIn(root, noteDir, "../attachments/link.png"); err == nil {
		t.Fatal("an image symlinked out of the notes folder was read")
	}
}

func TestPasteImageInNoteEditor(t *testing.T) {
	dir := t.TempDir()
	n := NewNotebook(workspace.TabID(1), dir, nil)
	n.Append(Note{Path: filepath.Join(dir, "note.md"), Title: "Note", Text: "# Note\n\nStart. "})
	n.revealAt = -1
	ed := n.Editors()[0]
	ed.Toggle()
	tester := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Light())
		n.View(c)
	}, 900, 600, ui.TesterOptions{})
	tester.ClickAt(200, 300)
	if !tester.Focused("Note") {
		t.Log("the source editor is not reported focused by its label; trying the paste")
	}
	tester.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, testPNG(t)))))
	tester.Key(ui.Cmd, ui.KeyV)
	tester.Frame()
	text := ed.Text()
	if !strings.Contains(text, "![Pasted image](attachments/") {
		t.Fatalf("pasted note = %q, want an attachment link", text)
	}
	matches, err := filepath.Glob(filepath.Join(dir, "attachments", "*", "pasted-*.png"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("attachments = %v, %v; want one", matches, err)
	}
	if data, err := os.ReadFile(matches[0]); err != nil || !bytes.Equal(data, testPNG(t)) {
		t.Fatalf("attachment bytes: %v", err)
	}

	// A text paste still reaches the editor.
	tester.SetClipboard("hello")
	tester.Key(ui.Cmd, ui.KeyV)
	tester.Frame()
	if !strings.Contains(ed.Text(), "hello") {
		t.Errorf("text paste did not reach the note: %q", ed.Text())
	}
}

func TestAttachPNGRefusesSymlinkedAttachments(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "attachments")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	path := filepath.Join(root, "note.md")
	e := NewEditor(Note{Path: path, Title: "Note", Text: "# Note\n"}, nil)
	e.SetAttachmentRoot(func() string { return root })
	if _, err := e.attachPNG(testPNG(t)); err == nil {
		t.Fatal("an attachment was written through a symlink out of the notes folder")
	}
	entries, err := os.ReadDir(outside)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("the refused attachment left files outside the notes folder: %v", entries)
	}
}
