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
	"errors"
	"fmt"
	"io"
	"os"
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
	// Immediate reports that the command finishes in the terminal.
	Immediate bool
	// Output is help or version text for standard output.
	Output string
	// ExitCode is zero for success, 2 for usage errors, and 1 for I/O errors.
	ExitCode int
	// Err is the diagnostic for an immediate command that cannot finish.
	Err error
}

// Read reads the arguments and the input, which is the program's own stdin
// for a diff. Commands that need no window are completed before GUI startup.
func Read(args []string, stdin io.Reader, version string) Command {
	if len(args) == 0 {
		return Command{}
	}
	switch args[0] {
	case "diff":
		return readDiff(args[1:], stdin)
	case "help", "-h", "--help":
		return Command{Immediate: true, Output: usage}
	case "version", "-v", "--version":
		return Command{Immediate: true, Output: "devtote " + version}
	default:
		if strings.HasPrefix(args[0], "-") {
			return immediateError(fmt.Errorf("unknown option %s", args[0]), 2)
		}
		return readFiles(args)
	}
}

// readFiles checks that every file named on the command line can be opened
// before the window starts, so a typo reports in the terminal instead of a
// dialog about a file that is no longer there.
func readFiles(paths []string) Command {
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			var pe *os.PathError
			if errors.As(err, &pe) {
				err = pe.Err
			}
			return immediateError(fmt.Errorf("open %s: %w", path, err), 1)
		}
		if info.IsDir() {
			return immediateError(fmt.Errorf("open %s: is a directory", path), 1)
		}
	}
	return Command{Files: paths}
}

func immediateError(err error, code int) Command {
	return Command{Immediate: true, Err: err, ExitCode: code}
}

// readDiff reads what a diff command was given: no argument means the diff
// itself is on stdin, and two files are compared here.
func readDiff(rest []string, stdin io.Reader) Command {
	switch len(rest) {
	case 0:
		data, err := readBounded(stdin, maxInputSize)
		if err != nil {
			return immediateError(err, 1)
		}
		if strings.TrimSpace(string(data)) == "" {
			return immediateError(fmt.Errorf("no diff on the input: pipe one in, or name two files"), 1)
		}
		return Command{Diff: string(data)}
	case 1:
		return immediateError(fmt.Errorf("diff takes two files, or none and a diff on the input"), 2)
	case 2:
		return compareFiles(rest[0], rest[1]) //nolint:gosec // The switch guarantees two arguments.
	default:
		return immediateError(fmt.Errorf("diff takes two files, or none and a diff on the input"), 2)
	}
}

// compareFiles compares two files, as `diff a.txt b.txt` does, and returns
// the diff it makes.
func compareFiles(a, b string) Command {
	oldText, err := readFile(a)
	if err != nil {
		return immediateError(err, 1)
	}
	newText, err := readFile(b)
	if err != nil {
		return immediateError(err, 1)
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
		return nil, fmt.Errorf("input exceeds %d MiB", limit>>20)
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
  devtote diff a.txt b.txt     show the diff of two files in a tab
  diff -u a.txt b.txt | devtote diff
                                show a unified diff in a tab
  devtote -h, --help           show this help
  devtote -v, --version        show the version`
