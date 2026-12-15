// Package jq is the editor's jq panel: a filter over the document being
// edited, run by the jq the computer has installed.
//
// The panel sits beside the editor rather than in a tab of its own: a filter
// is read against the document it filters, and the two are looked at
// together.
package jq

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	uieditor "github.com/egoist/mygo/ui/editor"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/core/shell"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/components"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
)

// Mode is how jq writes its answer.
type Mode int

const (
	// Pretty writes the answer indented, as jq does by default: what a
	// person reads.
	Pretty Mode = iota
	// Compact writes it on one line each: what a document sent over a wire
	// looks like.
	Compact
	// Raw writes strings without their quotes, as jq's -r does.
	Raw
)

// Modes returns the modes the panel offers, in the order its menu lists
// them.
func Modes() []Mode { return []Mode{Pretty, Compact, Raw} }

// String names a mode as a person reads it.
func (m Mode) String() string { return modeLabel(m) }

// modeLabel localizes the display without changing the mode's stable value.
func modeLabel(m Mode) string {
	switch m {
	case Compact:
		return l10n.T("jq.mode.compact")
	case Raw:
		return l10n.T("jq.mode.raw")
	default:
		return l10n.T("jq.mode.pretty")
	}
}

// ModeAt returns the mode at index i of that list.
func ModeAt(i int) Mode {
	list := Modes()
	if i < 0 || i >= len(list) {
		return Pretty
	}
	return list[i]
}

// args returns the flags that make jq write its answer the mode's way.
func (m Mode) args() []string {
	switch m {
	case Compact:
		return []string{"-c"}
	case Raw:
		return []string{"-r"}
	default:
		return nil
	}
}

// Recipe is a filter worth knowing, which the panel offers when nothing has
// been run yet: the ones a person reaches for first.
type Recipe struct {
	// Filter is what to run.
	Filter string
	// Says is what it does, in a line.
	Says string
}

// DefaultRecipes returns the built-in filters in the current language.
// User-provided recipes from settings are displayed verbatim instead.
func DefaultRecipes() []Recipe {
	return []Recipe{
		{Filter: ".", Says: l10n.T("jq.recipe.document")},
		{Filter: ".foo.bar", Says: l10n.T("jq.recipe.field")},
		{Filter: ".[0]", Says: l10n.T("jq.recipe.element")},
		{Filter: ".[] | .name", Says: l10n.T("jq.recipe.eachField")},
		{Filter: "keys", Says: l10n.T("jq.recipe.keys")},
		{Filter: "select(.n > 1)", Says: l10n.T("jq.recipe.select")},
		{Filter: "sort_by(.name)", Says: l10n.T("jq.recipe.sort")},
		{Filter: "[.[] | .n] | add", Says: l10n.T("jq.recipe.sum")},
	}
}

// State is the panel's state, kept by the editor across frames.
type State struct {
	// Filter is what is typed in the expression box.
	Filter string
	// Mode is how the answer is written.
	Mode Mode
	// modeName is the mode as its menu shows it.
	modeName string
	// Help says whether the tutorial shows; presetsOpen and historyOpen
	// say which of the two lists of filters shows under the query.
	Help        bool
	presetsOpen bool
	historyOpen bool
	// menuSel is the row selected by the keyboard in whichever toolbar
	// menu is open.
	menuSel    int
	menuScroll ui.ScrollState
	// history is what has been run, newest first, with no repeat: the
	// filters this document has been read through, which a person comes
	// back to and changes by a character.
	history []string
	// onRun is told each filter run, which the app keeps across runs.
	onRun func(filter string)
	// recipes are the filters kept at hand, which the app sets from its
	// settings: the panel offers the ones DefaultRecipes names until it
	// does.
	recipes []Recipe
	// recipeName is the preset as its menu shows it.
	recipeName string

	// result is what jq last wrote, and err what went wrong running it.
	result shell.Result
	err    error
	// ran is the filter the answer came from, which is empty before the
	// first run.
	ran string
	// running is the run in flight, and runningSince when it started.
	running      bool
	runningSince time.Time
	// pending asks for a run on the next frame, and done reports that one
	// finished, which the editor reads to ask for a frame.
	pending bool

	// cancel stops the run in flight, as closing the panel does.
	cancel context.CancelFunc
	// output is the read-only editor of the answer, kept across frames.
	output *uieditor.State
	// resultActions builds the row that copies or saves the answer.
	resultActions func(*ui.Context, string, string, func() bool)
	// took is how long the last run took, in words.
	took string
}

