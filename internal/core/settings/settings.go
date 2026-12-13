// Package settings keeps what the app remembers between runs: the jq
// filters run, the files opened, and where the window was.
//
// It is a JSON file in the app's user data directory, written whole when
// something changes and read once as the app starts. Nothing here depends
// on a window: it is the file, and what it holds.
package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/Marlowick/DevTote/internal/core/fileio"
)

// MaxRecent is how many entries each list keeps: as many as a menu of them
// reads well.
const MaxRecent = 10

// Settings is what is remembered between runs.
type Settings struct {
	// JQFilters are the jq filters run, newest first.
	JQFilters []string `json:"jqFilters,omitempty"`
	// RegexFilters are the regular expressions run, newest first.
	RegexFilters []RegexFilter `json:"regexFilters,omitempty"`
	// Files are the files opened, newest first.
	Files []string `json:"files,omitempty"`
	// Commands are the programs the panels run, when a computer keeps one
	// somewhere the path does not: "qr", "mermaid", "plantuml", each with
	// the program to run.
	Commands map[string]string `json:"commands,omitempty"`
	// JQRecipes are the filters a person keeps at hand: a filter and what
	// it does, chosen from a menu in the panel rather than typed again.
	// They replace the ones the panel offers by default.
	JQRecipes []Recipe `json:"jqRecipes,omitempty"`
	// RegexRecipes are the regular expressions a person keeps at hand.
	RegexRecipes []RegexRecipe `json:"regexRecipes,omitempty"`
	// Theme is the appearance chosen in the View menu: "system", "light",
	// or "dark". Empty follows the app's startup choice.
	Theme string `json:"theme,omitempty"`
	// Font is the installed family used by the interface and Markdown.
	// Empty follows the platform's system sans.
	Font string `json:"font,omitempty"`
	// NotesDir is where notes are read and new notes are written. Empty
	// uses Documents/Notes. Changing it switches the notebook's source;
	// existing files are never moved automatically.
	NotesDir string `json:"notesDir,omitempty"`
}

// RegexFilter is a regular expression run before, with its flags.
type RegexFilter struct {
	Expr  string `json:"expr"`
	Flags string `json:"flags,omitempty"`
}

// RegexRecipe is a regular expression kept at hand, with its flags and
// what it finds.
type RegexRecipe struct {
	Expr  string `json:"expr"`
	Flags string `json:"flags,omitempty"`
	Says  string `json:"say,omitempty"`
}

// Recipe is a filter kept at hand, with the line that says what it does.
type Recipe struct {
	// Filter is what runs.
	Filter string `json:"expr"`
	// Says is what it does, in a line: the second line of its entry in the
	// menu, and what a person reads to tell two similar filters apart.
	Says string `json:"say,omitempty"`
}

// Store is the settings of one app, kept in a file.
type Store struct {
	mu   sync.Mutex
	path string
	// data is what the file holds, as the app has it now.
	data Settings
	err  error
}

// Open reads the settings at path, or starts fresh when there are none: a
// first run has no file, which is not a failure.
func Open(path string) *Store {
	s := &Store{path: path}
	data, err := os.ReadFile(path) //nolint:gosec // The user owns and chooses this settings file.
	if os.IsNotExist(err) {
		return s
	}
	if err != nil {
		s.err = fmt.Errorf("read settings %q: %w", path, err)
		return s
	}
	var fresh Settings
	if err := json.Unmarshal(data, &fresh); err != nil {
		s.err = fmt.Errorf("decode settings %q: %w", path, err)
		return s
	}
	s.data = fresh
	return s
}

// Err returns the last settings read error until a successful reload clears it.
func (s *Store) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

// Data returns a copy of what is remembered.
func (s *Store) Data() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dataCopy()
}

func (s *Store) dataCopy() Settings {
	return Settings{
		JQFilters:    append([]string(nil), s.data.JQFilters...),
		RegexFilters: append([]RegexFilter(nil), s.data.RegexFilters...),
		Files:        append([]string(nil), s.data.Files...),
		JQRecipes:    append([]Recipe(nil), s.data.JQRecipes...),
		RegexRecipes: append([]RegexRecipe(nil), s.data.RegexRecipes...),
		Commands:     copyMap(s.data.Commands),
		Theme:        s.data.Theme,
		Font:         s.data.Font,
		NotesDir:     s.data.NotesDir,
	}
}

