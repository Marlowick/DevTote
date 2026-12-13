package icons

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestEveryDrawingParses(t *testing.T) {
	names := []string{
		"search", "chevron-down", "sort-up", "sort-down",
		"format", "minify", "preview", "split", "edit", "trash", "link",
	}
	for _, name := range names {
		svg := icon(name)
		if svg == nil {
			t.Errorf("%s parsed as nil", name)
		}
	}
}

func TestDrawingsAreEmbeddedAndCurrentColor(t *testing.T) {
	for _, name := range []string{"search", "format", "preview", "trash", "link"} {
		data, err := drawings.ReadFile("assets/" + name + ".svg")
		if err != nil {
			t.Fatal(err)
		}
		if !containsAll(string(data), "currentColor", `viewBox="0 0 24 24"`, `stroke-linecap="round"`) {
			t.Errorf("%s is not a round, currentColor drawing on the shared canvas", name)
		}
	}
}

func containsAll(s string, parts ...string) bool {
	for _, part := range parts {
		if !strings.Contains(s, part) {
			return false
		}
	}
	return true
}

func TestTabMarksParse(t *testing.T) {
	for name, svg := range map[string]*ui.SVG{
		"file-code":     FileCode,
		"file-data":     FileData,
		"file-markdown": FileMarkdown,
		"file-text":     FileText,
		"file-calc":     FileCalc,
		"file-diff":     FileDiff,
		"notebook":      Notebook,
		"tool":          Tool,
		"time":          Time,
		"settings":      Settings,
	} {
		if svg == nil {
			t.Errorf("%s parsed as nil", name)
		}
	}
}
