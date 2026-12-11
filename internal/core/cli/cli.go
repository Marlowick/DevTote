// Package cli reads what the program was started with, so that a diff made
// in a terminal opens in a tab of the window.
//
//	diff a.txt b.txt | devtote diff
//	devtote diff a.txt b.txt
//	devtote a.txt
//
// The program has no window of its own to draw into before the window
// exists: it reads its arguments and its input as it starts, and hands what
// it read to the app to open once the window is ready.
package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/Marlowick/DevTote/internal/core/fileio"
)

const maxInputSize = 32 << 20 // 32 MiB, matching the editor's file limit

// Command is what the program was asked to show.
type Command struct {
	// Diff is the text a diff wrote, when the program was asked for one:
	// the input of `diff … | devtote diff`, or what the two files it named
	// come to.
	Diff string
	// Files are the files to open, when it was asked for files.
	Files []string
	// Err says what the arguments asked for and cannot be done, which the
	// window shows once it opens.
	Err error
}

// Read reads the arguments and the input, which is the program's own stdin
// for a diff.
func Read(args []string, stdin io.Reader) Command {
	if len(args) == 0 {
		return Command{}
	}
	switch args[0] {
	case "diff":
		return readDiff(args[1:], stdin)
	case "help", "-h", "--help":
		return Command{Err: fmt.Errorf("%s", usage)}
	default:
		// Anything else is taken as files to open.
		return Command{Files: args}
	}
}

// readDiff reads what a diff command was given: no argument means the diff
// itself is on stdin, and two files are compared here.
func readDiff(rest []string, stdin io.Reader) Command {
	switch len(rest) {
	case 0:
		data, err := readBounded(stdin, maxInputSize)
		if err != nil {
			return Command{Err: err}
		}
		if strings.TrimSpace(string(data)) == "" {
			return Command{Err: fmt.Errorf("no diff on the input: pipe one in, or name two files")}
		}
		return Command{Diff: string(data)}
	case 1:
		// One file and no other: what `diff a.txt -` would be given, the
		// diff itself is on stdin.
		return readDiff(nil, stdin)
	case 2:
		return compareFiles(rest[0], rest[1]) //nolint:gosec // The switch guarantees two arguments.
	default:
		return Command{Err: fmt.Errorf("diff takes two files, or none and a diff on the input")}
	}
}

// compareFiles compares two files, as `diff a.txt b.txt` does, and returns
// the diff it makes.
func compareFiles(a, b string) Command {
	oldText, err := readFile(a)
	if err != nil {
		return Command{Err: err}
	}
	newText, err := readFile(b)
	if err != nil {
		return Command{Err: err}
	}
	return Command{Diff: Unified(string(oldText), string(newText), a, b)}
}

// readBounded keeps a pipe from making startup allocate without limit.
func readBounded(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("input exceeds %d bytes", limit)
	}
	return data, nil
}

func readFile(path string) ([]byte, error) {
	data, err := fileio.ReadFileLimited(path, maxInputSize)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// usage says what the program reads.
const usage = `usage:
  devtote                      open the window
  devtote a.txt b.txt          open files in tabs
  diff a.txt b.txt | devtote diff
                                show a diff in a tab
  devtote diff a.txt b.txt     show the diff of two files in a tab`
