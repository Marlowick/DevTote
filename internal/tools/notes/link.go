package notes

import (
	"log"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/l10n"
)

// NoteScheme starts a link to another note: "note:welcome.md" opens the
// note in the same folder, and "note:welcome.md#editing" opens it at that
// heading.
const NoteScheme = "note:"

// splitNoteLink splits a note link's target into its file and its heading's
// slug, which is empty when the link names none.
func splitNoteLink(target string) (file, anchor string) {
	file, anchor, _ = strings.Cut(target, "#")
	return strings.TrimSpace(file), strings.TrimSpace(anchor)
}

// NoteLinks reports whether dest names another note.
func NoteLinks(dest string) bool { return strings.HasPrefix(dest, NoteScheme) }

// External reports whether dest leaves the app: a web address, a mail
// address, or a file on disk.
func External(dest string) bool {
	return externalKindOf(dest) != externalNone
}

// externalKind says what opening dest would leave the app for.
type externalKind int

const (
	externalNone externalKind = iota
	externalWeb
	externalMail
	externalFile
)

// externalKindOf classifies a link's destination.
func externalKindOf(dest string) externalKind {
	lower := strings.ToLower(dest)
	switch {
	case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"):
		return externalWeb
	case strings.HasPrefix(lower, "mailto:"):
		return externalMail
	case strings.HasPrefix(lower, "file://"):
		return externalFile
	}
	return externalNone
}

// confirmOpen asks the user whether to open dest, which leaves the app, and
// runs open when they say yes.
//
// The system's message dialog blocks until it is answered, so it runs on a
// goroutine of its own: the view must never wait on it. Everything that
// touches the window again goes through after, which the notebook gives as
// the window's Update.
func confirmOpen(dest string, after func(func())) {
	if !External(dest) {
		return
	}
	go func() {
		label, detail := externalText(dest)
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Type:    mygo.MessageQuestion,
			Message: label,
			Detail:  detail,
			Buttons: []string{l10n.T("action.cancel"), l10n.T("action.open")},
			// Escape cancels; Enter opens only once the user chooses to.
			CancelButton:  0,
			DefaultButton: 0,
		})
		if err != nil || res.Button != 1 {
			return
		}
		after(func() { openExternal(dest) })
	}()
}

// externalText says what the dialog asks, and what it opens.
func externalText(dest string) (label, detail string) {
	switch externalKindOf(dest) {
	case externalMail:
		return l10n.T("notes.openMail"), dest
	case externalFile:
		return l10n.T("notes.openFile"), strings.TrimPrefix(dest, "file://")
	default:
		return l10n.T("notes.openWeb"), dest
	}
}

// openExternal opens a link the notes do not handle: a web address in the
// browser, a path in the app for it. It runs on the UI thread, after the
// user agreed.
func openExternal(dest string) {
	var err error
	switch externalKindOf(dest) {
	case externalWeb, externalMail:
		err = mygo.Shell.OpenExternal(dest)
	case externalFile:
		err = mygo.Shell.OpenPath(filepath.FromSlash(strings.TrimPrefix(dest, "file://")))
	}
	if err != nil {
		log.Printf("notes: opening confirmed external link: %v", err)
	}
}

// ResolveNote returns the path of the note a link names, given the folder
// the notes live in. A note link names a file, not a directory, so only its
// base name is taken: a link never leaves the notes folder.
func ResolveNote(dir, from, target string) (path, anchor string) {
	file, anchor := splitNoteLink(target)
	if file == "" {
		return "", anchor
	}
	// A link is a URL path: a space may come as %20. Decode it before the
	// path is read, so a note with a space in its name is reachable.
	if unescaped, err := url.PathUnescape(file); err == nil {
		file = unescaped
	}
	// A path is taken as relative to the notes folder, and one that climbs
	// out of it is refused.
	clean := filepath.Clean(filepath.FromSlash(file))
	if filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
		return "", anchor
	}
	return filepath.Join(dir, clean), anchor
}