// SetResultActions gives the panel the editor's row of result actions.
func (s *State) SetResultActions(fn func(*ui.Context, string, string, func() bool)) {
	s.resultActions = fn
}

// SetRecipes gives the panel the filters a person keeps at hand, from the
// app's settings: they replace the ones offered by default.
func (s *State) SetRecipes(recipes []Recipe) {
	s.recipes = append([]Recipe(nil), recipes...)
	s.recipeName = ""
}

// recipesList returns the filters the panel offers: the person's own, or
// the defaults when none were set.
func (s *State) recipesList() []Recipe {
	if len(s.recipes) > 0 {
		return s.recipes
	}
	return DefaultRecipes()
}

// History returns the filters run, newest first.
func (s *State) History() []string { return s.history }

// SetHistory puts filters in the history, as the app does as it starts with
// what it remembered.
func (s *State) SetHistory(filters []string) {
	s.history = nil
	// The settings hold the newest first; remember puts each at the
	// front, so feed it from the oldest to keep that order.
	for i := len(filters) - 1; i >= 0; i-- {
		s.remember(filters[i])
	}
}

// OnRun, when set, is told each filter run, which the app keeps so that it
// is there the next time.
func (s *State) SetOnRun(fn func(filter string)) { s.onRun = fn }

// remember adds a filter to the history, newest first and once only: a
// filter run twice is one entry, moved to the front.
func (s *State) remember(filter string) {
	filter = strings.TrimSpace(filter)
	if filter == "" {
		return
	}
	out := make([]string, 0, len(s.history)+1)
	out = append(out, filter)
	for _, f := range s.history {
		if f != filter {
			out = append(out, f)
		}
	}
	// The list is what a person reads, so it stops where reading stops.
	if len(out) > maxHistory {
		out = out[:maxHistory]
	}
	s.history = out
}

// maxHistory is how many filters the history keeps: as many as the app
// remembers for the files it opened.
const maxHistory = settings.MaxRecent

// Request asks for the filter to run again, as the Run button does.
func (s *State) Request() { s.pending = true }

// Pending reports whether a run was asked for and not yet started, which
// the editor reads to start it in the frame after the one that asked.
func (s *State) Pending() bool { return s.pending }

// ClearPending takes the request, so that one run is started per press.
func (s *State) ClearPending() { s.pending = false }

// Run runs with a background context. UI owners should use RunContext.
func (s *State) Run(document string, done func(func())) {
	s.RunContext(context.Background(), document, done)
}

// RunContext runs the filter on a goroutine and hands the result to done.
func (s *State) RunContext(parent context.Context, document string, done func(func())) {
	filter := strings.TrimSpace(s.Filter)
	if filter == "" || s.running {
		return
	}
	if s.cancel != nil {
		s.cancel()
	}
	ctx, cancel := context.WithCancel(parent)
	s.cancel = cancel
	s.running = true
	s.runningSince = time.Now()
	s.ran = filter
	s.remember(filter)
	if s.onRun != nil {
		s.onRun(filter)
	}
	args := append(s.Mode.args(), filter)

	go func() {
		res, err := shell.Run(ctx, shell.Command{
			Name:  "jq",
			Args:  args,
			Stdin: document,
		})
		done(func() {
			s.running = false
			s.err = err
			s.result = res
			if err == nil && res.OK() {
				s.output = nil // made afresh from the answer
				s.took = res.Took.Round(time.Millisecond).String()
			} else {
				s.took = ""
			}
		})
	}()
}

