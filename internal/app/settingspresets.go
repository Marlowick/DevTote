package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/editor/jq"
	"github.com/Marlowick/DevTote/internal/tools/editor/regexpanel"
	"github.com/Marlowick/DevTote/internal/ui/components"
	"github.com/Marlowick/DevTote/internal/ui/theme"
)

// ensurePresets loads the preset drafts once per page and again after an
// external reload or a language change. An unset list shows the panel's
// built-in defaults, so a person can see what the menu offers before
// deciding to change it.
func (t *settingsTab) ensurePresets() {
	if t.presetsLoaded {
		return
	}
	t.presetsLoaded = true
	if t.app != nil && t.app.store != nil {
		data := t.app.store.Data()
		if len(data.JQRecipes) > 0 {
			t.jqPresets = append([]settings.Recipe(nil), data.JQRecipes...)
		} else {
			t.jqPresets = defaultJQPresets()
		}
		if len(data.RegexRecipes) > 0 {
			t.regexPresets = append([]settings.RegexRecipe(nil), data.RegexRecipes...)
		} else {
			t.regexPresets = defaultRegexPresets()
		}
		return
	}
	t.jqPresets = defaultJQPresets()
	t.regexPresets = defaultRegexPresets()
}

// defaultJQPresets returns the built-in jq presets in the settings shape.
func defaultJQPresets() []settings.Recipe {
	out := make([]settings.Recipe, 0, 8)
	for _, recipe := range jq.DefaultRecipes() {
		out = append(out, settings.Recipe{Filter: recipe.Filter, Says: recipe.Says})
	}
	return out
}

// defaultRegexPresets returns the built-in regex presets in the settings
// shape, flags included.
func defaultRegexPresets() []settings.RegexRecipe {
	out := make([]settings.RegexRecipe, 0, 8)
	for _, recipe := range regexpanel.DefaultRecipes() {
		out = append(out, settings.RegexRecipe{
			Expr: recipe.Expr, Flags: recipe.Flags.String(), Says: recipe.Says,
		})
	}
	return out
}

// customJQPresets reports whether settings hold their own jq list; when
// false the built-in defaults are in use and Restore defaults is inert.
func (t *settingsTab) customJQPresets() bool {
	return t.app != nil && t.app.store != nil && len(t.app.store.Data().JQRecipes) > 0
}

func (t *settingsTab) customRegexPresets() bool {
	return t.app != nil && t.app.store != nil && len(t.app.store.Data().RegexRecipes) > 0
}

// commitJQPresets writes the draft rows to settings and applies them to the
// open editor panels. Rows with an empty filter are kept only while being
// edited; they are not written as runnable presets.
func (t *settingsTab) commitJQPresets() {
	if t.app == nil || t.app.store == nil {
		return
	}
	valid := make([]settings.Recipe, 0, len(t.jqPresets))
	for _, recipe := range t.jqPresets {
		filter := strings.TrimSpace(recipe.Filter)
		if filter == "" {
			continue
		}
		valid = append(valid, settings.Recipe{
			Filter: filter,
			Says:   strings.TrimSpace(recipe.Says),
		})
	}
	t.app.keepSettings(func() error { return t.app.store.SetRecipes(valid) })
	t.app.applyPresets()
}

func (t *settingsTab) commitRegexPresets() {
	if t.app == nil || t.app.store == nil {
		return
	}
	valid := make([]settings.RegexRecipe, 0, len(t.regexPresets))
	for _, recipe := range t.regexPresets {
		expr := strings.TrimSpace(recipe.Expr)
		if expr == "" {
			continue
		}
		valid = append(valid, settings.RegexRecipe{
			Expr:  expr,
			Flags: strings.TrimSpace(recipe.Flags),
			Says:  strings.TrimSpace(recipe.Says),
		})
	}
	t.app.keepSettings(func() error { return t.app.store.SetRegexRecipes(valid) })
	t.app.applyPresets()
}

