package editor

import (
	"strings"

	uieditor "github.com/egoist/mygo/ui/editor"
)

// calcLanguage highlights a sheet of expressions: numbers, the functions
// and constants the sheet knows, the names it defines or uses, and the
// operators between them. A line that does not read as an expression is
// not coloured apart, so prose stays prose.
var calcLanguage = &uieditor.Language{
	Name:           "Calc",
	Extensions:     []string{".calc"},
	LineComment:    "#",
	Brackets:       []uieditor.BracketPair{{Open: "(", Close: ")"}},
	AutoClose:      []uieditor.BracketPair{{Open: "(", Close: ")"}},
	TabSize:        2,
	Tokenizer:      uieditor.TokenizerFunc(tokenizeCalc),
	WordChars:      "_",
	IncreaseIndent: nil,
}

// calcFunctions and calcConstants are the names the highlighter colours
// apart. They are the sheet's own, listed here so that the two stay in one
// place: a name added to the evaluator is added here.
var calcFunctions = map[string]bool{
	"abs": true, "sqrt": true, "round": true, "floor": true, "ceil": true,
	"min": true, "max": true, "pow": true, "mod": true, "log": true,
	"ln": true, "exp": true, "sin": true, "cos": true, "tan": true,
	"sum": true, "datetime": true, "timestamp": true,
}

var calcConstants = map[string]bool{
	"pi": true, "e": true, "tau": true,
}

// tokenizeCalc highlights one line of a sheet.
func tokenizeCalc(line string, state uint64, tokens []uieditor.Token) ([]uieditor.Token, uint64) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return tokens, 0
	}
	if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
		return append(tokens, uieditor.Token{End: len(line), Kind: uieditor.TokenComment}), 0
	}

	i := 0
	// A name at the start of a line, followed by "=", is being defined.
	defining := false
	if j := strings.IndexByte(trimmed, '='); j > 0 && !strings.HasPrefix(trimmed[j:], "==") {
		name := strings.TrimSpace(trimmed[:j])
		if isWord(name) {
			defining = true
		}
	}

	for i < len(line) {
		c := line[i]
		switch {
		case c == ' ' || c == '\t':
			i++
		case c >= '0' && c <= '9' || (c == '.' && i+1 < len(line) && line[i+1] >= '0' && line[i+1] <= '9'):
			for i < len(line) && (line[i] >= '0' && line[i] <= '9' || line[i] == '.') {
				i++
			}
			tokens = append(tokens, uieditor.Token{End: i, Kind: uieditor.TokenNumber})
		case isWordStart(c):
			start := i
			for i < len(line) && isWordPart(line[i]) {
				i++
			}
			word := line[start:i]
			kind := uieditor.TokenProperty
			switch {
			case calcFunctions[word]:
				kind = uieditor.TokenFunction
			case calcConstants[word]:
				kind = uieditor.TokenConstant
			case defining && start == strings.Index(line, word):
				kind = uieditor.TokenVariable
			}
			tokens = append(tokens, uieditor.Token{End: i, Kind: kind})
		case strings.IndexByte("+-*/^%=", c) >= 0:
			i++
			tokens = append(tokens, uieditor.Token{End: i, Kind: uieditor.TokenOperator})
		case c == '(' || c == ')' || c == ',':
			i++
			tokens = append(tokens, uieditor.Token{End: i, Kind: uieditor.TokenPunctuation})
		default:
			i++
			tokens = append(tokens, uieditor.Token{End: i, Kind: uieditor.TokenText})
		}
	}
	return tokens, 0
}

// isWord reports whether s is one word of letters, digits and _.
func isWord(s string) bool {
	if s == "" || !isWordStart(s[0]) {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isWordPart(s[i]) {
			return false
		}
	}
	return true
}

func isWordStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
}

func isWordPart(c byte) bool {
	return isWordStart(c) || c >= '0' && c <= '9'
}
