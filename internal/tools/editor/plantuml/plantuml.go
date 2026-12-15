// Package plantuml is the editor's plantuml panel: the diagram written in
// the text on the left, drawn by plantuml on the right.
package plantuml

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

// Command is the program that draws a plantuml diagram, which the app sets
// from its settings: plantuml is a jar run by its command, wherever it is.
var Command = "plantuml"

// State is the panel's state.
type State struct {
	image imagepanel.State
	// theme is the diagram's palette, which plantuml names.
	theme string
}

// Themes are the palettes plantuml offers, in the order the panel lists them.
var Themes = []string{"default", "sketchy", "spacelab", "cerulean"}

// View builds the panel.
func (s *State) View(c *ui.Context, document string) *imagepanel.State {
	if s.theme == "" {
		s.theme = "default"
	}
	components.PanelFixed(c, "plantuml", func() {
		components.Toolbar(c, "plantuml-options", func() {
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

// Run draws with a background context. UI owners should use RunContext.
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
		data, err := diagram.Render(ctx, diagram.PlantUML, text, command, diagram.Style{
			Theme: theme, PlantUSVG: true,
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

// diagramOf returns the diagram the document holds: the text as it is, since
// plantuml reads its own @startuml and @enduml.
func diagramOf(document string) string {
	if len(document) == 0 {
		return ""
	}
	return document
}
