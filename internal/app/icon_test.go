package app

import (
	"bytes"
	"image"
	_ "image/png"
	"testing"
)

func TestAppIconIsAnEmbeddedPNG(t *testing.T) {
	img, format, err := image.DecodeConfig(bytes.NewReader(appIconPNG))
	if err != nil || format != "png" {
		t.Fatalf("app icon: format=%q, err=%v", format, err)
	}
	if img.Width != img.Height || img.Width < 512 {
		t.Fatalf("app icon = %dx%d, want a square of at least 512", img.Width, img.Height)
	}
}
