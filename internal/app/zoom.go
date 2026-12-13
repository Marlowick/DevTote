package app

// The zoom the window takes, in steps a person reads: a scale of sizes, as a
// browser offers, rather than a percentage that drifts.
var zoomSteps = []float32{0.5, 0.67, 0.8, 0.9, 1, 1.1, 1.25, 1.5, 1.75, 2, 2.5, 3}

// zoom returns the zoom in use, 1 for the content's own size.
func (a *App) zoom() float32 {
	if a.zoomLevel <= 0 {
		return 1
	}
	return a.zoomLevel
}

// zoomBy moves the zoom one step of zoomSteps: -1 narrows, 1 enlarges. It
// stops at either end rather than wrapping, as an editor does.
func (a *App) zoomBy(direction int) {
	current := a.zoom()
	at := 0
	for i, step := range zoomSteps {
		if step <= current+0.001 {
			at = i
		}
	}
	next := at + direction
	switch {
	case next < 0:
		next = 0
	case next >= len(zoomSteps):
		next = len(zoomSteps) - 1
	}
	a.setZoom(zoomSteps[next])
}

// setZoom draws the window at size, and asks for a frame: the zoom sizes
// every element, so the page is built again.
func (a *App) setZoom(size float32) {
	if size == a.zoom() {
		return
	}
	a.zoomLevel = size
	if a.win != nil {
		a.win.Update(func() {})
	}
}

// resetZoom puts the window back at its own size, the size a document is
// read at unless a person asked for another.
func (a *App) resetZoom() { a.setZoom(1) }
