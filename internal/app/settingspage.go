package app

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/components"
	"github.com/Marlowick/DevTote/internal/ui/icons"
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
	// jqPresets and regexPresets are the draft lists the page edits, as
	// the panels receive them. presetsLoaded says whether they have been
	// read from the store yet, false until the first frame and after an
	// external reload.
	jqPresets     []settings.Recipe
	regexPresets  []settings.RegexRecipe
	presetsLoaded bool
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
	t.ensurePresets()
	th := c.Theme()
	// A quiet canvas with raised cards gives the page three clear levels:
	// the page title, the grouped cards, and the rows inside each card.
	components.Panel(c, "settings", func() {
		ui.Row(c.Key("settings-center")).FillWidth().Justify(ui.Center).Children(func() {
			ui.Column(c.Key("settings-page")).FillWidth().MinWidth(0).MaxWidth(820).
				Gap(16).Children(func() {
				ui.Row(c.Key("settings-header")).FillWidth().Gap(12).AlignItems(ui.Center).
					PaddingBottom(4).Children(func() {
					mark := ui.Box(c.Key("settings-mark")).Size(40, 40).Center().
						Radius(theme.RadiusMedium).Background(theme.SecondaryContainer(th))
					mark.Children(func() {
						ui.Icon(c, icons.Settings).Size(20, 20).
							TextColor(theme.OnSecondaryContainer(th))
					})
					ui.Column(c.Key("settings-heading")).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, l10n.T("settings.title")).FontSize(theme.TextDisplay).
							FontWeight(600).TextColor(th.Text)
						ui.Text(c, l10n.T("settings.subtitle")).FontSize(theme.TextSmall).
							TextColor(th.TextMuted).Wrap()
					})
				})
				a.settingsAppearance(c, th)
				a.settingsNotes(c, th)
				t.settingsJQPresets(c, th)
				t.settingsRegexPresets(c, th)
				a.settingsPrograms(c, th)
				a.settingsFile(c, th)
			})
		})
	}).Background(theme.SurfaceLow(th))
}

// settingsSection builds one card of the settings page: a titled surface on
// the quiet canvas, with its rows grouped inside instead of running flat
// down the page.
func settingsSection(c *ui.Context, t *ui.Theme, key, title string, body func()) {
	card := ui.Column(c.Key(key)).FillWidth().Shrink(0).Gap(12).
		Padding(16).Radius(theme.RadiusMedium).
		Background(theme.Card(t)).Border(1, theme.CardBorder(t))
	card.Children(func() {
		ui.Text(c, title).FontSize(theme.TextTitle).FontWeight(600).TextColor(t.Text)
		body()
	})
}

// settingsSegmented builds a compact one-of-many choice as a segmented
// control: it gives the selected value a quiet raised face instead of a
// row of competing primary buttons, and carries radio-group semantics.
func settingsSegmented(c *ui.Context, key, label string, labels []string, selected int, choose func(int)) {
	if selected < 0 || selected >= len(labels) {
		selected = 0
	}
	choice := ui.Segmented(c.Key(key), &selected, labels...)
	choice.Label(label)
	if choice.Changed() {
		choose(selected)
	}
}

// settingsAppearance builds the language, appearance and type choices.
func (a *App) settingsAppearance(c *ui.Context, t *ui.Theme) {
	settingsSection(c, t, "settings-appearance", l10n.T("settings.appearance"), func() {
		components.Toolbar(c, "settings-theme", func() {
			ui.Text(c, l10n.T("settings.theme")).FontSize(theme.TextSmall).
				TextColor(t.TextMuted).Width(120)
			values := []string{themeSystem, themeLight, themeDark}
			labels := []string{l10n.T("theme.system"), l10n.T("theme.light"), l10n.T("theme.dark")}
			selected := 0
			current := a.themeChoice()
			for i, value := range values {
				if value == current {
					selected = i
				}
			}
			settingsSegmented(c, "theme-choice", l10n.T("settings.theme"), labels, selected, func(i int) {
				a.setTheme(values[i])
			})
			ui.Box(c).Grow(1)
		})
		components.Toolbar(c, "settings-language", func() {
			ui.Text(c, l10n.T("settings.language")).FontSize(theme.TextSmall).
				TextColor(t.TextMuted).Width(120)
			values := []string{cmdLangSystem, cmdLangEnglish, cmdLangChinese}
			labels := []string{l10n.T("language.system"), l10n.T("language.en"), l10n.T("language.zhHans")}
			selected := 0
			for i, value := range values {
				if a.languageChecked(value) {
					selected = i
				}
			}
			settingsSegmented(c, "language-choice", l10n.T("settings.language"), labels, selected, func(i int) {
				a.setLanguage(values[i])
			})
			ui.Box(c).Grow(1)
		})
		components.Toolbar(c, "settings-font", func() {
			ui.Text(c, l10n.T("settings.font")).FontSize(theme.TextSmall).
				TextColor(t.TextMuted).Width(120)
			name := theme.UIFont()
			if name == "" {
				name = l10n.T("font.system")
			}
			ui.Text(c, name).FontSize(theme.TextBody).Grow(1).SingleLine().Tooltip(name)
			if ui.Button(c.Key("settings-font-choose"), l10n.T("settings.choose")).Height(28).Clicked() {
				a.openFontPicker()
			}
		})
	})
}

