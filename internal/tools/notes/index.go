// Package notes keeps the app's notes as Markdown files: it indexes a
// directory of them, searches it from the command palette, and shows the
// ones chosen in the notebook, a tab that collects them.
//
// There is no list and no sidebar by design: a note is reached through the
// command palette, and a note changed in the notebook is written back to
// its file.
package notes

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// Extensions are the files that are notes: Markdown, so that any editor
// reads them.
var Extensions = []string{".md", ".markdown"}

// Note is one Markdown file, as the index holds it.
type Note struct {
	// Path is the file's absolute path.
	Path string
	// Title is the front matter's title, else the first heading, else the
	// file's name without its extension.
	Title string
	// Tags are the front matter's tags, as the search reads them.
	Tags []string
	// Modified is when the file last changed, which orders the notes.
	Modified time.Time
	// Text is the whole file, read when the note was indexed.
	Text string
}

// Body returns the note's text after its front matter, which is metadata
// rather than prose.
func (n Note) Body() string {
	_, rest, ok := frontMatterBlock(n.Text)
	if !ok {
		return n.Text
	}
	return rest
}

// Index is a directory of notes, as the palette searches it.
type Index struct {
	// Dir is the directory the notes were read from.
	Dir   string
	notes []Note
	// referrers maps a note's path to the notes whose text links to it,
	// newest first.
	referrers map[string][]Note
}

// LoadContext reads every note in dir and the directories under it, and
// stops when ctx is done: a directory of thousands of notes is read for as
// long as its reader waits, and a reader who changed their mind, closed the
// notebook or chose another folder does not hold the window for the rest.
//
// What it read before the stop is returned with the error, so that a partial
// index is still usable: it is replaced by a whole one when the read is done.
func LoadContext(ctx context.Context, dir string) (*Index, error) {
	ix := &Index{Dir: dir, referrers: make(map[string][]Note)}
	if dir == "" {
		return ix, nil
	}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			// A file that went away while walking, or a directory we may
			// not read: skip it rather than fail the whole load.
			if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			// Hidden directories hold the user's tooling, not notes.
			if path != dir && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if !isMarkdown(d.Name()) {
			return nil
		}
		note, err := readNote(path)
		if err != nil {
			// Indexing is best-effort: one unreadable note must not hide the rest.
			return nil //nolint:nilerr
		}
		ix.notes = append(ix.notes, note)
		return nil
	})
	stopped := err
	sort.SliceStable(ix.notes, func(i, j int) bool {
		return ix.notes[i].Modified.After(ix.notes[j].Modified)
	})
	if stopped != nil {
		// Stopped early: what was read is still an index, of the notes
		// reached so far.
		return ix, stopped
	}
	ix.referrers = buildReferrers(ix.notes, ix.Dir)
	return ix, nil
}

// Load reads every note in dir, without a way to stop it early.
func Load(dir string) (*Index, error) { return LoadContext(context.Background(), dir) }

// Notes returns the notes, the ones changed last first.
func (ix *Index) Notes() []Note { return ix.notes }

// Len returns how many notes there are.
func (ix *Index) Len() int { return len(ix.notes) }

// Find returns the note at path, and whether it is indexed.
func (ix *Index) Find(path string) (Note, bool) {
	path = filepath.Clean(path)
	for _, n := range ix.notes {
		if n.Path == path {
			return n, true
		}
	}
	return Note{}, false
}

// Referrers returns the notes whose text links to the note at path, newest
// first: the ones whose "note:" link opens it, or a section of it.
func (ix *Index) Referrers(path string) []Note {
	if path == "" {
		return nil
	}
	return append([]Note(nil), ix.referrers[filepath.Clean(path)]...)
}

// buildReferrers reads the note links of every note, and gathers them by
// the note they open. A note that does not exist is not counted: a broken
// link does not make a referrer. A note linking to a target twice counts
// once, and linking to itself does not count.
func buildReferrers(notes []Note, dir string) map[string][]Note {
	known := make(map[string]bool, len(notes))
	for _, n := range notes {
		known[n.Path] = true
	}
	referrers := make(map[string][]Note)
	for _, n := range notes {
		seen := make(map[string]bool)
		for _, target := range noteDestinations(n.Text) {
			path, _ := ResolveNote(dir, n.Path, target)
			if path == "" || path == n.Path || !known[path] || seen[path] {
				continue
			}
			seen[path] = true
			referrers[path] = append(referrers[path], n)
		}
	}
	for path, refs := range referrers {
		sort.SliceStable(refs, func(i, j int) bool {
			return refs[i].Modified.After(refs[j].Modified)
		})
		referrers[path] = refs
	}
	return referrers
}

// noteDestinations returns the targets of the links in text that name
// another note, without their scheme. Links in code, images and raw HTML are
// not links, and are not read.
func noteDestinations(text string) []string {
	d := parser.New(parser.Default | parser.ExtFrontmatter)
	d.Set(text)
	var out []string
	for i := 1; i < d.Len(); i++ {
		for _, in := range d.Inlines(i) {
			if in.Kind != parser.Link || in.Pending || !NoteLinks(in.Dest) {
				continue
			}
			out = append(out, strings.TrimSpace(strings.TrimPrefix(in.Dest, NoteScheme)))
		}
	}
	return out
}

