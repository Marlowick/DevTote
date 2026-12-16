package workspace

// Workspace is the set of open tabs and the one shown. Its zero value is
// not ready to use: call New so that the active index and IDs start at
// their first values.
//
// A workspace is owned by one goroutine, the UI thread, and every method
// here runs there. Work that a tab starts may go on a goroutine and report
// back with Window.Update, which runs its closure on the UI thread.
type Workspace struct {
	registry *Registry

	tabs   []Tab
	active int
	// nextID is the ID the next tab takes. IDs are never reused, so a
	// stale reference to a closed tab can be told apart from a new one.
	nextID TabID
}

// New returns a workspace whose tabs come from registry.
func New(r *Registry) *Workspace {
	if r == nil {
		panic("workspace: New with a nil registry")
	}
	return &Workspace{registry: r, nextID: 1}
}

// Registry returns the tools the workspace opens tabs from.
func (w *Workspace) Registry() *Registry { return w.registry }

// Len returns the number of open tabs.
func (w *Workspace) Len() int { return len(w.tabs) }

// Tabs returns the open tabs in tab-bar order. The slice is the
// workspace's own: callers read it, and change the workspace through its
// methods instead.
func (w *Workspace) Tabs() []Tab { return w.tabs }

// Active returns the index of the tab shown, -1 when there is none.
func (w *Workspace) Active() int {
	if len(w.tabs) == 0 {
		return -1
	}
	return w.active
}

// Current returns the tab shown, nil when there is none.
func (w *Workspace) Current() Tab {
	if w.active < 0 || w.active >= len(w.tabs) {
		return nil
	}
	return w.tabs[w.active]
}

// SetActive shows tab i, clamped to the open tabs.
func (w *Workspace) SetActive(i int) {
	w.active = w.clamp(i)
}

// Find returns the index of the tab with id, -1 when none has it.
func (w *Workspace) Find(id TabID) int {
	for i, t := range w.tabs {
		if t.ID() == id {
			return i
		}
	}
	return -1
}

// IndexOf returns the index of tab t, comparing identity, -1 when it is
// not open.
func (w *Workspace) IndexOf(t Tab) int {
	for i, open := range w.tabs {
		if open == t {
			return i
		}
	}
	return -1
}

// Open makes a new tab of the tool named name and shows it. The tab goes
// after the one shown, as a browser opens a tab beside the current one.
func (w *Workspace) Open(name string) (Tab, error) {
	id := w.nextID
	w.nextID++
	t, err := w.registry.Build(name, id)
	if err != nil {
		// The ID is spent even though nothing took it: reusing it would
		// alias a later tab onto work a failed one may have started.
		return nil, err
	}
	w.insertAt(w.active+1, t)
	return t, nil
}

// Add takes an already built tab, as a session restore does, and shows it
// at the end of the tab bar. A tab whose ID is already open is refused.
func (w *Workspace) Add(t Tab) error {
	if t == nil {
		return errNilTab
	}
	if w.Find(t.ID()) >= 0 {
		return errDuplicateTab
	}
	if t.ID() >= w.nextID {
		w.nextID = t.ID() + 1
	}
	w.insertAt(len(w.tabs), t)
	return nil
}

// Close closes the tab at index i and shows its neighbour when it leaves.
// The tab is forgotten only after its Close succeeds: a tab that cannot
// release or save its state stays open so the person can retry or cancel.
func (w *Workspace) Close(i int) error {
	if i < 0 || i >= len(w.tabs) {
		return nil
	}
	t := w.tabs[i]
	if err := t.Close(); err != nil {
		return err
	}
	if j := w.IndexOf(t); j >= 0 {
		w.removeAt(j)
	}
	return nil
}

// CloseTab closes tab t; it reports false when t is not open.
func (w *Workspace) CloseTab(t Tab) (bool, error) {
	i := w.IndexOf(t)
	if i < 0 {
		return false, nil
	}
	return true, w.Close(i)
}

// CloseAll closes every tab, from the last to the first, and returns the
// error of the first Close that failed. The others are closed regardless.
func (w *Workspace) CloseAll() error {
	var first error
	for i := len(w.tabs) - 1; i >= 0; i-- {
		if err := w.Close(i); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// Next shows the tab after the one shown, wrapping round; Previous shows
// the one before it.
func (w *Workspace) Next() { w.SetActive(w.active + 1) }

// Previous shows the tab before the one shown, wrapping round.
func (w *Workspace) Previous() { w.SetActive(w.active - 1) }

// Move puts the tab at index from at index to, which is where it lands in
// the tab bar; to is clamped to the open tabs. The tab shown follows the
// tab it was showing, not the index.
func (w *Workspace) Move(from, to int) {
	if from < 0 || from >= len(w.tabs) || from == to {
		return
	}
	to = w.clamp(to)
	t := w.tabs[from]
	shown := w.Current()
	w.tabs = append(w.tabs[:from], w.tabs[from+1:]...)
	w.tabs = append(w.tabs, nil)
	copy(w.tabs[to+1:], w.tabs[to:])
	w.tabs[to] = t
	w.active = w.indexOf(shown)
	if w.active < 0 {
		w.active = w.clamp(to)
	}
}

// clamp keeps i inside the open tabs, and returns 0 for an empty workspace
// so that Active reports -1 through its length check.
func (w *Workspace) clamp(i int) int {
	if len(w.tabs) == 0 {
		return 0
	}
	if i < 0 {
		return 0
	}
	if i >= len(w.tabs) {
		return len(w.tabs) - 1
	}
	return i
}

// indexOf returns the index of tab t by identity, or -1.
func (w *Workspace) indexOf(t Tab) int {
	if t == nil {
		return -1
	}
	for i, open := range w.tabs {
		if open == t {
			return i
		}
	}
	return -1
}

// insertAt puts t at index i of the tab bar and shows it.
func (w *Workspace) insertAt(i int, t Tab) {
	i = max(0, min(i, len(w.tabs)))
	w.tabs = append(w.tabs, nil)
	copy(w.tabs[i+1:], w.tabs[i:])
	w.tabs[i] = t
	w.active = i
}

// removeAt forgets the tab at index i, closing it in the tab bar. The tab
// shown stays the one that was shown unless it was i, in which case the
// next tab is shown, or the last one when i was the last.
func (w *Workspace) removeAt(i int) {
	w.tabs = append(w.tabs[:i], w.tabs[i+1:]...)
	if i < w.active {
		w.active--
	} else if i == w.active && w.active >= len(w.tabs) {
		w.active = len(w.tabs) - 1
	}
	if len(w.tabs) == 0 {
		w.active = 0
	}
}
