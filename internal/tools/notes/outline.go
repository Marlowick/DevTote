package notes

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// Heading is one heading of a note, as the notebook's navigation shows it:
// where it sits in the outline, and how deep.
type Heading struct {
	// Level is the heading's, from 1 to 6.
	Level int
	// Text is what it says.
	Text string
	// Line is where the heading starts in the note's source, from 0, which
	// is how its place in the note is worked out without measuring it: the
	// cards clip what they hold, so a heading cannot report its box.
	Line int
	// Slug is its anchor, as GitHub makes one, which links scroll to. It is
	// empty for a heading whose text makes no slug.
	Slug string
}

// Outline is a note's headings, in the order they appear.
type Outline []Heading

// Headings returns the headings of text, in order, as the navigation lists
// them. Code blocks and quotes hold no headings to show.
func Headings(text string) Outline {
	// Frontmatter is read as metadata, so that a "title:" line is not
	// taken for a heading.
	d := parser.New(parser.Default | parser.ExtFrontmatter)
	d.Set(text)
	var out Outline
	for i := 1; i < d.Len(); i++ {
		b := d.Block(i)
		if b.Kind != parser.Heading || b.Level < 1 {
			continue
		}
		// A heading inside a quote or a list item belongs to that block,
		// not to the note's outline.
		if b.Parent > 0 {
			continue
		}
		t := strings.TrimSpace(parser.PlainText(d.Inlines(i)))
		if t == "" {
			continue
		}
		out = append(out, Heading{
			Level: b.Level,
			Text:  t,
			Line:  strings.Count(d.Source()[:b.Start], "\n"),
			Slug:  markdown.Slug(t),
		})
	}
	return out
}

// Trail returns the headings leading to slug: the heading itself and its
// ancestors, from the outermost in. It is what the navigation shows as the
// reader's place, as "Welcome › Try a link" says which section of which
// note is being read.
//
// A slug that matches no heading returns the last heading before it, so a
// reader between sections is placed under the one above.
func (o Outline) Trail(slug string) []Heading {
	i := o.Index(slug)
	if i < 0 {
		return nil
	}
	return o.Path(i)
}

// Index returns the index of the heading with slug, -1 when there is none.
func (o Outline) Index(slug string) int {
	for i, h := range o {
		if h.Slug == slug {
			return i
		}
	}
	return -1
}

// Path returns the headings from the outermost ancestor of i to i itself.
func (o Outline) Path(i int) []Heading {
	if i < 0 || i >= len(o) {
		return nil
	}
	// Walk back for the nearest heading of a shallower level, then repeat.
	var stack []Heading
	level := o[i].Level + 1
	for j := i; j >= 0; j-- {
		if o[j].Level < level {
			stack = append(stack, o[j])
			level = o[j].Level
			if level == 1 {
				break
			}
		}
	}
	// The walk collected them innermost first.
	for l, r := 0, len(stack)-1; l < r; l, r = l+1, r-1 {
		stack[l], stack[r] = stack[r], stack[l]
	}
	return stack
}
