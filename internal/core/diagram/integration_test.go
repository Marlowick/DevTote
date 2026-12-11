package diagram

import (
	"bytes"
	"context"
	"image"
	_ "image/png"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestRealRenderers(t *testing.T) {
	if os.Getenv("DEVTOTE_INTEGRATION") == "" {
		t.Skip("set DEVTOTE_INTEGRATION=1 to run installed renderers")
	}
	t.Run("mermaid", func(t *testing.T) {
		command, err := exec.LookPath("mmdc")
		if err != nil {
			t.Skip("mmdc is not installed")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		data, err := Render(ctx, Mermaid, "flowchart LR\n  A[DevTote] --> B[Works]", command, Style{Background: "white"})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
			t.Fatalf("Mermaid returned %d non-PNG bytes", len(data))
		}
		config, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || config.Width <= 0 || config.Height <= 0 {
			t.Fatalf("invalid rendered PNG: config=%+v err=%v", config, err)
		}
	})
	t.Run("plantuml-sandbox", func(t *testing.T) {
		command, err := exec.LookPath("plantuml")
		if err != nil {
			t.Skip("plantuml is not installed")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		data, err := Render(ctx, PlantUML, "@startuml\nAlice -> Bob: DevTote\n@enduml", command, Style{PlantUSVG: true})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(data, []byte("<svg")) {
			t.Fatalf("PlantUML returned %d non-SVG bytes", len(data))
		}
		for _, tt := range []struct {
			name           string
			theme          string
			rootBackground bool
		}{
			{name: "light", theme: "plain", rootBackground: true},
			{name: "dark", theme: "carbon-gray"},
		} {
			t.Run(tt.name, func(t *testing.T) {
				styled, err := Render(ctx, PlantUML, "@startuml\nAlice -> Bob: DevTote\n@enduml", command, Style{
					Theme: tt.theme, PlantUSVG: true,
				})
				if err != nil {
					t.Fatal(err)
				}
				root := strings.SplitN(string(styled), ">", 2)[0]
				if got := strings.Contains(root, "background:"); got != tt.rootBackground {
					t.Fatalf("root background = %v, want %v: %s", got, tt.rootBackground, root)
				}
			})
		}
		_, err = Render(ctx, PlantUML, "@startuml\n!include /etc/passwd\n@enduml", command, Style{})
		// Some PlantUML versions print the sandbox diagnostic, while others
		// only return their error exit status. Both must reject the include.
		if err == nil {
			t.Fatal("sandboxed local include was not rejected")
		}
	})
}