// Answer returns what the panel shows: jq's output, or what went wrong.
func (s *State) Answer() string {
	if s.output == nil {
		return ""
	}
	return s.output.Buffer.String()
}

// HelpShown reports whether the tutorial shows, for tests.
func (s *State) HelpShown() bool { return s.Help }

// Ran returns the filter of the last run, for tests.
func (s *State) Ran() string { return s.ran }

// Running reports whether a run is in flight, for tests.
func (s *State) Running() bool { return s.running }

// Stop cancels the run in flight, as closing the tab does.
func (s *State) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
}

// View builds the panel: the tools, the filter and how it runs, and the
// answer, in the same shape as the regex panel.
func (s *State) View(c *ui.Context, done func(func())) {
	theme := c.Theme()
	// The panel's own room, from the shared parts: a tool that padded
	// itself would sit off the next one.
	components.PanelFixed(c, "jq", func() {
		s.viewToolbar(c, theme)
		s.viewQuery(c, theme)
		s.viewAnswer(c, theme)
	})
	s.viewHelp(c, theme)
}

// viewToolbar builds the row above the query: the filters kept at hand, the
// history, the tutorial, and what the last run was and took.
func (s *State) viewToolbar(c *ui.Context, theme *ui.Theme) {
	components.Toolbar(c, "tools", func() {
		s.viewPresets(c, theme)
		s.viewHistoryMenu(c, theme)
		help := ui.Button(c.Key("help"), "?").Height(28)
		help.Label(l10n.T("jq.helpHint"))
		if help.Clicked() {
			s.Help = !s.Help
		}
		if s.Help {
			help.Background(theme.Surface)
		}

		ui.Box(c).Grow(1)
		if summary := s.summaryText(); summary != "" {
			ui.Text(c, summary).Font("SF Mono, Menlo, Consolas, monospace").
				FontSize(11).TextColor(theme.TextMuted).SingleLine().
				MaxWidth(260).Tooltip(s.ran)
		}
	})
}

// summaryText names the last run in the toolbar, empty while there is none
// or while it runs.
func (s *State) summaryText() string {
	if s.ran == "" || s.running {
		return ""
	}
	if s.took == "" {
		return s.ran
	}
	return s.ran + " · " + s.took
}

// viewQuery builds the filter across the panel, then its compact action
// row: the filter takes the whole width, and the output mode and Run sit
// under its right edge.
func (s *State) viewQuery(c *ui.Context, theme *ui.Theme) {
	ui.Column(c.Key("query")).Shrink(0).FillWidth().Padding(0, 0, 8, 0).
		Gap(6).Children(func() {
		// The box wraps what is typed at the panel's width without putting
		// a line break in the filter, and is as high as the lines that
		// makes: a filter is one expression however long it reads.
		expr := ui.TextAreaBase(c.Key("filter"), &s.Filter)
		expr.Lines(1, 6)
		box := expr.Padding(5, 8).Radius(uitheme.FieldRadius(theme)).
			Background(uitheme.Field(theme)).Border(1, uitheme.FieldBorder(theme)).
			FillWidth()
		if expr.Focused() {
			box.Border(1, theme.Accent)
		}
		expr.Font("SF Mono, Menlo, Consolas, monospace").FontSize(12)
		expr.Label(l10n.T("jq.filter"))
		expr.Placeholder(".items[] | .name")
		expr.AutoFocus()

		ui.Row(c.Key("query-actions")).FillWidth().Gap(8).
			AlignItems(ui.Center).Children(func() {
			ui.Box(c).Grow(1)

			s.modeName = modeLabel(s.Mode)
			labels := make([]string, 0, len(Modes()))
			for _, m := range Modes() {
				labels = append(labels, modeLabel(m))
			}
			ui.Select(c.Key("mode"), &s.modeName, labels).Width(104).
				Radius(uitheme.RadiusSmall).Height(28).Label(l10n.T("jq.output")).Tooltip(l10n.T("jq.output"))
			for i := range Modes() {
				if labels[i] == s.modeName && ModeAt(i) != s.Mode {
					s.Mode = ModeAt(i)
					s.Request()
				}
			}

			run := ui.PrimaryButton(c.Key("run"), l10n.T("command.run.title")).Height(28)
			run.Label(l10n.T("jq.runHint")).Disabled(s.running)
			if run.Clicked() {
				s.Request()
			}
		})
	})
}

