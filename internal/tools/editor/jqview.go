package editor

import (
	uieditor "github.com/egoist/mygo/ui/editor"

	"github.com/Marlowick/DevTote/internal/tools/editor/jq"
)

// ToggleJQ shows the jq panel beside the JSON, or hides it.
func (t *Tab) ToggleJQ() { t.togglePanel(panelJQ) }

// JQOpen reports whether the jq panel shows.
func (t *Tab) JQOpen() bool { return t.panel == panelJQ }

// SetReload gives the tab the way to ask its window for a frame, which a
// panel's run uses to show its answer.
func (t *Tab) SetReload(fn func(func())) { t.reload = fn }

// advanceJQ starts a filter asked for, once per frame: the loader shows in
// the frame that asked, so that a filter over a large document is not a
// window that stopped.
func (t *Tab) advanceJQ() {
	if t.panel != panelJQ || !t.jq.Pending() {
		return
	}
	t.jq.ClearPending()
	t.jq.RunContext(t.lifetime, t.panelText(), t.dispatch)
}

// OpenFind opens the editor's find bar, on the text that was selected or
// the word at the caret, as Cmd+F does: the menu's Find calls it.
//
// The bar is opened by the editor's own command, not by State.Find: only
// the command takes the focus into the query field, which is what Cmd+F
// must do — a bar that opens with the caret still in the text is a bar the
// user types past.
func (t *Tab) OpenFind() {
	if t.state == nil {
		return
	}
	if !t.state.Run(uieditor.Find) {
		t.state.Find("")
	}
}

// OpenReplace opens the editor's find bar with its replacement field, where
// replacing is done.
func (t *Tab) OpenReplace() {
	if t.state == nil {
		return
	}
	if !t.state.Run(uieditor.FindReplace) {
		t.OpenFind()
	}
}

// SetJQRecipes gives the panel the filters a person keeps at hand, as the
// app read them from its settings.
func (t *Tab) SetJQRecipes(recipes []jq.Recipe) { t.jq.SetRecipes(recipes) }

// SetJQHistory gives the panel the filters run before, as the app read them
// from its settings.
func (t *Tab) SetJQHistory(filters []string) { t.jq.SetHistory(filters) }

// SetJQOnRun gives the panel what to tell each filter run, which the app
// keeps so that it is there the next time.
func (t *Tab) SetJQOnRun(fn func(filter string)) { t.jq.SetOnRun(fn) }

// SetJQFilter puts a filter in the panel's box, for tests and for a command
// that fills it.
func (t *Tab) SetJQFilter(filter string) { t.jq.Filter = filter }

// JQHistory returns the filters run before, for tests.
func (t *Tab) JQHistory() []string { return t.jq.History() }

// JQHelpShown reports whether the panel's tutorial shows, for tests.
func (t *Tab) JQHelpShown() bool { return t.jq.HelpShown() }

// JQAnswer returns what the panel shows, for tests.
func (t *Tab) JQAnswer() string { return t.jq.Answer() }
