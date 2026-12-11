package diagramblock

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/diagram"
)

func pngOf(t *testing.T, w, h int) ui.ImageSource {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{A: 0xff})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	src, err := ui.DecodeBitmap(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return src
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func TestDisplaySizeShowsMermaidAtItsLogicalSizeAndCapsBoth(t *testing.T) {
	if w, h := displaySize(diagram.Mermaid, pngOf(t, 400, 200)); w != 200 || h != 100 {
		t.Fatalf("small mermaid = %vx%v, want 200x100", w, h)
	}
	if w, h := displaySize(diagram.Mermaid, pngOf(t, 2000, 1600)); abs(w-525) > 0.01 || abs(h-420) > 0.01 {
		t.Fatalf("large mermaid = %vx%v, want 525x420", w, h)
	}
	if w, h := displaySize(diagram.PlantUML, pngOf(t, 1000, 200)); abs(w-720) > 0.01 || abs(h-144) > 0.01 {
		t.Fatalf("wide plantuml = %vx%v, want 720x144", w, h)
	}
}
