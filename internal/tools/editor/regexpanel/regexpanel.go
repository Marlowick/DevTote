// Package regexpanel is the editor's regular expression panel: a pattern
// and its flags over the document being edited, and the distinct matches
// it finds, counted and ordered.
//
// The panel sits beside the editor rather than in a tab of its own: a
// pattern is read against the text it searches, and the two are looked at
// together.
package regexpanel

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/regexmatch"
	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/components"
	"github.com/Marlowick/DevTote/internal/ui/icons"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
)

// Entry is a pattern run before, with the flags it ran with.
type Entry struct {
	Expr  string
	Flags regexmatch.Set
}

// Recipe is a pattern worth knowing, with its flags and what it finds.
type Recipe struct {
	Expr  string
	Flags regexmatch.Set
	Says  string
}

// DefaultRecipes returns the built-in patterns in the current language.
func DefaultRecipes() []Recipe {
	return []Recipe{
		{Expr: `\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`, Says: l10n.T("regex.recipe.email")},
		{Expr: `https?://\S+`, Says: l10n.T("regex.recipe.url")},
		{Expr: `\b\d{4}-\d{2}-\d{2}\b`, Says: l10n.T("regex.recipe.date")},
		{Expr: `\b\d+(?:\.\d+)?\b`, Says: l10n.T("regex.recipe.number")},
		{Expr: `\b[A-Z][A-Za-z]*\b`, Says: l10n.T("regex.recipe.acronym")},
		{Expr: `TODO|FIXME`, Flags: regexmatch.Set(regexmatch.IgnoreCase), Says: l10n.T("regex.recipe.todo")},
		{Expr: `"[^"\n]*"`, Says: l10n.T("regex.recipe.quoted")},
		{Expr: `#[0-9A-Fa-f]{3,8}\b`, Says: l10n.T("regex.recipe.color")},
	}
}

// State is the panel's state, kept by the editor across frames.
type State struct {
	// Expr is the pattern as typed.
	Expr string
	// Flags are the Go regular expression flags turned on.
	Flags regexmatch.Set
	// Sort is how the aggregated results are ordered.
	Sort regexmatch.Sort
	// Help says whether the syntax guide shows; presetsOpen and historyOpen
	// say which list of patterns shows under the row.
	Help        bool
	presetsOpen bool
	historyOpen bool
	// menuSel is the row selected by the keyboard in whichever toolbar
	// menu is open.
	menuSel    int
	menuScroll ui.ScrollState

	// history is what has been run, newest first, with no repeat.
	history []Entry
	// onRun is told each pattern run explicitly, which the app keeps.
	onRun func(Entry)
	// recipes are the patterns kept at hand, from the app's settings.
	recipes []Recipe

	// result is the last match, ranExpr what it came from, answer the
	// complete result text exposed to copy/save actions.
	result  regexmatch.Result
	answer  string
	ranExpr string
	// docAt, exprAt and flagsAt are what result was computed from, so a
	// frame that changed nothing does not search again.
	docAt, exprAt string
	flagsAt       regexmatch.Set
	haveResult    bool

	// resultActions builds the row that copies or saves the whole answer.
	resultActions func(*ui.Context, string, string, func() bool)
	// copiedKey names the control just copied from, for brief feedback.
	copiedKey string
	// detailOpen shows the complete text of detailText in a dialog.
	detailOpen  bool
	detailText  string
	detailCount int
}

// SetRecipes gives the panel the patterns a person keeps at hand, from the
// app's settings: they replace the ones offered by default.
func (s *State) SetRecipes(recipes []Recipe) {
	s.recipes = append([]Recipe(nil), recipes...)
}

// recipesList returns the patterns the panel offers.
func (s *State) recipesList() []Recipe {
	if len(s.recipes) > 0 {
		return s.recipes
	}
	return DefaultRecipes()
}

// History returns the patterns run, newest first.
func (s *State) History() []Entry { return append([]Entry(nil), s.history...) }

