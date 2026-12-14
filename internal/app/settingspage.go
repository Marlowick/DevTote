package app

import (
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/shell"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/components"
	"github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// settingsTab is the tab that shows what the app remembers, with the
// choices that matter in one place: a person should not have to find
// settings.json to change the appearance, the notes folder, or which
// program draws a diagram.
type settingsTab struct {
	id   workspace.TabID
	name string
	// app is the shell the page changes: the settings command makes the
	// tab, so the page needs no global to find it.
	app *App
}

// newSettingsTab returns the tab, which the settings command opens once and
// then brings into view.
func newSettingsTab(id workspace.TabID, a *App) *settingsTab {
	return &settingsTab{id: id, app: a}
}

// ID implements workspace.Tab.
func (t *settingsTab) ID() workspace.TabID { return t.id }

// Title implements workspace.Tab.
func (t *settingsTab) Title() string {
	if t.name == "" {
		return l10n.T("settings.title")
	}
	return t.name
}

// Kind implements workspace.Tab.
func (t *settingsTab) Kind() workspace.Kind { return workspace.KindTool }

// Close implements workspace.Tab.
func (t *settingsTab) Close() error { return nil }

// View implements workspace.Tab: the settings, grouped, each explaining
// what it changes and where it is written.
func (t *settingsTab) View(c *ui.Context) {
	a := t.app
	if a == nil {
		return
	}
	theme := c.Theme()
	components.Panel(c, "settings", func() {
		a.settingsAppearance(c, theme)
		a.settingsNotes(c, theme)
		a.settingsPrograms(c, theme)
		a.settingsFile(c, theme)
	})
}

// settingsAppearance builds the language, appearance and type choices.
func (a *App) settingsAppearance(c *ui.Context, t *ui.Theme) {
	components.Section(c, t, "settings-appearance", l10n.T("settings.appearance"), func() {
		components.Toolbar(c, "settings-theme", func() {
			ui.Text(c, l10n.T("settings.theme")).FontSize(theme.TextSmall).
				TextColor(t.TextMuted).Width(120)
			choices := []struct {
				value string
				key   string
			}{
				{themeSystem, "theme.system"},
				{themeLight, "theme.light"},
				{themeDark, "theme.dark"},
			}
			current := a.themeChoice()
			for _, choice := range choices {
				button := ui.Button(c.Key("theme-"+choice.value), l10n.T(choice.key)).Height(28)
				button.Disabled(current == choice.value)
				if button.Clicked() {
					a.setTheme(choice.value)
				}
			}
			ui.Box(c).Grow(1)
		})
		components.Toolbar(c, "settings-font", func() {
			ui.Text(c, l10n.T("settings.font")).FontSize(theme.TextSmall).
				TextColor(t.TextMuted).Width(120)
			name := theme.UIFont()
			if name == "" {
				name = l10n.T("font.system")
			}
			ui.Text(c, name).FontSize(theme.TextBody).Grow(1).SingleLine()
			if ui.Button(c.Key("settings-font-choose"), l10n.T("settings.choose")).Clicked() {
				a.openFontPicker()
			}
		})
	})
}

// settingsNotes builds the notes folder and what happens to it.
func (a *App) settingsNotes(c *ui.Context, t *ui.Theme) {
	components.Section(c, t, "settings-notes", l10n.T("settings.notes"), func() {
		components.Toolbar(c, "settings-notes-dir", func() {
			ui.Text(c, l10n.T("settings.notesFolder")).FontSize(theme.TextSmall).
				TextColor(t.TextMuted).Width(120)
			dir := a.notesDir()
			if dir == "" {
				dir = l10n.T("settings.notesDefault")
			}
			ui.Text(c, dir).FontSize(theme.TextSmall).
				Font("SF Mono, Menlo, Consolas, monospace").Grow(1).SingleLine().
				Tooltip(dir).Selectable()
			if ui.Button(c.Key("settings-notes-choose"), l10n.T("settings.choose")).Clicked() {
				a.chooseNotesFolder()
			}
		})
		components.Hint(c, t, l10n.T("settings.notesHint"))
		components.Toolbar(c, "settings-notes-actions", func() {
			if ui.Button(c.Key("settings-notes-reindex"), l10n.T("command.reindexNotes.title")).Clicked() {
				a.reindex()
			}
			if ui.Button(c.Key("settings-notes-open"), l10n.T("command.openNotesFolder.title")).Clicked() {
				a.openNotesFolder()
			}
		})
		components.Hint(c, t, l10n.Tf("settings.notesCount", map[string]any{
			"count": a.noteCount(),
		}))
	})
}

// noteCount returns how many notes are indexed, for the page.
func (a *App) noteCount() int {
	a.notesMu.RLock()
	defer a.notesMu.RUnlock()
	if a.notes == nil {
		return 0
	}
	return a.notes.Len()
}

// settingsPrograms builds the helper programs, with what each is for.
func (a *App) settingsPrograms(c *ui.Context, t *ui.Theme) {
	if !a.helpersProbed {
		a.probeHelpers()
	}
	components.Section(c, t, "settings-programs", l10n.T("settings.programs"), func() {
		components.Hint(c, t, l10n.T("help.helpersIntro"))
		for i, h := range helpers() {
			probe := a.helperAt(i)
			// The tool names the program, and a row of hint text carries
			// what it is for: a table of statuses reads as jargon without it.
			components.Toolbar(c, "settings-program-"+h.key, func() {
				ui.Text(c, l10n.T(h.tool)).FontSize(theme.TextSmall).TextColor(t.TextMuted).Width(100)
				state := l10n.T("help.helpers.missing")
				if probe.Found() {
					state = l10n.T("help.helpers.ready")
				}
				ui.Text(c, state).FontSize(theme.TextSmall).FontWeight(500).
					TextColor(map[bool]ui.Color{true: t.TextMuted, false: t.Danger}[probe.Found()]).
					Width(72)
				ui.Text(c, programDetail(probe, h.install)).FontSize(theme.TextSmall).
					Font("SF Mono, Menlo, Consolas, monospace").TextColor(t.TextMuted).
					Grow(1).SingleLine().Tooltip(programDetail(probe, h.install))
			})
		}
		components.Toolbar(c, "settings-programs-actions", func() {
			if ui.Button(c.Key("settings-programs-retest"), l10n.T("help.helpers.retest")).Clicked() {
				a.helpersProbed = false
			}
			if ui.Button(c.Key("settings-programs-help"), l10n.T("help.helpers")).Clicked() {
				a.showHelpers()
			}
		})
	})
}

// settingsFile builds where the settings live, and the way to open them.
func (a *App) settingsFile(c *ui.Context, t *ui.Theme) {
	components.Section(c, t, "settings-file", l10n.T("settings.file"), func() {
		path := ""
		if a.store != nil {
			path = a.store.Path()
		}
		components.Toolbar(c, "settings-file-path", func() {
			shown := path
			if shown == "" {
				shown = l10n.T("settings.fileUnknown")
			}
			ui.Text(c, shown).FontSize(theme.TextSmall).
				Font("SF Mono, Menlo, Consolas, monospace").TextColor(t.TextMuted).
				Grow(1).SingleLine().Tooltip(shown)
		})
		components.Hint(c, t, l10n.Tf("settings.fileHint", map[string]any{"name": filepath.Base("settings.json")}))
		components.Toolbar(c, "settings-file-actions", func() {
			if ui.Button(c.Key("settings-open"), l10n.T("menu.openSettings")).Clicked() {
				if path != "" {
					if err := mygo.Shell.OpenPath(path); err != nil {
						a.toastError(l10n.Tf("app.settingsOpenFailed", map[string]any{"error": err.Error()}))
					}
				}
			}
			if ui.Button(c.Key("settings-reload"), l10n.T("menu.reloadSettings")).Clicked() {
				a.reloadSettings()
			}
		})
	})
}

// programDetail says where a helper is, or how to install it.
func programDetail(probe shell.Probe, install string) string {
	if probe.Found() {
		detail := probe.Path
		if probe.Version != "" {
			detail += " · " + probe.Version
		}
		return detail
	}
	return install
}
