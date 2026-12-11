package app

import "testing"

func TestThemeChoicesApply(t *testing.T) {
	a := &App{}
	if got := a.themeChoice(); got != themeLight {
		t.Fatalf("default theme = %q, want light", got)
	}
	if !a.applyTheme(themeDark) {
		t.Fatal("dark theme was rejected")
	}
	if a.opts.FollowSystemTheme || !a.opts.Dark {
		t.Fatalf("dark theme state = follow %v, dark %v", a.opts.FollowSystemTheme, a.opts.Dark)
	}
	a.opts.FollowSystemTheme = true
	if got := a.themeChoice(); got != themeSystem {
		t.Fatalf("system theme choice = %q", got)
	}
	if got := a.themeMenu(); got.Label == "" || len(got.Submenu) != 3 {
		t.Fatalf("theme menu = %+v", got)
	}
	if a.applyTheme("sepia") {
		t.Fatal("an unknown theme was accepted")
	}
}