// SetHistory puts patterns in the history, as the app does at startup.
func (s *State) SetHistory(entries []Entry) {
	s.history = nil
	// The settings hold the newest first; remember puts each at the front,
	// so feed it from the oldest to keep that order.
	for i := len(entries) - 1; i >= 0; i-- {
		s.remember(entries[i])
	}
}

// SetOnRun is told each explicit run, which the app keeps.
func (s *State) SetOnRun(fn func(Entry)) { s.onRun = fn }

// SetResultActions gives the panel the editor's row of result actions:
// copy the whole result, and save it to a file.
func (s *State) SetResultActions(fn func(*ui.Context, string, string, func() bool)) {
	s.resultActions = fn
}

// remember puts entry at the front of the history, once.
func (s *State) remember(entry Entry) {
	entry.Expr = strings.TrimSpace(entry.Expr)
	if entry.Expr == "" {
		return
	}
	out := make([]Entry, 0, len(s.history)+1)
	out = append(out, entry)
	for _, old := range s.history {
		if old.Expr != entry.Expr || old.Flags != entry.Flags {
			out = append(out, old)
		}
	}
	if len(out) > settings.MaxRecent {
		out = out[:settings.MaxRecent]
	}
	s.history = out
}

// Result returns the last match, for tests.
func (s *State) Result() regexmatch.Result { return s.result }

// Answer returns the complete results as the panel writes them, with no
// display truncation or escaping.
func (s *State) Answer() string {
	if s.result.Err != nil {
		return ""
	}
	return s.answer
}

// HelpShown reports whether the syntax guide shows, for tests.
func (s *State) HelpShown() bool { return s.Help }

// Run computes the pattern explicitly and remembers it.
func (s *State) Run(document string) { s.run(document, true) }

// run searches document, and remembers the pattern when asked.
func (s *State) run(document string, remember bool) {
	s.result = regexmatch.Find(document, s.Expr, s.Flags, s.Sort)
	s.ranExpr = strings.TrimSpace(s.Expr)
	s.docAt, s.exprAt, s.flagsAt = document, s.Expr, s.Flags
	s.haveResult = s.ranExpr != ""
	s.copiedKey = ""
	if s.result.Err != nil {
		s.answer = ""
	} else {
		s.answer = s.answerText()
	}
	if remember && s.ranExpr != "" {
		entry := Entry{Expr: s.ranExpr, Flags: s.Flags}
		s.remember(entry)
		if s.onRun != nil {
			s.onRun(entry)
		}
	}
}

// View builds the panel: the tools, the query, and the table of matches.
func (s *State) View(c *ui.Context, document string) {
	theme := c.Theme()
	// A pattern and its flags are cheap to apply: the table follows what
	// is typed, while only an explicit Run is remembered.
	if document != s.docAt || s.Expr != s.exprAt || s.Flags != s.flagsAt {
		s.run(document, false)
	}
	components.PanelFixed(c, "regex", func() {
		s.viewToolbar(c, theme, document)
		s.viewQuery(c, theme, document)
		s.viewAnswer(c, theme)
	})
	s.viewHelp(c, theme)
	s.viewDetail(c, theme)
}

// viewToolbar builds the row above the query: the saved patterns, the
// history, the syntax guide, and the result count.
func (s *State) viewToolbar(c *ui.Context, theme *ui.Theme, document string) {
	components.Toolbar(c, "tools", func() {
		s.viewPresets(c, theme, document)
		s.viewHistoryMenu(c, theme, document)
		help := ui.Button(c.Key("help"), "?").Height(28)
		help.Label(l10n.T("regex.helpHint"))
		if help.Clicked() {
			s.Help = !s.Help
		}
		if s.Help {
			help.Background(theme.Surface)
		}
		ui.Box(c).Grow(1)
		if summary := s.summaryText(); summary != "" {
			ui.Text(c, summary).FontSize(11).TextColor(theme.TextMuted)
		}
	})
}

