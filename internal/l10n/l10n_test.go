package l10n

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCatalogParityAndMessages(t *testing.T) {
	read := func(name string) map[string]string {
		data, err := files.ReadFile("locales/" + name)
		if err != nil {
			t.Fatal(err)
		}
		var messages map[string]string
		if err := json.Unmarshal(data, &messages); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return messages
	}
	en, zh := read("en.json"), read("zh-Hans.json")
	if len(en) != len(zh) {
		t.Fatalf("catalog sizes differ: en=%d zh=%d", len(en), len(zh))
	}
	for key, message := range en {
		if strings.HasPrefix(key, "@@") {
			continue
		}
		if _, ok := zh[key]; !ok {
			t.Errorf("Chinese catalog is missing %q", key)
			continue
		}
		for _, locale := range []string{"en", "zh-Hans"} {
			if strings.HasPrefix(key, "sample.") || strings.HasPrefix(key, "notes.sample.") {
				text := RawIn(locale, key)
				if text == "" || text == key {
					t.Errorf("%s %q did not resolve its literal message", locale, key)
				}
				continue
			}
			args := map[string]any{
				"tool": "Editor", "error": "example", "name": "example",
				"panel": "URL", "folder": "Notes", "format": "JSON",
				"input": "input", "side": "A", "tab": "Tab", "time": "1 minute",
				"language": "Mermaid", "size": "1 MB", "current": 1, "total": 2,
				"line": 2, "column": 3, "count": 2, "number": 2,
				"date": "2025-01-02", "title": "Note", "mode": "JSON", "notes": "A, B", "distinct": 2, "shown": 1,
				"mod": "Cmd", "program": "jq", "target": "note.md",
			}
			if got := Catalog.Format(locale, key, args); got == key || got == "" {
				t.Errorf("%s %q did not resolve its message %q", locale, key, message)
			}
		}
	}
	for key := range zh {
		if _, ok := en[key]; !ok {
			t.Errorf("English catalog is missing %q", key)
		}
	}
}

func TestCommandAliasesAreBilingual(t *testing.T) {
	aliases := Search("command.openFile.search")
	for _, want := range []string{"open", "打开", "file", "文件"} {
		if !strings.Contains(aliases, want) {
			t.Errorf("aliases %q do not contain %q", aliases, want)
		}
	}
}

func TestToolCommandInterpolation(t *testing.T) {
	if got := Catalog.Format("en", "command.newTool", map[string]any{"tool": "Editor"}); got != "New Editor" {
		t.Fatalf("English tool command = %q", got)
	}
	if got := Catalog.Format("zh-Hans", "command.newTool", map[string]any{"tool": "编辑器"}); got != "新建编辑器" {
		t.Fatalf("Chinese tool command = %q", got)
	}
}
