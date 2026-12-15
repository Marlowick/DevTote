package app

import (
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/Marlowick/DevTote/internal/core/pinyin"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tool"
	"github.com/Marlowick/DevTote/internal/ui/components"
	"github.com/Marlowick/DevTote/internal/ui/theme"
)

// commandMenu is the command palette's state. The palette is a top-anchored
// chooser over the window, so it covers the search entry that opened it
// instead of sitting as a centered dialog.
type commandMenu struct {
	Open        bool
	Query       string
	Label       string
	Placeholder string
	EmptyText   string
	// Scope names a command group the menu is limited to; empty is global.
	Scope    string
	scopeAt  string
	selected int
	queryAt  string
	matches  []command.Item
	scroll   ui.ScrollState
}

// commandScopeNotes limits the main palette to Notes commands.
const commandScopeNotes = "notes"

// commandRowHeight and commandListHeight keep the command rows compact and
// the list scrolled by a known amount.
const (
	commandRowHeight  float32 = 42
	commandListHeight float32 = 320
)

// refresh filters the commands for the current query and keeps the chosen
// row in range and enabled.
func (m *commandMenu) refresh(items []command.Item) []command.Item {
	queryChanged := m.Query != m.queryAt
	scopeChanged := m.Scope != m.scopeAt
	if queryChanged || scopeChanged {
		m.queryAt, m.scopeAt = m.Query, m.Scope
		m.selected = 0
		m.scroll.Y = 0
	}
	m.matches = rankedCommands(items, m.Query)
	if m.selected >= len(m.matches) {
		m.selected = max(len(m.matches)-1, 0)
	}
	if m.selected < 0 {
		m.selected = 0
	}
	if m.selected < len(m.matches) && m.matches[m.selected].Disabled {
		m.step(1)
	}
	if queryChanged || scopeChanged {
		m.ensureVisible(commandListHeight)
	}
	return m.matches
}

// ensureVisible keeps the keyboard choice inside the visible list.
func (m *commandMenu) ensureVisible(height float32) {
	if m.selected < 0 || len(m.matches) == 0 {
		return
	}
	top := float32(m.selected) * commandRowHeight
	if m.scroll.Y > top {
		m.scroll.Y = top
	}
	if m.scroll.Y+height < top+commandRowHeight {
		m.scroll.Y = top + commandRowHeight - height
	}
}

// step moves the choice over disabled rows, stopping at either end.
func (m *commandMenu) step(delta int) {
	for i := m.selected + delta; i >= 0 && i < len(m.matches); i += delta {
		if !m.matches[i].Disabled {
			m.selected = i
			return
		}
	}
}

// rankedCommands returns the commands matching every term of query. With no
// query, the app's category order is kept. Matching favors title prefixes
// and word starts, then title substrings, then keyword matches.
func rankedCommands(items []command.Item, query string) []command.Item {
	terms := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	if len(terms) == 0 {
		return items
	}
	type scored struct {
		item  command.Item
		score int
		order int
	}
	matches := make([]scored, 0, len(items))
	for i, item := range items {
		if score, ok := commandScore(item, terms); ok {
			matches = append(matches, scored{item: item, score: score, order: i})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].order < matches[j].order
	})
	out := make([]command.Item, len(matches))
	for i := range matches {
		out[i] = matches[i].item
	}
	return out
}

func commandScore(item command.Item, terms []string) (int, bool) {
	title := strings.ToLower(item.Title)
	keywords := strings.ToLower(item.Keywords)
	titleWords := strings.Fields(title)
	keywordWords := strings.Fields(keywords)
	score := 0
	for _, term := range terms {
		switch {
		case title == term:
			score += 1000
		case strings.HasPrefix(title, term):
			score += 500
		case strings.Contains(" "+title, " "+term):
			score += 300
		case strings.Contains(title, term):
			score += 200
		case strings.Contains(keywords, term):
			score += 80
		case phrasePinyinHit(append(append([]string(nil), titleWords...), keywordWords...), term):
			// A query typed in letters finds a command named in hanzi:
			// "biji" reads 笔记, and "bj" reads it by its initials. Matching
			// stays inside one word, so the readings of unrelated words
			// cannot spell an accidental match.
			score += 70
		case tokenSubsequence(titleWords, term) || tokenSubsequence(keywordWords, term):
			score += 10
		default:
			return 0, false
		}
	}
	return score, true
}

