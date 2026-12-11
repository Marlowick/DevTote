package settings

import (
	"path/filepath"
	"testing"
)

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
