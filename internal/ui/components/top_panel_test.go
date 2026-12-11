package components

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTopPanelSitsAtTheTop(t *testing.T) {
	open := true
	tt := ui.NewTesterWith(func(c *ui.Context) {
		TopPanel(c, &open, 0, func(panel ui.Element) {
			ui.Text(c, "Quick pick").Label("Quick pick")
		})
	}, 700, 500, ui.TesterOptions{})
	tt.Frame()
	r, ok := tt.Find("Quick pick")
	if !ok {
		t.Fatal("the panel's text is not in the frame")
	}
	if y := r.Y; y < 0 || y > 40 {
		t.Errorf("TopPanel text top = %v, want it at the window's top", y)
	}
}
