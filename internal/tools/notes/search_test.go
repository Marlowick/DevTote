package notes

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func searchTestIndex() *Index {
	at := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	return &Index{notes: []Note{
		{
			Path:     "/notes/guide.md",
			Title:    "Markdown guide",
			Tags:     []string{"Guide", "markdown"},
			Modified: at.Add(3 * time.Hour),
			Text:     "---\ntags: [guide, markdown]\n---\n\n# Markdown guide\n\nEverything about headings and links.\n",
		},
		{
			Path:     "/notes/setup.md",
			Title:    "Setup guide",
			Tags:     []string{"setup"},
			Modified: at.Add(2 * time.Hour),
			Text:     "# Setup guide\n\nInstall alpha and beta, then restart.\n",
		},
		{
			Path:     "/notes/draft.md",
			Title:    "Draft notes",
			Tags:     []string{"draft"},
			Modified: at.Add(time.Hour),
			Text:     "# Draft notes\n\nalpha only. Status: unfinished.\n",
		},
		{
			Path:     "/notes/regex.md",
			Title:    "Regex notes",
			Tags:     []string{"reference"},
			Modified: at,
			Text:     "# Regex notes\n\nlines 12 and 34, and a quoted phrase here.\n",
		},
	}}
}

func searchTitles(m []Match) []string {
	out := make([]string, len(m))
	for i, match := range m {
		out[i] = match.Title
	}
	return out
}

func containsTitle(m []Match, title string) bool {
	for _, match := range m {
		if match.Title == title {
			return true
		}
	}
	return false
}

func TestSearchRanksTagTitleAndBody(t *testing.T) {
	ix := searchTestIndex()
	m := ix.Search("guide")
	if got := searchTitles(m); len(got) != 2 || got[0] != "Markdown guide" || got[1] != "Setup guide" {
		t.Fatalf("guide = %v, want the tag match before the title match", got)
	}
	if m[0].Field != FieldTag || m[0].Detail != "#Guide" {
		t.Errorf("tag match = %+v, want the guide tag", m[0])
	}
	if m[1].Field != FieldTitle || m[1].Detail == "" {
		t.Errorf("title match = %+v, want a title field and a detail", m[1])
	}
	m = ix.Search("markdown")
	if len(m) == 0 || m[0].Title != "Markdown guide" || m[0].Field != FieldTag || m[0].Detail != "#markdown" {
		t.Fatalf("markdown = %+v, want the tag match first", m)
	}
	m = ix.Search("install")
	if len(m) != 1 || m[0].Title != "Setup guide" || m[0].Field != FieldBody {
		t.Fatalf("install = %+v, want the body match", m)
	}
	if m[0].Detail != "Install alpha and beta, then restart." {
		t.Errorf("body detail = %q, want the matched line", m[0].Detail)
	}
}

func TestSearchTermsPhrasesExclusionsAndFields(t *testing.T) {
	ix := searchTestIndex()
	for _, test := range []struct {
		query string
		want  string
	}{
		{query: "alpha beta", want: "Setup guide"},
		{query: `"alpha only"`, want: "Draft notes"},
		{query: "alpha -draft", want: "Setup guide"},
		{query: "tag:guide", want: "Markdown guide"},
		{query: "title:setup", want: "Setup guide"},
		{query: "body:everything", want: "Markdown guide"},
	} {
		m := ix.Search(test.query)
		if len(m) != 1 || m[0].Title != test.want {
			t.Errorf("Search(%q) = %v, want %q", test.query, searchTitles(m), test.want)
		}
	}
	if m := ix.Search("tag:gui"); len(m) != 0 {
		t.Errorf("tag:gui = %v, want no exact tag match", searchTitles(m))
	}
	if m := ix.Search("title:alpha"); len(m) != 0 {
		t.Errorf("title:alpha = %v, want no title match", searchTitles(m))
	}
	if m := ix.Search("title:install"); containsTitle(m, "Setup guide") {
		t.Errorf("title:install = %v, want no title match for a body word", searchTitles(m))
	}
	if m := ix.Search("alpha gamma"); len(m) != 0 {
		t.Errorf("alpha gamma = %v, want no note holding both", searchTitles(m))
	}
	if m := ix.Search("-draft alpha"); len(m) != 1 || m[0].Title != "Setup guide" {
		t.Errorf("-draft alpha = %v, want only the setup note", searchTitles(m))
	}
}