// viewHistory builds the history popover anchored under its button, so
// that opening it does not push the query or answer down.
func (s *State) viewHistory(c *ui.Context, theme *ui.Theme, anchor ui.Element) {
	if !s.historyOpen {
		return
	}
	choose := func(i int) {
		if i < 0 || i >= len(s.history) {
			return
		}
		s.Filter = s.history[i]
		s.historyOpen = false
		s.Request()
	}
	ui.PopoverBase(c, anchor, &s.historyOpen, func(panel ui.Element) {
		s.menuPanel(c, theme, panel, "history", func() {
			for i, filter := range s.history {
				mark := itoa(i + 1)
				if filter == s.Filter {
					mark = "●"
				}
				row := components.MenuItem(c, theme, "history-"+itoa(i), mark, filter, "")
				if i == s.menuSel {
					row.Background(uitheme.SecondaryContainer(theme))
				}
				if row.Hovered() {
					components.Hover(row, theme)
				}
				if row.Clicked() {
					choose(i)
				}
			}
		})
		s.menuKeys(panel, len(s.history), choose)
	})
}

// viewPresets builds the menu of the filters a person keeps at hand: the
// presets, each with what it does, chosen to be put in the box and run.
//
// It is a menu of the same shape as the history beside it: both are lists of
// filters to pick from, and a button that opens the list is what a person
// learns once.
func (s *State) viewPresets(c *ui.Context, theme *ui.Theme) {
	recipes := s.recipesList()
	if len(recipes) == 0 {
		return
	}
	button := ui.Button(c.Key("presets-button"), l10n.T("jq.presets")).Height(28)
	button.Label(l10n.T("jq.presetsHint")).Disabled(len(recipes) == 0)
	if button.Clicked() {
		if !s.presetsOpen {
			s.menuSel = 0
			s.menuScroll.Y = 0
		}
		s.presetsOpen = !s.presetsOpen
		s.historyOpen = false
	}
	if s.presetsOpen {
		button.Background(theme.Surface)
	}
	s.viewPresetList(c, theme, button)
}

// viewPresetList builds the preset popover anchored under its button, with
// one filter and its explanation per row.
func (s *State) viewPresetList(c *ui.Context, theme *ui.Theme, anchor ui.Element) {
	if !s.presetsOpen {
		return
	}
	recipes := s.recipesList()
	choose := func(i int) {
		if i < 0 || i >= len(recipes) {
			return
		}
		s.Filter = recipes[i].Filter
		s.presetsOpen = false
		s.Request()
	}
	ui.PopoverBase(c, anchor, &s.presetsOpen, func(panel ui.Element) {
		s.menuPanel(c, theme, panel, "presets", func() {
			for i, r := range recipes {
				mark := itoa(i + 1)
				if r.Filter == s.Filter {
					mark = "●"
				}
				row := components.MenuItem(c, theme, "preset-"+itoa(i), mark, r.Filter, r.Says)
				if i == s.menuSel {
					row.Background(uitheme.SecondaryContainer(theme))
				}
				if row.Hovered() {
					components.Hover(row, theme)
				}
				if row.Clicked() {
					choose(i)
				}
			}
		})
		s.menuKeys(panel, len(recipes), choose)
	})
}

// menuPanel gives a toolbar popover its GitHub surface and width.
func (s *State) menuPanel(c *ui.Context, theme *ui.Theme, panel ui.Element, key string, body func()) {
	panel.Width(460).MaxWidthPercent(92).Padding(6).
		Radius(uitheme.RadiusSmall).Background(uitheme.SurfaceHigh(theme)).
		Border(1, uitheme.CardBorder(theme)).
		Shadow(0, 8, 24, 0, uitheme.CardShadowLift(theme))
	panel.Children(func() {
		ui.Scroll(c.Key(key + "-scroll")).TrackScroll(&s.menuScroll).MaxHeight(380).
			MinHeight(0).Shrink(1).Children(func() {
			ui.Column(c.Key(key + "-menu")).FillWidth().Gap(1).Children(body)
		})
	})
}