// viewQuery builds the query bar: the pattern, the flags, and Run, as a
// search bar with its filters beside it.
func (s *State) viewQuery(c *ui.Context, theme *ui.Theme, document string) {
	ui.Row(c.Key("query")).Shrink(0).FillWidth().Padding(0, 0, 8, 0).
		Gap(8).AlignItems(ui.Center).Children(func() {
		expr := ui.TextAreaBase(c.Key("pattern"), &s.Expr)
		expr.Lines(1, 4)
		box := expr.Padding(5, 8).Radius(uitheme.FieldRadius(theme)).
			Background(uitheme.Field(theme)).Border(1, uitheme.FieldBorder(theme)).
			Grow(1).MinWidth(0)
		if expr.Focused() {
			box.Border(1, theme.Accent)
		}
		expr.Font("SF Mono, Menlo, Consolas, monospace").FontSize(12)
		expr.Label(l10n.T("regex.pattern"))
		expr.Placeholder(`\b\w+@\w+\.\w+\b`)
		expr.AutoFocus()

		ui.Text(c, l10n.T("regex.flags")).FontSize(11).TextColor(theme.TextMuted)
		flags := ui.Row(c.Key("flags")).Shrink(0).Padding(2).Gap(2).
			Radius(uitheme.RadiusSmall).Background(theme.Surface)
		// Flags read as a compact segmented control, not pills.
		flags.Children(func() {
			for _, f := range regexmatch.Flags() {
				name := strings.ToLower(f.Letter())
				flag := ui.Box(c.Key("flag-"+f.Letter())).Size(24, 22).Center().Radius(uitheme.RadiusSmall).
					Focusable().Role(ui.RoleButton).
					Label(l10n.T("regex.flag." + name + ".hint")).
					Tooltip(l10n.T("regex.flag." + name))
				flag.TextColor(theme.TextMuted)
				flag.Children(func() {
					ui.Text(c, f.Letter()).Font("SF Mono, Menlo, Consolas, monospace").FontSize(11)
				})
				if s.Flags.Has(f) {
					flag.Background(theme.Accent).TextColor(theme.AccentText)
				} else if flag.Hovered() {
					flag.Background(theme.SurfaceHover).TextColor(theme.Text)
				}
				if flag.Clicked() {
					s.Flags = s.Flags.Toggle(f)
					s.run(document, false)
				}
			}
		})

		// Results update with every edit; the button's job is to keep
		// this pattern in the history used by the app.
		remember := ui.PrimaryButton(c.Key("run"), l10n.T("regex.remember")).Height(28)
		remember.Label(l10n.T("regex.rememberHint"))
		if remember.Clicked() {
			s.run(document, true)
		}
	})
}

// summaryText names the result in the toolbar, empty while there is none.
func (s *State) summaryText() string {
	if s.result.Err != nil || !s.haveResult {
		return ""
	}
	return l10n.Tf("regex.summary", map[string]any{
		"total": s.result.Total, "distinct": len(s.result.Groups),
	})
}

// viewPresets builds the button that opens the patterns kept at hand.
func (s *State) viewPresets(c *ui.Context, theme *ui.Theme, document string) {
	recipes := s.recipesList()
	button := ui.Button(c.Key("presets-button"), l10n.T("regex.presets")).Height(28)
	button.Label(l10n.T("regex.presetsHint")).Disabled(len(recipes) == 0)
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
	s.viewPresetList(c, theme, document, button)
}

