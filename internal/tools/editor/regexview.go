package editor

import (
	"github.com/Marlowick/DevTote/internal/tools/editor/regexpanel"
)

// SetRegexRecipes gives the regex panel the patterns a person keeps at
// hand, as the app read them from its settings.
func (t *Tab) SetRegexRecipes(recipes []regexpanel.Recipe) { t.regex.SetRecipes(recipes) }

// SetRegexHistory gives the regex panel the patterns run before.
func (t *Tab) SetRegexHistory(entries []regexpanel.Entry) { t.regex.SetHistory(entries) }

// SetRegexOnRun is told each explicit regex run, which the app keeps.
func (t *Tab) SetRegexOnRun(fn func(regexpanel.Entry)) { t.regex.SetOnRun(fn) }

// SetRegexExpr fills the pattern box, for tests and commands.
func (t *Tab) SetRegexExpr(expr string) { t.regex.Expr = expr }

// RegexHistory returns the patterns run before, for tests.
func (t *Tab) RegexHistory() []regexpanel.Entry { return t.regex.History() }

// RegexHelpShown reports whether the syntax guide shows, for tests.
func (t *Tab) RegexHelpShown() bool { return t.regex.HelpShown() }

// RegexAnswer returns the aggregated matches, for tests.
func (t *Tab) RegexAnswer() string { return t.regex.Answer() }

// RegexResult returns the last result, for tests.
func (t *Tab) RegexResult() (groups int, total int) {
	r := t.regex.Result()
	return len(r.Groups), r.Total
}
