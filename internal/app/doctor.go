package app

import (
	"context"
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/shell"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/editor/merMarkdown"
	"github.com/Marlowick/DevTote/internal/tools/editor/plantuml"
	"github.com/Marlowick/DevTote/internal/tools/editor/qr"
	"github.com/Marlowick/DevTote/internal/ui/theme"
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

// helpers returns the optional programs, reading each program as it is set
// right now: a path from settings counts as much as one on the path.
func helpers() []helper {
	return []helper{
		{key: "mermaid", tool: "panel.mermaid.title", command: func() string { return merMarkdown.Command }, versionFlag: "--version",
			install: installCommand(runtime.GOOS, "mermaid")},
		{key: "plantuml", tool: "panel.plantuml.title", command: func() string { return plantuml.Command }, versionFlag: "-version",
			install: installCommand(runtime.GOOS, "plantuml")},
		{key: "qr", tool: "panel.qr.title", command: func() string { return qr.Command }, versionFlag: "--version",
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

// probeHelpers asks each program what it is. It runs the programs, so it is
// done on a goroutine and the answer applied on the UI thread.
func (a *App) probeHelpers() {
	probes := make([]shell.Probe, len(helpers()))
	go func() {
		for i, h := range helpers() {
			probes[i] = shell.ProbeVersion(context.Background(), h.command(), h.versionFlag)
		}
		a.reload(func() {
			a.helperProbes = probes
			a.helpersProbed = true
		})
	}()
}

// helpersView builds the page that says which optional programs the tools
// have and how to get the ones they lack: a person learns what to install
// without editing settings.json first.
func (a *App) helpersView(c *ui.Context) {
	if !a.helpersProbed {
		a.probeHelpers()
	}
	t := c.Theme()
	list := helpers()
	ui.Scroll(c.Key("helpers-scroll")).Grow(1).FillWidth().Children(func() {
		ui.Column(c.Key("helpers")).FillWidth().Gap(10).Children(func() {
			ui.Text(c, l10n.T("help.helpersIntro")).FontSize(theme.TextSmall).TextColor(t.TextMuted)
			for i, h := range list {
				row := ui.Column(c.Key("helper-"+h.key)).FillWidth().Shrink(0).
					Padding(10, 12).Gap(4).Radius(theme.RadiusSmall).
					Background(theme.Card(t)).Border(1, theme.CardBorder(t))
				row.Children(func() {
					ui.Row(c.Key("helper-head-" + h.key)).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, l10n.T(h.tool)).FontSize(theme.TextBody).FontWeight(600)
						probe := shell.Probe{}
						if i < len(a.helperProbes) {
							probe = a.helperProbes[i]
						}
						state := l10n.T("help.helpers.missing")
						if probe.Found() {
							state = l10n.T("help.helpers.ready")
						}
						ui.Text(c, state).FontSize(theme.TextSmall).
							TextColor(map[bool]ui.Color{true: t.Text, false: t.Danger}[probe.Found()])
						ui.Box(c).Grow(1)
					})
					if probe := a.helperAt(i); probe.Found() {
						detail := probe.Path
						if probe.Version != "" {
							detail += " · " + probe.Version
						}
						ui.Text(c, detail).FontSize(theme.TextSmall).TextColor(t.TextMuted).SingleLine()
						return
					}
					ui.Text(c, h.install).FontSize(theme.TextSmall).Font("SF Mono, Menlo, Consolas, monospace").
						Selectable().TextColor(t.Text)
					if ui.Button(c.Key("copy-"+h.key), l10n.T("help.helpers.copy")).Clicked() {
						c.Services().WriteClipboard(h.install)
					}
				})
			}
			if ui.Button(c.Key("helpers-retest"), l10n.T("help.helpers.retest")).Clicked() {
				a.helpersProbed = false
			}
			ui.Text(c, strings.TrimSpace(l10n.T("help.helpersHint"))).FontSize(theme.TextSmall).TextColor(t.TextMuted)
		})
	})
}

// helperAt returns the probe at index i, or an empty one while probing.
func (a *App) helperAt(i int) shell.Probe {
	if i < 0 || i >= len(a.helperProbes) {
		return shell.Probe{}
	}
	return a.helperProbes[i]
}
