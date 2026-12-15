package app

import (
	"context"
	"runtime"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/shell"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/editor/merMarkdown"
	"github.com/Marlowick/DevTote/internal/tools/editor/plantuml"
	"github.com/Marlowick/DevTote/internal/tools/editor/qr"
)

// helper is one optional program the tools run, as the doctor shows it.
type helper struct {
	// key is the program's key in settings' commands map, and in the
	// messages: "jq", "mermaid", "plantuml", "qr".
	key string
	// name names it in the window: the tool that uses it.
	tool string
	// command is the program as it is configured now.
	command func() string
	// versionFlag is what asks it for its version.
	versionFlag string
	// install is the command that installs it on this platform.
	install string
}

// helpers returns the optional programs, snapshotting each program as it is
// set right now: a path from settings counts as much as one on the path. The
// returned closures read the captured values, so probes and dialogs running
// on their own goroutines never race a settings change.
func helpers() []helper {
	mermaid := merMarkdown.Command
	plantumlCommand := plantuml.Command
	qrCommand := qr.Command
	return []helper{
		{key: "mermaid", tool: "panel.mermaid.title", command: func() string { return mermaid }, versionFlag: "--version",
			install: installCommand(runtime.GOOS, "mermaid")},
		{key: "plantuml", tool: "panel.plantuml.title", command: func() string { return plantumlCommand }, versionFlag: "-version",
			install: installCommand(runtime.GOOS, "plantuml")},
		{key: "qr", tool: "panel.qr.title", command: func() string { return qrCommand }, versionFlag: "--version",
			install: installCommand(runtime.GOOS, "qr")},
		{key: "jq", tool: "panel.jq.title", command: func() string { return "jq" }, versionFlag: "--version",
			install: installCommand(runtime.GOOS, "jq")},
	}
}

func installCommand(goos, key string) string {
	if key == "mermaid" {
		return "npm install -g @mermaid-js/mermaid-cli"
	}
	programs := map[string]string{"jq": "jq", "qr": "qrencode", "plantuml": "plantuml"}
	program := programs[key]
	switch goos {
	case "darwin":
		return "brew install " + program
	case "linux":
		return "sudo apt-get install " + program
	case "windows":
		return "scoop install " + program
	default:
		return ""
	}
}

// resetHelperProbes forgets the last check, so the next view asks again.
func (a *App) resetHelperProbes() {
	a.helpersMu.Lock()
	a.helperGen++
	a.helperProbes = nil
	a.helperDone = nil
	a.helpersProbed = false
	a.helpersProbing = false
	a.helpersMu.Unlock()
}

// helpersState reports whether a whole check has landed and whether one is
// running.
func (a *App) helpersState() (probed, probing bool) {
	a.helpersMu.Lock()
	defer a.helpersMu.Unlock()
	return a.helpersProbed, a.helpersProbing
}

// helperState returns what index i answered, and whether it has answered
// yet. An unanswered row is still being checked, not missing.
func (a *App) helperState(i int) (shell.Probe, bool) {
	a.helpersMu.Lock()
	defer a.helpersMu.Unlock()
	if i < 0 || i >= len(a.helperProbes) || i >= len(a.helperDone) {
		return shell.Probe{}, false
	}
	return a.helperProbes[i], a.helperDone[i]
}

