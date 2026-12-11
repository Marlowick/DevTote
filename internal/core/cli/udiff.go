package cli

import (
	"fmt"
	"strings"
)

// Unified writes the differences between two texts as a unified diff, the
// shape `diff -u` writes: a header naming the two files, then hunks of
// context with the lines added and removed.
//
// It is what `devtote diff a.txt b.txt` shows, so that the window says the
// same thing the shell would have.
func Unified(oldText, newText, oldName, newName string) string {
	oldLines := splitLines(oldText)
	newLines := splitLines(newText)
	ops := diffLines(oldLines, newLines)

	var b strings.Builder
	fmt.Fprintf(&b, "--- %s\n", oldName)
	fmt.Fprintf(&b, "+++ %s\n", newName)
	writeHunks(&b, ops, oldLines, newLines, context)
	return b.String()
}

// context is how many unchanged lines a hunk shows around its changes, as
// diff's three.
const context = 3

// opKind says what an operation does to a line.
type opKind int

const (
	opSame opKind = iota
	opDelete
	opInsert
)

// op is one line of the diff: what it does, and its line's number in the old
// text (for a line kept or removed) and in the new (for one kept or added).
type op struct {
	kind     opKind
	oldLine  int
	newLine  int
	oldIndex int
	newIndex int
}

// splitLines splits a text into lines, without their newlines, and without
// the empty line a final newline would leave.
func splitLines(text string) []string {
	if text == "" {
		return nil
	}
	trimmed := strings.TrimSuffix(text, "\n")
	return strings.Split(trimmed, "\n")
}

// diffLines compares two texts line by line, with the longest common
// subsequence of their lines: a line kept goes in both, one removed only in
// the old, one added only in the new.
//
// It is O(n·m) in time and memory, which a text read from a shell's diff is
// small enough for.
func diffLines(oldLines, newLines []string) []op {
	n, m := len(oldLines), len(newLines)
	// lcs[i][j] is the length of the longest common subsequence of the
	// old lines from i and the new from j.
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if oldLines[i] == newLines[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
				continue
			}
			lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
		}
	}

	ops := make([]op, 0, n+m)
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case oldLines[i] == newLines[j]:
			ops = append(ops, op{kind: opSame, oldLine: i + 1, newLine: j + 1, oldIndex: i, newIndex: j})
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			ops = append(ops, op{kind: opDelete, oldLine: i + 1, oldIndex: i})
			i++
		default:
			ops = append(ops, op{kind: opInsert, newLine: j + 1, newIndex: j})
			j++
		}
	}
	for ; i < n; i++ {
		ops = append(ops, op{kind: opDelete, oldLine: i + 1, oldIndex: i})
	}
	for ; j < m; j++ {
		ops = append(ops, op{kind: opInsert, newLine: j + 1, newIndex: j})
	}
	return ops
}

// writeHunks writes the operations as hunks, each with its changed lines and
// context lines of the unchanged ones around them.
func writeHunks(b *strings.Builder, ops []op, oldLines, newLines []string, ctx int) {
	for i := 0; i < len(ops); {
		// Skip the unchanged lines far from any change.
		if ops[i].kind == opSame {
			i++
			continue
		}
		// A hunk starts a little before this change.
		start := max(0, i-ctx)
		// It runs until the unchanged lines after a change outrun the
		// context.
		end := i
		for end < len(ops) {
			if ops[end].kind != opSame {
				end++
				continue
			}
			// Count the unchanged run that starts here.
			run := end
			for run < len(ops) && ops[run].kind == opSame {
				run++
			}
			if run == len(ops) || run-end > 2*ctx {
				end = min(run, end+ctx)
				break
			}
			end = run
		}
		writeHunk(b, ops[start:end], oldLines, newLines)
		i = end
	}
}

// writeHunk writes one hunk: its header with the lines it covers, then its
// lines.
func writeHunk(b *strings.Builder, ops []op, oldLines, newLines []string) {
	if len(ops) == 0 {
		return
	}
	oldStart, oldCount := 0, 0
	newStart, newCount := 0, 0
	for _, o := range ops {
		switch o.kind {
		case opSame:
			oldCount++
			newCount++
			if oldStart == 0 {
				oldStart = o.oldLine
			}
			if newStart == 0 {
				newStart = o.newLine
			}
		case opDelete:
			oldCount++
			if oldStart == 0 {
				oldStart = o.oldLine
			}
		case opInsert:
			newCount++
			if newStart == 0 {
				newStart = o.newLine
			}
		}
	}
	fmt.Fprintf(b, "@@ -%d,%d +%d,%d @@\n", oldStart, oldCount, newStart, newCount)
	for _, o := range ops {
		switch o.kind {
		case opSame:
			b.WriteString(" " + oldLines[o.oldIndex] + "\n")
		case opDelete:
			b.WriteString("-" + oldLines[o.oldIndex] + "\n")
		case opInsert:
			b.WriteString("+" + newLines[o.newIndex] + "\n")
		}
	}
}

// max returns the larger of a and b.
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// min returns the smaller of a and b.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
