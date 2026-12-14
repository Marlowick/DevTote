package app

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/theme"
)

// openFontPicker opens the palette of installed families, with the system
// sans offered as its own choice.
func (a *App) openFontPicker() {
	current := theme.UIFont()
	families := ui.FontFamilies()
	items := make([]command.Item, 0, len(families)+1)
	names := make(map[string]string, len(families)+1)

	systemID := "font:system"
	names[systemID] = ""
	items = append(items, command.Item{
		ID:       systemID,
		Title:    l10n.T("font.system"),
		Detail:   fontCurrentDetail(current == ""),
		Keywords: "system sans interface font typeface 字体 字体族 系统",
	})

	for i, family := range families {
		if family.Name == "" {
			continue
		}
		id := "font:" + strconv.Itoa(i)
		names[id] = family.Name
		items = append(items, command.Item{
			ID:       id,
			Title:    family.Name,
			Detail:   fontCurrentDetail(family.Name == current),
			Keywords: "font typeface 字体 字体族 " + family.Name,
		})
	}

	if current != "" {
		currentID := ""
		for _, item := range items {
			if item.Title == current {
				currentID = item.ID
				break
			}
		}
		if currentID == "" {
			currentID = "font:current"
			names[currentID] = current
			items = append([]command.Item{{
				ID:       currentID,
				Title:    current,
				Detail:   l10n.T("font.current"),
				Keywords: "font typeface 字体 字体族 " + current,
			}}, items...)
		} else {
			for i, item := range items {
				if item.ID == currentID {
					items = append([]command.Item{item}, append(items[:i], items[i+1:]...)...)
					break
				}
			}
		}
	}

	a.fontItems, a.fontNames = items, names
	a.fontPick.Label = l10n.T("font.picker")
	a.fontPick.Placeholder = l10n.T("font.picker.placeholder")
	a.fontPick.EmptyText = l10n.T("font.picker.empty")
	a.fontPick.Query = ""
	a.fontPick.queryAt = ""
	a.fontPick.selected = 0
	a.fontPick.scroll.Y = 0
	a.fontPick.Open = true
	a.palette.Open = false
}

// fontCurrentDetail marks the family in use on the palette row.
func fontCurrentDetail(current bool) string {
	if !current {
		return ""
	}
	return l10n.T("font.current")
}

// fontPickView builds the family chooser and applies the family it names.
func (a *App) fontPickView(c *ui.Context) {
	a.showCommandMenu(c, &a.fontPick, a.fontItems, a.chooseFont)
}

// chooseFont applies a family from the picker to the next frame and keeps
// it in settings.
func (a *App) chooseFont(id string) {
	name, ok := a.fontNames[id]
	if !ok {
		return
	}
	theme.SetUIFont(name)
	a.keepSettings(func() error { return a.store.SetFont(name) })
	a.fontPick.Open = false
	a.draw()
}
