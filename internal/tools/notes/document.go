package notes

import "strings"

// DocumentText implements workspace.TextDocument: a notebook reads as its
// notes joined, which is what a comparison of the notebook compares.
func (n *Notebook) DocumentText() (string, bool) {
	var b strings.Builder
	for i, e := range n.Editors() {
		if i > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(e.Text())
	}
	return b.String(), true
}
