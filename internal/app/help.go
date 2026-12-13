package app

import (
	"embed"
	"strings"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/theme"
)

//go:embed help/guide_*.md
var helpGuides embed.FS

// helpPage names what the Help window shows.
type helpPage int

const (
	helpGuidePage helpPage = iota
	helpShortcutsPage
	helpHelpersPage
)

// showHelp opens the short guide from the Help menu.
func (a *App) showHelp() {
	a.helpOpen = true
	a.helpPage = helpGuidePage
	a.draw()
}

// showShortcuts opens the keyboard list, which is built from the commands
// themselves so that it cannot drift from what the app binds.
func (a *App) showShortcuts() {
	a.helpOpen = true
	a.helpPage = helpShortcutsPage
	a.draw()
}

// showHelpers opens the page that says which optional programs are
// installed, and how to get the ones that are not.
func (a *App) showHelpers() {
	a.helpOpen = true
	a.helpPage = helpHelpersPage
	a.helpersProbed = false
	a.draw()
}

// helpView builds the guide as a readable modal document rather than a
// separate browser: the app remains offline and the guide works in both
// languages.
func (a *App) helpView(c *ui.Context) {
	if !a.helpOpen {
		return
	}
	t := c.Theme()
	ui.DialogBase(c.Key("help"), &a.helpOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .40))
		panel.Width(760).MaxWidthPercent(94).MaxHeightPercent(88).
			Padding(20).Gap(12).Radius(theme.RadiusExtraLarge).
			Background(theme.SurfaceHigh(t)).Border(1, theme.CardBorder(t)).
			Shadow(0, 8, 24, 0, theme.CardShadowLift(t)).
			Label(l10n.T("help.title"))
		panel.Children(func() {
			// The document carries its own first heading; the dialog keeps
			// only the way out, so the guide's title is not printed twice.
			ui.Row(c.Key("help-heading")).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, helpPageTitle(a.helpPage)).FontSize(theme.TextCaption).TextColor(t.TextMuted).Grow(1)
				for _, page := range []struct {
					page  helpPage
					title string
				}{{helpGuidePage, l10n.T("help.guide")}, {helpShortcutsPage, l10n.T("help.shortcuts")}, {helpHelpersPage, l10n.T("help.helpers")}} {
					button := ui.Button(c.Key("help-tab-"+itoa(int(page.page))), page.title)
					button.Disabled(page.page == a.helpPage)
					if button.Clicked() {
						a.helpPage = page.page
					}
				}
				ui.Button(c.Key("help-close"), l10n.T("action.close")).OnClick(func() { a.helpOpen = false })
			})
			if a.helpPage == helpHelpersPage {
				a.helpersView(c)
				return
			}
			ui.Scroll(c.Key("help-scroll")).Grow(1).FillWidth().Children(func() {
				theme.MarkdownColumn(c, "help-document", func() {
					markdown.View(c.Key("help-text"), a.helpText(), &markdown.Options{Theme: theme.Markdown(t)})
				})
			})
		})
	})
}

// helpPageTitle names the page in the heading.
func helpPageTitle(page helpPage) string {
	switch page {
	case helpShortcutsPage:
		return l10n.T("help.shortcuts")
	case helpHelpersPage:
		return l10n.T("help.helpers")
	default:
		return l10n.T("help.guide")
	}
}

// helpText is what the open page shows.
func (a *App) helpText() string {
	if a.helpPage == helpShortcutsPage {
		return a.shortcutList()
	}
	return helpGuide()
}

// shortcutList writes the keyboard list from the commands the app builds:
// each shortcut row comes from the same table the palette and the menus read,
// so a key that changes changes here too.
func (a *App) shortcutList() string {
	var b strings.Builder
	b.WriteString("# " + l10n.T("help.shortcuts") + "\n\n")
	b.WriteString(l10n.T("help.shortcutsIntro") + "\n\n")
	seen := make(map[string]bool, len(a.commands))
	rows := make([]struct{ keys, title string }, 0, len(a.commands))
	for _, item := range a.commands {
		if item.Shortcut.Key == ui.KeyUnknown || seen[item.ID] {
			continue
		}
		seen[item.ID] = true
		rows = append(rows, struct{ keys, title string }{
			keys:  ui.ShortcutText(item.Shortcut.Mods, item.Shortcut.Key),
			title: a.menuTitle(item),
		})
	}
	// The window keys the app binds without a palette command are listed
	// after them, from the same list the bindings read.
	for _, extra := range []struct{ keys, key string }{
		{"Cmd/Ctrl+1…9", "help.shortcut.tabNumber"},
		{"Cmd/Ctrl+Shift+N", "help.shortcut.searchNotes"},
		{"Ctrl+Option+Cmd+N", "help.shortcut.newFromMode"},
		{"Cmd/Ctrl+E", "help.shortcut.toggleNote"},
	} {
		rows = append(rows, struct{ keys, title string }{extra.keys, l10n.T(extra.key)})
	}
	if len(rows) == 0 {
		return b.String()
	}
	b.WriteString("| " + l10n.T("help.shortcutsKeys") + " | " + l10n.T("help.shortcutsAction") + " |\n")
	b.WriteString("| --- | --- |\n")
	for _, row := range rows {
		b.WriteString("| `" + row.keys + "` | " + row.title + " |\n")
	}
	return b.String()
}

// helpGuide reads the embedded guide in the interface language: a Chinese
// interface reads the Chinese guide, anything else the English one, so that
// the words around the app and the words of its guide are the same language.
func helpGuide() string { return guideIn(i18n.Locale()) }

// guideIn returns the guide of locale, falling back to English when the
// catalog has none for it.
func guideIn(locale string) string {
	chinese := strings.HasPrefix(strings.ToLower(locale), "zh")
	if chinese {
		if data, err := helpGuides.ReadFile("help/guide_zh-Hans.md"); err == nil {
			return string(data)
		}
	}
	data, err := helpGuides.ReadFile("help/guide_en.md")
	if err != nil {
		panic(err)
	}
	return string(data)
}