// probeHelpers asks each program what it is. Each program runs on its own
// goroutine and lands as it answers, so a slow PlantUML does not hold the
// other rows in a misleading "Not found" state.
func (a *App) probeHelpers() {
	a.helpersMu.Lock()
	if a.helpersProbing {
		a.helpersMu.Unlock()
		return
	}
	a.helperGen++
	gen := a.helperGen
	list := helpers()
	a.helperProbes = make([]shell.Probe, len(list))
	a.helperDone = make([]bool, len(list))
	a.helpersProbing = true
	a.helpersProbed = false
	a.helpersMu.Unlock()

	go func() {
		var wg sync.WaitGroup
		for i, h := range list {
			i, h := i, h
			wg.Add(1)
			go func() {
				defer wg.Done()
				p := shell.ProbeVersion(context.Background(), h.command(), h.versionFlag)
				a.reload(func() {
					a.helpersMu.Lock()
					if gen == a.helperGen && i < len(a.helperProbes) && i < len(a.helperDone) {
						a.helperProbes[i] = p
						a.helperDone[i] = true
					}
					a.helpersMu.Unlock()
				})
			}()
		}
		wg.Wait()
		a.reload(func() {
			a.helpersMu.Lock()
			if gen == a.helperGen {
				a.helpersProbed = true
				a.helpersProbing = false
			}
			a.helpersMu.Unlock()
		})
	}()
}

// checkHelpersAgain re-reads settings (where a user may have edited command
// paths), then probes every helper afresh.
func (a *App) checkHelpersAgain() {
	if a.store != nil {
		if _, err := a.store.Reload(); err != nil {
			a.showSettingsError(err)
		} else {
			a.applySettings()
			a.invalidateSettingsPresets()
			a.installMenu()
		}
	}
	a.resetHelperProbes()
	a.probeHelpers()
	a.draw()
}

// helperStateText returns the state label and its ink for a helper row.
func helperStateText(t *ui.Theme, probe shell.Probe, done bool) (string, ui.Color) {
	if !done {
		return l10n.T("help.helpers.checking"), t.TextMuted
	}
	if !probe.Found() {
		return l10n.T("help.helpers.missing"), t.Danger
	}
	if probe.VersionErr != nil {
		return l10n.T("help.helpers.failed"), t.Danger
	}
	return l10n.T("help.helpers.ready"), t.Text
}

// helperDetail describes a helper that answered: its path and version, or
// why it cannot run.
func helperDetail(probe shell.Probe, install string) string {
	if !probe.Found() {
		return install
	}
	detail := probe.Path
	if probe.VersionErr != nil {
		detail += " · " + probe.VersionErr.Error()
	} else if probe.Version != "" {
		detail += " · " + probe.Version
	}
	return detail
}

// helperConfigured reports whether key has a path of its own in settings.
func (a *App) helperConfigured(key string) bool {
	if a.store == nil {
		return false
	}
	return strings.TrimSpace(a.store.Data().Commands[key]) != ""
}

// chooseHelperProgram asks for a program file for helper key and saves its
// path, so a Homebrew install outside a GUI app's PATH is one pick away.
func (a *App) chooseHelperProgram(h helper) {
	picker := a.openDialog
	if picker == nil {
		picker = mygo.Dialog.Open
	}
	win := a.win
	name := l10n.T(h.tool)
	go func() {
		paths, err := picker(mygo.OpenDialogOptions{
			Parent:      win,
			Title:       l10n.Tf("settings.chooseProgram", map[string]any{"program": name}),
			DefaultPath: h.command(),
		})
		if err != nil {
			a.reload(func() {
				a.toastError(l10n.Tf("settings.chooseProgramFailed", map[string]any{"program": name, "error": err.Error()}))
			})
			return
		}
		if len(paths) == 0 || paths[0] == "" {
			return
		}
		path := paths[0]
		a.reload(func() { a.setHelperCommand(h.key, path) })
	}()
}

// setHelperCommand saves a program path (empty restores the default on
// PATH), applies it to the panels and checks the programs again.
func (a *App) setHelperCommand(key, path string) {
	if a.store != nil {
		a.keepSettings(func() error {
			if path == "" {
				return a.store.ClearCommand(key)
			}
			return a.store.SetCommand(key, path)
		})
	}
	var commands map[string]string
	if a.store != nil {
		commands = a.store.Data().Commands
	}
	applyCommands(commands)
	a.resetHelperProbes()
	a.probeHelpers()
	a.draw()
}
