// Package tool describes the tools the app offers: what each is called,
// what it is for, and how a tab of it is made. The app builds its New menu,
// its command palette and its tab identity from the descriptors the
// plugins mounted, so a tool is added by mounting one plugin.
package tool

import (
	"github.com/egoist/mygo/ui/command"

	"github.com/Marlowick/DevTote/internal/l10n"

	"github.com/Marlowick/DevTote/internal/workspace"
)

// The stable names of the core tools. A test or a plugin refers to a tool
// by one, and the display name may change with the language.
const (
	Plain       = "plain"
	Diff        = "diff"
	DiffPreview = "diff.preview"
	Time        = "time"
	Notebook    = "notes.notebook"
)

// Category groups related commands without changing their stable IDs.
type Category string

const (
	CategoryCreate      Category = "create"
	CategoryTools       Category = "tools"
	CategoryFile        Category = "file"
	CategoryTabs        Category = "tabs"
	CategoryEditor      Category = "editor"
	CategoryCompare     Category = "compare"
	CategoryNotes       Category = "notes"
	CategoryApplication Category = "application"
)

// Label returns the category's name in the current language.
func (c Category) Label() string { return l10n.T("category." + string(c)) }

// Rank orders the palette's categories: the tools a person reaches for come
// first, then the file and tab commands every app has, then the application
// commands. A category a plugin adds without a rank sorts after the core ones
// and keeps its mount order within that group.
func (c Category) Rank() int {
	switch c {
	case CategoryEditor:
		return 0
	case CategoryTools:
		return 1
	case CategoryCompare:
		return 2
	case CategoryNotes:
		return 3
	case CategoryFile:
		return 4
	case CategoryTabs:
		return 5
	case CategoryApplication:
		return 6
	default:
		return 7
	}
}

// Descriptor is one tool, as the app knows it.
type Descriptor struct {
	// Name is the registry key the tool's factory is registered under and
	// the stable identity of a tab.
	Name string
	// Category groups the tool with related palette commands.
	Category Category
	// Title names the tool in menus, and a tab of it opens with this as
	// its title.
	Title string
	// Detail says what the tool does, as a line under its name in the
	// command palette.
	Detail string
	// Keywords are search aliases for the palette, such as "beautify" for
	// a JSON formatter. They are not shown.
	Keywords string
	// Shortcut, when it has a key, is drawn beside the tool's command.
	Shortcut command.Shortcut
}

// item returns the descriptor as a palette item that opens the tool.
func (d Descriptor) item() command.Item {
	title := l10n.Tf("command.newTool", map[string]any{"tool": d.Title})
	if d.Category != CategoryCreate {
		title = d.Category.Label() + ": " + title
	}
	return command.Item{
		ID:       ID(d.Name),
		Title:    title,
		Detail:   d.Detail,
		Keywords: d.Keywords + " " + l10n.Search("command.newTab.search") + " " + d.Category.Label(),
		Shortcut: d.Shortcut,
	}
}

// ID returns the palette ID of the command that opens tool name.
func ID(name string) string { return "tool:" + name }

// Set is the tools the app offers, in the order its menu lists them.
type Set struct {
	tools  []Descriptor
	byName map[string]Descriptor
}

// NewSet returns a set of the given tools. It panics on a repeated name, as
// the set is built once at startup and a repeat is a programming mistake.
func NewSet(tools ...Descriptor) *Set {
	s := &Set{byName: make(map[string]Descriptor, len(tools))}
	for _, d := range tools {
		if d.Name == "" {
			panic("tool: Descriptor with an empty name")
		}
		if _, dup := s.byName[d.Name]; dup {
			panic("tool: duplicate descriptor " + d.Name)
		}
		s.byName[d.Name] = d
		s.tools = append(s.tools, d)
	}
	return s
}

// All returns the tools in order.
func (s *Set) All() []Descriptor { return s.tools }

// Get returns the tool named name.
func (s *Set) Get(name string) (Descriptor, bool) {
	d, ok := s.byName[name]
	return d, ok
}

// Items returns the palette items that open every tool.
func (s *Set) Items() []command.Item {
	items := make([]command.Item, 0, len(s.tools))
	for _, d := range s.tools {
		items = append(items, d.item())
	}
	return items
}

// Bind registers the set's factories in r, so that the workspace can make
// their tabs by name. The order of registration is the set's order, which
// is the New menu's.
func (s *Set) Bind(r *workspace.Registry, factories map[string]workspace.Factory) {
	for _, d := range s.tools {
		f, ok := factories[d.Name]
		if !ok {
			panic("tool: no factory for " + d.Name)
		}
		r.Register(d.Name, f)
	}
}
