package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// tabActionsMore builds the "…" that holds the tab's shortcuts beyond the
// three its bar shows. The menu names each of them: a drawing says little in
// a list, and its name is what a person looks for.
func (a *App) tabActionsMore(c *ui.Context, rest []workspace.StatusItem) {
	t := c.Theme()
	b := ui.Box(c.Key("tab-actions-more")).Size(28, 28).Center().
		Radius(theme.RadiusSmall).Focusable().Role(ui.RoleButton).
		Label(l10n.T("tab.moreActions")).Tooltip(l10n.T("tab.moreActions"))
	b.TextColor(t.TextMuted)
	b.Children(func() {
		ui.Text(c, "…").FontSize(theme.TextBody).FontWeight(500)
	})
	if b.Hovered() {
		b.Background(t.SurfaceHover).TextColor(t.Text)
	}
	b.Menu(func(m *ui.Menu) {
		for _, it := range rest {
			item := m.Item(it.Label).Disabled(it.Disabled)
			if it.Detail != "" {
				item.Tooltip(it.Detail)
			}
			if item.Chosen() && it.Run != nil && !it.Disabled {
				it.Run()
				a.draw()
			}
		}
	})
}