func TestSearchRegularExpressions(t *testing.T) {
	ix := searchTestIndex()
	for _, test := range []struct {
		query string
		want  string
	}{
		{query: `/stat\w+/`, want: "Draft notes"},
		{query: `/^# Setup/`, want: "Setup guide"},
		{query: `/12 and \d+/`, want: "Regex notes"},
		{query: `tag:/^guide$/`, want: "Markdown guide"},
	} {
		m := ix.Search(test.query)
		if len(m) != 1 || m[0].Title != test.want {
			t.Errorf("Search(%q) = %v, want %q", test.query, searchTitles(m), test.want)
		}
	}
	// A half-written expression is a literal, so the list does not empty
	// while a person is still typing one.
	if m := ix.Search("/unfinished"); len(m) != 0 {
		t.Errorf("unfinished expression = %v, want its literal text", searchTitles(m))
	}
}

func TestSearchEmptyQueryAndStableOrder(t *testing.T) {
	ix := searchTestIndex()
	m := ix.Search("  ")
	if len(m) != len(ix.notes) {
		t.Fatalf("empty query = %d notes, want %d", len(m), len(ix.notes))
	}
	if m[0].Title != "Markdown guide" || m[3].Title != "Regex notes" {
		t.Errorf("empty query order = %v, want the notes newest first", searchTitles(m))
	}
	if m[0].Detail == "" {
		t.Error("empty query did not show each note's snippet")
	}
}

func TestFrontMatterTagsAndBody(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
		body string
	}{
		{
			name: "flow",
			text: "---\ntitle: Guide\ntags: [guide, markdown]\n---\n\nProse.\n",
			want: []string{"guide", "markdown"},
			body: "Prose.\n",
		},
		{
			name: "comma list and quotes",
			text: "---\ntags: guide, \"web dev\", guide\n---\n\nProse.\n",
			want: []string{"guide", "web dev"},
			body: "Prose.\n",
		},
		{
			name: "block list",
			text: "---\nTag:\n  - guide\n  - diagrams\nother: value\n---\n\nProse.\n",
			want: []string{"guide", "diagrams"},
			body: "Prose.\n",
		},
		{
			name: "none",
			text: "# Prose\n",
			want: nil,
			body: "# Prose\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			note := Note{Path: filepath.FromSlash("/notes/a.md"), Title: "Guide", Text: tt.text}
			note.Tags = frontMatterTags(tt.text)
			if len(note.Tags) != len(tt.want) {
				t.Fatalf("tags = %v, want %v", note.Tags, tt.want)
			}
			for i := range tt.want {
				if note.Tags[i] != tt.want[i] {
					t.Errorf("tag %d = %q, want %q", i, note.Tags[i], tt.want[i])
				}
			}
			if got := note.Body(); got != tt.body {
				t.Errorf("body = %q, want %q", got, tt.body)
			}
		})
	}
}

func TestSearchFindsHanziByPinyin(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.md"), []byte("# 笔记指南\n\n这是一篇关于笔记的文章。\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other.md"), []byte("# Other\n\nnothing here.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ix, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"biji", "bj", "biji zhinan", "笔记"} {
		matches := ix.Search(query)
		if len(matches) != 1 || matches[0].Title != "笔记指南" {
			t.Errorf("%q found %d notes, want the Hanzi one", query, len(matches))
		}
	}
	if got := ix.Search("nothing here"); len(got) != 1 || got[0].Title != "Other" {
		t.Errorf("an English search stopped working: %d notes", len(got))
	}
}