// settingsNotes builds the notes folder and what happens to it.
func (a *App) settingsNotes(c *ui.Context, t *ui.Theme) {
	settingsSection(c, t, "settings-notes", l10n.T("settings.notes"), func() {
		chosen := a.notesFolderChosen()
		components.Toolbar(c, "settings-notes-dir", func() {
			ui.Text(c, l10n.T("settings.notesFolder")).FontSize(theme.TextSmall).
				TextColor(t.TextMuted).Width(120)
			shown := chosen
			if shown == "" {
				shown = l10n.T("settings.notesNotChosen")
			}
			ui.Text(c, shown).FontSize(theme.TextSmall).
				Font("SF Mono, Menlo, Consolas, monospace").Grow(1).SingleLine().
				Tooltip(shown).Selectable()
			if ui.Button(c.Key("settings-notes-choose"), l10n.T("settings.choose")).Height(28).Clicked() {
				a.chooseNotesFolder()
			}
		})
		if chosen == "" {
			components.Hint(c, t, l10n.T("settings.notesHintUnset"))
		} else {
			components.Hint(c, t, l10n.T("settings.notesHint"))
		}
		components.Toolbar(c, "settings-notes-actions", func() {
			reindex := ui.Button(c.Key("settings-notes-reindex"), l10n.T("command.reindexNotes.title")).Height(28)
			reindex.Disabled(chosen == "")
			if reindex.Clicked() {
				a.reindex()
			}
			open := ui.Button(c.Key("settings-notes-open"), l10n.T("command.openNotesFolder.title")).Height(28)
			open.Disabled(chosen == "")
			if open.Clicked() {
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

// settingsPrograms builds the optional programs the tools can call, with
// each one's status and path, the install command when it is missing, and
// the controls to point at one or check again. All program settings live on
// this page, as in any desktop app; Help is for documentation and keys.
func (a *App) settingsPrograms(c *ui.Context, t *ui.Theme) {
	probed, probing := a.helpersState()
	if !probed && !probing {
		a.probeHelpers()
	}
	settingsSection(c, t, "settings-programs", l10n.T("settings.programs"), func() {
		components.Hint(c, t, l10n.T("help.helpersIntro"))
		for i, h := range helpers() {
			i, h := i, h
			probe, done := a.helperState(i)
			block := ui.Column(c.Key("settings-program-" + h.key)).FillWidth().Shrink(0).Gap(4)
			block.Children(func() {
				components.Toolbar(c, "settings-program-row-"+h.key, func() {
					// The tool names the program, and a row of hint text
					// carries what it is for: a table of statuses reads as
					// jargon without it.
					ui.Text(c, l10n.T(h.tool)).FontSize(theme.TextSmall).TextColor(t.TextMuted).Width(100)
					state, ink := helperStateText(t, probe, done)
					ui.Text(c, state).FontSize(theme.TextSmall).FontWeight(500).
						TextColor(ink).Width(76)
					detail := ""
					if done {
						detail = helperDetail(probe, h.install)
					}
					ui.Text(c, detail).FontSize(theme.TextSmall).
						Font("SF Mono, Menlo, Consolas, monospace").TextColor(t.TextMuted).
						Grow(1).MinWidth(0).SingleLine().Tooltip(detail).Selectable()
					if done && !probe.Found() && h.install != "" {
						copyInstall := ui.Button(c.Key("settings-program-copy-"+h.key), l10n.T("help.helpers.copy")).Height(28)
						copyInstall.Label(l10n.T("help.helpers.copy"))
						if copyInstall.Clicked() {
							c.Services().WriteClipboard(h.install)
						}
					}
					if h.key != "jq" {
						if ui.Button(c.Key("settings-program-change-"+h.key), l10n.T("settings.choosePath")).Height(28).
							Clicked() {
							a.chooseHelperProgram(h)
						}
						if a.helperConfigured(h.key) {
							if ui.Button(c.Key("settings-program-reset-"+h.key), l10n.T("settings.resetPath")).Height(28).
								Clicked() {
								a.setHelperCommand(h.key, "")
							}
						}
					}
				})
				if done && !probe.Found() && h.key == "plantuml" {
					components.Hint(c, t, l10n.T("help.helpers.plantumlJava"))
				}
			})
		}
		components.Toolbar(c, "settings-programs-actions", func() {
			if ui.Button(c.Key("settings-programs-retest"), l10n.T("help.helpers.retest")).Height(28).Clicked() {
				a.checkHelpersAgain()
			}
		})
		components.Hint(c, t, strings.TrimSpace(l10n.T("help.helpersHint")))
	})
}

// settingsFile builds where the settings live, and the way to open them.
func (a *App) settingsFile(c *ui.Context, t *ui.Theme) {
	settingsSection(c, t, "settings-file", l10n.T("settings.file"), func() {
		path := ""
		if a.store != nil {
			path = a.store.Path()
		}
		shown := path
		if shown == "" {
			shown = l10n.T("settings.fileUnknown")
		}
		pathBox := ui.Row(c.Key("settings-file-path")).FillWidth().Shrink(0).
			Padding(8, 10).Radius(theme.RadiusSmall).
			Background(theme.SurfaceLow(t)).Border(1, theme.OutlineVariant(t))
		pathBox.Children(func() {
			ui.Text(c, shown).FontSize(theme.TextSmall).
				Font("SF Mono, Menlo, Consolas, monospace").TextColor(t.TextMuted).
				Grow(1).MinWidth(0).SingleLine().Selectable().Tooltip(shown)
		})
		components.Hint(c, t, l10n.Tf("settings.fileHint", map[string]any{"name": filepath.Base("settings.json")}))
		components.Toolbar(c, "settings-file-actions", func() {
			if ui.Button(c.Key("settings-open"), l10n.T("menu.openSettings")).Height(28).Clicked() {
				if path != "" {
					if err := mygo.Shell.OpenPath(path); err != nil {
						a.toastError(l10n.Tf("app.settingsOpenFailed", map[string]any{"error": err.Error()}))
					}
				}
			}
			if ui.Button(c.Key("settings-reload"), l10n.T("menu.reloadSettings")).Height(28).Clicked() {
				a.reloadSettings()
			}
		})
	})
}
