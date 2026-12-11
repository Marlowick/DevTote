package regexmatch

import (
	"errors"
	"testing"
)

func TestFindAggregatesAndOrders(t *testing.T) {
	text := "foo Foo foo\nbar foo\nbaz"
	result := Find(text, `\bfoo\b`, Set(IgnoreCase), TextAsc)
	if result.Err != nil {
		t.Fatal(result.Err)
	}
	if result.Total != 4 {
		t.Fatalf("total = %d, want 4", result.Total)
	}
	if len(result.Groups) != 2 {
		t.Fatalf("groups = %+v, want foo and Foo", result.Groups)
	}
	if result.Groups[0].Text != "Foo" || result.Groups[0].Count != 1 || result.Groups[1].Text != "foo" || result.Groups[1].Count != 3 {
		t.Fatalf("text order = %+v", result.Groups)
	}
	result = Find(text, `\bfoo\b`, Set(IgnoreCase), CountDesc)
	if result.Groups[0].Text != "foo" || result.Groups[0].Count != 3 {
		t.Fatalf("count order = %+v", result.Groups)
	}
}

func TestFindFlags(t *testing.T) {
	for _, test := range []struct {
		name, pattern, text string
		flags               Set
		want                int
	}{
		{name: "case", pattern: "foo", text: "FOO foo", flags: Set(IgnoreCase), want: 2},
		{name: "multiline", pattern: "^foo", text: "x\nfoo\nfoo", flags: Set(Multiline), want: 2},
		{name: "dotall", pattern: "a.b", text: "a\nb a\rb", flags: Set(DotAll), want: 2},
		{name: "ungreedy", pattern: "<.*>", text: "<a><b>", flags: Set(Ungreedy), want: 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := Find(test.text, test.pattern, test.flags, TextAsc)
			if r.Err != nil || r.Total != test.want {
				t.Fatalf("Find = %+v, want %d matches", r, test.want)
			}
		})
	}
}

func TestFindErrors(t *testing.T) {
	if r := Find("x", "", 0, TextAsc); !errors.Is(r.Err, ErrEmpty) {
		t.Fatalf("empty pattern error = %v, want ErrEmpty", r.Err)
	}
	if r := Find("x", "(", 0, TextAsc); r.Err == nil {
		t.Fatal("invalid pattern did not report an error")
	}
}

func TestSortGroupsAndFlags(t *testing.T) {
	groups := []Group{{Text: "b", Count: 1}, {Text: "a", Count: 3}, {Text: "c", Count: 3}}
	for _, test := range []struct {
		order Sort
		want  []string
	}{
		{TextAsc, []string{"a", "b", "c"}},
		{TextDesc, []string{"c", "b", "a"}},
		{CountDesc, []string{"a", "c", "b"}},
		{CountAsc, []string{"b", "a", "c"}},
	} {
		got := SortGroups(groups, test.order)
		for i := range test.want {
			if got[i].Text != test.want[i] {
				t.Fatalf("order %v = %+v, want %v", test.order, got, test.want)
			}
		}
	}
	if got := Set(IgnoreCase | Multiline).String(); got != "im" {
		t.Fatalf("flags = %q, want im", got)
	}
	if got := ParseFlags("imsU"); got != Set(IgnoreCase|Multiline|DotAll|Ungreedy) {
		t.Fatalf("parsed flags = %v", got)
	}
}