// viewPresetList builds the preset patterns as a popover under their
// button: each is a pattern and what it finds, and a press runs it.
func (s *State) viewPresetList(c *ui.Context, theme *ui.Theme, document string, anchor ui.Element) {
	if !s.presetsOpen {
		return
	}
	recipes := s.recipesList()
	choose := func(i int) {
		if i < 0 || i >= len(recipes) {
			return
		}
		r := recipes[i]
		s.Expr, s.Flags = r.Expr, r.Flags
		s.presetsOpen = false
		s.run(document, true)
	}
	ui.PopoverBase(c, anchor, &s.presetsOpen, func(panel ui.Element) {
		s.menuPanel(c, theme, panel, "presets", func() {
			for i, r := range recipes {
				mark := fmt.Sprint(i + 1)
				if r.Expr == s.Expr && r.Flags == s.Flags {
					mark = "●"
				}
				row := components.MenuItem(c, theme, "preset-"+fmt.Sprint(i), mark, r.Expr, r.Says)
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

// menuKeys moves the menu's keyboard choice and runs it on Enter.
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

// viewHistoryMenu builds the button that opens the patterns run before.
func (s *State) viewHistoryMenu(c *ui.Context, theme *ui.Theme, document string) {
	button := ui.Button(c.Key("history-button"), l10n.T("regex.history")).Height(28)
	button.Label(l10n.T("regex.historyHint")).Disabled(len(s.history) == 0)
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
	s.viewHistory(c, theme, document, button)
}

// viewHistory builds the patterns run before as a popover under the
// history button.
func (s *State) viewHistory(c *ui.Context, theme *ui.Theme, document string, anchor ui.Element) {
	if !s.historyOpen {
		return
	}
	choose := func(i int) {
		if i < 0 || i >= len(s.history) {
			return
		}
		entry := s.history[i]
		s.Expr, s.Flags = entry.Expr, entry.Flags
		s.historyOpen = false
		s.run(document, true)
	}
	ui.PopoverBase(c, anchor, &s.historyOpen, func(panel ui.Element) {
		s.menuPanel(c, theme, panel, "history", func() {
			for i, entry := range s.history {
				mark := fmt.Sprint(i + 1)
				if entry.Expr == s.Expr && entry.Flags == s.Flags {
					mark = "●"
				}
				row := components.MenuItem(c, theme, "history-"+fmt.Sprint(i), mark, entryText(entry), "")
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

// viewAnswer builds the aggregated matches, or what went wrong.
func (s *State) viewAnswer(c *ui.Context, theme *ui.Theme) {
	ui.Column(c.Key("answer")).Fill().Children(func() {
		if s.result.Err != nil {
			if errors.Is(s.result.Err, regexmatch.ErrEmpty) {
				// No pattern yet: the panel is quiet; the Presets menu
				// above still offers one.
				return
			}
			ui.Column(c.Key("pattern-error")).Shrink(0).Padding(12, 16).Gap(4).
				Radius(uitheme.RadiusMedium).Background(uitheme.ErrorContainer(theme)).Children(func() {
				ui.Text(c, l10n.T("regex.invalid")).FontSize(uitheme.TextSmall).Bold().
					TextColor(uitheme.OnErrorContainer(theme))
				ui.Text(c, s.result.Err.Error()).FontSize(uitheme.TextSmall).
					TextColor(uitheme.OnErrorContainer(theme))
			})
			return
		}
		if !s.haveResult {
			return
		}
		if len(s.result.Groups) == 0 {
			ui.Text(c, l10n.T("regex.noMatches")).FontSize(11).TextColor(theme.TextMuted).
				Padding(10, 10)
			return
		}
		groups := s.result.Groups
		if len(groups) > maxGroupsShown {
			groups = groups[:maxGroupsShown]
		}
		if s.resultActions != nil && s.answer != "" {
			s.resultActions(c, "regex-actions", s.answer, nil)
		}
		ui.Row(c.Key("matches-head")).Shrink(0).FillWidth().Padding(6, 12).Gap(12).
			AlignItems(ui.Center).Background(uitheme.SurfaceLow(theme)).
			BorderWidth(0, 0, 1, 0).BorderColor(theme.Border).Children(func() {
			ui.Text(c, l10n.T("regex.index")).FontSize(uitheme.TextSmall).FontWeight(500).
				TextColor(theme.TextMuted).Width(indexWidth).TextAlign(ui.End)
			matchInk, countInk := theme.TextMuted, theme.TextMuted
			if s.Sort == regexmatch.TextAsc || s.Sort == regexmatch.TextDesc {
				matchInk = theme.Text
			}
			if s.Sort == regexmatch.CountAsc || s.Sort == regexmatch.CountDesc {
				countInk = theme.Text
			}
			ui.Row(c.Key("match-head")).Grow(1).MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
				ui.Text(c, l10n.T("regex.match")).FontSize(uitheme.TextSmall).FontWeight(500).TextColor(matchInk)
				s.sortStack(c, theme, "text", regexmatch.TextAsc, regexmatch.TextDesc,
					s.Sort == regexmatch.TextAsc, s.Sort == regexmatch.TextDesc)
			})
			ui.Row(c.Key("count-head")).Width(countWidth).Gap(4).AlignItems(ui.Center).Justify(ui.End).Children(func() {
				ui.Text(c, l10n.T("regex.count")).FontSize(uitheme.TextSmall).FontWeight(500).TextColor(countInk)
				s.sortStack(c, theme, "count", regexmatch.CountAsc, regexmatch.CountDesc,
					s.Sort == regexmatch.CountAsc, s.Sort == regexmatch.CountDesc)
			})
			ui.Box(c.Key("actions-head")).Width(actionsWidth)
		})
		ui.Scroll(c.Key("matches-scroll")).Grow(1).FillWidth().Clip().Children(func() {
			for i, g := range groups {
				row := ui.Row(c.Key("match-"+fmt.Sprint(i))).Shrink(0).FillWidth().
					Padding(6, 12).Gap(12).AlignItems(ui.Center).
					BorderWidth(0, 0, 1, 0).BorderColor(theme.Border)
				row.Children(func() {
					ui.Text(c, fmt.Sprint(i+1)).Font("monospace").FontSize(11).
						Width(indexWidth).TextAlign(ui.End).TextColor(theme.TextMuted)
					text := displayText(g.Text)
					ui.Text(c, text).Font("monospace").FontSize(12).SingleLine().
						TextColor(theme.Text).Tooltip(l10n.T("regex.viewMatchHint")).
						Grow(1).MinWidth(0)
					ui.Text(c, fmt.Sprint(g.Count)).Font("monospace").FontSize(12).
						Width(countWidth).TextAlign(ui.End).TextColor(theme.Text)
					ui.Row(c.Key("match-actions")).Width(actionsWidth).Gap(4).
						AlignItems(ui.Center).Justify(ui.End).Children(func() {
						view := ui.Button(c.Key("view-"+fmt.Sprint(i)), l10n.T("regex.viewMatch")).
							Height(24).Padding(0, 8).FontSize(11)
						view.Label(l10n.T("regex.viewMatchHint"))
						if view.Clicked() {
							s.openDetail(g)
						}
						copyKey := "match-" + fmt.Sprint(i)
						label := l10n.T("regex.copyMatch")
						if s.copiedKey == copyKey {
							label = "✓"
						}
						copyButton := ui.Button(c.Key("copy-"+fmt.Sprint(i)), label).
							Height(24).Padding(0, 8).FontSize(11)
						copyButton.Label(l10n.T("regex.copyMatchHint"))
						if copyButton.Clicked() {
							c.Services().WriteClipboard(g.Text)
							s.copiedKey = copyKey
						}
					})
				})
				if row.Hovered() {
					row.Background(theme.SurfaceHover)
				}
			}
		})
		if len(s.result.Groups) > len(groups) {
			ui.Text(c, l10n.Tf("regex.more", map[string]any{
				"shown": len(groups), "total": len(s.result.Groups),
			})).FontSize(11).TextColor(theme.TextMuted).Padding(3, 10)
		}
	})
}

// The table's first and last columns, in DIPs.
const (
	indexWidth   = float32(40)
	countWidth   = float32(88)
	actionsWidth = float32(96)
)

// setSort orders the aggregated matches without searching again; the
// arrows over the table's columns call it.
func (s *State) setSort(order regexmatch.Sort) {
	if s.Sort == order {
		return
	}
	s.Sort = order
	s.result.Groups = regexmatch.SortGroups(s.result.Groups, order)
	s.copiedKey = ""
	if s.result.Err == nil {
		s.answer = s.answerText()
	}
}

// sortUpIcon and sortDownIcon are the small chevrons stacked into the one
// vertical sort control Kibana puts beside a table heading.
var (
	sortUpIcon   = icons.SortUp
	sortDownIcon = icons.SortDown
)

// sortStack builds one narrow vertical pair of sort arrows for a column.
// It is a single 16-DIP column, so the table header gives the field name
// the room that two side-by-side buttons used to take.
func (s *State) sortStack(c *ui.Context, theme *ui.Theme, column string,
	ascOrder, descOrder regexmatch.Sort, asc, desc bool) {
	stack := ui.Column(c.Key("sort-" + column)).Shrink(0).Width(24).Gap(0).AlignItems(ui.Center)
	stack.Children(func() {
		s.sortArrow(c, theme, "sort-"+column+"-asc", sortUpIcon, asc,
			l10n.T("regex.sort."+column+"Asc"), func() { s.setSort(ascOrder) })
		s.sortArrow(c, theme, "sort-"+column+"-desc", sortDownIcon, desc,
			l10n.T("regex.sort."+column+"Desc"), func() { s.setSort(descOrder) })
	})
}

// sortArrow builds one half of the vertical sort control, marked when it is
// the direction in use.
func (s *State) sortArrow(c *ui.Context, theme *ui.Theme, key string, icon *ui.SVG, active bool, label string, run func()) {
	b := ui.Box(c.Key(key)).Size(24, 16).Center().Radius(2).
		Focusable().Role(ui.RoleButton).Label(label).Tooltip(label).
		Cursor(ui.CursorPointer)
	b.TextColor(theme.TextMuted)
	if active {
		b.TextColor(theme.Text)
	} else {
		b.Opacity(0.55)
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(10, 10)
	})
	if b.Hovered() {
		b.TextColor(theme.Text)
		b.Opacity(1)
	}
	if b.Clicked() {
		run()
	}
}

// maxGroupsShown bounds the rows the answer builds; the summary still
// counts them all, and the table says how many are shown.
const maxGroupsShown = 1000

// answerText writes each distinct match with its count, one per line,
// using the complete raw match text.
func (s *State) answerText() string {
	var b strings.Builder
	for _, g := range s.result.Groups {
		fmt.Fprintf(&b, "%6d  %s\n", g.Count, g.Text)
	}
	return b.String()
}

// maxPreviewRunes bounds only the single-line table preview; the complete
// text is kept in Group.Text and shown in the detail dialog or copied.
const maxPreviewRunes = 240

// displayText keeps a match on one line for the table, escaping whitespace
// and truncating by runes, never by bytes. It is a preview only: copying
// always uses the original Group.Text.
func displayText(text string) string {
	text = strings.ReplaceAll(text, `\`, `\\`)
	text = strings.ReplaceAll(text, "\r", `\r`)
	text = strings.ReplaceAll(text, "\n", `\n`)
	text = strings.ReplaceAll(text, "\t", `\t`)
	if utf8.RuneCountInString(text) > maxPreviewRunes {
		runes := []rune(text)
		text = string(runes[:maxPreviewRunes]) + "…"
	}
	return text
}

// openDetail shows the complete raw match text in a dialog.
func (s *State) openDetail(g regexmatch.Group) {
	s.detailOpen = true
	s.detailText = g.Text
	s.detailCount = g.Count
}

// viewDetail builds the dialog that shows a match's complete text, with
// its original newlines, tabs and backslashes, selectable and copyable.
func (s *State) viewDetail(c *ui.Context, theme *ui.Theme) {
	if !s.detailOpen {
		return
	}
	open := s.detailOpen
	ui.DialogBase(c.Key("regex-detail"), &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .40))
		_, winH := c.Size()
		panel.Width(640).MaxWidthPercent(92).MaxHeight(min(winH-80, 700)).
			Padding(18).Gap(12).Radius(uitheme.RadiusExtraLarge).
			Background(uitheme.SurfaceHigh(theme)).Border(1, uitheme.CardBorder(theme)).
			Shadow(0, 8, 24, 0, uitheme.CardShadowLift(theme)).
			Label(l10n.T("regex.detail.title"))
		panel.Children(func() {
			ui.Row(c.Key("detail-head")).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, l10n.T("regex.detail.title")).FontSize(uitheme.TextTitle).FontWeight(600).Grow(1)
				ui.Text(c, l10n.Tf("regex.detail.meta", map[string]any{
					"count": s.detailCount,
					"chars": utf8.RuneCountInString(s.detailText),
					"lines": strings.Count(s.detailText, "\n") + 1,
				})).FontSize(uitheme.TextSmall).TextColor(theme.TextMuted)
			})
			ui.Scroll(c.Key("detail-scroll")).Grow(1).FillWidth().Children(func() {
				ui.Column(c.Key("detail-body")).FillWidth().Shrink(0).
					Padding(10, 12).Radius(uitheme.RadiusSmall).
					Background(theme.Surface).Border(1, theme.Border).Children(func() {
					ui.Text(c, s.detailText).Font("SF Mono, Menlo, Consolas, monospace").
						FontSize(12).Wrap().Selectable().TextColor(theme.Text)
				})
			})
			components.DialogActions(c, func() {
				label := l10n.T("regex.detail.copy")
				if s.copiedKey == "detail" {
					label = l10n.T("panel.action.copied")
				}
				copyButton := ui.PrimaryButton(c.Key("detail-copy"), label)
				if copyButton.Clicked() {
					c.Services().WriteClipboard(s.detailText)
					s.copiedKey = "detail"
				}
				if ui.Button(c.Key("detail-close"), l10n.T("action.close")).Clicked() {
					s.detailOpen = false
				}
			})
		})
	})
	if !open {
		s.detailOpen = false
	}
}

// entryText writes a pattern and its flags for a menu.
func entryText(entry Entry) string {
	if f := entry.Flags.String(); f != "" {
		return "(?" + f + ")" + entry.Expr
	}
	return entry.Expr
}

// viewHelp builds the syntax guide, over the window, while Help is set.
func (s *State) viewHelp(c *ui.Context, theme *ui.Theme) {
	if !s.Help {
		return
	}
	open := true
	ui.DialogBase(c.Key("regex-help"), &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .40)).Padding(16)
		_, winH := c.Size()
		panel.Width(680).MaxWidthPercent(92).MaxHeight(winH-80).
			Padding(24).Gap(16).Radius(uitheme.RadiusExtraLarge).
			Background(uitheme.SurfaceHigh(theme)).Border(1, uitheme.CardBorder(theme)).
			Shadow(0, 8, 24, 0, uitheme.CardShadowLift(theme)).
			Label(l10n.T("regex.help.title"))
		panel.Children(func() {
			components.DialogTitle(c, theme, l10n.T("regex.help.title"), l10n.T("regex.help.intro"))
			ui.Scroll(c.Key("help-scroll")).Grow(1).FillWidth().Children(func() {
				ui.Column(c.Key("help-body")).FillWidth().Gap(10).Children(func() {
					for _, section := range helpSections {
						title := l10n.T("regex.help." + section.ID + ".title")
						body := l10n.T("regex.help." + section.ID + ".body")
						components.Section(c, theme, "help-"+section.ID, title, func() {
							ui.Text(c, body).FontSize(uitheme.TextSmall).TextColor(theme.TextMuted)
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

// section is one part of the syntax guide.
type section struct {
	ID      string
	Example string
}

var helpSections = []section{
	{ID: "classes", Example: `\d \w \s  .  [abc]  [^abc]`},
	{ID: "anchors", Example: `^ start  $ end  \b word boundary`},
	{ID: "quantifiers", Example: `*  +  ?  {3}  {2,5}  *?`},
	{ID: "groups", Example: `(abc)  (?:abc)  a|b`},
	{ID: "flags", Example: `i ignore case  m ^/$ per line  s . matches \n  U ungreedy`},
}
