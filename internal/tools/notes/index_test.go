package notes

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeIndexNote(t *testing.T, dir, name, text string, modified time.Time) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReferrers(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	writeIndexNote(t, dir, "a.md", "# A\n\n[To B](note:b.md) and [again](note:b.md#top), [to C](note:c.md), [self](note:a.md), [missing](note:missing.md).\n", at.Add(3*time.Hour))
	writeIndexNote(t, dir, "b.md", "# B\n\n[Reference][a]\n\n[a]: note:a.md\n", at.Add(2*time.Hour))
	writeIndexNote(t, dir, "c.md", "# C\n\n[To B](note:b.md)\n\n```\n[not a link](note:b.md)\n```\n", at.Add(time.Hour))
	writeIndexNote(t, dir, "d.md", "# D\n\nNo links here.\n", at)

	ix, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	refs := ix.Referrers(filepath.Join(dir, "b.md"))
	if len(refs) != 2 || refs[0].Title != "A" || refs[1].Title != "C" {
		t.Fatalf("referrers of B = %v, want A and C, newest first", refs)
	}
	refs = ix.Referrers(filepath.Join(dir, "a.md"))
	if len(refs) != 1 || refs[0].Title != "B" {
		t.Fatalf("referrers of A = %v, want the reference-style link", refs)
	}
	if refs := ix.Referrers(filepath.Join(dir, "c.md")); len(refs) != 1 || refs[0].Title != "A" {
		t.Fatalf("referrers of C = %v, want A", refs)
	}
	if refs := ix.Referrers(filepath.Join(dir, "d.md")); len(refs) != 0 {
		t.Fatalf("referrers of D = %v, want none", refs)
	}
	if refs := ix.Referrers(filepath.Join(dir, "missing.md")); len(refs) != 0 {
		t.Fatalf("referrers of a missing note = %v, want none", refs)
	}
}

func TestReferrersInSubdirectories(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "guides")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	welcome := writeIndexNote(t, dir, "welcome.md", "# Welcome\n\n[Guide](note:guides/start.md)\n", at)
	writeIndexNote(t, sub, "start.md", "# Start\n\n[Branch](note:branch.md)\n", at)
	writeIndexNote(t, dir, "branch.md", "# Branch\n\nNo links.\n", at)

	ix, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	refs := ix.Referrers(filepath.Join(sub, "start.md"))
	if len(refs) != 1 || refs[0].Path != welcome {
		t.Fatalf("referrers of guides/start.md = %v, want welcome", refs)
	}
}

func TestTitleOfSkipsFrontMatterWithoutTitle(t *testing.T) {
	text := "---\ntags: [guide]\n---\n\n# Real title\n\nProse.\n"
	if got := TitleOf(text, filepath.FromSlash("/notes/file.md")); got != "Real title" {
		t.Fatalf("title = %q, want the heading under the front matter", got)
	}
}

func TestNoteLinksDecodeURLPaths(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	source := writeIndexNote(t, dir, "source.md", "# Source\n\n[A note](note:my%20note.md#top)\n", at)
	target := writeIndexNote(t, dir, "my note.md", "# My note\n", at)
	ix, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	refs := ix.Referrers(target)
	if len(refs) != 1 || refs[0].Path != source {
		t.Fatalf("referrers of a URL-encoded note link = %v, want source", refs)
	}
	if got, anchor := ResolveNote(dir, "", "my%20note.md#top"); got != target || anchor != "top" {
		t.Fatalf("resolved = %q, %q; want %q, top", got, anchor, target)
	}
}

func TestEncodedNoteTraversalIsRefused(t *testing.T) {
	dir := t.TempDir()
	for _, target := range []string{"%2e%2e/secret.md", "..%2fsecret.md", "%2e%2e%2fsecret.md"} {
		if path, _ := ResolveNote(dir, "", target); path != "" {
			t.Errorf("ResolveNote(%q) = %q, want a refusal", target, path)
		}
	}
}
