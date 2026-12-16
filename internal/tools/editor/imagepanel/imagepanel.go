// Package imagepanel is the shape of a tool that draws a picture: the text
// on one side, the picture it makes on the other, with the picture zoomed
// and opened large.
//
// The tools that make one — a QR code, a diagram from mermaid or plantuml —
// differ in what they run and what they say; how the picture is shown, and
// how a person looks at it, is the same, and is written once here.
package imagepanel

import (
	"time"

	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/components"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

// State is the panel's state, kept by the editor across frames.
type State struct {
	// data is the picture, as the program wrote it, and err what went wrong
	// making it.
	data []byte
	err  error

	// source is the picture decoded, kept until the data changes: decoding
	// an SVG parses it, which is not done twice for one picture.
	source ui.ImageSource
	// revision identifies immutable result data without retaining a second
	// byte-for-byte copy merely to detect changes.
	revision        uint64
	decodedRevision uint64

	// zoom is how large the picture shows, as a multiple of its own size:
	// the arrows change it. Zero asks for the fit, which the first frame
	// that knows the pane's size works out.
	zoom float32
	// fit is set while the picture is to be fitted to the pane: the first
	// frame that laid one out gives it the size that shows it whole.
	fit bool
	// open shows the picture large, over the window, where it zooms
	// further.
	open bool

	// ran is what the picture was made from, which is shown above it.
	ran string
	// took is how long the program took, in words.
	took string

	// running is the run in flight, and done reports that one finished.
	running bool
	// pending asks for a run on the next frame, which the editor reads to
	// start it after the frame that asked.
	pending bool
}

// SetResult gives the panel what a run wrote, which the editor does on the
// UI thread once the program is done.
func (s *State) SetResult(data []byte, err error, ran string, took time.Duration) {
	s.running = false
	s.revision++
	// A new picture is fitted again: a diagram larger than the one before
	// is shown whole, rather than cut at the pane's edge.
	s.fit = true
	s.err = err
	s.data = data
	s.ran = ran
	if err != nil || len(data) == 0 {
		s.took = ""
		return
	}
	s.took = took.Round(time.Millisecond).String()
}

// Data returns the picture as the program wrote it.
func (s *State) Data() []byte { return s.data }

// Err returns the last rendering or image-read error.
func (s *State) Err() error { return s.err }

// Request asks for the picture to be made again.
func (s *State) Request() { s.pending = true }

// Pending reports whether a run was asked for and not started, and
// ClearPending takes the request.
func (s *State) Pending() bool      { return s.pending }
func (s *State) ClearPending()      { s.pending = false }
func (s *State) SetRunning(on bool) { s.running = on }

// Zoom returns how large the picture shows: its own size when it was never
// fitted, the fitted one after.
func (s *State) Zoom() float32 {
	if s.zoom <= 0 {
		return 1
	}
	return s.zoom
}

// fitting reports whether the picture is still to be fitted to its pane.
func (s *State) fitting() bool { return s.fit || s.zoom <= 0 }

// fitTo sets the zoom that shows a picture of w×h whole in a pane of the
// given size.
//
// It never enlarges: a code or a small diagram shows at its own size, and
// only one larger than the pane shrinks. A picture that fills the pane at
// its own size leaves the room around it as the drawing means it.
func (s *State) fitTo(w, h, paneW, paneH float32) {
	if w <= 0 || h <= 0 || paneW <= 0 || paneH <= 0 {
		return
	}
	z := min(paneW/w, paneH/h)
	if z > 1 {
		z = 1
	}
	s.SetZoom(z)
	s.fit = false
}

// Fit requests fit-to-pane on the next layout that knows the picture's
// size. It deliberately leaves the current zoom alone until then.
func (s *State) Fit() { s.fit = true }

// SetZoom sets how large the picture shows, within what a pane holds.
func (s *State) SetZoom(z float32) {
	// A diagram drawn at twice the size has to come down to a fifth to fit
	// a narrow pane: the floor is what a picture can shrink to and still
	// read, not what a round number suggests.
	if z < 0.1 {
		z = 0.1
	}
	if z > 8 {
		z = 8
	}
	s.zoom = z
}

// Open reports whether the picture shows large, and Toggle opens it or puts
// it back.
func (s *State) Open() bool { return s.open }
func (s *State) Toggle()    { s.open = !s.open }

// View builds the panel: what was made, the picture, and how to look at it.
func (s *State) View(c *ui.Context, running bool) {
	theme := c.Theme()
	ui.Column(c.Key("picture")).Fill().Children(func() {
		s.viewBar(c, theme, running)
		s.viewPicture(c, theme, running)
	})
	s.viewLarge(c, theme)
}

// viewBar builds the line above the picture: what made it, and the zoom.
func (s *State) viewBar(c *ui.Context, theme *ui.Theme, running bool) {
	components.Toolbar(c, "picture-bar", func() {
		ui.Text(c, s.ran).FontSize(11).TextColor(theme.TextMuted).
			SingleLine().MaxWidth(200)
		ui.Box(c).Grow(1)
		if s.took != "" {
			ui.Text(c, s.took).FontSize(11).TextColor(theme.TextMuted)
		}
		out := ui.Box(c.Key("zoom-out")).Shrink(0).Padding(3, 9).Radius(uitheme.RadiusSmall).
			Focusable().Role(ui.RoleButton).Label(l10n.T("picture.zoomOut"))
		out.Children(func() { ui.Text(c, "−").FontSize(12) })
		if out.Clicked() {
			s.SetZoom(s.Zoom() / 1.25)
		}
		ui.Textf(c, "%d%%", int(s.Zoom()*100)).FontSize(11).TextColor(theme.TextMuted)
		in := ui.Box(c.Key("zoom-in")).Shrink(0).Padding(3, 9).Radius(uitheme.RadiusSmall).
			Focusable().Role(ui.RoleButton).Label(l10n.T("picture.zoomIn"))
		in.Children(func() { ui.Text(c, "+").FontSize(12) })
		if in.Clicked() {
			s.SetZoom(s.Zoom() * 1.25)
		}
		large := ui.Box(c.Key("zoom-fit")).Shrink(0).Padding(3, 9).Radius(uitheme.RadiusSmall).
			Focusable().Role(ui.RoleButton).Label(l10n.T("picture.fitHint"))
		large.Children(func() { ui.Text(c, l10n.T("picture.fit")).FontSize(11).TextColor(theme.TextMuted) })
		if large.Clicked() {
			s.Fit()
		}
	})
}

// viewPicture builds the picture, in a scroll view that the zoom moves: a
// code or a diagram is often larger than the pane it is shown in.
func (s *State) viewPicture(c *ui.Context, theme *ui.Theme, running bool) {
	switch {
	case running:
		ui.Column(c.Key("loading")).Grow(1).Center().Gap(8).Children(func() {
			ui.Spinner(c.Key("spinner")).Label(l10n.T("picture.rendering"))
			ui.Text(c, l10n.T("picture.rendering")).FontSize(11).TextColor(theme.TextMuted)
		})
	case s.err != nil:
		// The tool that could not draw says why, in the app's way of
		// saying a thing failed rather than in its own.
		components.ErrorTitled(c, theme, "error", l10n.T("picture.failedTitle"), s.err.Error())
	case len(s.data) == 0:
		components.Empty(c, theme, "idle", l10n.T("picture.empty.title"),
			l10n.T("picture.empty.body"), nil)
	default:
		src, err := s.decoded()
		if err != nil {
			components.Error(c, theme, "bad", l10n.Tf("picture.decodeFailed", map[string]any{"error": err.Error()}))
			return
		}
		scroll := ui.Scroll(c.Key("picture-scroll")).Grow(1).FillWidth()
		// The pane the picture has, as the frame before laid it out: the
		// fit needs a size, and the picture is in it.
		if r := scroll.Bounds(); s.fitting() {
			if w, h := ui.ImageSize(src); r.W > 0 && r.H > 0 {
				s.fitTo(w, h, r.W-24, r.H-24) // the padding around it
			}
		}
		scroll.Children(func() {
			ui.Column(c.Key("picture-pad")).FillWidth().Padding(12).Children(func() {
				// A press or Enter opens the picture large, which is how a
				// code is read off the screen and a diagram is studied.
				img := sized(c.Key("img"), src, s.Zoom())
				img.Focusable().Role(ui.RoleButton).Cursor(ui.CursorPointer).
					Label(l10n.T("picture.label")).Tooltip(l10n.T("picture.openHint"))
				if img.Clicked() {
					s.open = true
				}
			})
		})
	}
}

// decoded returns the picture as an image source, kept until the data
// changes.
func (s *State) decoded() (ui.ImageSource, error) {
	if s.source != nil && s.decodedRevision == s.revision {
		return s.source, nil
	}
	src, err := ui.DecodeImage(s.data)
	s.decodedRevision = s.revision
	if err != nil {
		s.source = nil
		return nil, err
	}
	s.source = src
	return src, nil
}

// viewLarge builds the picture over the window, as large as the window
// holds: a press closes it.
func (s *State) viewLarge(c *ui.Context, theme *ui.Theme) {
	if !s.open {
		return
	}
	src, err := s.decoded()
	if err != nil {
		s.open = false
		return
	}
	open := true
	ui.Modal(c.Key("picture-large"), &open, func() {
		ui.Column(c.Key("large")).Padding(12).Gap(8).Children(func() {
			ui.Textf(c, "%d%%", int(s.Zoom()*100)).FontSize(11).TextColor(theme.TextMuted)
			sized(c.Key("large-img"), src, s.Zoom())
		})
	})
	if !open {
		s.open = false
	}
}

// sized builds the picture at its own size times zoom, which is what the
// panel's arrows and its fit button change: an image is shown at a size,
// not scaled after the fact.
func sized(c *ui.Context, src ui.ImageSource, zoom float32) ui.Element {
	w, h := ui.ImageSize(src)
	if w <= 0 || h <= 0 {
		return ui.Image(c, src)
	}
	return ui.Image(c, src).Size(w*zoom, h*zoom).Fit(ui.ScaleDown)
}
