package diff

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
)

// numberField builds a number that is typed in a field of the given width,
// with a pair of arrows beside it to step it: the arrows are what a field of
// figures has, rather than the two buttons a number input puts at its sides.
//
// It reads the value, shows what is typed as soon as it is a number in
// range, and calls onChange with the new value, so that the caller compares
// again.
func numberField(c *ui.Context, key, label string, value *float64, lo, hi, step float64, onChange func()) {
	text := formatInt(*value)
	ui.Row(c.Key(key)).Shrink(0).Gap(2).AlignItems(ui.Center).Children(func() {
		field := ui.TextInput(c.Key(key+"-field"), &text).Width(44).Radius(uitheme.RadiusSmall)
		field.Label(label)
		if field.Changed() {
			if v, err := strconv.ParseFloat(strings.TrimSpace(text), 64); err == nil && v >= lo && v <= hi && v != *value {
				*value = v
				onChange()
			}
		}
		// What the app set, or what was typed, shown in full once the
		// field loses the focus.
		if !field.Focused() {
			text = formatInt(*value)
		}
		before := *value
		ui.Stepper(c.Key(key+"-step"), value, lo, hi, step).Label(label)
		if *value != before {
			onChange()
		}
	})
}

// formatInt writes a count of spaces or a level as a whole number.
func formatInt(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