// phrasePinyinHit reports whether term is part of one word's reading or
// initials, rather than a subsequence spread over several words.
func phrasePinyinHit(words []string, term string) bool {
	if term == "" {
		return false
	}
	for _, word := range words {
		if strings.Contains(pinyin.Readings(word), term) ||
			strings.Contains(pinyin.Initials(word), term) {
			return true
		}
	}
	return false
}

// tokenSubsequence reports whether term is a subsequence of one word.
func tokenSubsequence(words []string, term string) bool {
	for _, word := range words {
		if subsequence(word, term) {
			return true
		}
	}
	return false
}

// subsequence reports whether every rune of term occurs in text in order.
func subsequence(text, term string) bool {
	want := []rune(term)
	at := 0
	for _, r := range text {
		if at < len(want) && r == want[at] {
			at++
			if at == len(want) {
				return true
			}
		}
	}
	return len(want) == 0
}

// commandMenuView draws the main command palette.
func (a *App) commandMenuView(c *ui.Context) {
	if !a.palette.Open {
		return
	}
	items := a.paletteCommands()
	if a.palette.Scope == commandScopeNotes {
		scoped := make([]command.Item, 0, len(items))
		for _, item := range items {
			if a.commandCategories[item.ID] == tool.CategoryNotes {
				scoped = append(scoped, item)
			}
		}
		items = scoped
	}
	a.showCommandMenu(c, &a.palette, items, func(id string) { a.run(id) })
}

// showCommandMenu draws a searchable menu at the top of the window. It is
// modal: the backdrop consumes the click that closes it, so a press cannot
// fall through to the editor or status bar behind it.
func (a *App) showCommandMenu(c *ui.Context, menu *commandMenu, items []command.Item, choose func(string)) {
	if !menu.Open {
		return
	}
	matches := menu.refresh(items)
	components.TopPanel(c, &menu.Open, 560, func(panel ui.Element) {
		a.commandMenuBody(c, panel, menu, matches, choose)
	})
}

