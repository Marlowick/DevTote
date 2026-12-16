// Package timeconv is the time tool: a moment typed in, its forms out.
//
// It is a tab of its own, as the diff is: a time is looked at on its own
// rather than beside a document, and a tab keeps what was typed while
// another tab is read.
package timeconv

import (
	"strings"
	"time"

	"github.com/Marlowick/DevTote/internal/ui/components"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/convert"
	"github.com/Marlowick/DevTote/internal/l10n"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// Tab is one conversion.
type Tab struct {
	id     workspace.TabID
	number int

	// input is what is typed: a timestamp, or a date.
	input string
	// editing shows the box the text is typed in, which the fields close
	// once a moment reads.
	editing bool

	// now is when the entry was last read, which the relative time is
	// measured from.
	now time.Time
	// copied names the form last copied, which says so for a moment.
	copied string
}

// Opener is what a factory asks for the tabs already open, to number the
// one it makes.
type Opener interface {
	Tabs() []workspace.Tab
}

// New returns a factory that makes a time tab, named after the ones already
// open.
func New(o Opener) workspace.Factory {
	return func(id workspace.TabID) (workspace.Tab, error) {
		return &Tab{
			id:      id,
			number:  nextNumber(o),
			editing: true,
			now:     time.Now(),
		}, nil
	}
}

// nextNumber numbers the conversions already open.
func nextNumber(o Opener) int {
	n := 1
	for _, tab := range o.Tabs() {
		if _, ok := tab.(*Tab); ok {
			n++
		}
	}
	return n
}

// ID implements workspace.Tab.
func (t *Tab) ID() workspace.TabID { return t.id }

// Title implements workspace.Tab.
func (t *Tab) Title() string {
	if t.number <= 1 {
		return l10n.T("time.title")
	}
	return l10n.Tf("time.numbered", map[string]any{"number": t.number})
}

// Kind implements workspace.Tab.
func (t *Tab) Kind() workspace.Kind { return workspace.KindTool }

// Close implements workspace.Tab.
func (t *Tab) Close() error { return nil }

// View implements workspace.Tab: a box to type a moment in, and its forms
// under it.
//
// The forms are rows of a table rather than a column of labels: a time has
// ten forms, each with a name as long as the next, and a table lines them
// up to be read and copied.
func (t *Tab) View(c *ui.Context) {
	theme := c.Theme()
	forms, moment, err := convert.Times(t.input)
	components.Panel(c, "time", func() {
		t.viewInput(c, theme)
		switch {
		case strings.TrimSpace(t.input) == "":
			components.Hint(c, theme, l10n.T("time.hint"))
		case err != nil:
			components.Error(c, theme, "time-error", l10n.Tf("time.invalid", map[string]any{"input": t.input}))
		default:
			components.Section(c, theme, "time-moment", "", func() {
				ui.Text(c, moment.Local().Format("2006-01-02 15:04:05 MST")).
					FontSize(15).Bold().TextColor(theme.Text)
			})
			t.viewForms(c, theme, forms, moment)
		}
	})
}

// viewInput builds the box the moment is typed in.
func (t *Tab) viewInput(c *ui.Context, theme *ui.Theme) {
	components.Toolbar(c, "time-input", func() {
		// A GitHub input: the canvas inside its border, rather than a bare
		// line on the page.
		box := ui.TextInput(c.Key("input"), &t.input).
			Placeholder("2024-03-15 10:30:00, or 1710469800").
			FontSize(13).Width(340).AutoFocus()
		components.Field(c, theme, "input", box)
		box.Label(l10n.T("time.moment"))
		if box.Changed() {
			// The relative time is measured from now, which a new moment
			// makes worth reading again.
			t.now = time.Now()
		}
		if ui.Button(c.Key("now"), l10n.T("time.now")).Clicked() {
			t.input = time.Now().Format("2006-01-02 15:04:05")
			t.now = time.Now()
		}
	})
}

// viewForms builds the moment in each form: a row per form, its name beside
// its value, the value selected and copied as it is.
func (t *Tab) viewForms(c *ui.Context, theme *ui.Theme, forms []convert.TimeForm, moment time.Time) {
	now := t.now
	if now.IsZero() {
		now = time.Now()
	}
	ui.Column(c.Key("time-forms")).Shrink(0).Gap(1).Children(func() {
		for _, f := range forms {
			name, value := localizedForm(f, now, moment)
			row := ui.Row(c.Key("form-"+f.Name)).Shrink(0).FillWidth().
				Padding(6, 10).Radius(uitheme.RadiusSmall).Gap(12).AlignItems(ui.Center).
				Focusable().Role(ui.RoleButton).Cursor(ui.CursorPointer).
				Label(name + ": " + value).Tooltip(l10n.T("time.copyHint"))
			row.Children(func() {
				ui.Text(c, name).FontSize(11).TextColor(theme.TextMuted).Width(110)
				ui.Text(c, value).FontSize(13).Selectable().Grow(1)
				if t.copied == f.Name {
					ui.Text(c, l10n.T("time.copied")).FontSize(11).TextColor(theme.TextMuted)
				}
			})
			if row.Hovered() {
				row.Background(uitheme.SurfaceHigh(theme))
			}
			// A press copies the value, which is what a person wants of a
			// form: the one they need, in the field they paste it into.
			if row.Clicked() {
				mygo.Clipboard.WriteText(value)
				t.copied = f.Name
			}
		}
	})
}

// localizedForm keeps protocol names and values intact while localizing
// DevTote's display-only names, weekdays, and relative-time wording.
func localizedForm(f convert.TimeForm, now, moment time.Time) (name, value string) {
	name, value = f.Name, f.Value
	switch f.Name {
	case "Local":
		name = l10n.T("time.form.local")
	case "Date":
		name = l10n.T("time.form.date")
	case "Time":
		name = l10n.T("time.form.time")
	case "Weekday":
		name = l10n.T("time.form.weekday")
		value = l10n.T("time.weekday." + itoa(int(moment.Local().Weekday())))
	case "Relative":
		name = l10n.T("time.form.relative")
		value = relativeTime(now, moment)
	}
	return name, value
}

func relativeTime(now, moment time.Time) string {
	d := now.Sub(moment)
	ahead := d < 0
	if ahead {
		d = -d
	}
	var phrase string
	switch {
	case d < time.Minute:
		phrase = l10n.T("time.relative.lessMinute")
	case d < time.Hour:
		phrase = l10n.Tf("time.relative.minutes", map[string]any{"count": int(d.Minutes())})
	case d < 24*time.Hour:
		phrase = l10n.Tf("time.relative.hours", map[string]any{"count": int(d.Hours())})
	case d < 30*24*time.Hour:
		phrase = l10n.Tf("time.relative.days", map[string]any{"count": int(d.Hours() / 24)})
	case d < 365*24*time.Hour:
		phrase = l10n.Tf("time.relative.months", map[string]any{"count": int(d.Hours() / (24 * 30))})
	default:
		phrase = l10n.Tf("time.relative.years", map[string]any{"count": int(d.Hours() / (24 * 365))})
	}
	key := "time.relative.past"
	if ahead {
		key = "time.relative.future"
	}
	return l10n.Tf(key, map[string]any{"time": phrase})
}

// itoa writes i in decimal.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte('0' + i%10)
		i /= 10
	}
	return string(b[p:])
}

// SetInput puts a moment in the box, for tests and for a command that fills
// it.
func (t *Tab) SetInput(text string) { t.input = text }