// menuKeys moves the menu's keyboard choice and runs it on Enter. The
// PopoverBase owns Escape and the focus scope.
func (s *State) menuKeys(panel ui.Element, count int, choose func(int)) {
	if count == 0 {
		return
	}
	moved := false
	switch {
	case panel.OverlayShortcut(0, ui.KeyDown):
		s.menuSel = min(s.menuSel+1, count-1)
		moved = true
	case panel.OverlayShortcut(0, ui.KeyUp):
		s.menuSel = max(s.menuSel-1, 0)
		moved = true
	case panel.OverlayShortcut(0, ui.KeyPageDown):
		s.menuSel = min(s.menuSel+8, count-1)
		moved = true
	case panel.OverlayShortcut(0, ui.KeyPageUp):
		s.menuSel = max(s.menuSel-8, 0)
		moved = true
	case panel.OverlayShortcut(0, ui.KeyHome):
		s.menuSel = 0
		moved = true
	case panel.OverlayShortcut(0, ui.KeyEnd):
		s.menuSel = count - 1
		moved = true
	case panel.OverlayShortcut(0, ui.KeyEnter):
		choose(s.menuSel)
	}
	if moved {
		s.ensureMenuVisible()
	}
}

// ensureMenuVisible keeps the chosen row inside a capped menu.
func (s *State) ensureMenuVisible() {
	const row, view = float32(48), float32(360)
	top := float32(s.menuSel) * row
	if s.menuScroll.Y > top {
		s.menuScroll.Y = top
	}
	if s.menuScroll.Y+view < top+row {
		s.menuScroll.Y = top + row - view
	}
}

// viewHistoryMenu builds the button that opens the filters run before: the
// same shape as the presets beside it.
func (s *State) viewHistoryMenu(c *ui.Context, theme *ui.Theme) {
	button := ui.Button(c.Key("history-button"), l10n.T("jq.history")).Height(28)
	button.Label(l10n.T("jq.historyHint")).Disabled(len(s.history) == 0)
	if button.Clicked() {
		if !s.historyOpen {
			s.menuSel = 0
			s.menuScroll.Y = 0
		}
		s.historyOpen = !s.historyOpen
		s.presetsOpen = false
	}
	if s.historyOpen {
		button.Background(theme.Surface)
	}
	s.viewHistory(c, theme, button)
}

// viewAnswer builds the answer, or what it is doing while jq runs.
func (s *State) viewAnswer(c *ui.Context, theme *ui.Theme) {
	ui.Column(c.Key("answer")).Fill().Children(func() {
		switch {
		case s.running:
			ui.Column(c.Key("loading")).Grow(1).Center().Gap(8).Children(func() {
				ui.Spinner(c.Key("spinner")).Label(l10n.T("jq.running"))
				ui.Text(c, l10n.T("jq.running")).FontSize(11).TextColor(theme.TextMuted)
			})
			return
		case s.ran == "":
			// Nothing run yet: the panel is quiet. The presets are still
			// in the menu above, but no list of them fills the answer.
			return
		}

		text, isError := s.answer()
		var lang *uieditor.Language
		if !isError {
			lang = uieditor.LanguageFor("answer.json")
		}
		if s.output == nil || s.output.Buffer.String() != text {
			s.output = s.jsonEditor(text, lang)
		}
		if s.output.Theme == nil || s.output.Theme.Background != theme.Background {
			s.output.Theme = uitheme.CodeTheme(theme)
		}
		// jq's own complaint, which names the line of the filter that it
		// could not read, is text rather than JSON; it keeps the editor's
		// face without the highlighting.
		s.output.Buffer.SetLanguage(lang)
		ui.Column(c.Key("answer-view")).Fill().Children(func() {
			if s.resultActions != nil && text != "" {
				s.resultActions(c, "jq-actions", text, nil)
			}
			uieditor.View(c.Key("out"), s.output).Fill()
		})
	})
}

