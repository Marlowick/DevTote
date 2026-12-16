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
	// copied says the full URL was just copied, for feedback.
	copied bool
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
		ui.Row(c.Key("url-center")).FillWidth().Justify(ui.Center).Children(func() {
			ui.Column(c.Key("url-page")).FillWidth().MinWidth(0).MaxWidth(840).
				Gap(12).Children(func() {
				s.viewPreview(c, theme)
				s.viewMain(c, theme)
				s.viewQuery(c, theme)
			})
		})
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
	s.copied = false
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

// viewPreview builds the current URL as one read-only field, with the
// copy and apply actions where they are seen before scrolling.
func (s *State) viewPreview(c *ui.Context, theme *ui.Theme) {
	preview := s.preview()
	components.Card(c, theme, "url-preview", func() {
		ui.Row(c.Key("url-actions")).FillWidth().Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, l10n.T("url.preview")).FontSize(uitheme.TextSmall).FontWeight(600).
				TextColor(theme.TextMuted)
			ui.Box(c).Grow(1)
			copyLabel := l10n.T("url.copy")
			if s.copied {
				copyLabel = "✓ " + l10n.T("panel.action.copied")
			}
			copyButton := ui.Button(c.Key("copy"), copyLabel).Height(28).Padding(0, 10)
			copyButton.Label(l10n.T("url.copyHint")).Tooltip(l10n.T("url.copyHint"))
			if copyButton.Clicked() {
				c.Services().WriteClipboard(preview)
				s.copied = true
			}
			if s.dirty {
				save := ui.PrimaryButton(c.Key("save"), l10n.T("url.apply")).Height(28).Padding(0, 12)
				save.Label(l10n.T("url.applyHint")).Tooltip(l10n.T("url.applyHint"))
				if save.Clicked() {
					s.saveRequested = true
					s.dirty = false
				}
			}
		})
		box := ui.Column(c.Key("url-preview-box")).FillWidth().Shrink(0).Padding(8, 10).
			Radius(uitheme.RadiusSmall).Background(uitheme.Field(theme)).
			Border(1, uitheme.FieldBorder(theme))
		box.Children(func() {
			ui.Text(c, preview).Font("SF Mono, Menlo, Consolas, monospace").FontSize(12).
				TextColor(theme.Text).Wrap().Selectable()
		})
	})
}

// viewMain builds the URL's outline in a card: scheme, host and port on
// one row, then path and fragment on the next.
func (s *State) viewMain(c *ui.Context, theme *ui.Theme) {
	components.Card(c, theme, "url-parts", func() {
		ui.Text(c, l10n.T("url.section.parts")).FontSize(uitheme.TextSmall).FontWeight(600).
			TextColor(theme.TextMuted)
		ui.Row(c.Key("url-authority")).FillWidth().Shrink(0).Gap(10).
			AlignItems(ui.End).Children(func() {
			s.field(c, theme, "scheme", &s.parts.Scheme, "https").Width(88).Shrink(0)
			s.field(c, theme, "host", &s.parts.Host, l10n.T("url.placeholder.host")).
				Grow(1).MinWidth(80)
			s.field(c, theme, "port", &s.parts.Port, l10n.T("url.placeholder.port")).
				Width(104).Shrink(0)
		})
		ui.Row(c.Key("url-path-row")).FillWidth().Shrink(0).Gap(10).
			AlignItems(ui.End).Children(func() {
			s.field(c, theme, "path", &s.path, l10n.T("url.placeholder.path")).
				Grow(1).MinWidth(100)
			s.field(c, theme, "fragment", &s.parts.Fragment, l10n.T("url.placeholder.fragment")).
				Width(170).Shrink(0)
		})
	})
}

