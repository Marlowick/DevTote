package editor

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	uieditor "github.com/egoist/mygo/ui/editor"

	"github.com/Marlowick/DevTote/internal/core/fileio"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// filters returns the dialog filters a mode offers, so that opening a file
// shows the ones that fit it first.
func filtersFor(m Mode) []mygo.FileFilter {
	all := mygo.FileFilter{Name: l10n.T("file.filter.all"), Extensions: []string{"*"}}
	switch m {
	case JSON:
		return []mygo.FileFilter{
			{Name: "JSON", Extensions: []string{"json", "jsonc", "json5"}},
			all,
		}
	case Markdown:
		return []mygo.FileFilter{
			{Name: "Markdown", Extensions: []string{"md", "markdown", "mdx"}},
			all,
		}
	default:
		return []mygo.FileFilter{all}
	}
}

// modeForPath returns the mode a file opens in, from what it is called: a
// .json file opens as JSON, a .md file as Markdown. Anything else keeps the
// mode it is opened with.
func modeForPath(path string, fallback Mode) Mode {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json", ".jsonc", ".json5", ".webmanifest":
		return JSON
	case ".md", ".markdown", ".mdx", ".mkd":
		return Markdown
	case ".calc":
		return Calc
	case ".txt", ".log", "":
		return Plain
	}
	return fallback
}

// Load reads a file into the tab, and names the tab after it. The mode
// follows the file's extension, unless the reader chose one already, which
// is kept: a text file opened on purpose as Calc stays Calc.
//
// It runs on the UI thread and does not block for long: a file of the size
// the editor handles reads in a few milliseconds. A very large file is
// refused, with what it weighs, rather than freezing the window.
func (t *Tab) Load(path string) error {
	data, err := readTextFile(path, maxFileSize)
	if err != nil {
		return err
	}
	t.path = path
	t.name = filepath.Base(path)
	if !t.modeChosen {
		t.mode = modeForPath(path, t.mode)
	}
	t.buf.Reset(string(data))
	t.buf.SetLanguage(t.mode.language())
	t.state.SetSelections(uieditor.Selection{})
	t.sheet, t.sheetText = nil, ""
	t.results, t.shown = nil, false
	t.rememberDisk()
	return nil
}

// readTextFile enforces the allocation limit while reading, not after an
// unbounded os.ReadFile. Stat supplies a useful size in the common case; the
// limited read still catches a file that grows between Stat and Read.
func readTextFile(path string, limit int64) ([]byte, error) {
	if info, err := os.Stat(path); err != nil {
		return nil, err
	} else if info.Size() > limit {
		return nil, &TooLargeError{Path: path, Size: info.Size()}
	}
	data, err := fileio.ReadFileLimited(path, limit)
	if errors.Is(err, fileio.ErrTooLarge) {
		return nil, &TooLargeError{Path: path, Size: limit + 1}
	}
	if err != nil {
		return nil, err
	}
	if bytes.IndexByte(data, 0) >= 0 {
		// A binary file opened by mistake: say so rather than show
		// replacement characters.
		return nil, &BinaryError{Path: path}
	}
	return data, nil
}

// ErrNoPath is returned by SaveFile for a tab that has never been saved:
// there is nowhere to write it, and the app asks where.
var ErrNoPath = os.ErrNotExist

// SaveFile writes the text to the tab's path. A tab that has none returns
// ErrNoPath, and the app asks where to put it with SaveAs.
func (t *Tab) SaveFile() error {
	if t.path == "" {
		return ErrNoPath
	}
	return t.writeTo(t.path)
}

// SaveAs writes the text to path, and keeps writing there from now on. The
// tab takes the file's name, as an editor's does.
func (t *Tab) SaveAs(path string) error {
	if err := t.writeTo(path); err != nil {
		return err
	}
	t.path = path
	t.name = filepath.Base(path)
	if !t.modeChosen {
		t.mode = modeForPath(path, t.mode)
		t.buf.SetLanguage(t.mode.language())
	}
	return nil
}

// writeTo writes the text to path, through a temporary file that replaces
// it once it is whole: a write that fails leaves the old file as it was,
// rather than cut in half.
func (t *Tab) writeTo(path string) error {
	if err := fileio.WriteFileAtomic(path, []byte(t.buf.String()), 0o644); err != nil {
		return err
	}
	t.buf.MarkSaved()
	t.rememberDisk()
	return nil
}

// Path returns the file the tab is saved to, "" for one never saved.
func (t *Tab) Path() string { return t.path }

// FileName returns what the tab is called: its file's name, or the name it
// was made with.
func (t *Tab) FileName() string { return t.name }

// maxFileSize is the largest file the editor opens: beyond it, the text
// would take longer to lay out than a person waits.
const maxFileSize = 32 << 20 // 32 MiB

// TooLargeError says a file was not opened because of its size.
type TooLargeError struct {
	Path string
	Size int64
}

func (e *TooLargeError) Error() string {
	return l10n.Tf("file.tooLarge", map[string]any{"name": filepath.Base(e.Path), "size": byteSize(e.Size)})
}

// BinaryError says a file was not opened because it is not text.
type BinaryError struct{ Path string }

func (e *BinaryError) Error() string {
	return l10n.Tf("file.notText", map[string]any{"name": filepath.Base(e.Path)})
}

// byteSize writes a count of bytes as a person reads it.
func byteSize(n int64) string {
	switch {
	case n >= 1<<20:
		return l10n.Tf("file.size.mb", map[string]any{"count": n >> 20})
	case n >= 1<<10:
		return l10n.Tf("file.size.kb", map[string]any{"count": n >> 10})
	default:
		return l10n.Tf("file.size.bytes", map[string]any{"count": n})
	}
}

// Keeps the tab a workspace.Tab with a file behind it.
var (
	_ workspace.Tab   = (*Tab)(nil)
	_ workspace.Saver = (*Tab)(nil)
)