// copyMap returns a copy of m, which a caller may change.
func copyMap(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// RememberFilter puts a jq filter at the front of the list, once: a filter
// run twice is one entry, moved up.
func (s *Store) RememberFilter(filter string) {
	s.mu.Lock()
	s.data.JQFilters = remember(s.data.JQFilters, filter)
	data := s.data
	s.mu.Unlock()
	s.save(data)
}

// RememberRegexFilter puts a regular expression at the front of its own
// history, newest first and once only.
func (s *Store) RememberRegexFilter(entry RegexFilter) {
	if entry.Expr == "" {
		return
	}
	s.mu.Lock()
	s.data.RegexFilters = rememberRegex(s.data.RegexFilters, entry)
	data := s.data
	s.mu.Unlock()
	s.save(data)
}

// SetRegexRecipes replaces the regular expressions kept at hand.
func (s *Store) SetRegexRecipes(recipes []RegexRecipe) {
	s.mu.Lock()
	s.data.RegexRecipes = append([]RegexRecipe(nil), recipes...)
	data := s.data
	s.mu.Unlock()
	s.save(data)
}

// SetTheme remembers the appearance chosen in the View menu.
func (s *Store) SetTheme(theme string) {
	s.mu.Lock()
	s.data.Theme = theme
	data := s.data
	s.mu.Unlock()
	s.save(data)
}

// SetFont remembers the interface and Markdown family; empty means the
// platform's system sans.
func (s *Store) SetFont(font string) {
	s.mu.Lock()
	s.data.Font = font
	data := s.data
	s.mu.Unlock()
	s.save(data)
}

// ForgetFile takes a path out of the recent list, as a menu does when the
// file is gone or the person says so.
func (s *Store) ForgetFile(path string) {
	s.mu.Lock()
	files := make([]string, 0, len(s.data.Files))
	for _, kept := range s.data.Files {
		if kept != path {
			files = append(files, kept)
		}
	}
	s.data.Files = files
	data := s.data
	s.mu.Unlock()
	s.save(data)
}

// RememberFile puts a path at the front of the files opened, once.
func (s *Store) RememberFile(path string) {
	s.mu.Lock()
	s.data.Files = remember(s.data.Files, path)
	data := s.data
	s.mu.Unlock()
	s.save(data)
}

// SetRecipes replaces the filters kept at hand, and writes them: what a
// person set by editing the file, the app then keeps.
func (s *Store) SetRecipes(recipes []Recipe) {
	s.mu.Lock()
	s.data.JQRecipes = append([]Recipe(nil), recipes...)
	data := s.data
	s.mu.Unlock()
	s.save(data)
}

// Reload reads the file again. A failed read or decode keeps the current
// settings in memory and leaves the file available for the user to repair.
func (s *Store) Reload() (Settings, error) {
	data, err := os.ReadFile(s.path) //nolint:gosec // The user owns and chooses this settings file.
	if err != nil {
		err = fmt.Errorf("read settings %q: %w", s.path, err)
	} else {
		var fresh Settings
		if decodeErr := json.Unmarshal(data, &fresh); decodeErr != nil {
			err = fmt.Errorf("decode settings %q: %w", s.path, decodeErr)
		} else {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.data = fresh
			s.err = nil
			return s.dataCopy(), nil
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err = err
	return s.dataCopy(), err
}

// SetNotesDir remembers the notes folder. Empty restores Documents/Notes;
// changing the folder switches what the notebook reads, without moving any
// files between folders.
func (s *Store) SetNotesDir(dir string) {
	s.mu.Lock()
	s.data.NotesDir = dir
	data := s.data
	s.mu.Unlock()
	s.save(data)
}

// Path returns where the settings are kept, for a menu that shows the file
// in the file manager.
func (s *Store) Path() string { return s.path }

// Forget clears what is remembered: the menu's Clear Recent.
func (s *Store) Forget() {
	s.mu.Lock()
	s.data = Settings{}
	s.mu.Unlock()
	s.save(Settings{})
}

// rememberRegex puts entry first in list, once by expression and flags,
// keeping at most MaxRecent entries.
func rememberRegex(list []RegexFilter, entry RegexFilter) []RegexFilter {
	out := make([]RegexFilter, 0, len(list)+1)
	out = append(out, entry)
	for _, item := range list {
		if item.Expr != entry.Expr || item.Flags != entry.Flags {
			out = append(out, item)
		}
	}
	if len(out) > MaxRecent {
		out = out[:MaxRecent]
	}
	return out
}

// remember puts v first in list, once, keeping at most MaxRecent entries.
func remember(list []string, v string) []string {
	if v == "" {
		return list
	}
	out := make([]string, 0, len(list)+1)
	out = append(out, v)
	for _, item := range list {
		if item != v {
			out = append(out, item)
		}
	}
	if len(out) > MaxRecent {
		out = out[:MaxRecent]
	}
	return out
}

// save writes the settings whole, through a temporary file that replaces
// the old one: a write that fails leaves the file as it was.
func (s *Store) save(data Settings) {
	if s.path == "" {
		return
	}
	body, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	if err := fileio.WriteFileAtomic(s.path, append(body, '\n'), 0o600); err != nil {
		return
	}
}