// field builds one labelled field of the panel, with its label above the
// input so the form stays compact in a split panel.
func (s *State) field(c *ui.Context, theme *ui.Theme, name string, value *string, placeholder string) ui.Element {
	label := l10n.T("url.field." + name)
	col := ui.Column(c.Key("field-" + name)).MinWidth(0).Gap(4)
	col.Children(func() {
		ui.Text(c, label).FontSize(uitheme.TextSmall).FontWeight(500).
			TextColor(theme.TextMuted).SingleLine()
		in := components.Field(c, theme, "in-"+name,
			ui.TextInput(c.Key("in-"+name), value).Radius(uitheme.RadiusSmall).
				Placeholder(placeholder).FontSize(13))
		in.Label(label)
		if in.Changed() {
			s.edited()
			if name == "path" {
				s.parts.Paths = splitPath(*value)
			}
		}
	})
	return col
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
	components.Card(c, theme, "url-query", func() {
		ui.Row(c.Key("query-title")).FillWidth().Shrink(0).Gap(8).
			AlignItems(ui.Center).Children(func() {
			ui.Text(c, l10n.T("url.query")).FontSize(uitheme.TextSmall).FontWeight(600).
				TextColor(theme.TextMuted)
			ui.Row(c.Key("query-count")).Shrink(0).Padding(1, 7).
				Radius(uitheme.RadiusFull).Background(uitheme.SecondaryContainer(theme)).
				Children(func() {
					ui.Textf(c, "%d", len(params)).FontSize(uitheme.TextCaption).
						FontWeight(500).TextColor(uitheme.OnSecondaryContainer(theme))
				})
			ui.Box(c).Grow(1)
			// The order: the URL's own, or by name. A press flips it, and
			// the URL keeps its own order whatever the list shows.
			sortLabel := l10n.T("url.urlOrder")
			if s.showSorted {
				sortLabel = "A→Z"
			}
			sortButton := ui.Button(c.Key("sort"), sortLabel).Height(28).Padding(0, 10).
				FontSize(uitheme.TextSmall)
			sortButton.Label(l10n.T("url.sortHint")).Tooltip(l10n.T("url.sortHint"))
			if s.showSorted {
				sortButton.Background(uitheme.SecondaryContainer(theme)).
					TextColor(uitheme.OnSecondaryContainer(theme))
			}
			if sortButton.Clicked() {
				s.showSorted = !s.showSorted
			}
			add := ui.Button(c.Key("add"), l10n.T("url.addParamButton")).Height(28).
				Padding(0, 10).FontSize(uitheme.TextSmall)
			add.Label(l10n.T("url.addParam")).Tooltip(l10n.T("url.addParam"))
			if add.Clicked() {
				s.adding = true
				s.editing = ""
				s.newP = urlx.Param{}
			}
		})
		if s.adding {
			s.viewAddRow(c, theme)
		}
		if len(params) == 0 && !s.adding {
			components.Hint(c, theme, l10n.T("url.noParams"))
			return
		}
		if len(params) == 0 {
			return
		}
		ui.Column(c.Key("query-rows")).FillWidth().Shrink(0).Gap(6).Children(func() {
			for _, at := range params {
				s.viewParamRow(c, theme, at, &s.parts.Query[at])
			}
		})
	})
}

