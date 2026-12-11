// Package plugin is the mounting point for the app's language modes and
// tools. A plugin registers complete entries with a Host, and the app builds
// its tool registry, menus, command palette and tab identity from what
// was mounted.
//
// The core set is mounted at startup from internal/plugins; another build
// mounts another list. Mounting is compile-time wiring, not a dynamic
// library: a plugin is a Go type that knows how to make its tabs.
package plugin

import (
	"github.com/egoist/mygo/ui/editor"

	"github.com/Marlowick/DevTote/internal/tool"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// Opener is what a tool factory asks for the tabs already open, to number
// the one it makes.
type Opener interface {
	Tabs() []workspace.Tab
}

// Plugin mounts its modes and tools on a host.
type Plugin interface {
	// Name identifies the plugin in diagnostics.
	Name() string
	Mount(*Host)
}

// Mode is one language mode of the editor, as the app mounts it: a mode
// picker entry, a New File entry, and the factory that makes its tabs.
type Mode struct {
	// Name is the stable mode identifier stored with an editor tab.
	Name string
	// Title is the mode as the picker reads it: "Plain text", "JSON".
	Title string
	// Detail says what the mode is for, under its title in a picker.
	Detail string
	// Keywords are search aliases for the pickers.
	Keywords string
	// Descriptor describes the mode as a tool: its tab title, menu title
	// and palette description.
	Descriptor tool.Descriptor
	// Factory makes a tab in the mode.
	Factory workspace.Factory
}

// Tool is one tool the app can open in a tab.
type Tool struct {
	Descriptor tool.Descriptor
	Factory    workspace.Factory
}

// Host collects the modes and tools plugins mount, in mount order. It is
// deliberately small: plugins own their factories and metadata, while the
// app owns the workspace and the behavior of the tabs.
type Host struct {
	opener   Opener
	bindings []editor.Binding
	modes    []Mode
	tools    []Tool
	seen     map[string]string
}

// NewHost returns a host whose factories number their tabs by the tabs open
// in opener, and whose editors use bindings.
func NewHost(opener Opener, bindings []editor.Binding) *Host {
	return &Host{
		opener:   opener,
		bindings: append([]editor.Binding(nil), bindings...),
		seen:     make(map[string]string),
	}
}

// Tabs returns the tabs a factory counts for a new name.
func (h *Host) Tabs() []workspace.Tab {
	if h.opener == nil {
		return nil
	}
	return h.opener.Tabs()
}

// Bindings returns the editor bindings the host was made with.
func (h *Host) Bindings() []editor.Binding {
	return append([]editor.Binding(nil), h.bindings...)
}

// AddMode mounts a language mode. It is also a tool: the descriptor opens
// a tab and appears in the New menus.
func (h *Host) AddMode(mode Mode) {
	if mode.Name == "" || mode.Descriptor.Name == "" {
		panic("plugin: mode with an empty name")
	}
	if mode.Descriptor.Name != mode.Name {
		panic("plugin: mode " + mode.Name + " has descriptor " + mode.Descriptor.Name)
	}
	if mode.Factory == nil {
		panic("plugin: mode " + mode.Name + " has no factory")
	}
	h.claim(mode.Name)
	mode.Descriptor.Category = tool.CategoryCreate
	h.modes = append(h.modes, mode)
}

// AddTool mounts a tool.
func (h *Host) AddTool(entry Tool) {
	if entry.Descriptor.Name == "" || entry.Factory == nil {
		panic("plugin: tool with an empty name or factory")
	}
	h.claim(entry.Descriptor.Name)
	h.tools = append(h.tools, entry)
}

// claim refuses a duplicate name, which would make two entries open one
// factory, or one menu list two tools under the same stable ID.
func (h *Host) claim(name string) {
	if _, dup := h.seen[name]; dup {
		panic("plugin: duplicate mode or tool " + name)
	}
	h.seen[name] = name
}

// Modes returns the mounted modes in mount order.
func (h *Host) Modes() []Mode {
	return append([]Mode(nil), h.modes...)
}

// Descriptors returns every mounted mode and tool, in mount order.
func (h *Host) Descriptors() []tool.Descriptor {
	out := make([]tool.Descriptor, 0, len(h.modes)+len(h.tools))
	for _, mode := range h.modes {
		out = append(out, mode.Descriptor)
	}
	for _, entry := range h.tools {
		out = append(out, entry.Descriptor)
	}
	return out
}

// Factories returns the factory of every mounted mode and tool.
func (h *Host) Factories() map[string]workspace.Factory {
	out := make(map[string]workspace.Factory, len(h.modes)+len(h.tools))
	for _, mode := range h.modes {
		out[mode.Name] = mode.Factory
	}
	for _, entry := range h.tools {
		out[entry.Descriptor.Name] = entry.Factory
	}
	return out
}

// Tools returns the mounted entries as the app's immutable tool set.
func (h *Host) Tools() *tool.Set {
	return tool.NewSet(h.Descriptors()...)
}

// Mount runs every plugin's Mount on a fresh host, in order.
func Mount(opener Opener, bindings []editor.Binding, plugins ...Plugin) *Host {
	h := NewHost(opener, bindings)
	for _, p := range plugins {
		if p == nil {
			panic("plugin: nil plugin")
		}
		p.Mount(h)
	}
	return h
}
