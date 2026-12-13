package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/theme"
)

func (a *App) toast(message string) {
	a.showToast(ui.Toast{ID: message, Title: message})
}

func (a *App) toastError(message string) {
	a.showToast(ui.Toast{ID: message, Title: message, Type: "error", Timeout: -1})
}

func (a *App) showToast(toast ui.Toast) {
	if toast.Title == "" {
		return
	}
	show := func() {
		a.toasts = append(a.toasts, toast)
	}
	if a.win == nil {
		show()
		return
	}
	a.win.Update(show)
}

func (a *App) toastView(c *ui.Context) {
	for _, toast := range a.toasts {
		c.AddToast(toast)
	}
	a.toasts = nil
	ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Padding(16, 20).AlignItems(ui.End).Gap(8)
		for _, toast := range toasts {
			parts := ui.ToastBase(c, toast)
			t := c.Theme()
			border := theme.CardBorder(t)
			text := t.Text
			if toast.Type == "error" {
				border = t.Danger
				text = t.Danger
			}
			parts.Root.Row().AlignItems(ui.Center).Gap(12).MaxWidth(460).
				Padding(10, 12).Radius(theme.RadiusSmall).
				Background(theme.Card(t)).Border(1, border).
				Shadow(0, 6, 20, 0, ui.RGBA(0, 0, 0, 0.18))
			parts.Root.Children(func() {
				ui.Text(c, toast.Title).Grow(1).TextColor(text)
				parts.CloseButton().Label(l10n.T("action.close")).Padding(2, 6).
					Children(func() { ui.Text(c, "×").TextColor(t.TextMuted) })
			})
		}
	})
}