func (t *settingsTab) resetJQPresets() {
	t.jqPresets = defaultJQPresets()
	if t.app != nil && t.app.store != nil {
		t.app.keepSettings(func() error { return t.app.store.SetRecipes(nil) })
		t.app.applyPresets()
	}
}

func (t *settingsTab) resetRegexPresets() {
	t.regexPresets = defaultRegexPresets()
	if t.app != nil && t.app.store != nil {
		t.app.keepSettings(func() error { return t.app.store.SetRegexRecipes(nil) })
		t.app.applyPresets()
	}
}

func (t *settingsTab) removeJQPreset(i int) {
	if i < 0 || i >= len(t.jqPresets) {
		return
	}
	t.jqPresets = append(t.jqPresets[:i], t.jqPresets[i+1:]...)
	if len(t.jqPresets) == 0 {
		t.resetJQPresets()
		return
	}
	t.commitJQPresets()
}

func (t *settingsTab) removeRegexPreset(i int) {
	if i < 0 || i >= len(t.regexPresets) {
		return
	}
	t.regexPresets = append(t.regexPresets[:i], t.regexPresets[i+1:]...)
	if len(t.regexPresets) == 0 {
		t.resetRegexPresets()
		return
	}
	t.commitRegexPresets()
}

// settingsJQPresets builds the jq presets editor: each row is the filter
// and the line the jq panel shows beside it in its Presets menu.
func (t *settingsTab) settingsJQPresets(c *ui.Context, th *ui.Theme) {
	settingsSection(c, th, "settings-jq-presets", l10n.T("settings.jqPresets"), func() {
		components.Hint(c, th, l10n.T("settings.jqPresetsIntro"))
		presetHead(c, th, "jq-presets-head", []presetColumn{
			{label: l10n.T("settings.presetFilter"), width: 280},
			{label: l10n.T("settings.presetDescription"), grow: true},
			{width: presetRemoveWidth},
		})
		remove := -1
		for i := range t.jqPresets {
			i := i
			recipe := &t.jqPresets[i]
			row := ui.Row(c.Key(fmt.Sprintf("jq-preset-%d", i))).FillWidth().Shrink(0).
				Gap(8).AlignItems(ui.Center)
			row.Children(func() {
				filter := ui.TextInput(c.Key(fmt.Sprintf("jq-preset-filter-%d", i)), &recipe.Filter).
					Label(l10n.T("settings.presetFilter")).
					Placeholder(l10n.T("settings.presetFilter")).
					Font("SF Mono, Menlo, Consolas, monospace").FontSize(12).
					Height(30).Width(280).Radius(theme.RadiusSmall)
				if filter.Changed() {
					t.commitJQPresets()
				}
				says := ui.TextInput(c.Key(fmt.Sprintf("jq-preset-says-%d", i)), &recipe.Says).
					Label(l10n.T("settings.presetDescription")).
					Placeholder(l10n.T("settings.presetDescription")).
					FontSize(12).Height(30).Grow(1).MinWidth(0).Radius(theme.RadiusSmall)
				if says.Changed() {
					t.commitJQPresets()
				}
				if ui.Button(c.Key(fmt.Sprintf("jq-preset-remove-%d", i)), l10n.T("settings.removePreset")).
					Height(28).Width(presetRemoveWidth).Clicked() {
					remove = i
				}
			})
		}
		if remove >= 0 {
			t.removeJQPreset(remove)
		}
		components.Toolbar(c, "settings-jq-presets-actions", func() {
			if ui.Button(c.Key("jq-preset-add"), l10n.T("settings.addJQPreset")).Height(28).Clicked() {
				t.jqPresets = append(t.jqPresets, settings.Recipe{})
			}
			restore := ui.Button(c.Key("jq-preset-reset"), l10n.T("settings.restoreDefaults")).Height(28)
			restore.Disabled(!t.customJQPresets())
			if restore.Clicked() {
				t.resetJQPresets()
			}
		})
	})
}