// isMarkdown reports whether name is a note's file.
func isMarkdown(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	for _, want := range Extensions {
		if ext == want {
			return true
		}
	}
	return false
}

// readNote reads one file into a note.
func readNote(path string) (Note, error) {
	data, err := os.ReadFile(path) //nolint:gosec // The notes walker supplies user-selected note paths.
	if err != nil {
		return Note{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return Note{}, err
	}
	text := string(data)
	return Note{
		Path:     path,
		Title:    TitleOf(text, path),
		Tags:     frontMatterTags(text),
		Modified: info.ModTime(),
		Text:     text,
	}, nil
}

// TitleOf returns the title a note shows: the front matter's, else the
// first level-one heading before any other text, else the file's name.
func TitleOf(text, path string) string {
	if t := frontMatterTitle(text); t != "" {
		return t
	}
	body := text
	if _, rest, ok := frontMatterBlock(text); ok {
		body = rest
	}
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if heading, ok := strings.CutPrefix(line, "# "); ok {
			if t := strings.TrimSpace(heading); t != "" {
				return t
			}
		}
		if line != "" {
			break
		}
	}
	name := filepath.Base(path)
	return strings.TrimSuffix(name, filepath.Ext(name))
}

// frontMatterBlock returns the lines between the first "---" and the next,
// and the text after the block.
func frontMatterBlock(text string) (block, rest string, ok bool) {
	rest, ok = strings.CutPrefix(text, "---")
	if !ok {
		return "", text, false
	}
	// The opening line may end in \r\n.
	if i := strings.IndexByte(rest, '\n'); i >= 0 {
		rest = rest[i+1:]
	} else {
		return "", text, false
	}
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return "", text, false
	}
	block = strings.TrimSuffix(rest[:end], "\r")
	after := rest[end+4:]
	after = strings.TrimLeft(after, "\r\n")
	return block, after, true
}

// frontMatterTitle reads "title:" from a YAML front matter block.
func frontMatterTitle(text string) string {
	block, _, ok := frontMatterBlock(text)
	if !ok {
		return ""
	}
	for _, line := range strings.Split(block, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok || !strings.EqualFold(strings.TrimSpace(key), "title") {
			continue
		}
		return cleanYAMLString(value)
	}
	return ""
}

// frontMatterTags reads "tags:" (or "tag:") from a YAML front matter block,
// both the flow form, "tags: [a, b]", and the block form, a line of
// "- a" entries under it.
func frontMatterTags(text string) []string {
	block, _, ok := frontMatterBlock(text)
	if !ok {
		return nil
	}
	lines := strings.Split(block, "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		key, value, ok := strings.Cut(lines[i], ":")
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "tags", "tag":
		default:
			continue
		}
		if v := strings.TrimSpace(value); v != "" {
			out = append(out, splitTags(v)...)
			continue
		}
		// The block form: the "- tag" lines that follow, up to the next
		// key or the end of the block.
		for j := i + 1; j < len(lines); j++ {
			line := strings.TrimSpace(lines[j])
			if line == "" {
				continue
			}
			if !strings.HasPrefix(line, "-") {
				break
			}
			if tag := cleanTag(strings.TrimPrefix(line, "-")); tag != "" {
				out = append(out, tag)
			}
			i = j
		}
	}
	return dedupeTags(out)
}

// splitTags reads an inline list of tags, "a, b", "[a, b]" or "[a]".
func splitTags(value string) []string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
		value = strings.TrimSuffix(strings.TrimPrefix(value, "["), "]")
	}
	var out []string
	for _, part := range strings.Split(value, ",") {
		if tag := cleanTag(part); tag != "" {
			out = append(out, tag)
		}
	}
	return out
}

// cleanTag trims a tag's space and quotes.
func cleanTag(tag string) string {
	tag = strings.TrimSpace(tag)
	tag = strings.Trim(tag, `"'`)
	return strings.TrimSpace(tag)
}

// dedupeTags keeps the first of the tags equal without case.
func dedupeTags(tags []string) []string {
	seen := make(map[string]bool, len(tags))
	out := tags[:0]
	for _, tag := range tags {
		key := strings.ToLower(tag)
		if tag == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, tag)
	}
	return out
}

// cleanYAMLString trims a scalar's space and quotes.
func cleanYAMLString(value string) string {
	return strings.Trim(strings.TrimSpace(value), `"'`)
}

// DefaultDir returns the directory the notes live in by default: "Notes" in
// the user's documents folder.
func DefaultDir(documents string) string {
	if documents == "" {
		return ""
	}
	return filepath.Join(documents, "Notes")
}

// With returns the index of the folder with the given notes added: the
// guides the program carries, which are notes a search finds beside the
// files of the folder.
func (ix *Index) With(extra []Note) *Index {
	if len(extra) == 0 {
		return ix
	}
	out := &Index{Dir: ix.Dir}
	out.notes = append(append([]Note(nil), ix.notes...), extra...)
	sort.SliceStable(out.notes, func(i, j int) bool {
		return out.notes[i].Modified.After(out.notes[j].Modified)
	})
	out.referrers = buildReferrers(out.notes, out.Dir)
	return out
}
