package workspace

import "github.com/egoist/mygo/ui"

// Status is a tab that describes itself in the window's status bar: what it
// is set to, and what the person is doing in it.
//
// The bar asks the tab shown for one every frame, so a tab answers cheaply:
// what it already holds, never work of its own.
type Status interface {
	// StatusItems returns what to show beside the tab, from the left: a
	// label of the bar's own, or a choice it offers to change.
	StatusItems() []StatusItem
}

// StatusKind says what a StatusItem is.
type StatusKind int

const (
	// StatusText is a label: a line and column, a size, a state.
	StatusText StatusKind = iota
	// StatusAction is something to do, shown at the end of the bar: format
	// the text, preview it.
	StatusAction
	// StatusChoice is a set of values of which one is chosen, as the
	// editor's mode, shown at the start of the bar.
	StatusChoice
)

// StatusItem is one thing the status bar shows for a tab.
type StatusItem struct {
	// ID is the stable widget identity. Label is display copy and may change
	// with the locale; ID must not.
	ID   string
	Kind StatusKind
	// Label names it: "Ln 3, Col 12" for a text, "Format" for an action.
	Label string
	// Glyph is what an action shows in place of its label when it has one,
	// as "{}" for formatting JSON. Icon takes its place when both are set:
	// a drawing says more than a pair of characters set in the bar's font.
	Glyph string
	// Icon is the drawing of an action, shown in place of its glyph or its
	// label.
	Icon *ui.SVG
	// Detail says what an action does, as its tooltip.
	Detail string
	// Disabled leaves an action visible but unusable, as formatting text
	// that is not JSON.
	Disabled bool
	// Active marks the action as on, as a preview showing.
	Active bool

	// Options and Chosen are a choice's values, and the one chosen.
	Options []string
	Chosen  int
	// Choose runs when the person chooses another value, with its index.
	// Every option calls it, the chosen one included, so a tab that also
	// shows the choice reads the index it is given.
	Choose func(index int)
	// Run is what an action does.
	Run func()
}
