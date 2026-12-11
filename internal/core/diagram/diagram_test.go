package diagram

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestDrawRejectsOversizeSourceBeforeStartingRenderer(t *testing.T) {
	old := Commands[Mermaid]
	Commands[Mermaid] = "renderer-must-not-start"
	t.Cleanup(func() { Commands[Mermaid] = old })

	_, err := Draw(context.Background(), Mermaid, strings.Repeat("x", MaxSourceSize+1))
	if err == nil || !strings.Contains(err.Error(), "source exceeds") {
		t.Fatalf("oversize-source error = %v", err)
	}
}

func TestDrawRejectsUnknownLanguage(t *testing.T) {
	_, err := Draw(context.Background(), Language("unknown"), "source")
	if err == nil {
		t.Fatal("unknown language was accepted")
	}
}

func TestRenderPassesPlantUMLStyleToRenderer(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake renderer is a POSIX shell script")
	}
	tests := []struct {
		name  string
		theme string
	}{
		{name: "light", theme: "plain"},
		{name: "dark", theme: "carbon-gray"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			command := filepath.Join(dir, "plantuml")
			script := `#!/bin/sh
printf '%s\n' "$@" > "$0.args"
last=
for last in "$@"; do :; done
printf '%s' '<svg xmlns="http://www.w3.org/2000/svg"></svg>' > "${last%.puml}.svg"
`
			if err := os.WriteFile(command, []byte(script), 0o700); err != nil {
				t.Fatal(err)
			}
			data, err := Render(context.Background(), PlantUML, "@startuml\nAlice -> Bob\n@enduml", command, Style{
				Theme: tt.theme, PlantUSVG: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), "<svg") {
				t.Fatalf("renderer returned %q", data)
			}
			raw, err := os.ReadFile(command + ".args")
			if err != nil {
				t.Fatal(err)
			}
			args := strings.Split(strings.TrimSpace(string(raw)), "\n")
			want := []string{"-DPLANTUML_SECURITY_PROFILE=SANDBOX", "-tsvg", "-charset", "UTF-8", "-theme", tt.theme}
			if len(args) != len(want)+1 || !slices.Equal(args[:len(want)], want) {
				t.Fatalf("PlantUML args = %q, want %q plus input", args, want)
			}
			if filepath.Ext(args[len(args)-1]) != ".puml" {
				t.Fatalf("PlantUML input arg = %q", args[len(args)-1])
			}
		})
	}
}
