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
			// only the pages and the way out, so the guide's title is not
			// printed twice. One segmented control replaces a row of
			// primary buttons and says which page is open at a glance.
			pages := []struct {
				page  helpPage
				title string
			}{{helpGuidePage, l10n.T("help.guide")}, {helpShortcutsPage, l10n.T("help.shortcuts")}}
			titles := make([]string, len(pages))
			selected := 0
			for i, page := range pages {
				titles[i] = page.title
				if page.page == a.helpPage {
					selected = i
				}
			}
			ui.Row(c.Key("help-heading")).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				tabs := ui.Segmented(c.Key("help-tabs"), &selected, titles...)
				tabs.Label(l10n.T("help.title"))
				if tabs.Changed() && selected >= 0 && selected < len(pages) {
					a.helpPage = pages[selected].page
				}
				ui.Box(c).Grow(1)
				ui.Button(c.Key("help-close"), l10n.T("action.close")).Height(28).OnClick(func() { a.helpOpen = false })
			})
			ui.Scroll(c.Key("help-scroll")).Grow(1).FillWidth().Children(func() {
				theme.MarkdownColumn(c, "help-document", func() {
					markdown.View(c.Key("help-text"), a.helpText(), &markdown.Options{Theme: theme.Markdown(t), WrapCode: true})
				})
			})
		})
	})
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
	seen := make(map[string]bool, len(a.commands)+12)
	rows := make([]struct {
		keys  string
		title string
	}, 0, len(a.commands)+12)
	add := func(keys, title string) {
		if keys == "" || seen[keys] {
			return
		}
		seen[keys] = true
		rows = append(rows, struct {
			keys  string
			title string
		}{keys, title})
	}
	for _, item := range a.commands {
		if item.Shortcut.Key == ui.KeyUnknown {
			continue
		}
		add(ui.ShortcutText(item.Shortcut.Mods, item.Shortcut.Key), a.menuTitle(item))
	}
	// Window and menu keys the app binds without a palette command: each
	// chord is added once, through the same deduplication as the commands.
	for _, extra := range []struct {
		mods  ui.Modifiers
		key   ui.Key
		raw   string
		title string
	}{
		{ui.Cmd, ui.KeyN, "", "help.shortcut.newPlain"},
		{ui.Cmd, ui.KeyEqual, "", "help.shortcut.enlarge"},
		{ui.Cmd, ui.KeyMinus, "", "help.shortcut.shrink"},
		{ui.Cmd, ui.Key0, "", "help.shortcut.resetZoom"},
		{ui.Cmd, ui.KeyF, "", "help.shortcut.find"},
		{ui.Cmd | ui.Alt, ui.KeyF, "", "help.shortcut.replace"},
		{ui.Cmd, ui.KeyE, "", "help.shortcut.toggleNote"},
		{0, 0, "Cmd/Ctrl+1…9", "help.shortcut.tabNumber"},
		{newFromModeMods(), ui.KeyN, "", "help.shortcut.newFromMode"},
	} {
		keys := extra.raw
		if keys == "" {
			keys = ui.ShortcutText(extra.mods, extra.key)
		}
		add(keys, l10n.T(extra.title))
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
			return strings.ReplaceAll(string(data), "\r\n", "\n")
		}
	}
	data, err := helpGuides.ReadFile("help/guide_en.md")
	if err != nil {
		panic(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}
