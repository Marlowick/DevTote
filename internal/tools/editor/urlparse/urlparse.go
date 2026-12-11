// Package urlparse is the editor's URL panel: the URL on the left, taken
// apart on the right.
//
// It reads and writes: a field edited in the panel is written back into the
// document on the left as the panel saves, so that a query parameter is
// changed where it is named rather than in the URL's escaped text.
package urlparse

import (
	"sort"
	"strings"

	"github.com/Marlowick/DevTote/internal/ui/components"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/urlx"
	"github.com/Marlowick/DevTote/internal/l10n"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
)

// State is the panel's state, kept by the editor across frames.
type State struct {
	// parts is the URL as the panel last read it, which its fields edit.
	parts urlx.Parts
	// read is the text the parts were read from, so that a change on the
	// left is read again and no other change is.
	read string
	// err says what did not read, when the text is not a URL.
	err error
	// dirty says a field was edited since the URL was read.
	dirty bool
	// showSorted sorts the query by name, which a long one needs.
	showSorted bool
	// editing names the value being edited — "scheme", "p3-name" — and is
	// empty when every field shows what it holds.
	editing string
	// path is the path as one line, which the field edits: the segments
	// follow it as it is written.
	path string
	// editKey is the parameter being added, when a row is open for it.
	adding bool
	newP   urlx.Param
	// saveRequested says Apply was pressed, which the editor reads to
	// write the URL into its text.
	saveRequested bool
}

// View builds the panel: the URL's parts, each editable, and what to do
// with them.
//
// It returns the URL to write back into the document when a field was
// edited and saved, and "" otherwise: the panel does not touch the document
// itself, which the editor it belongs to does.
func (s *State) View(c *ui.Context, document string) (save string, ok bool) {
	theme := c.Theme()
	s.sync(document)
	components.Panel(c, "url", func() {
		if s.err != nil {
			// A URL that does not read is a fault, and says so in the
			// color of one: gray text the same as any other leaves a
			// person reading it as a remark.
			components.Error(c, theme, "url-error", l10n.Tf("url.invalid", map[string]any{"error": s.err.Error()}))
			return
		}
		if s.parts.Raw == "" {
			components.Empty(c, theme, "url-idle", l10n.T("url.empty.title"),
				l10n.T("url.empty.body"), nil)
			return
		}
		s.viewMain(c, theme)
		s.viewQuery(c, theme)
		s.viewActions(c, theme)
	})
	if s.saveRequested {
		s.saveRequested = false
		return s.parts.String(), true
	}
	return "", false
}

// sync reads the document again when it changed, unless the panel has
// edits of its own to keep: a field being typed in is not overwritten by
// what the document still says.
func (s *State) sync(document string) {
	text := firstURL(document)
	if text == s.read {
		return
	}
	s.read = text
	s.dirty = false
	p := urlx.Parse(text)
	// A text that does not read as a URL is reported rather than shown as
	// the parts of the one before.
	if p.Err != nil {
		s.err = p.Err
		s.parts = urlx.Parts{Raw: text}
		return
	}
	s.err = nil
	s.parts = p
	s.path = p.Path
}

// firstURL returns the URL the document holds: its first line that is one,
// so that a log line or a comment around it does not stop the panel.
func firstURL(text string) string {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		return line
	}
	return ""
}

// viewMain builds the URL's outline: its scheme, authority, path and
// fragment, each shown as it reads and edited only once its Edit is
// pressed.
func (s *State) viewMain(c *ui.Context, theme *ui.Theme) {
	s.field(c, theme, "scheme", &s.parts.Scheme, "https")
	s.field(c, theme, "host", &s.parts.Host, l10n.T("url.placeholder.host"))
	s.field(c, theme, "port", &s.parts.Port, l10n.T("url.placeholder.port"))
	s.field(c, theme, "path", &s.path, l10n.T("url.placeholder.path"))
	s.field(c, theme, "fragment", &s.parts.Fragment, l10n.T("url.placeholder.fragment"))
}

// field builds one labelled field of the panel.
func (s *State) field(c *ui.Context, theme *ui.Theme, name string, value *string, placeholder string) {
	label := l10n.T("url.field." + name)
	ui.Row(c.Key("field-" + name)).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(theme.TextMuted).Width(58)
		in := components.Field(c, theme, "in-"+name,
			ui.TextInput(c.Key("in-"+name), value).Radius(uitheme.RadiusSmall).
				Placeholder(placeholder).FontSize(12))
		in.Label(label)
		if in.Changed() {
			s.edited()
			if name == "path" {
				s.parts.Paths = splitPath(*value)
			}
		}
	})
}

