package app

import (
	"path/filepath"
	"testing"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/l10n"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
)

func TestStartupRestoresJQAndRegexHistoriesSeparately(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	tab, err := factories["plain"](1)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.ws.Add(tab); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	editor := tab.(*editorTool.Tab)

	path := filepath.Join(t.TempDir(), "settings.json")
	store := settings.Open(path)
	store.RememberFilter(".items[]")
	store.RememberFilter(".name")
	store.RememberRegexFilter(settings.RegexFilter{Expr: `\d+`, Flags: "i"})
	store.RememberRegexFilter(settings.RegexFilter{Expr: `foo`, Flags: ""})

	a.store = settings.Open(path)
	a.applySettings()

	if got := editor.JQHistory(); len(got) != 2 || got[0] != ".name" || got[1] != ".items[]" {
		t.Fatalf("jq history = %v", got)
	}
	regex := editor.RegexHistory()
	if len(regex) != 2 || regex[0].Expr != "foo" || regex[1].Expr != `\d+` || !regex[1].Flags.Has(1) {
		t.Fatalf("regex history = %+v", regex)
	}
}

func TestIdlePresetCopyIsGone(t *testing.T) {
	for _, key := range []string{"jq.empty.title", "jq.empty.body", "jq.try", "regex.try"} {
		if got := l10nText(key); got != key {
			t.Errorf("%s still has copy %q", key, got)
		}
	}
}

// l10nText resolves a key, or returns it when the catalog lacks one.
func l10nText(key string) string { return l10n.T(key) }
