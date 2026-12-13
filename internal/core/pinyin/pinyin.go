// Package pinyin reads the readings of the characters a search may type, so
// that a query written in letters finds the words written in hanzi: "biji"
// finds 笔记, "bj" finds it too.
//
// The table is not a complete dictionary. It holds the readings a developer's
// interface uses — the words of the app's menus and tools, and the words a
// note is often titled with — which is what a palette search needs: a
// character the table does not know keeps its literal, and a Chinese word is
// still found by typing it.
package pinyin

import "strings"

// Entry is one character's reading: the hanzi, and its pinyin without tones,
// in lower case. A character with several readings appears once, with the one
// a person would search by.
type Entry struct {
	Hanzi  string
	Pinyin string
}

// entries is the table, one line per character.
var entries = []Entry{
	{"笔", "bi"}, {"记", "ji"}, {"本", "ben"}, {"文", "wen"}, {"档", "dang"},
	{"编", "bian"}, {"辑", "ji"}, {"器", "qi"}, {"工", "gong"}, {"具", "ju"},
	{"件", "jian"}, {"标", "biao"}, {"签", "qian"}, {"页", "ye"}, {"对", "dui"},
	{"比", "bi"}, {"应", "ying"}, {"用", "yong"}, {"新", "xin"}, {"建", "jian"},
	{"打", "da"}, {"开", "kai"}, {"保", "bao"}, {"存", "cun"}, {"另", "ling"},
	{"关", "guan"}, {"闭", "bi"}, {"删", "shan"}, {"除", "chu"}, {"搜", "sou"},
	{"索", "suo"}, {"查", "cha"}, {"找", "zhao"}, {"帮", "bang"}, {"助", "zhu"},
	{"使", "shi"}, {"说", "shuo"}, {"明", "ming"}, {"教", "jiao"}, {"程", "cheng"},
	{"设", "she"}, {"置", "zhi"}, {"主", "zhu"}, {"题", "ti"}, {"语", "yu"},
	{"言", "yan"}, {"字", "zi"}, {"体", "ti"}, {"外", "wai"}, {"观", "guan"},
	{"窗", "chuang"}, {"口", "kou"}, {"全", "quan"}, {"屏", "ping"}, {"命", "ming"},
	{"令", "ling"}, {"面", "mian"}, {"板", "ban"}, {"格", "ge"}, {"式", "shi"},
	{"压", "ya"}, {"缩", "suo"}, {"转", "zhuan"}, {"换", "huan"}, {"时", "shi"},
	{"间", "jian"}, {"正", "zheng"}, {"则", "ze"}, {"匹", "pi"}, {"配", "pei"},
	{"图", "tu"}, {"绘", "hui"}, {"制", "zhi"}, {"渲", "xuan"}, {"染", "ran"},
	{"二", "er"}, {"维", "wei"}, {"码", "ma"}, {"复", "fu"}, {"粘", "zhan"},
	{"贴", "tie"}, {"剪", "jian"}, {"切", "qie"}, {"撤", "che"}, {"销", "xiao"},
	{"重", "chong"}, {"做", "zuo"}, {"选", "xuan"}, {"中", "zhong"}, {"调", "diao"},
	{"试", "shi"}, {"运", "yun"}, {"行", "xing"}, {"停", "ting"}, {"止", "zhi"},
	{"刷", "shua"}, {"载", "zai"}, {"入", "ru"}, {"出", "chu"}, {"导", "dao"},
	{"历", "li"}, {"史", "shi"}, {"预", "yu"}, {"过", "guo"}, {"滤", "lv"},
	{"错", "cuo"}, {"误", "wu"}, {"失", "shi"}, {"败", "bai"}, {"成", "cheng"},
	{"功", "gong"}, {"完", "wan"}, {"已", "yi"}, {"未", "wei"}, {"留", "liu"},
	{"恢", "hui"}, {"录", "lu"}, {"最", "zui"}, {"近", "jin"}, {"为", "wei"},
	{"把", "ba"}, {"所", "suo"}, {"有", "you"}, {"显", "xian"}, {"示", "shi"},
	{"隐", "yin"}, {"藏", "cang"}, {"列", "lie"}, {"软", "ruan"}, {"号", "hao"},
	{"符", "fu"}, {"串", "chuan"}, {"解", "jie"}, {"校", "jiao"}, {"验", "yan"},
	{"通", "tong"}, {"知", "zhi"}, {"项", "xiang"}, {"目", "mu"}, {"空", "kong"},
	{"无", "wu"}, {"取", "qu"}, {"消", "xiao"}, {"确", "que"}, {"定", "ding"},
	{"是", "shi"}, {"否", "fou"}, {"请", "qing"}, {"先", "xian"}, {"后", "hou"},
	{"左", "zuo"}, {"右", "you"}, {"上", "shang"}, {"下", "xia"}, {"内", "nei"},
	{"容", "rong"}, {"单", "dan"}, {"词", "ci"}, {"句", "ju"}, {"段", "duan"},
	{"落", "luo"}, {"首", "shou"}, {"尾", "wei"}, {"替", "ti"}, {"部", "bu"},
	{"分", "fen"}, {"排", "pai"}, {"序", "xu"}, {"去", "qu"}, {"大", "da"},
	{"小", "xiao"}, {"写", "xie"}, {"添", "tian"}, {"加", "jia"}, {"移", "yi"},
	{"改", "gai"}, {"名", "ming"}, {"称", "cheng"}, {"路", "lu"}, {"径", "jing"},
	{"夹", "jia"}, {"位", "wei"}, {"默", "mo"}, {"认", "ren"}, {"自", "zi"},
	{"义", "yi"}, {"系", "xi"}, {"统", "tong"}, {"亮", "liang"}, {"色", "se"},
	{"暗", "an"}, {"浅", "qian"}, {"深", "shen"}, {"退", "tui"}, {"章", "zhang"},
	{"清", "qing"}, {"任", "ren"}, {"务", "wu"}, {"待", "dai"}, {"办", "ban"},
	{"计", "ji"}, {"划", "hua"}, {"日", "ri"}, {"期", "qi"}, {"刻", "ke"},
	{"今", "jin"}, {"天", "tian"}, {"明", "ming"}, {"昨", "zuo"}, {"周", "zhou"},
	{"月", "yue"}, {"年", "nian"}, {"秒", "miao"}, {"点", "dian"}, {"个", "ge"},
	{"共", "gong"}, {"第", "di"}, {"模", "mo"}, {"视", "shi"}, {"预", "yu"},
	{"览", "lan"}, {"分", "fen"}, {"栏", "lan"}, {"跳", "tiao"}, {"步", "bu"},
	{"返", "fan"}, {"回", "hui"}, {"帮", "bang"}, {"注", "zhu"}, {"释", "shi"},
	{"网", "wang"}, {"址", "zhi"}, {"链", "lian"}, {"接", "jie"}, {"请", "qing"},
	{"求", "qiu"}, {"发", "fa"}, {"送", "song"}, {"参", "can"}, {"数", "shu"},
	{"头", "tou"}, {"身", "shen"}, {"态", "tai"}, {"结", "jie"}, {"果", "guo"},
	{"输", "shu"}, {"源", "yuan"}, {"当", "dang"}, {"前", "qian"}, {"区", "qu"},
	{"域", "yu"}, {"获", "huo"}, {"捕", "bu"}, {"符", "fu"}, {"指", "zhi"},
	{"南", "nan"}, {"北", "bei"}, {"东", "dong"}, {"西", "xi"}, {"中", "zhong"},
}

