package regexpanel

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/regexmatch"
	"github.com/Marlowick/DevTote/internal/l10n"
)

func TestRunAggregatesAndRemembers(t *testing.T) {
	var s State
	var runs []Entry
	s.SetOnRun(func(e Entry) { runs = append(runs, e) })
	s.Expr = `\bfoo\b`
	s.Flags = regexmatch.Set(regexmatch.IgnoreCase)
	s.Run("foo Foo foo bar")
	if groups, total := len(s.Result().Groups), s.Result().Total; groups != 2 || total != 3 {
		t.Fatalf("result = %d groups, %d matches", groups, total)
	}
	answer := s.Answer()
	if !strings.Contains(answer, "1  Foo") || !strings.Contains(answer, "2  foo") {
		t.Fatalf("answer = %q", answer)
	}
	if len(runs) != 1 || runs[0].Expr != `\bfoo\b` || runs[0].Flags != s.Flags {
		t.Fatalf("runs = %+v", runs)
	}
	if len(s.History()) != 1 {
		t.Fatalf("history = %+v", s.History())
	}

	s.Sort = regexmatch.CountDesc
	s.Run("foo Foo foo bar")
	if !strings.HasPrefix(strings.TrimSpace(s.Answer()), "2  foo") {
		t.Fatalf("count order answer = %q", s.Answer())
	}
	s.Flags = 0
	s.Run("foo Foo foo bar")
	if _, total := len(s.Result().Groups), s.Result().Total; total != 2 {
		t.Fatalf("case-sensitive total = %d, want 2", total)
	}
}

func TestHistoryDedupesAndKeepsTen(t *testing.T) {
	var s State
	s.SetHistory([]Entry{{Expr: "b"}, {Expr: "a"}, {Expr: "b"}})
	if got := s.History(); len(got) != 2 || got[0].Expr != "b" || got[1].Expr != "a" {
		t.Fatalf("history = %+v", got)
	}
	s.Expr = "a"
	s.Run("a")
	if got := s.History(); len(got) != 2 || got[0].Expr != "a" {
		t.Fatalf("moved history = %+v", got)
	}
	s.SetHistory(nil)
	for i := 0; i < 15; i++ {
		s.Expr = "re" + string(rune('a'+i))
		s.Run("")
	}
	if got := len(s.History()); got != 10 {
		t.Fatalf("history length = %d, want 10", got)
	}
}

func TestDefaultsAndFlags(t *testing.T) {
	recipes := DefaultRecipes()
	if len(recipes) < 6 {
		t.Fatalf("recipes = %d", len(recipes))
	}
	for _, r := range recipes {
		if _, err := regexmatch.Compile(r.Expr, r.Flags); err != nil {
			t.Errorf("recipe %q: %v", r.Expr, err)
		}
	}
	if got := regexmatch.Set(regexmatch.IgnoreCase | regexmatch.DotAll).String(); got != "is" {
		t.Fatalf("flags = %q", got)
	}
}

func TestSortArrowsReorderTheResult(t *testing.T) {
	var s State
	s.Expr = `\w+`
	s.Run("a a b c")
	if s.Answer() == "" || s.Result().Groups[0].Count != 2 {
		t.Fatalf("initial = %+v", s.Result().Groups)
	}
	s.setSort(regexmatch.CountAsc)
	if s.Result().Groups[0].Text != "b" || s.Result().Groups[2].Text != "a" {
		t.Fatalf("count asc = %+v", s.Result().Groups)
	}
	s.setSort(regexmatch.TextDesc)
	if s.Result().Groups[0].Text != "c" {
		t.Fatalf("text desc = %+v", s.Result().Groups)
	}
	s.setSort(regexmatch.CountDesc)
	if s.Result().Groups[0].Text != "a" || s.Result().Groups[0].Count != 2 {
		t.Fatalf("count desc = %+v", s.Result().Groups)
	}
}

