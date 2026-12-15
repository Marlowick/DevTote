// Package merMarkdown is the editor's mermaid panel: the diagram written in
// the text on the left, drawn by mmdc on the right.
package merMarkdown

import (
	"context"
	"errors"
	"time"

	"github.com/Marlowick/DevTote/internal/ui/components"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/diagram"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/editor/imagepanel"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
)

// Command is the program that draws a mermaid diagram, which the app sets
// from its settings: mmdc is the CLI the mermaid package installs.
var Command = "mmdc"

// State is the panel's state.
type State struct {
	image imagepanel.State
	// theme is the diagram's palette, which mmdc names.
	theme string
}

// Themes are the palettes mmdc offers, in the order the panel lists them.
var Themes = []string{"default", "dark", "forest", "neutral"}

// View builds the panel.
func (s *State) View(c *ui.Context, document string) *imagepanel.State {
	if s.theme == "" {
		s.theme = "default"
	}
	components.PanelFixed(c, "mermaid", func() {
		t := c.Theme()
		components.Toolbar(c, "mermaid-options", func() {
			ui.Text(c, l10n.T("diagram.theme")).FontSize(11).TextColor(t.TextMuted)
			ui.Select(c.Key("theme"), &s.theme, Themes).Width(110).Radius(uitheme.RadiusSmall)
			ui.Box(c).Grow(1)
			run := ui.PrimaryButton(c.Key("run"), l10n.T("command.run.title"))
			run.Label(l10n.T("diagram.draw"))
			if run.Clicked() {
				s.image.Request()
			}
		})
		s.image.View(c, false)
	})
	return &s.image
}

// Zoom returns how large the picture shows, for tests.
func (s *State) Zoom() float32 { return s.image.Zoom() }

// Picture returns the picture the panel holds, for tests.
func (s *State) Picture() []byte { return s.image.Data() }

// Run draws with a background context. UI owners should use RunContext so
// closing their tab cancels the renderer.
func (s *State) Run(document string, done func(func())) {
	s.RunContext(context.Background(), document, done)
}

// RunContext draws the diagram on a goroutine and hands the picture to done.
func (s *State) RunContext(ctx context.Context, document string, done func(func())) {
	text := diagramOf(document)
	if text == "" {
		s.image.SetResult(nil, nil, "", 0)
		return
	}
	s.image.SetRunning(true)
	started := time.Now()
	// Snapshot what the render task needs before it starts, so changing the
	// program setting affects only later drawings.
	command := Command
	theme := s.theme
	go func() {
		data, err := diagram.Render(ctx, diagram.Mermaid, text, command, diagram.Style{
			Theme: theme, Background: "white",
		})
		if err != nil {
			var derr *diagram.Error
			if errors.As(err, &derr) && derr.Missing {
				err = errors.New(l10n.Tf("panel.programMissing", map[string]any{"program": command}))
			}
		}
		done(func() { s.image.SetResult(data, err, text, time.Since(started)) })
	}()
}

// diagramOf returns the diagram the document holds: the text with its
// surrounding prose's blank lines kept, since mermaid reads them.
func diagramOf(document string) string {
	if len(document) == 0 {
		return ""
	}
	return document
}
