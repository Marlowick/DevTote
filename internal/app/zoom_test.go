package app

import "testing"

func TestZoomStepsStopAtEitherEnd(t *testing.T) {
	a := &App{}
	if got := a.zoom(); got != 1 {
		t.Fatalf("zoom = %v, want 1 to start", got)
	}
	a.zoomBy(-1)
	if a.zoom() >= 1 {
		t.Errorf("zooming out = %v, want less than 1", a.zoom())
	}
	for range 20 {
		a.zoomBy(-1)
	}
	if got := a.zoom(); got != zoomSteps[0] {
		t.Errorf("zoom out stopped at %v, want %v", got, zoomSteps[0])
	}
	for range 20 {
		a.zoomBy(1)
	}
	if got := a.zoom(); got != zoomSteps[len(zoomSteps)-1] {
		t.Errorf("zoom in stopped at %v, want %v", got, zoomSteps[len(zoomSteps)-1])
	}
	a.resetZoom()
	if got := a.zoom(); got != 1 {
		t.Errorf("reset = %v, want 1", got)
	}
}
