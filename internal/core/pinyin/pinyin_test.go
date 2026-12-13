package pinyin

import "testing"

func TestReadingsAndInitials(t *testing.T) {
	for _, test := range []struct{ hanzi, readings, initials string }{
		{"笔记", "biji", "bj"},
		{"编辑器", "bianjiqi", "bjq"},
		{"工具", "gongju", "gj"},
		{"对比", "duibi", "db"},
	} {
		if got := Readings(test.hanzi); got != test.readings {
			t.Errorf("Readings(%q) = %q, want %q", test.hanzi, got, test.readings)
		}
		if got := Initials(test.hanzi); got != test.initials {
			t.Errorf("Initials(%q) = %q, want %q", test.hanzi, got, test.initials)
		}
	}
}

func TestReadingsLeaveLettersAlone(t *testing.T) {
	if got := Readings("jt 笔记"); got != "jt biji" {
		t.Errorf("Readings = %q", got)
	}
	if got := Readings("jq"); got != "jq" {
		t.Errorf("Readings = %q", got)
	}
}

func TestUnknownCharactersAreLeftOut(t *testing.T) {
	if _, ok := Reading('鑫'); ok {
		t.Error("a character outside the table has a reading")
	}
	if got := Readings("鑫"); got != "" {
		t.Errorf("Readings of an unknown character = %q", got)
	}
	if Known('笔') != true {
		t.Error("笔 is not known")
	}
}
