package imagepanel

import "testing"

func TestFitRequestsLayoutInsteadOfResettingZoom(t *testing.T) {
	var state State
	state.SetZoom(2)
	state.Fit()
	if got := state.Zoom(); got != 2 {
		t.Fatalf("Fit immediately changed zoom to %v", got)
	}
	if !state.fitting() {
		t.Fatal("Fit did not request fit-to-pane layout")
	}
	state.fitTo(800, 600, 400, 600)
	if got := state.Zoom(); got != 0.5 {
		t.Fatalf("fitted zoom = %v, want 0.5", got)
	}
	if state.fitting() {
		t.Fatal("completed fit still requests another layout")
	}
}

func TestFitNeverEnlargesAndRejectsUnknownSizes(t *testing.T) {
	var state State
	state.SetZoom(2)
	state.fitTo(100, 100, 400, 400)
	if got := state.Zoom(); got != 1 {
		t.Fatalf("small picture was enlarged to %v", got)
	}
	state.SetZoom(3)
	state.fitTo(0, 100, 400, 400)
	if got := state.Zoom(); got != 3 {
		t.Fatalf("unknown image dimensions changed zoom to %v", got)
	}
}
