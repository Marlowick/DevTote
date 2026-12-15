package notes

import (
	"bytes"
	"embed"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/i18n"
)

// Sample is one built-in note. File names and note: links stay stable;
// only the prose changes between versions of the samples.
type Sample struct {
	File string
	Text string
}

// Asset is a file the tutorials show or link to, written beside them.
type Asset struct {
	File string
	Data []byte
}

// samplesFS holds the tutorials as ordinary Markdown files and the mark
// they show, so the prose can be edited without escaping it into Go source.
//
//go:embed samples/*.md samples/zh-Hans/*.md samples/assets/*
var samplesFS embed.FS

// The tutorials ship inside the program and are shown from there: they are
// not written into the person's notes folder. A folder of one's own is for
// one's own notes, and a guide that appears there is a file to delete, to
// keep out of a search, and to mistake for one's writing.

// sampleNames are the tutorials, in the order the notebook guide links to
// them.
var sampleNames = []string{
	"notebook-guide.md",
	"markdown-guide.md",
	"mermaid-guide.md",
	"plantuml-guide.md",
}

// DefaultSamples returns this build's tutorials in the interface language:
// a Chinese interface reads the Chinese guides, anything else the English
// ones. They are read from the program; nothing here is written into a notes
// folder.
func DefaultSamples() []Sample { return SamplesIn(i18n.Locale()) }

// SamplesIn returns the tutorials of locale: the Chinese guides for a Chinese
// interface, the English ones otherwise, the same four files in either.
func SamplesIn(locale string) []Sample {
	directory := "samples"
	if strings.HasPrefix(strings.ToLower(locale), "zh") {
		directory = "samples/zh-Hans"
	}
	samples := make([]Sample, 0, len(sampleNames))
	for _, name := range sampleNames {
		samples = append(samples, Sample{
			File: name,
			Text: string(embeddedFile(directory + "/" + name)),
		})
	}
	return samples
}

// embeddedFile reads a file compiled into the binary. The embed directive
// makes its absence a build error; a failure here would mean the build is
// corrupt rather than that the user's data is missing.
func embeddedFile(name string) []byte {
	data, err := samplesFS.ReadFile(name)
	if err != nil {
		panic("notes: embedded sample " + name + ": " + err.Error())
	}
	// A Windows checkout may hand the compiler CRLF line endings. The
	// guides are compared byte-for-byte with files written by the app and
	// parsed by tests expecting LF, so normalize them once here.
	if bytes.Contains(data, []byte("\r\n")) {
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	}
	return data
}

// legacySamplesManifest is the manifest an earlier release wrote when it did
// seed: a folder that carries one had the tutorials written into it, and
// they are removed if they are untouched.
const legacySamplesManifest = ".comb-samples.json"

// samplesManifest is the name later releases used, which is removed as well.
const samplesManifest = ".devtote-samples.json"

// legacySeedFiles are the files an earlier release seeded, and the names
// under which it did.
var legacySeedFiles = []string{
	"notebook-guide.md",
	"markdown-guide.md",
	"mermaid-guide.md",
	"plantuml-guide.md",
	filepath.Join("assets", "devtote-mark.svg"),
	filepath.Join("assets", "comb-mark.svg"),
}

// RemoveSamples deletes the tutorials an earlier release wrote into dir, and
// the manifest that recorded them, and reports how many files it removed. A
// file the person edited is left alone: only one that still is the built-in
// guide is removed.
func RemoveSamples(dir string) int {
	if dir == "" {
		return 0
	}
	seeded := false
	for _, name := range []string{samplesManifest, legacySamplesManifest} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			seeded = true
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
	if !seeded {
		// A folder this release never seeded: its files are the person's.
		return 0
	}
	removed := 0
	for _, name := range legacySeedFiles {
		path := filepath.Join(dir, name)
		if seededFile(path) {
			if err := os.Remove(path); err == nil {
				removed++
			}
		}
	}
	// The assets directory is the seed's when it is left empty.
	_ = os.Remove(filepath.Join(dir, "assets"))
	return removed
}

// seededFile reports whether path is a tutorial this program writes: its
// text is one of the embedded guides, in any language, byte for byte.
func seededFile(path string) bool {
	data, err := os.ReadFile(path) //nolint:gosec // The notes folder is the user's own.
	if err != nil {
		return false
	}
	text := string(data)
	for _, name := range sampleNames {
		for _, directory := range []string{"samples", "samples/zh-Hans"} {
			if embeddedFile(directory+"/"+name) != nil && string(embeddedFile(directory+"/"+name)) == text {
				return true
			}
		}
	}
	if asset := embeddedFile("samples/assets/devtote-mark.svg"); asset != nil && string(asset) == text {
		return true
	}
	return false
}
