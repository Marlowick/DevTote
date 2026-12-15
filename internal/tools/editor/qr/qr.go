// Package qr is the editor's QR panel: the text on the left, the code it
// makes on the right, drawn by the qrencode the computer has installed.
package qr

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/Marlowick/DevTote/internal/ui/components"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/fileio"
	"github.com/Marlowick/DevTote/internal/core/shell"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/editor/imagepanel"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
)

// Command is the program that draws a QR code, which the app sets from its
// settings: qrencode is where a Homebrew or a Debian install puts it, and a
// person whose computer has it elsewhere says so.
var Command = "qrencode"

const (
	maxInputSize = 64 << 10
	maxImageSize = 16 << 20
)

// State is the panel's state, kept by the editor across frames.
type State struct {
	image imagepanel.State
	// level is the error correction the code carries: a code read off a
	// screen takes the middle, one on paper takes more.
	level string
	// scale is how many pixels a module is: larger reads further away.
	scale int
}

// Levels are the error corrections qrencode offers, in the order the panel
// lists them.
var Levels = []string{"L", "M", "Q", "H"}

// View builds the panel.
func (s *State) View(c *ui.Context, document string, running bool) *imagepanel.State {
	if s.level == "" {
		s.level = "M"
	}
	if s.scale == 0 {
		s.scale = 8
	}
	// The tool's own room, and its own picture filling what is left: a QR
	// is looked at, not scrolled past.
	components.PanelFixed(c, "qr", func() {
		s.viewOptions(c)
		s.image.View(c, running)
	})
	return &s.image
}

// viewOptions builds the row above the picture: the correction and the size
// of the code, and the button that draws it.
func (s *State) viewOptions(c *ui.Context) {
	t := c.Theme()
	components.Toolbar(c, "qr-options", func() {
		ui.Text(c, l10n.T("qr.correction")).FontSize(11).TextColor(t.TextMuted)
		ui.Select(c.Key("level"), &s.level, Levels).Width(64).Radius(uitheme.RadiusSmall)
		ui.Text(c, l10n.T("qr.scale")).FontSize(11).TextColor(t.TextMuted)
		scale := float64(s.scale)
		ui.NumberInput(c.Key("scale"), &scale, 1, 32, 1).Width(80)
		s.scale = int(scale)
		ui.Box(c).Grow(1)
		run := ui.PrimaryButton(c.Key("run"), l10n.T("command.run.title"))
		run.Label(l10n.T("qr.draw"))
		if run.Clicked() {
			s.image.Request()
		}
	})
}

// Run uses a background context. UI owners should use RunContext.
func (s *State) Run(document string, done func(func())) {
	s.RunContext(context.Background(), document, done)
}

// RunContext runs qrencode on a goroutine and hands the picture to done.
func (s *State) RunContext(ctx context.Context, document string, done func(func())) {
	if s.level == "" {
		s.level = "M"
	}
	if s.scale == 0 {
		s.scale = 8
	}
	// Snapshot everything the background task reads: settings and the
	// panel's options can change while the program is still drawing.
	command := Command
	level := s.level
	scale := s.scale
	text := document
	if text == "" {
		s.image.SetResult(nil, nil, "", 0)
		return
	}
	if len(text) > maxInputSize {
		done(func() { s.image.SetResult(nil, errors.New(l10n.T("qr.inputTooLarge")), text, 0) })
		return
	}
	s.image.SetRunning(true)
	started := time.Now()
	go func() {
		// The code goes to a file, which qrencode writes: it draws a PNG,
		// and a PNG on its output would be binary on a stream meant for
		// text.
		f, err := os.CreateTemp("", "qr-*.png")
		if err != nil {
			done(func() { s.image.SetResult(nil, err, text, time.Since(started)) })
			return
		}
		name := f.Name()
		if err := f.Close(); err != nil {
			done(func() { s.image.SetResult(nil, err, text, time.Since(started)) })
			return
		}
		defer func() { _ = os.Remove(name) }()

		res, runErr := shell.Run(ctx, shell.Command{
			Name: command,
			Args: []string{
				"-o", name,
				"-l", level,
				"-s", itoa(scale),
				"-m", "2",
			},
			Stdin: text,
		})
		if runErr == nil && !res.OK() {
			runErr = errors.New(res.Error())
		}
		if runErr != nil {
			if errors.Is(runErr, shell.ErrNotFound) {
				runErr = errors.New(l10n.Tf("panel.programMissing", map[string]any{"program": command}))
			}
			done(func() { s.image.SetResult(nil, runErr, text, time.Since(started)) })
			return
		}
		data, err := fileio.ReadFileLimited(name, maxImageSize)
		done(func() { s.image.SetResult(data, err, text, time.Since(started)) })
	}()
}

// itoa writes i in decimal.
func itoa(i int) string { return fmt.Sprint(i) }