func TestAnswerKeepsCompleteRawMatches(t *testing.T) {
	long := strings.Repeat("中文😀", 200) + "\n\t\\quoted\\tail"
	doc := `"` + long + `"` + " " + `"second"`
	var s State
	s.Expr = `"[^"]*"`
	s.Sort = regexmatch.TextDesc
	s.Run(doc)
	if len(s.Result().Groups) != 2 {
		t.Fatalf("groups = %+v, want 2", s.Result().Groups)
	}
	answer := s.Answer()
	wantFirst := `"` + long + `"`
	if !strings.Contains(answer, wantFirst) {
		t.Fatalf("answer lost or escaped the full match: %q", answer)
	}
	if strings.Contains(answer, "…") || !strings.Contains(answer, `\quoted\`) {
		t.Fatalf("answer was truncated or escaped: %q", answer)
	}
	if !strings.Contains(answer, `"second"`) {
		t.Fatalf("answer missing second match: %q", answer)
	}
}

func TestDisplayTextIsRuneSafePreview(t *testing.T) {
	raw := strings.Repeat("中文😀", maxPreviewRunes)
	preview := displayText(raw)
	if !utf8.ValidString(preview) {
		t.Fatal("preview split a UTF-8 encoding")
	}
	if strings.ContainsRune(preview, '\uFFFD') {
		t.Fatal("preview contains a replacement character")
	}
	if got := utf8.RuneCountInString(preview); got != maxPreviewRunes+1 {
		t.Fatalf("preview runes = %d, want %d plus ellipsis", got, maxPreviewRunes)
	}
	if !strings.HasSuffix(preview, "…") {
		t.Fatalf("long preview = %q, want ellipsis", preview[len(preview)-10:])
	}
	if got := displayText("a\tb\nc\\d"); got != `a\tb\nc\\d` {
		t.Fatalf("display escaping = %q", got)
	}
}

func TestRegexPanelCopiesFullMatchAndShowsDetail(t *testing.T) {
	long := strings.Repeat("长文本", 120) + "\n\t\\tail"
	doc := `"` + long + `"` + " " + `"second"`
	var s State
	s.Expr = `"[^"]*"`
	s.Sort = regexmatch.TextDesc
	var actionsText string
	s.SetResultActions(func(c *ui.Context, key, text string, replace func() bool) {
		actionsText = text
	})
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		s.View(c, doc)
	}, 900, 600)
	tester.Frame()
	if actionsText != s.Answer() || !strings.Contains(actionsText, `"`+long+`"`) {
		t.Fatalf("result actions text = %q, want complete answer", actionsText)
	}
	findButton := func(label string, index int) (ui.AccessInfo, bool) {
		seen := 0
		for _, info := range tester.AccessAll() {
			if info.Role == ui.RoleButton && info.Name == label {
				if seen == index {
					return info, true
				}
				seen++
			}
		}
		return ui.AccessInfo{}, false
	}
	copyButton, ok := findButton(l10n.T("regex.copyMatchHint"), 0)
	if !ok {
		t.Fatal("no copy button for the first match")
	}
	tester.ClickAt(copyButton.Bounds.X+copyButton.Bounds.W/2, copyButton.Bounds.Y+copyButton.Bounds.H/2)
	tester.Frame()
	if got := tester.Clipboard(); got != `"`+long+`"` {
		t.Fatalf("copied match = %q, want complete raw match", got)
	}

	viewButton, ok := findButton(l10n.T("regex.viewMatchHint"), 0)
	if !ok {
		t.Fatal("no view button for the first match")
	}
	tester.ClickAt(viewButton.Bounds.X+viewButton.Bounds.W/2, viewButton.Bounds.Y+viewButton.Bounds.H/2)
	tester.Frame()
	if !tester.HasText(l10n.T("regex.detail.title")) || !tester.HasText(long) {
		t.Fatalf("detail dialog does not show the complete match: %q", tester.Texts())
	}
	if err := tester.Click(l10n.T("regex.detail.copy")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if got := tester.Clipboard(); got != `"`+long+`"` {
		t.Fatalf("detail copy = %q, want complete raw match", got)
	}
}
