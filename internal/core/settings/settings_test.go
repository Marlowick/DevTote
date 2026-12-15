package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestOpenReportsSettingsErrors(t *testing.T) {
	t.Run("missing file is a fresh start", func(t *testing.T) {
		store := Open(filepath.Join(t.TempDir(), "missing.json"))
		if store.Err() != nil {
			t.Fatalf("missing settings error = %v", store.Err())
		}
	})
	t.Run("malformed JSON names the file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "settings.json")
		if err := os.WriteFile(path, []byte(`{"theme":`), 0o600); err != nil {
			t.Fatal(err)
		}
		store := Open(path)
		if store.Err() == nil || !strings.Contains(store.Err().Error(), path) {
			t.Fatalf("malformed settings error = %v, want the path", store.Err())
		}
	})
	t.Run("read failure names the file", func(t *testing.T) {
		path := t.TempDir()
		store := Open(path)
		if store.Err() == nil || !strings.Contains(store.Err().Error(), path) {
			t.Fatalf("unreadable settings error = %v, want the path", store.Err())
		}
	})
}

func TestReloadKeepsOldSettingsUntilTheFileIsFixed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := Open(path)
	store.SetTheme("dark")
	if err := os.WriteFile(path, []byte(`{"theme":`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := store.Reload(); err == nil {
		t.Fatal("reloading malformed settings succeeded")
	}
	if got := store.Data().Theme; got != "dark" {
		t.Errorf("theme after failed reload = %q, want dark", got)
	}
	if store.Err() == nil {
		t.Error("the reload failure was not retained for display")
	}

	if err := os.WriteFile(path, []byte(`{"theme":"light"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := store.Reload()
	if err != nil {
		t.Fatalf("reloading repaired settings: %v", err)
	}
	if data.Theme != "light" || store.Data().Theme != "light" {
		t.Errorf("repaired theme = %q, stored theme = %q", data.Theme, store.Data().Theme)
	}
	if store.Err() != nil {
		t.Errorf("successful reload left an error: %v", store.Err())
	}
}

func TestHistoriesAreSeparateAndPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := Open(path)
	for i := 0; i < MaxRecent+3; i++ {
		store.RememberFilter("jq-" + string(rune('a'+i)))
		store.RememberRegexFilter(RegexFilter{Expr: "re-" + string(rune('a'+i)), Flags: "i"})
	}
	store.RememberFilter("jq-b") // moved to the front, not repeated
	store.RememberRegexFilter(RegexFilter{Expr: "re-b", Flags: "i"})
	data := store.Data()
	if len(data.JQFilters) != MaxRecent || data.JQFilters[0] != "jq-b" {
		t.Fatalf("jq history = %v", data.JQFilters)
	}
	if len(data.RegexFilters) != MaxRecent || data.RegexFilters[0].Expr != "re-b" {
		t.Fatalf("regex history = %v", data.RegexFilters)
	}
	for _, f := range data.RegexFilters {
		if f.Expr == "jq-b" {
			t.Fatal("the regex history holds a jq filter")
		}
	}
	for _, f := range data.JQFilters {
		if f == "re-b" {
			t.Fatal("the jq history holds a regex")
		}
	}

	reopened := Open(path)
	again := reopened.Data()
	if len(again.JQFilters) != MaxRecent || again.JQFilters[0] != "jq-b" {
		t.Fatalf("reopened jq history = %v", again.JQFilters)
	}
	if len(again.RegexFilters) != MaxRecent || again.RegexFilters[0].Expr != "re-b" {
		t.Fatalf("reopened regex history = %v", again.RegexFilters)
	}
}

func TestRegexRecipesRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := Open(path)
	store.SetRegexRecipes([]RegexRecipe{{Expr: `\d+`, Flags: "i", Says: "Numbers"}})
	reopened := Open(path)
	recipes := reopened.Data().RegexRecipes
	if len(recipes) != 1 || recipes[0].Expr != `\d+` || recipes[0].Flags != "i" || recipes[0].Says != "Numbers" {
		t.Fatalf("recipes = %+v", recipes)
	}
}

func TestThemeRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := Open(path)
	store.SetTheme("dark")
	if got := store.Data().Theme; got != "dark" {
		t.Fatalf("stored theme = %q", got)
	}
	reopened := Open(path)
	if got := reopened.Data().Theme; got != "dark" {
		t.Fatalf("reopened theme = %q", got)
	}
}

func TestFontRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := Open(path)
	store.SetFont("Inter")
	if got := store.Data().Font; got != "Inter" {
		t.Fatalf("stored font = %q", got)
	}
	reopened := Open(path)
	if got := reopened.Data().Font; got != "Inter" {
		t.Fatalf("reopened font = %q", got)
	}
}

func TestClearRecentFilesKeepsEveryOtherSetting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := Open(path)
	store.SetTheme("dark")
	store.SetNotesDir("/notes")
	store.RememberFile("/tmp/a.txt")
	store.RememberFile("/tmp/b.txt")
	before := store.Data()
	if len(before.Files) != 2 {
		t.Fatalf("files = %v, want the two opened", before.Files)
	}

	store.ClearRecentFiles()
	after := store.Data()
	if len(after.Files) != 0 {
		t.Errorf("files = %v, want the list cleared", after.Files)
	}
	// Everything else is what it was, in memory and on disk: the item that
	// clears a list of names clears nothing else.
	before.Files = nil
	if !reflect.DeepEqual(before, after) {
		t.Errorf("clearing the recent files changed other settings:\nbefore %+v\nafter  %+v", before, after)
	}
	reread := Open(path).Data()
	reread.Files = nil
	if !reflect.DeepEqual(before, reread) {
		t.Errorf("the file kept something else:\nwant %+v\ngot  %+v", before, reread)
	}
}

func TestAFailedWriteIsReported(t *testing.T) {
	// A directory where the file goes: the settings can be changed in
	// memory, and every write fails. The change stays, so a later attempt
	// has something to write, and the failure is what the caller reports.
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	store := Open(path)
	if err := store.SetTheme("dark"); err == nil {
		t.Fatal("a write that could not happen reported success")
	}
	if got := store.Data().Theme; got != "dark" {
		t.Errorf("theme = %q, want the change kept in memory", got)
	}
}

func TestCommandPathsSetAndClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := Open(path)
	if err := store.SetCommand("qr", "/opt/homebrew/bin/qrencode"); err != nil {
		t.Fatal(err)
	}
	reopened := Open(path)
	if got := reopened.Data().Commands["qr"]; got != "/opt/homebrew/bin/qrencode" {
		t.Fatalf("commands = %v", reopened.Data().Commands)
	}
	if err := reopened.ClearCommand("qr"); err != nil {
		t.Fatal(err)
	}
	if got := reopened.Data().Commands; got != nil {
		t.Fatalf("commands after clear = %v, want nil", got)
	}
}