// answer returns what to show: jq's output, or what went wrong.
func (s *State) answer() (text string, isError bool) {
	// A failed jq has its explanation on stderr; the exec error is only
	// "exit status N" and would hide the line of the filter to fix.
	if !s.result.OK() {
		return s.result.Error(), true
	}
	if s.err != nil {
		return s.err.Error(), true
	}
	if strings.TrimSpace(s.result.Stdout) == "" {
		return "null", false
	}
	return s.result.Stdout, false
}

// jsonEditor returns the read-only editor of the answer.
func (s *State) jsonEditor(text string, lang *uieditor.Language) *uieditor.State {
	st := &uieditor.State{
		Buffer:       uieditor.NewBuffer(text),
		SoftWrap:     true,
		ReadOnly:     true,
		LineNumbers:  uieditor.LineNumbersOn,
		NoActiveLine: true,
		CursorShape:  uieditor.CursorNone,
		Label:        l10n.T("jq.answer"),
	}
	st.Buffer.SetLanguage(lang)
	return st
}

// viewHelp builds the tutorial, over the window, while Help is set.
func (s *State) viewHelp(c *ui.Context, theme *ui.Theme) {
	if !s.Help {
		return
	}
	open := true
	ui.DialogBase(c.Key("jq-help"), &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .40)).Padding(16)
		_, winH := c.Size()
		panel.Width(680).MaxWidthPercent(92).MaxHeight(winH-80).
			Padding(24).Gap(16).Radius(uitheme.RadiusExtraLarge).
			Background(uitheme.SurfaceHigh(theme)).Border(1, uitheme.CardBorder(theme)).
			Shadow(0, 8, 24, 0, uitheme.CardShadowLift(theme)).
			Label(l10n.T("jq.help.title"))
		panel.Children(func() {
			components.DialogTitle(c, theme, l10n.T("jq.help.title"),
				l10n.T("jq.help.intro"))
			ui.Scroll(c.Key("help-scroll")).Grow(1).FillWidth().Children(func() {
				ui.Column(c.Key("help-body")).FillWidth().Gap(10).Children(func() {
					for _, section := range help {
						title := l10n.T("jq.help." + section.ID + ".title")
						body := l10n.T("jq.help." + section.ID + ".body")
						components.Section(c, theme, "help-"+section.ID, title, func() {
							ui.Text(c, body).FontSize(uitheme.TextSmall).TextColor(theme.TextMuted)
							// The example is set apart by its face and its
							// color, which is the room a code block would
							// add to without the editor one brings.
							ui.Column(c.Key("ex-"+section.ID)).FillWidth().Shrink(0).
								Padding(8, 12).Radius(uitheme.RadiusSmall).
								Background(theme.Surface).Children(func() {
								ui.Text(c, section.Example).FontSize(uitheme.TextSmall).
									Font("monospace").TextColor(theme.Accent)
							})
						})
					}
				})
			})
			components.DialogActions(c, func() {
				if ui.Button(c.Key("help-close"), l10n.T("action.close")).Clicked() {
					s.Help = false
				}
			})
		})
	})
	if !open {
		s.Help = false
	}
}

// section is one part of the tutorial.
type section struct {
	ID      string
	Example string
}

// help is the tutorial: the parts of jq a person needs to start, each with
// what it does and one example.
var help = []section{
	{ID: "field", Example: `.user.name`},
	{ID: "array", Example: `.[] | .id`},
	{ID: "pipes", Example: `.items[] | .name`},
	{ID: "choosing", Example: `.[] | select(.n > 10) | .id`},
	{ID: "shaping", Example: `[.[] | {id, name: .title}]`},
	{ID: "aggregation", Example: `.[] | .n | add`},
	{ID: "types", Example: `.[] | type`},
	{ID: "errors", Example: `.foo | .bar`},
}

// itoa writes i in decimal.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte('0' + i%10)
		i /= 10
	}
	return string(b[p:])
}
