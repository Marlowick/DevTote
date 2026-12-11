package regexpanel

import (
	"strings"
	"testing"

	"github.com/Marlowick/DevTote/internal/core/regexmatch"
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
