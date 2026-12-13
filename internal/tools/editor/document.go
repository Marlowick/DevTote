package editor

// DocumentText implements workspace.TextDocument: an editor is a document a
// comparison can read.
func (t *Tab) DocumentText() (string, bool) { return t.buf.String(), true }
