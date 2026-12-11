package notes

import (
	"embed"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Marlowick/DevTote/internal/core/fileio"
	"github.com/Marlowick/DevTote/internal/l10n"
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
//go:embed samples/*.md samples/assets/*
var samplesFS embed.FS

// samplesVersion is the version of the built-in notes. A notes folder
// carries it in its manifest, so a folder seeded once is not seeded again:
// a tutorial the user deleted stays deleted.
const samplesVersion = 2

// samplesManifest is the hidden file that records what was seeded. A folder
// seeded under the earlier name keeps that manifest: reading it avoids
// reseeding a folder whose tutorials the person may have deleted.
const samplesManifest = ".devtote-samples.json"

// legacySamplesManifest is the manifest name an earlier release wrote.
const legacySamplesManifest = ".comb-samples.json"

// samplesManifestFile is the manifest's shape.
type samplesManifestFile struct {
	Version int      `json:"version"`
	Files   []string `json:"files,omitempty"`
}

// sampleNames are the tutorials and the order the notebook guide links to
// them. They are also their file names in the notes folder.
var sampleNames = []string{
	"notebook-guide.md",
	"markdown-guide.md",
	"mermaid-guide.md",
	"plantuml-guide.md",
}

// DefaultSamples returns this launch's tutorials, in the order the
// notebook guide links to them.
func DefaultSamples() []Sample {
	samples := make([]Sample, 0, len(sampleNames))
	for _, name := range sampleNames {
		samples = append(samples, Sample{
			File: name,
			Text: string(embeddedFile("samples/" + name)),
		})
	}
	return samples
}

// sampleAssets returns the files the tutorials show.
func sampleAssets() []Asset {
	return []Asset{
		{
			File: filepath.Join("assets", "devtote-mark.svg"),
			Data: embeddedFile("samples/assets/devtote-mark.svg"),
		},
	}
}

// embeddedFile reads a file compiled into the binary. The embed directive
// makes its absence a build error; a failure here would mean the build is
// corrupt rather than that the user's data is missing.
func embeddedFile(name string) []byte {
	data, err := samplesFS.ReadFile(name)
	if err != nil {
		panic("notes: embedded sample " + name + ": " + err.Error())
	}
	return data
}

// WriteSamples seeds dir with the tutorials when it has not been seeded
// before, and reports how many notes it wrote. A file that is already there
// is left alone, so a user who edited or deleted a tutorial keeps it that
// way; the untouched built-in notes of an earlier version are removed.
func WriteSamples(dir string) (int, error) {
	if dir == "" {
		return 0, nil
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return 0, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if legacySample(entry.Name(), filepath.Join(dir, entry.Name())) {
			// The built-in note of an earlier version, untouched: the
			// user's own files never match these bytes.
			_ = os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
	if version, ok := readSamplesManifest(filepath.Join(dir, samplesManifest)); ok && version >= samplesVersion {
		return 0, nil
	}
	if version, ok := readSamplesManifest(filepath.Join(dir, legacySamplesManifest)); ok && version >= samplesVersion {
		return 0, nil
	}

	for _, asset := range sampleAssets() {
		path := filepath.Join(dir, asset.File)
		if _, err := os.Stat(path); err == nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			return 0, err
		}
		if err := fileio.WriteFileAtomic(path, asset.Data, 0o644); err != nil {
			return 0, err
		}
	}

	written := 0
	for _, sample := range DefaultSamples() {
		path := filepath.Join(dir, sample.File)
		if _, err := os.Stat(path); err == nil {
			continue
		}
		// Notes are ordinary user documents, not credentials; retain 0644.
		if err := fileio.WriteFileAtomic(path, []byte(sample.Text), 0o644); err != nil { //nolint:gosec
			return written, err
		}
		written++
	}
	// The manifest is written last: a crash before it leaves the folder
	// unseeded, so the missing files are written on the next launch.
	manifest, err := json.Marshal(samplesManifestFile{Version: samplesVersion, Files: sampleFiles()})
	if err != nil {
		return written, err
	}
	if err := fileio.WriteFileAtomic(filepath.Join(dir, samplesManifest), append(manifest, '\n'), 0o644); err != nil {
		return written, err
	}
	return written, nil
}

// readSamplesManifest reads a folder's seed version, when it has one.
func readSamplesManifest(path string) (int, bool) {
	data, err := os.ReadFile(path) //nolint:gosec // The notes folder is the user's own.
	if err != nil {
		return 0, false
	}
	var manifest samplesManifestFile
	if err := json.Unmarshal(data, &manifest); err != nil {
		return 0, false
	}
	return manifest.Version, true
}

// sampleFiles lists the files the seed writes, for the manifest.
func sampleFiles() []string {
	files := make([]string, 0, len(DefaultSamples())+len(sampleAssets()))
	for _, sample := range DefaultSamples() {
		files = append(files, sample.File)
	}
	for _, asset := range sampleAssets() {
		files = append(files, filepath.ToSlash(asset.File))
	}
	return files
}

// legacySamples are the files of the earlier built-in set, with the keys
// that hold their exact text in each language: a note is removed only when
// it still is the built-in note, never when it was edited. Their catalog
// text deliberately keeps the earlier product name: changing it would stop
// an untouched old note from matching.
var legacySamples = []struct {
	file string
	key  string
}{
	{file: "welcome.md", key: "notes.sample.welcome"},
	{file: "markdown-demo.md", key: "notes.sample.markdown"},
	{file: "keyboard-and-links.md", key: "notes.sample.keyboard"},
}

// legacySample reports whether path is an untouched built-in note of the
// earlier set.
func legacySample(name, path string) bool {
	var key string
	for _, legacy := range legacySamples {
		if legacy.file == name {
			key = legacy.key
			break
		}
	}
	if key == "" {
		return false
	}
	data, err := os.ReadFile(path) //nolint:gosec // The notes folder is the user's own.
	if err != nil {
		return false
	}
	text := string(data)
	for _, locale := range l10n.Catalog.Languages() {
		if l10n.RawIn(locale, key) == text {
			return true
		}
	}
	return false
}