// viewAddRow builds the row for a parameter being added: both fields are
// edited directly, with an explicit Add and Cancel.
func (s *State) viewAddRow(c *ui.Context, theme *ui.Theme) {
	nameIn := ui.TextInput(c.Key("add-name"), &s.newP.Name).Width(160).
		FontSize(13).Radius(uitheme.RadiusSmall).Placeholder(l10n.T("url.placeholder.paramName"))
	nameIn.Label(l10n.T("url.paramName"))
	valueIn := ui.TextInput(c.Key("add-value"), &s.newP.Value).Grow(1).MinWidth(0).
		FontSize(13).Radius(uitheme.RadiusSmall).Placeholder(l10n.T("url.placeholder.paramValue"))
	valueIn.Label(l10n.T("url.placeholder.paramValue"))
	ui.Column(c.Key("add-row")).FillWidth().Shrink(0).Gap(8).Children(func() {
		ui.Row(c.Key("add-fields")).FillWidth().Shrink(0).Gap(8).
			AlignItems(ui.Center).Children(func() {
			components.Field(c, theme, "add-name", nameIn)
			components.Field(c, theme, "add-value", valueIn)
		})
		ui.Row(c.Key("add-actions")).FillWidth().Shrink(0).Gap(8).
			Justify(ui.End).AlignItems(ui.Center).Children(func() {
			cancel := ui.Button(c.Key("add-cancel"), l10n.T("action.cancel")).Height(28)
			if cancel.Clicked() {
				s.adding = false
				s.newP = urlx.Param{}
			}
			add := ui.PrimaryButton(c.Key("add-confirm"), l10n.T("url.add")).Height(28)
			add.Disabled(strings.TrimSpace(s.newP.Name) == "")
			if add.Clicked() {
				s.addParam(s.newP)
			}
		})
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
// that edit it and take it out. row is its place in the query.
func (s *State) viewParamRow(c *ui.Context, theme *ui.Theme, row int, p *urlx.Param) {
	key := "p-" + itoa(row)
	valueKey := key + "-value"
	ui.Row(c.Key(key)).FillWidth().Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
		s.viewName(c, theme, key, p)
		if s.editing == valueKey {
			box := ui.TextAreaBase(c.Key("value-box"), &p.Value)
			box.Grow(1).MinWidth(0).Lines(1, 10)
			box.Padding(6, 10).Radius(uitheme.RadiusSmall).Background(uitheme.Field(theme)).
				Border(1, theme.Accent).FontSize(13)
			box.Label(l10n.Tf("url.paramValue", map[string]any{"name": p.Name}))
			box.Placeholder(l10n.T("url.placeholder.paramValue"))
			box.AutoFocus()
			box.Wrap()
			if box.Changed() {
				s.edited()
			}
		} else {
			shown := p.Value
			ink := theme.Text
			if shown == "" {
				shown = l10n.T("url.emptyValue")
				ink = theme.TextMuted
			}
			value := ui.Box(c.Key("value")).Grow(1).MinWidth(0).Padding(6, 10).
				Radius(uitheme.RadiusSmall).Background(uitheme.Field(theme)).
				Border(1, uitheme.FieldBorder(theme)).Focusable().Role(ui.RoleButton).
				Label(l10n.Tf("url.editValue", map[string]any{"name": p.Name})).
				Tooltip(l10n.Tf("url.editValue", map[string]any{"name": p.Name})).
				Cursor(ui.CursorPointer)
			value.Children(func() {
				ui.Text(c, shown).FontSize(13).TextColor(ink).Wrap()
			})
			if value.Hovered() || s.editing == valueKey {
				value.Border(1, theme.Accent)
			}
			if value.Clicked() {
				s.editing = valueKey
			}
		}
		if p.LooksJSON() {
			ui.Row(c.Key("json-badge")).Shrink(0).Padding(2, 6).
				Radius(uitheme.RadiusFull).Background(uitheme.SecondaryContainer(theme)).
				Children(func() {
					ui.Text(c, "JSON").FontSize(uitheme.TextCaption).FontWeight(500).
						TextColor(uitheme.OnSecondaryContainer(theme))
				})
		}
		if p.Value != "" {
			clear := ui.Box(c.Key("clear")).Size(28, 28).Center().
				Radius(uitheme.RadiusSmall).Focusable().Role(ui.RoleButton).
				Label(l10n.Tf("url.clearValue", map[string]any{"name": p.Name})).
				Tooltip(l10n.Tf("url.clearValue", map[string]any{"name": p.Name})).
				Cursor(ui.CursorPointer)
			clear.Children(func() { ui.Text(c, "×").FontSize(14).TextColor(theme.TextMuted) })
			if clear.Hovered() {
				clear.Background(uitheme.SurfaceHigh(theme))
			}
			if clear.Clicked() {
				p.Value = ""
				s.editing = ""
				s.edited()
			}
		}
		remove := ui.Box(c.Key("remove")).Height(28).Padding(0, 10).Center().
			Radius(uitheme.RadiusSmall).Focusable().Role(ui.RoleButton).
			Label(l10n.Tf("url.removeParam", map[string]any{"name": p.Name})).
			Tooltip(l10n.Tf("url.removeParam", map[string]any{"name": p.Name})).
			Cursor(ui.CursorPointer)
		remove.Children(func() {
			ui.Text(c, l10n.T("url.remove")).FontSize(uitheme.TextSmall).TextColor(theme.TextMuted)
		})
		if remove.Hovered() {
			remove.Background(uitheme.SurfaceHigh(theme))
		}
		if remove.Clicked() {
			s.removeParam(*p)
			return
		}
	})
}

// viewName builds the parameter's name: what it reads, or its box while it
// is edited.
func (s *State) viewName(c *ui.Context, theme *ui.Theme, key string, p *urlx.Param) {
	nameKey := key + "-name"
	if s.editing == nameKey {
		in := ui.TextInput(c.Key("name-in"), &p.Name).Width(160).FontSize(13).
			Radius(uitheme.RadiusSmall)
		in.Label(l10n.T("url.paramName"))
		in.AutoFocus()
		if in.Changed() {
			s.edited()
		}
		components.Field(c, theme, "name-in", in)
		return
	}
	row := ui.Box(c.Key("name")).Width(160).Padding(6, 10).Radius(uitheme.RadiusSmall).
		Background(uitheme.Field(theme)).Border(1, uitheme.FieldBorder(theme)).
		Focusable().Role(ui.RoleButton).Label(l10n.Tf("url.editName", map[string]any{"name": p.Name})).
		Tooltip(l10n.Tf("url.editName", map[string]any{"name": p.Name})).
		Cursor(ui.CursorPointer)
	row.Children(func() { ui.Text(c, p.Name).FontSize(13).SingleLine() })
	if row.Hovered() || s.editing == nameKey {
		row.Border(1, theme.Accent)
	}
	if row.Clicked() {
		s.editing = nameKey
	}
}

// addParam adds the parameter being typed, and closes the row.
func (s *State) addParam(p urlx.Param) {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return
	}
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

// preview returns the URL the fields make, which the person reads as they
// edit.
func (s *State) preview() string { return s.parts.String() }

// edited marks that a field changed, which shows the button that writes it
// back.
func (s *State) edited() {
	s.dirty = true
	s.copied = false
}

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
	s.read = ""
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
