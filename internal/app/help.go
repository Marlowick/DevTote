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

// showHelp opens the short guide from the Help menu.
func (a *App) showHelp() {
	a.helpOpen = true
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
			ui.Row(c.Key("help-heading")).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, l10n.T("help.title")).FontSize(theme.TextCaption).TextColor(t.TextMuted).Grow(1)
				ui.Button(c.Key("help-close"), l10n.T("action.close")).OnClick(func() { a.helpOpen = false })
			})
			ui.Scroll(c.Key("help-scroll")).Grow(1).FillWidth().Children(func() {
				theme.MarkdownColumn(c, "help-document", func() {
					markdown.View(c.Key("help-text"), helpGuide(), &markdown.Options{Theme: theme.Markdown(t)})
				})
			})
		})
	})
}

// helpGuide reads the embedded guide in the current interface language.
func helpGuide() string {
	locale := i18n.Locale()
	if strings.HasPrefix(strings.ToLower(locale), "zh") {
		data, err := helpGuides.ReadFile("help/guide_zh-Hans.md")
		if err == nil {
			return string(data)
		}
	}
	data, err := helpGuides.ReadFile("help/guide_en.md")
	if err != nil {
		panic(err)
	}
	return string(data)
}