// commandMenuBody builds the query field and the list inside TopPanel's
// menu surface.
func (a *App) commandMenuBody(c *ui.Context, panel ui.Element, menu *commandMenu, matches []command.Item, choose func(string)) {
	t := c.Theme()
	label, placeholder := menu.Label, menu.Placeholder
	if label == "" {
		label = l10n.T("app.searchCommands")
	}
	if placeholder == "" {
		placeholder = l10n.T("app.searchCommands")
	}
	query := ui.Row(c.Key("command-field")).Height(30).Padding(0, 8).Gap(6).
		Radius(theme.RadiusSmall).Background(theme.Field(t)).
		Border(1, theme.FieldBorder(t)).AlignItems(ui.Center)
	if menu.Scope == commandScopeNotes && placeholder == l10n.T("app.searchCommands") {
		placeholder = l10n.T("notes.commandSearch")
	}
	var field ui.Element
	query.Children(func() {
		// The field wears the same search mark as the title-bar entry it
		// replaces, so opening the palette reads as continuing in the same
		// control rather than arriving at a new kind of field.
		ui.Icon(c, searchIcon).Size(14, 14).Shrink(0).TextColor(t.TextMuted)
		// The chip is before the field; building it before the input keeps
		// the text at the end of the chip even when the scope clears.
		if menu.Scope == commandScopeNotes {
			chip := ui.Row(c.Key("command-scope-notes")).Shrink(0).Height(20).Padding(1, 6).
				Radius(4).Background(theme.SecondaryContainer(t))
			chip.Tooltip(l10n.T("notes.commandScopeHint"))
			chip.Children(func() {
				ui.Text(c, l10n.T("category.notes")).FontSize(theme.TextCaption).
					FontWeight(600).TextColor(theme.OnSecondaryContainer(t))
			})
			if chip.Clicked() {
				menu.Scope = ""
				menu.selected = 0
				menu.scroll.Y = 0
			}
		}
		field = ui.TextInputBase(c.Key("command-query"), &menu.Query).
			Height(30).Grow(1).MinWidth(0).Label(label).Placeholder(placeholder).
			Role(ui.RoleComboBox).AutoComplete(ui.AutoCompleteList).
			HasPopup(ui.PopupListBox).Expanded(true).AutoFocus()
	})
	if field.Focused() {
		query.Border(1, t.Accent)
	}
	// OnTextKey is the only place a backspace is seen when the query is
	// empty: the input would consume it after this frame. Taking it here
	// removes the scope chip rather than editing text.
	field.OnTextKey(func(k ui.TextKey) bool {
		if k.Key != ui.KeyBackspace || k.Mods != 0 || menu.Scope != commandScopeNotes || menu.Query != "" {
			return false
		}
		menu.Scope = ""
		menu.selected = 0
		menu.scroll.Y = 0
		return true
	})
	if panel.OverlayShortcut(ui.Cmd, ui.KeyK) {
		menu.Open = false
	}
	if menu.Scope == commandScopeNotes {
		ui.Text(c, l10n.T("notes.commandScopeHint")).FontSize(theme.TextCaption).
			TextColor(t.TextMuted).Padding(0, 4)
	}

	listHeight := min(float32(len(matches))*commandRowHeight, commandListHeight)
	if len(matches) == 0 {
		// The empty line needs a row of its own to show in.
		listHeight = commandRowHeight + 12
	}
	moved := false
	switch {
	case field.Shortcut(0, ui.KeyDown):
		menu.step(1)
		moved = true
	case field.Shortcut(0, ui.KeyUp):
		menu.step(-1)
		moved = true
	case field.Shortcut(0, ui.KeyPageDown):
		for range 8 {
			menu.step(1)
		}
		moved = true
	case field.Shortcut(0, ui.KeyPageUp):
		for range 8 {
			menu.step(-1)
		}
		moved = true
	case field.Shortcut(0, ui.KeyHome):
		menu.selected = 0
		moved = true
	case field.Shortcut(0, ui.KeyEnd):
		menu.selected = max(len(matches)-1, 0)
		moved = true
	}
	if moved {
		menu.ensureVisible(listHeight)
	}

	list := ui.Scroll(c.Key("command-list")).TrackScroll(&menu.scroll).
		Height(listHeight).MinHeight(0).Shrink(1).
		Role(ui.RoleListBox).Label(label)
	field.Controls(list)

	chosen := ""
	type drawnRow struct {
		row    ui.Element
		detail ui.Element
	}
	rows := make([]drawnRow, 0, len(matches))
	list.Children(func() {
		if len(matches) == 0 {
			text := menu.EmptyText
			if text == "" {
				text = l10n.T("app.noCommands")
			}
			ui.Text(c, text).FontSize(theme.TextSmall).TextColor(t.TextMuted).Padding(12)
			return
		}
		for _, item := range matches {
			row := ui.Row(c.Key(item.ID)).Height(commandRowHeight).MinHeight(commandRowHeight).
				Shrink(0).Gap(12).Padding(5, 10).AlignItems(ui.Center).
				Role(ui.RoleOption).Label(item.Title).Description(item.Detail).
				PositionInSet(len(rows)+1, len(matches)).KeepFocus().
				Disabled(item.Disabled).Radius(theme.RadiusSmall)
			if item.Shortcut.Key != ui.KeyUnknown {
				row.KeyShortcuts(item.Shortcut.Mods, item.Shortcut.Key)
			}
			var detail ui.Element
			row.Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Children(func() {
					ui.Text(c, item.Title).FontSize(theme.TextBody).FontWeight(500).SingleLine()
					if item.Detail != "" {
						detail = ui.Text(c, item.Detail).FontSize(theme.TextSmall).
							SingleLine().TextColor(t.TextMuted)
					}
				})
				if item.Shortcut.Key != ui.KeyUnknown {
					ui.Text(c, ui.ShortcutText(item.Shortcut.Mods, item.Shortcut.Key)).
						FontSize(theme.TextSmall)
				}
			})
			rows = append(rows, drawnRow{row: row, detail: detail})
			if row.Clicked() {
				chosen = item.ID
			}
		}
	})

	// The pointer's row becomes the one choice before any row is painted:
	// deferring the paint keeps exactly one row highlighted while moving
	// between the keyboard and the pointer.
	for i := range rows {
		if rows[i].row.Hovered() {
			menu.selected = i
			break
		}
	}
	for i := range rows {
		selected := i == menu.selected
		rows[i].row.Checked(selected).AccessSelected(selected)
		if selected {
			// The chosen row uses the theme's accent-subtle selection, the
			// same role as the notes chooser and selected side rows, rather
			// than a solid accent block that reads as a primary button.
			rows[i].row.Background(theme.SecondaryContainer(t)).
				TextColor(theme.OnSecondaryContainer(t))
			if rows[i].detail != (ui.Element{}) {
				rows[i].detail.TextColor(theme.OnSecondaryContainer(t))
			}
			field.ActiveDescendant(rows[i].row)
		}
	}

	if field.Submitted() && menu.selected >= 0 && menu.selected < len(matches) &&
		!matches[menu.selected].Disabled {
		chosen = matches[menu.selected].ID
	}
	if chosen != "" {
		menu.Open = false
		choose(chosen)
	}
}
