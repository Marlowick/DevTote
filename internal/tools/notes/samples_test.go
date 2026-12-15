package notes

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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

func TestRemoveSamplesDeletesOnlyUntouchedGuides(t *testing.T) {
	dir := t.TempDir()
	// A folder an earlier release seeded carries its manifest.
	if err := os.WriteFile(filepath.Join(dir, samplesManifest), []byte(`{"version":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	guide := filepath.Join(dir, "notebook-guide.md")
	builtin := embeddedFile("samples/notebook-guide.md")
	if err := os.WriteFile(guide, builtin, 0o644); err != nil {
		t.Fatal(err)
	}
	edited := filepath.Join(dir, "markdown-guide.md")
	if err := os.WriteFile(edited, []byte("# Mine\n\nEdited after the seed.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mine := filepath.Join(dir, "mine.md")
	if err := os.WriteFile(mine, []byte("# Mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if removed := RemoveSamples(dir); removed != 1 {
		t.Fatalf("removed %d files, want the untouched guide only", removed)
	}
	if _, err := os.Stat(guide); !os.IsNotExist(err) {
		t.Error("the untouched guide was left in the notes folder")
	}
	if data, err := os.ReadFile(edited); err != nil || !strings.Contains(string(data), "Edited after") {
		t.Errorf("an edited guide was removed: %q, %v", data, err)
	}
	if _, err := os.Stat(mine); err != nil {
		t.Errorf("a note of the person's own was removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, samplesManifest)); !os.IsNotExist(err) {
		t.Error("the seed manifest was left behind")
	}
}

func TestRemoveSamplesLeavesAnUnseededFolderAlone(t *testing.T) {
	dir := t.TempDir()
	guide := filepath.Join(dir, "notebook-guide.md")
	if err := os.WriteFile(guide, embeddedFile("samples/notebook-guide.md"), 0o644); err != nil {
		t.Fatal(err)
	}
	if removed := RemoveSamples(dir); removed != 0 {
		t.Fatalf("removed %d files from a folder this release never seeded", removed)
	}
	if _, err := os.Stat(guide); err != nil {
		t.Error("a guide without a manifest was removed")
	}
}

func TestDefaultSamplesAreReadNotWritten(t *testing.T) {
	for _, sample := range DefaultSamples() {
		if sample.Text == "" || !strings.HasPrefix(sample.Text, "---\ntitle: ") {
			t.Errorf("%s has no embedded text", sample.File)
		}
	}
}

func TestSamplesFollowTheInterfaceLanguage(t *testing.T) {
	english := SamplesIn("en")
	chinese := SamplesIn("zh-Hans")
	if len(english) != len(chinese) || len(english) == 0 {
		t.Fatalf("tutorials: %d English, %d Chinese", len(english), len(chinese))
	}
	for i := range english {
		if english[i].File != chinese[i].File {
			t.Errorf("tutorial %d is %q in English and %q in Chinese", i, english[i].File, chinese[i].File)
		}
		if english[i].Text == chinese[i].Text {
			t.Errorf("%s reads the same in both languages", english[i].File)
		}
	}
	if !strings.Contains(chinese[0].Text, "笔记") {
		t.Errorf("the Chinese notebook guide = %q", chinese[0].Text[:60])
	}
	// A locale the catalog does not ship reads English.
	if got := SamplesIn("fr"); got[0].Text != english[0].Text {
		t.Error("an unknown locale did not fall back to English")
	}
}

func TestEmbeddedSamplesUseLFLineEndings(t *testing.T) {
	for _, name := range sampleNames {
		for _, directory := range []string{"samples", "samples/zh-Hans"} {
			if bytes.Contains(embeddedFile(directory+"/"+name), []byte("\r")) {
				t.Errorf("%s/%s kept CR line endings", directory, name)
			}
		}
	}
}
