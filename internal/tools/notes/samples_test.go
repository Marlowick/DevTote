package notes

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Marlowick/DevTote/internal/l10n"
)

func TestWriteSamplesSeedsTutorialsOnce(t *testing.T) {
	dir := t.TempDir()
	written, err := WriteSamples(dir)
	if err != nil {
		t.Fatal(err)
	}
	if written != len(DefaultSamples()) {
		t.Fatalf("wrote %d notes, want %d", written, len(DefaultSamples()))
	}
	for _, sample := range DefaultSamples() {
		data, err := os.ReadFile(filepath.Join(dir, sample.File))
		if err != nil {
			t.Fatalf("%s: %v", sample.File, err)
		}
		if string(data) != sample.Text {
			t.Errorf("%s does not hold its tutorial", sample.File)
		}
	}
	for _, asset := range sampleAssets() {
		if _, err := os.Stat(filepath.Join(dir, asset.File)); err != nil {
			t.Errorf("asset %s: %v", asset.File, err)
		}
	}
	if version, ok := readSamplesManifest(filepath.Join(dir, samplesManifest)); !ok || version != samplesVersion {
		t.Fatalf("manifest = %d, %v; want version %d", version, ok, samplesVersion)
	}

	// A tutorial the user deletes stays deleted.
	if err := os.Remove(filepath.Join(dir, "mermaid-guide.md")); err != nil {
		t.Fatal(err)
	}
	if written, err := WriteSamples(dir); err != nil || written != 0 {
		t.Fatalf("second seed wrote %d, %v; want none", written, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "mermaid-guide.md")); !os.IsNotExist(err) {
		t.Error("the deleted tutorial came back")
	}
}

func TestWriteSamplesRemovesOnlyUntouchedBuiltinNotes(t *testing.T) {
	dir := t.TempDir()
	welcome := filepath.Join(dir, "welcome.md")
	builtin := l10n.RawIn("en", "notes.sample.welcome")
	if builtin == "" || builtin == "notes.sample.welcome" {
		t.Fatal("the legacy welcome sample is missing")
	}
	if err := os.WriteFile(welcome, []byte(builtin), 0o644); err != nil {
		t.Fatal(err)
	}
	edited := filepath.Join(dir, "markdown-demo.md")
	if err := os.WriteFile(edited, []byte("# Mine\n\nEdited after the seed.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mine := filepath.Join(dir, "mine.md")
	if err := os.WriteFile(mine, []byte("# Mine\n\nA user's note.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := WriteSamples(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(welcome); !os.IsNotExist(err) {
		t.Error("the untouched built-in welcome note was not removed")
	}
	if data, err := os.ReadFile(edited); err != nil || !strings.Contains(string(data), "Edited after the seed") {
		t.Errorf("the edited legacy note was changed: %q, %v", data, err)
	}
	if data, err := os.ReadFile(mine); err != nil || !strings.Contains(string(data), "A user's note") {
		t.Errorf("the user's note was changed: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "notebook-guide.md")); err != nil {
		t.Error("the tutorials were not seeded beside an existing note")
	}
}

func TestDefaultSamplesAreEnglishTutorials(t *testing.T) {
	files := make(map[string]bool, len(DefaultSamples()))
	for _, sample := range DefaultSamples() {
		files[sample.File] = true
	}
	for _, sample := range DefaultSamples() {
		if !strings.HasPrefix(sample.Text, "---\ntitle: ") {
			t.Errorf("%s has no front matter title", sample.File)
		}
		if len(frontMatterTags(sample.Text)) == 0 {
			t.Errorf("%s has no tags", sample.File)
		}
		if !strings.Contains(sample.Text, "](") {
			t.Errorf("%s has no links", sample.File)
		}
		for _, target := range noteDestinations(sample.Text) {
			file, _ := splitNoteLink(target)
			if !files[file] {
				t.Errorf("%s links to %q, which is not a tutorial", sample.File, file)
			}
		}
	}
}

func TestWriteSamplesRespectsTheEarlierManifest(t *testing.T) {
	dir := t.TempDir()
	manifest := `{"version": ` + strconv.Itoa(samplesVersion) + `}`
	if err := os.WriteFile(filepath.Join(dir, legacySamplesManifest), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	written, err := WriteSamples(dir)
	if err != nil {
		t.Fatal(err)
	}
	if written != 0 {
		t.Fatalf("an earlier manifest reseeded %d notes", written)
	}
}
