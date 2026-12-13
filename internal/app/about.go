package app

import (
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/icons"
	"github.com/Marlowick/DevTote/internal/ui/theme"
)

// appVersion is the version the About window names, set by the composition
// root from the same place the bundle's version comes from.
var appVersion = "0.2.0"

// SetVersion records the version the program was built as, which the About
// window and the window title show.
func SetVersion(version string) {
	if version != "" {
		appVersion = version
	}
}

// showAbout opens the About window: what the app is, which version it is,
// and where its licenses are. The empty About menu item is what this
// replaces — a role alone names the app but says nothing about it.
func (a *App) showAbout() {
	a.aboutOpen = true
	a.draw()
}

// aboutView builds the About window.
func (a *App) aboutView(c *ui.Context) {
	if !a.aboutOpen {
		return
	}
	t := c.Theme()
	ui.DialogBase(c.Key("about"), &a.aboutOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .40))
		panel.Width(440).MaxWidthPercent(92).Padding(24).Gap(14).
			Radius(theme.RadiusExtraLarge).Background(theme.SurfaceHigh(t)).
			Border(1, theme.CardBorder(t)).
			Shadow(0, 8, 24, 0, theme.CardShadowLift(t)).Label(l10n.T("about.title"))
		panel.Children(func() {
			ui.Row(c.Key("about-mark")).FillWidth().Gap(14).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, icons.Format).Size(40, 40).TextColor(t.Accent)
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					ui.Text(c, l10n.T("about.app")).FontSize(theme.TextTitle).FontWeight(600)
					ui.Textf(c, "%s · %s", l10n.Tf("about.version", map[string]any{"version": appVersion}), runtime.GOOS+"/"+runtime.GOARCH).
						FontSize(theme.TextSmall).TextColor(t.TextMuted)
				})
			})
			ui.Text(c, l10n.T("about.pitch")).FontSize(theme.TextSmall).
				TextColor(t.TextMuted).Wrap()
			ui.Column(c.Key("about-rows")).FillWidth().Gap(4).Children(func() {
				aboutRow(c, t, l10n.T("about.license"), l10n.T("about.licenseValue"))
				aboutRow(c, t, l10n.T("about.framework"), "mygo 0.11.1")
				if path := a.storePath(); path != "" {
					aboutRow(c, t, l10n.T("about.settings"), path)
				}
			})
			ui.Row(c.Key("about-actions")).FillWidth().Gap(8).Children(func() {
				if ui.Button(c.Key("about-notices"), l10n.T("about.notices")).Clicked() {
					a.showNotices()
				}
				ui.Box(c).Grow(1)
				if ui.PrimaryButton(c.Key("about-close"), l10n.T("action.close")).Clicked() {
					a.aboutOpen = false
				}
			})
		})
	})
}

// aboutRow builds one labelled value of the About window.
func aboutRow(c *ui.Context, t *ui.Theme, label, value string) ui.Element {
	return ui.Row(c).FillWidth().Shrink(0).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(theme.TextSmall).TextColor(t.TextMuted).Width(90)
		ui.Text(c, value).FontSize(theme.TextSmall).Grow(1).SingleLine().Tooltip(value).Selectable()
	})
}

// storePath returns the settings file's path, empty before one is open.
func (a *App) storePath() string {
	if a.store == nil {
		return ""
	}
	return a.store.Path()
}

// showNotices opens the third-party notices beside the source, when the app
// was built from a checkout; a downloaded app has no file to open and the
// button is left out.
func (a *App) showNotices() {
	path := a.opts.NoticesPath
	if path == "" {
		return
	}
	if err := mygo.Shell.OpenPath(path); err != nil {
		a.toastError(l10n.Tf("about.noticesFailed", map[string]any{"error": err.Error()}))
	}
}