// splitPath splits a path into its segments, as the URL carries them.
func splitPath(p string) []string {
	p = strings.TrimPrefix(strings.TrimSpace(p), "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

// viewQuery builds the query's parameters one by one, in the order the URL
// writes them, or in name order when that is asked for.
//
// A name that appears twice is two rows: the URL carries two parameters,
// and a list that folded them into one would lose the second's value. The
// rows are the URL's own, in its own order, so that the list reads as the
// query does.
func (s *State) viewQuery(c *ui.Context, theme *ui.Theme) {
	params := s.ordered()
	ui.Column(c.Key("query")).Shrink(0).Gap(3).Children(func() {
		ui.Row(c.Key("query-title")).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, l10n.T("url.query")).FontSize(11).TextColor(theme.TextMuted).Width(58)
			ui.Textf(c, "%d", len(params)).FontSize(11).TextColor(theme.TextMuted)
			ui.Box(c).Grow(1)
			// The order: the URL's own, or by name. A press flips it, and
			// the URL keeps its own order whatever the list shows.
			sort := ui.Box(c.Key("sort")).Padding(3, 9).Radius(uitheme.RadiusSmall).
				Focusable().Role(ui.RoleButton).Label(l10n.T("url.sortHint"))
			sort.Children(func() {
				label := l10n.T("url.urlOrder")
				if s.showSorted {
					label = "A→Z"
				}
				ui.Text(c, label).FontSize(11).TextColor(theme.TextMuted)
			})
			if s.showSorted {
				sort.Background(uitheme.SurfaceHigh(theme))
			}
			if sort.Clicked() {
				s.showSorted = !s.showSorted
			}
			add := ui.Box(c.Key("add")).Padding(3, 9).Radius(uitheme.RadiusSmall).
				Focusable().Role(ui.RoleButton).Label(l10n.T("url.addParam"))
			add.Children(func() { ui.Text(c, "+").FontSize(11).TextColor(theme.TextMuted) })
			if add.Hovered() {
				add.Background(uitheme.SurfaceHigh(theme))
			}
			if add.Clicked() {
				s.adding = true
				s.editing = ""
			}
		})

		if s.adding {
			s.viewParamRow(c, theme, -1, &s.newP)
		}
		for _, at := range params {
			s.viewParamRow(c, theme, at, &s.parts.Query[at])
		}
	})
}

// ordered returns the places of the query's parameters in the order the
// list shows them: their own, or their names'.
func (s *State) ordered() []int {
	places := make([]int, len(s.parts.Query))
	for i := range places {
		places[i] = i
	}
	if !s.showSorted {
		return places
	}
	// Sorted by name, and by value for the names that repeat, so that the
	// order is the same every frame.
	sort.SliceStable(places, func(a, b int) bool {
		pa, pb := s.parts.Query[places[a]], s.parts.Query[places[b]]
		if pa.Name != pb.Name {
			return pa.Name < pb.Name
		}
		return pa.Value < pb.Value
	})
	return places
}

// viewParamRow builds one parameter: its name, its value, and the buttons
// that edit it and take it out. row is its place in the query, -1 for the
// row being added.
func (s *State) viewParamRow(c *ui.Context, theme *ui.Theme, row int, p *urlx.Param) {
	key := "p-" + itoa(row)
	valueKey := key + "-value"
	ui.Column(c.Key(key)).Shrink(0).Gap(2).Children(func() {
		// The name, and the buttons that act on this parameter.
		ui.Row(c.Key("row")).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
			s.viewName(c, theme, key, row, p)
			if p.LooksJSON() {
				ui.Text(c, "JSON").FontSize(11).TextColor(theme.TextMuted)
			}
			ui.Box(c).Grow(1)
			s.viewValueButtons(c, theme, valueKey, p)
			if row >= 0 {
				remove := ui.Box(c.Key("remove")).Padding(3, 8).Radius(uitheme.RadiusSmall).
					Focusable().Role(ui.RoleButton).
					Label(l10n.Tf("url.removeParam", map[string]any{"name": p.Name}))
				remove.Children(func() {
					ui.Text(c, l10n.T("url.remove")).FontSize(11).TextColor(theme.TextMuted)
				})
				if remove.Hovered() {
					remove.Background(uitheme.SurfaceHigh(theme))
				}
				if remove.Clicked() {
					s.removeParam(*p)
					return
				}
			}
		})
		// The value: what it holds, wrapped over as many lines as it
		// takes, so that a long one — an escaped object, a sentence —
		// reads whole rather than cut at the panel's width. It is a box
		// of its own, and only an Edit turns it into one to type in.
		ui.Row(c.Key("value-line")).Shrink(0).FillWidth().Padding(0, 0, 0, 66).
			Children(func() {
				if s.editing == valueKey {
					box := ui.TextAreaBase(c.Key("value-box"), &p.Value)
					box.Lines(1, 10)
					box.Padding(6, 8).Radius(uitheme.RadiusSmall).Background(uitheme.SurfaceHigh(theme)).
						Border(1, theme.Border).FontSize(12)
					box.Label(l10n.Tf("url.paramValue", map[string]any{"name": p.Name}))
					box.AutoFocus()
					box.Wrap()
					if box.Changed() {
						s.edited()
					}
					return
				}
				shown := p.Value
				if shown == "" {
					shown = "—"
				}
				ui.Text(c, shown).FontSize(11).Wrap()
			})
	})
	if row < 0 && p.Name != "" {
		s.addParam(*p)
	}
}