// settingsRegexPresets builds the regex presets editor: expression, flags
// (i, m, s, U) and the line shown beside it in the Presets menu.
func (t *settingsTab) settingsRegexPresets(c *ui.Context, th *ui.Theme) {
	settingsSection(c, th, "settings-regex-presets", l10n.T("settings.regexPresets"), func() {
		components.Hint(c, th, l10n.T("settings.regexPresetsIntro"))
		presetHead(c, th, "regex-presets-head", []presetColumn{
			{label: l10n.T("settings.presetExpression"), width: 240},
			{label: l10n.T("regex.flags"), width: 64},
			{label: l10n.T("settings.presetDescription"), grow: true},
			{width: presetRemoveWidth},
		})
		remove := -1
		for i := range t.regexPresets {
			i := i
			recipe := &t.regexPresets[i]
			row := ui.Row(c.Key(fmt.Sprintf("regex-preset-%d", i))).FillWidth().Shrink(0).
				Gap(8).AlignItems(ui.Center)
			row.Children(func() {
				expr := ui.TextInput(c.Key(fmt.Sprintf("regex-preset-expr-%d", i)), &recipe.Expr).
					Label(l10n.T("settings.presetExpression")).
					Placeholder(l10n.T("settings.presetExpression")).
					Font("SF Mono, Menlo, Consolas, monospace").FontSize(12).
					Height(30).Width(240).Radius(theme.RadiusSmall)
				if expr.Changed() {
					t.commitRegexPresets()
				}
				flags := ui.TextInput(c.Key(fmt.Sprintf("regex-preset-flags-%d", i)), &recipe.Flags).
					Label(l10n.T("regex.flags")).
					Placeholder("imsU").
					Font("SF Mono, Menlo, Consolas, monospace").FontSize(12).
					Height(30).Width(64).Radius(theme.RadiusSmall)
				if flags.Changed() {
					t.commitRegexPresets()
				}
				says := ui.TextInput(c.Key(fmt.Sprintf("regex-preset-says-%d", i)), &recipe.Says).
					Label(l10n.T("settings.presetDescription")).
					Placeholder(l10n.T("settings.presetDescription")).
					FontSize(12).Height(30).Grow(1).MinWidth(0).Radius(theme.RadiusSmall)
				if says.Changed() {
					t.commitRegexPresets()
				}
				if ui.Button(c.Key(fmt.Sprintf("regex-preset-remove-%d", i)), l10n.T("settings.removePreset")).
					Height(28).Width(presetRemoveWidth).Clicked() {
					remove = i
				}
			})
		}
		if remove >= 0 {
			t.removeRegexPreset(remove)
		}
		components.Toolbar(c, "settings-regex-presets-actions", func() {
			if ui.Button(c.Key("regex-preset-add"), l10n.T("settings.addRegexPreset")).Height(28).Clicked() {
				t.regexPresets = append(t.regexPresets, settings.RegexRecipe{})
			}
			restore := ui.Button(c.Key("regex-preset-reset"), l10n.T("settings.restoreDefaults")).Height(28)
			restore.Disabled(!t.customRegexPresets())
			if restore.Clicked() {
				t.resetRegexPresets()
			}
		})
	})
}

// presetRemoveWidth keeps the remove buttons and the blank header column
// the same width, so every preset field lines up down the page.
const presetRemoveWidth float32 = 96

// presetColumn describes one column of a preset editor header.
type presetColumn struct {
	label string
	width float32
	grow  bool
}

func presetHead(c *ui.Context, th *ui.Theme, key string, columns []presetColumn) {
	ui.Row(c.Key(key)).FillWidth().Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
		for _, column := range columns {
			if column.label == "" {
				ui.Box(c).Shrink(0).Width(column.width)
				continue
			}
			text := ui.Text(c, column.label).FontSize(theme.TextCaption).
				TextColor(th.TextMuted).SingleLine()
			if column.grow {
				text.Grow(1).MinWidth(0)
			} else {
				text.Shrink(0).Width(column.width)
			}
		}
	})
}