// readingsByHanzi maps one character to its reading, built once.
var readingsByHanzi = build()

func build() map[rune]string {
	out := make(map[rune]string, len(entries))
	for _, e := range entries {
		for _, r := range e.Hanzi {
			if _, seen := out[r]; !seen {
				out[r] = e.Pinyin
			}
		}
	}
	return out
}

// Reading returns r's reading without tones, and whether the table knows r.
func Reading(r rune) (string, bool) {
	p, ok := readingsByHanzi[r]
	return p, ok
}

// Initial returns the first letter of r's reading, and whether the table
// knows r.
func Initial(r rune) (rune, bool) {
	p, ok := readingsByHanzi[r]
	if !ok || p == "" {
		return 0, false
	}
	return rune(p[0]), true
}

// Readings writes the reading of every hanzi in s, leaving letters and spaces
// as they are: 笔记 reads "biji". A character the table does not know is left
// out, so that a mixed string reads as its letters and the readings it has.
func Readings(s string) string {
	var b strings.Builder
	b.Grow(len(s) * 2)
	for _, r := range s {
		if r < 128 {
			b.WriteRune(r)
			continue
		}
		if p, ok := readingsByHanzi[r]; ok {
			b.WriteString(p)
		}
	}
	return b.String()
}

// Initials writes the first letter of every hanzi's reading in s, leaving
// letters and spaces: 笔记 reads "bj".
func Initials(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 128 {
			b.WriteRune(r)
			continue
		}
		if initial, ok := Initial(r); ok {
			b.WriteRune(initial)
		}
	}
	return b.String()
}

// Known reports whether the table knows r's reading.
func Known(r rune) bool {
	_, ok := readingsByHanzi[r]
	return ok
}
