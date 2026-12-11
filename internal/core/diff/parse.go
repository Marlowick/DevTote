package diff

import (
	"regexp"
	"strings"
)

// Parsed is a diff output read back into the two texts it describes: what
// a person gets from `diff a.txt b.txt`, or from git and the like, pasted
// into the tool.
type Parsed struct {
	// Old and New are the texts the diff describes.
	Old, New string
	// OldName and NewName are the names the diff gives its sides, when it
	// gives any.
	OldName, NewName string
	// Recognized reports whether the text read as a diff at all, so that a
	// text that is not one is said to be rather than split wrongly.
	Recognized bool
}

// hunkHeader matches a unified diff's hunk header: "@@ -1,3 +1,4 @@".
var hunkHeader = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// normalRange matches a normal diff's range: "3c3", "1,2d0", "0a1,4".
var normalRange = regexp.MustCompile(`^(\d+)(?:,(\d+))?[acd](\d+)(?:,(\d+))?$`)

// ParseDiff reads a unified or normal diff back into the texts it describes.
//
// A unified diff is what `diff -u`, git and most tools write: hunks with
// context, whose lines start with ' ', '-' or '+'. A normal diff is what
// plain `diff a.txt b.txt` writes: a range line such as "3c3", then "< old"
// and "> new". Both are read.
//
// A diff carries only the lines near its changes. The lines a hunk skips
// are unknown, and are left out rather than invented: the comparison shows
// the hunks, which is what the diff says.
func ParseDiff(text string) Parsed {
	lines := strings.Split(text, "\n")
	if looksUnified(lines) {
		return parseUnified(lines)
	}
	if looksNormal(lines) {
		return parseNormal(lines)
	}
	return Parsed{}
}

// looksUnified reports whether lines read as a unified diff.
func looksUnified(lines []string) bool {
	for _, line := range lines {
		if hunkHeader.MatchString(line) {
			return true
		}
	}
	return false
}

// looksNormal reports whether lines read as a normal diff.
func looksNormal(lines []string) bool {
	for _, line := range lines {
		if normalRange.MatchString(strings.TrimSpace(line)) {
			return true
		}
	}
	return false
}

// parseUnified reads the texts of a unified diff: the old text from its
// context and '-' lines, the new one from its context and '+' lines.
func parseUnified(lines []string) Parsed {
	var (
		oldLines, newLines []string
		oldName, newName   string
		oldNoNewline       bool
		newNoNewline       bool
		lastLine           byte
	)
	headers := 0
	inHunk := false
	for _, line := range lines {
		if m := hunkHeader.FindStringSubmatch(line); m != nil {
			inHunk = true
			continue
		}
		if !inHunk {
			// The headers of the diff, before its first hunk.
			switch {
			case headers < 2 && strings.HasPrefix(line, "--- "):
				oldName = fileName(line[4:])
				headers++
			case headers < 2 && strings.HasPrefix(line, "+++ "):
				newName = fileName(line[4:])
				headers++
			}
			continue
		}
		if line == "" {
			continue
		}
		switch line[0] {
		case ' ':
			oldLines = append(oldLines, line[1:])
			newLines = append(newLines, line[1:])
			lastLine = ' '
		case '-':
			oldLines = append(oldLines, line[1:])
			lastLine = '-'
		case '+':
			newLines = append(newLines, line[1:])
			lastLine = '+'
		case '\\':
			// "\ No newline at end of file" describes the line before it,
			// which ends without a newline: the side holding that line
			// records it, and joinLines writes it so.
			if len(oldLines) > 0 && (lastLine == ' ' || lastLine == '-') {
				oldNoNewline = true
			}
			if len(newLines) > 0 && (lastLine == ' ' || lastLine == '+') {
				newNoNewline = true
			}
		}
	}
	return Parsed{
		Old:        joinLinesEnding(oldLines, oldNoNewline),
		New:        joinLinesEnding(newLines, newNoNewline),
		OldName:    oldName,
		NewName:    newName,
		Recognized: true,
	}
}

// parseNormal reads the texts of a normal diff: '< ' lines are the old
// text, '> ' lines the new one.
func parseNormal(lines []string) Parsed {
	var oldLines, newLines []string
	seen := false
	var oldNoNewline, newNoNewline bool
	var lastLine byte
	for _, line := range lines {
		if normalRange.MatchString(strings.TrimSpace(line)) {
			seen = true
			continue
		}
		switch {
		case strings.HasPrefix(line, "< "):
			oldLines = append(oldLines, line[2:])
			lastLine = '<'
		case strings.HasPrefix(line, "> "):
			newLines = append(newLines, line[2:])
			lastLine = '>'
		case line == `\ No newline at end of file`:
			oldNoNewline = oldNoNewline || lastLine == '<'
			newNoNewline = newNoNewline || lastLine == '>'
		}
	}
	return Parsed{
		Old:        joinLinesEnding(oldLines, oldNoNewline),
		New:        joinLinesEnding(newLines, newNoNewline),
		Recognized: seen,
	}
}

// joinLinesEnding writes lines as a text, without the final newline when
// noNewline says the last line had none.
func joinLinesEnding(lines []string, noNewline bool) string {
	if len(lines) == 0 {
		return ""
	}
	if noNewline {
		return strings.Join(lines, "\n")
	}
	return strings.Join(lines, "\n") + "\n"
}

// fileName returns the name a unified diff's header gives a side, without
// the timestamp some tools append.
func fileName(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\t'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}
