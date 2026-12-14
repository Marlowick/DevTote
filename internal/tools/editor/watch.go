package editor

import (
	"os"
)

// externalChange is what a tab remembers of its file on disk, to tell a
// change made elsewhere from the tab's own save. It holds the size and the
// modification time rather than a hash: a file of the size the editor
// handles is read again only when one of the two differs.
type externalChange struct {
	size    int64
	modTime int64
	known   bool
}

// rememberDisk records the file as it is now, after a load or a write, so
// that a later check tells an outside change from the tab's own.
func (t *Tab) rememberDisk() {
	if t.path == "" {
		t.disk.known = false
		return
	}
	info, err := os.Stat(t.path)
	if err != nil {
		t.disk.known = false
		return
	}
	t.disk = externalChange{size: info.Size(), modTime: info.ModTime().UnixNano(), known: true}
}

// Changed reports whether the file changed on disk since the tab read or
// wrote it, and whether the tab knows the file at all.
func (t *Tab) Changed() bool {
	if t.path == "" || !t.disk.known {
		return false
	}
	info, err := os.Stat(t.path)
	if err != nil {
		return true
	}
	return info.Size() != t.disk.size || info.ModTime().UnixNano() != t.disk.modTime
}

// AcceptDisk takes the file as it is on disk as the version the tab knows,
// without reading it: keeping the tab's text and comparing the two both mean
// "I have seen this change", and neither is a reason to ask again. A file
// that changes once more is a new question, which is what the copy records.
func (t *Tab) AcceptDisk() {
	t.rememberDisk()
}

// Reload reads the file again, discarding what the tab holds, and reports
// what went wrong when it cannot.
func (t *Tab) Reload() error {
	if t.path == "" {
		return ErrNoPath
	}
	path := t.path
	if err := t.Load(path); err != nil {
		return err
	}
	t.rememberDisk()
	return nil
}
