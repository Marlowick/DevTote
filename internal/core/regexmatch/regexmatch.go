// Package regexmatch aggregates the matches of a regular expression in a
// document. It is pure: the panel that shows the answer owns the text and
// the controls.
package regexmatch

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Flag is a regular expression flag as Go names it.
type Flag uint8

const (
	IgnoreCase Flag = 1 << iota
	Multiline
	DotAll
	Ungreedy
)

// Flags returns the flags in the order Go writes them.
func Flags() []Flag { return []Flag{IgnoreCase, Multiline, DotAll, Ungreedy} }

// Letter returns the flag's letter: i, m, s or U.
func (f Flag) Letter() string {
	switch f {
	case IgnoreCase:
		return "i"
	case Multiline:
		return "m"
	case DotAll:
		return "s"
	case Ungreedy:
		return "U"
	}
	return ""
}

// Set is the flags turned on.
type Set uint8

// Has reports whether f is on.
func (s Set) Has(f Flag) bool { return s&Set(f) != 0 }

// Toggle turns f on or off.
func (s Set) Toggle(f Flag) Set { return s ^ Set(f) }

// String returns the flags as a Go flag group's letters, "" when none.
func (s Set) String() string {
	var b strings.Builder
	for _, f := range Flags() {
		if s.Has(f) {
			b.WriteString(f.Letter())
		}
	}
	return b.String()
}

// Sort is how the aggregated matches are ordered.
type Sort int

const (
	// TextAsc orders matches A to Z.
	TextAsc Sort = iota
	// TextDesc orders matches Z to A.
	TextDesc
	// CountDesc orders the most frequent first.
	CountDesc
	// CountAsc orders the least frequent first.
	CountAsc
)

// SortAt returns the sort at index i of the list the panel offers.
func SortAt(i int) Sort {
	all := []Sort{TextAsc, TextDesc, CountDesc, CountAsc}
	if i < 0 || i >= len(all) {
		return TextAsc
	}
	return all[i]
}

// Group is one distinct match and how many times it was found.
type Group struct {
	Text  string
	Count int
}

// Result is what a pattern found in a document.
type Result struct {
	// Groups are the distinct matches, in the order asked for.
	Groups []Group
	// Total is how many matches there were, counted with their repeats.
	Total int
	// Err is why the pattern could not be read.
	Err error
}

// Empty is what a result with no pattern reports.
var ErrEmpty = errors.New("regexmatch: no pattern")

// maxMatches bounds the work one document can ask for; a person can raise
// it by narrowing the pattern.
const maxMatches = 200_000

// Compile reads pattern with flags, as Go's regexp reads it.
func Compile(pattern string, flags Set) (*regexp.Regexp, error) {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return nil, ErrEmpty
	}
	if f := flags.String(); f != "" {
		pattern = "(?" + f + ")" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return re, nil
}

// Find returns the distinct matches of pattern in text, with their counts.
// The matches are ordered as order says.
func Find(text, pattern string, flags Set, order Sort) Result {
	re, err := Compile(pattern, flags)
	if err != nil {
		return Result{Err: err}
	}
	matches := re.FindAllString(text, maxMatches)
	counts := make(map[string]int, len(matches))
	for _, match := range matches {
		counts[match]++
	}
	groups := make([]Group, 0, len(counts))
	for match, count := range counts {
		groups = append(groups, Group{Text: match, Count: count})
	}
	return Result{Groups: SortGroups(groups, order), Total: len(matches)}
}

// SortGroups returns a copy of groups in order. Equal counts fall back to
// the text, and equal texts to the count, so the order never depends on the
// map's walk.
func SortGroups(groups []Group, order Sort) []Group {
	out := append([]Group(nil), groups...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		switch order {
		case TextDesc:
			if a.Text != b.Text {
				return a.Text > b.Text
			}
			return a.Count > b.Count
		case CountDesc:
			if a.Count != b.Count {
				return a.Count > b.Count
			}
			return a.Text < b.Text
		case CountAsc:
			if a.Count != b.Count {
				return a.Count < b.Count
			}
			return a.Text < b.Text
		default:
			if a.Text != b.Text {
				return a.Text < b.Text
			}
			return a.Count > b.Count
		}
	})
	return out
}

// Summary names a result in one line: its total matches and distinct ones.
func Summary(result Result) string {
	if result.Err != nil {
		return result.Err.Error()
	}
	return fmt.Sprintf("%d matches, %d distinct", result.Total, len(result.Groups))
}

// ParseFlags reads the letters of Go's regular expression flags: i, m, s
// and U. Letters it does not know are ignored.
func ParseFlags(s string) Set {
	var out Set
	for _, r := range s {
		switch r {
		case 'i', 'I':
			out = out.Toggle(IgnoreCase)
		case 'm', 'M':
			out = out.Toggle(Multiline)
		case 's', 'S':
			out = out.Toggle(DotAll)
		case 'U', 'u':
			out = out.Toggle(Ungreedy)
		}
	}
	return out
}
