package workspace

// TextDocument is a tab whose text another tab can read: an editor, a
// notebook of them. The app's comparisons read it, so that they take the
// text of a tab without knowing which tool made it.
//
// A tab that holds no document of its own — a comparison, a command list —
// simply does not implement this, and a comparison leaves it out.
type TextDocument interface {
	// DocumentText returns the tab's text as it is now, or false when it
	// has none to give.
	DocumentText() (string, bool)
}

// DocumentOf returns the text of tab, for a reader that only knows the
// interface.
func DocumentOf(tab Tab) (string, bool) {
	if tab == nil {
		return "", false
	}
	doc, ok := tab.(TextDocument)
	if !ok {
		return "", false
	}
	return doc.DocumentText()
}