// viewName builds the parameter's name: what it reads, or its box while it
// is edited.
func (s *State) viewName(c *ui.Context, theme *ui.Theme, key string, row int, p *urlx.Param) {
	nameKey := key + "-name"
	if s.editing == nameKey {
		in := ui.TextInput(c.Key("name-in"), &p.Name).Width(120).FontSize(12).Radius(uitheme.RadiusSmall)
		in.Label(l10n.T("url.paramName"))
		in.AutoFocus()
		if in.Changed() {
			s.edited()
		}
		return
	}
	row2 := ui.Box(c.Key("name")).Width(120).Padding(5, 8).Radius(uitheme.RadiusSmall).
		Focusable().Role(ui.RoleButton).Label(l10n.Tf("url.editName", map[string]any{"name": p.Name}))
	row2.Children(func() { ui.Text(c, p.Name).FontSize(12).SingleLine() })
	if row2.Hovered() {
		row2.Background(uitheme.SurfaceHigh(theme))
	}
	if row2.Clicked() {
		s.editing = nameKey
	}
}

// viewValueButtons builds Edit and ×, which act on a parameter's value: Edit
// opens it to be typed in, and × empties it.
func (s *State) viewValueButtons(c *ui.Context, theme *ui.Theme, valueKey string, p *urlx.Param) {
	edit := ui.Box(c.Key("edit")).Padding(3, 9).Radius(uitheme.RadiusSmall).
		Focusable().Role(ui.RoleButton).Label(l10n.Tf("url.editValue", map[string]any{"name": p.Name}))
	edit.Children(func() { ui.Text(c, l10n.T("url.edit")).FontSize(11).TextColor(theme.TextMuted) })
	if s.editing == valueKey {
		edit.Background(uitheme.SurfaceHigh(theme))
	}
	if edit.Hovered() {
		edit.Background(uitheme.SurfaceHigh(theme))
	}
	if edit.Clicked() {
		if s.editing == valueKey {
			s.editing = ""
		} else {
			s.editing = valueKey
		}
	}
	if p.Value == "" {
		return
	}
	clear := ui.Box(c.Key("clear")).Padding(3, 8).Radius(uitheme.RadiusSmall).
		Focusable().Role(ui.RoleButton).Label(l10n.Tf("url.clearValue", map[string]any{"name": p.Name}))
	clear.Children(func() { ui.Text(c, "×").FontSize(12).TextColor(theme.TextMuted) })
	if clear.Hovered() {
		clear.Background(uitheme.SurfaceHigh(theme))
	}
	if clear.Clicked() {
		p.Value = ""
		s.editing = ""
		s.edited()
	}
}

// addParam adds the parameter being typed, and closes the row.
func (s *State) addParam(p urlx.Param) {
	s.parts.Query = append(s.parts.Query, p)
	s.newP = urlx.Param{}
	s.adding = false
	s.edited()
}

// removeParam takes a parameter out of the query.
func (s *State) removeParam(p urlx.Param) {
	for i := range s.parts.Query {
		if s.parts.Query[i] == p {
			s.parts.Query = append(s.parts.Query[:i], s.parts.Query[i+1:]...)
			break
		}
	}
	s.edited()
}

// viewActions builds what the panel offers: writing the URL back into the
// document, and copying it.
func (s *State) viewActions(c *ui.Context, theme *ui.Theme) {
	ui.Row(c.Key("url-actions")).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, s.preview()).FontSize(11).TextColor(theme.TextMuted).
			SingleLine().MaxWidth(280)
		ui.Box(c).Grow(1)
		if s.dirty {
			save := ui.PrimaryButton(c.Key("save"), l10n.T("url.apply"))
			save.Label(l10n.T("url.applyHint"))
			if save.Clicked() {
				s.saveRequested = true
				s.dirty = false
			}
		}
	})
}

// preview returns the URL the fields make, which the person reads as they
// edit.
func (s *State) preview() string { return s.parts.String() }

// edited marks that a field changed, which shows the button that writes it
// back.
func (s *State) edited() { s.dirty = true }

// SetQueryValue sets the value of the parameter at index i.
func (s *State) SetQueryValue(i int, value string) {
	if i < 0 || i >= len(s.parts.Query) {
		return
	}
	s.parts.Query[i].Value = value
	s.edited()
}

// ParamCount returns how many parameters the query holds, for tests.
func (s *State) ParamCount() int { return len(s.parts.Query) }

// Preview returns the URL the fields make, for tests.
func (s *State) Preview() string { return s.parts.String() }

// SetText makes the panel read text as if the document held it, which the
// editor does once it has written the URL back.
func (s *State) SetText(text string) {
	s.read = text
	s.sync(text)
}

// SaveRequested is what a test reads: whether Apply was pressed since the
// last frame.
func (s *State) SaveRequested() bool { return s.saveRequested }

// itoa writes i in decimal.
func itoa(i int) string {
	if i < 0 {
		return "new"
	}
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
