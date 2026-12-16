// Package workspace holds the app's tabs: which are open, which is shown,
// and what each one does when it is closed, saved or run.
//
// The workspace owns the tab model and the tab bar. It knows nothing of
// the tools themselves: a tool registers a Factory in the Registry, and
// the app opens tabs through it.
package workspace

import (
	"errors"
	"fmt"
	"sync"

	"github.com/egoist/mygo/ui"
)

// TabID identifies a tab for the life of the process. Closing a tab frees
// its ID; a reopened tab gets a new one.
type TabID int

// Kind says what a tab is for, which decides how the app treats it: an
// editor asks before it closes with unsaved changes, a tool does not.
type Kind int

const (
	// KindUnknown is the zero value, never a tab's kind.
	KindUnknown Kind = iota
	// KindEditor holds text the user edits and saves.
	KindEditor
	// KindTool runs something: it takes input, it runs, it shows a result.
	KindTool
	// KindNotebook collects notes chosen from the command palette, one
	// under the other, rather than one tab each.
	KindNotebook
)

// String returns the kind's name, for tests and logs.
func (k Kind) String() string {
	switch k {
	case KindEditor:
		return "editor"
	case KindTool:
		return "tool"
	case KindNotebook:
		return "notebook"
	default:
		return "unknown"
	}
}

// Tab is one page of the workspace. The workspace calls View only for the
// tab it shows, on the UI thread, once per frame.
type Tab interface {
	// ID is the tab's identifier, as the workspace gave it.
	ID() TabID
	// Title is the text of the tab in the tab bar. It is read every
	// frame, so it may follow the tab's content.
	Title() string
	// Kind says what the tab is for.
	Kind() Kind
	// View builds the tab's page from its state.
	View(c *ui.Context)
	// Close releases what the tab holds: it cancels the requests it
	// started and frees resources. The workspace forgets the tab only when
	// Close returns nil; a failed Close leaves the tab open for retry.
	Close() error
}

// The optional capabilities a tab may have. The app asks for them with a
// type assertion: a command that saves runs the tab's Save only when the
// tab is a Saver, and is disabled otherwise. Keeping them apart lets a tab
// have the ones it needs, rather than every tab carrying every method.
//
// They live in this package so that the tools and the app share one
// definition; each is checked where it is used, never on the Tab itself.

// Saver is a tab whose content is written to a destination, as a file.
type Saver interface {
	// Dirty reports whether the tab has changes that are not saved.
	Dirty() bool
	// Save writes them. It runs on the UI thread, so it must not block
	// on the network or on a slow disk: a tab that can, does so on a
	// goroutine and reports back with Window.Update.
	Save() error
	// Location is where Save writes, for the tab's title and menus: a
	// path, or "" for a tab with no destination yet.
	Location() string
}

// Closer is a tab that must confirm before it closes, as one with unsaved
// changes. Close, if allowed, is the tab's own Close.
type Closer interface {
	// CanClose reports whether the tab may close now.
	CanClose() bool
}

// Runner is a tab that runs something on demand, as a request or a query.
type Runner interface {
	// Running reports whether it is running, so that the command can be
	// disabled and the tab can show progress.
	Running() bool
	// Run starts it. It must return at once: the work goes on a
	// goroutine, which reports back with the window's Update.
	Run()
}

var (
	// errNilTab is returned by Add for a nil tab.
	errNilTab = errors.New("workspace: nil tab")
	// errDuplicateTab is returned by Add for a tab ID already open.
	errDuplicateTab = errors.New("workspace: tab ID already open")
)

// Registry maps a tool's identifier to the function that makes its tab.
// It is the single source for the tab bar's New menu, the command palette's
// items, and restoring a session.
type Registry struct {
	mu        sync.RWMutex
	factories map[string]Factory
	order     []string
}

// Factory makes a tab for a tool. The workspace gives it the ID to use, so
// that the tab cannot invent one the workspace does not know.
type Factory func(id TabID) (Tab, error)

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{factories: make(map[string]Factory)}
}

// Register adds a tool under name, which must be unique and nonempty. It
// panics on a duplicate, as the tools are registered once at startup and a
// duplicate is a programming mistake, not a runtime condition.
func (r *Registry) Register(name string, f Factory) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if name == "" {
		panic("workspace: Register with an empty name")
	}
	if f == nil {
		panic("workspace: Register " + name + " with a nil factory")
	}
	if _, ok := r.factories[name]; ok {
		panic("workspace: duplicate tool name " + name)
	}
	r.factories[name] = f
	r.order = append(r.order, name)
}

// Build makes the tab named name.
func (r *Registry) Build(name string, id TabID) (Tab, error) {
	r.mu.RLock()
	f, ok := r.factories[name]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("workspace: no tool named %q", name)
	}
	return f(id)
}

// Names lists the registered tools in registration order, which is the
// order of the New menu.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]string(nil), r.order...)
}
