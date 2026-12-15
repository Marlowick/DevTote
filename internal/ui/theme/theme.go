// Package theme builds the app's look: GitHub's Primer design, its system
// type, canvas and border roles, and the compact controls of a developer
// tool.
//
// Everything the app draws takes its colors from one ui.Theme: the window's
// chrome, its controls, the code editor, Markdown, and every panel. A look
// is written once here, and every part of the app follows it, rather than
// each part keeping colors of its own.
package theme

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// Primer's corner scale: controls and cards share the small radius, while
// dialogs and overlays take the medium one. Labels and count pills use the
// full round.
const (
	RadiusSmall      float32 = 6
	RadiusMedium     float32 = 6
	RadiusLarge      float32 = 6
	RadiusExtraLarge float32 = 12
	RadiusFull       float32 = 999
)

// GitHub Primer's light and dark roles. Names follow the design system, so
// a component asks for a role rather than for a literal color.
const (
	lightCanvasDefault = "#ffffff"
	lightCanvasSubtle  = "#f6f8fa"
	lightCanvasInset   = "#f6f8fa"
	lightBorderDefault = "#d0d7de"
	lightBorderMuted   = "#d8dee4"
	lightFgDefault     = "#1f2328"
	lightFgMuted       = "#656d76"
	lightAccent        = "#0969da"
	lightAccentHover   = "#0860ca"
	lightAccentPressed = "#0757ba"
	lightAccentSubtle  = "#ddf4ff"
	lightDanger        = "#cf222e"
	lightDangerSubtle  = "#ffebe9"
	lightDangerInk     = "#82071e"
	lightAttention     = "#9a6700"
	lightSuccess       = "#1a7f37"
	lightSuccessSubtle = "#dafbe1"
	lightHeader        = "#24292f"
	lightHeaderField   = "#32383f"
	lightHeaderBorder  = "#444c56"
	lightOverlay       = "#ffffff"

	darkCanvasDefault = "#0d1117"
	darkCanvasSubtle  = "#161b22"
	darkCanvasInset   = "#010409"
	darkBorderDefault = "#30363d"
	darkBorderMuted   = "#21262d"
	darkFgDefault     = "#e6edf3"
	darkFgMuted       = "#8b949e"
	darkAccent        = "#2f81f7"
	darkAccentInk     = "#79c0ff"
	darkAccentHover   = "#388bfd"
	darkAccentPressed = "#388bfd"
	darkAccentSubtle  = "#1f6feb33"
	darkDanger        = "#f85149"
	darkDangerSubtle  = "#f8514933"
	darkDangerInk     = "#ffdcd7"
	darkAttention     = "#d29922"
	darkSuccess       = "#3fb950"
	darkSuccessSubtle = "#2ea04326"
	darkHeader        = "#161b22"
	darkHeaderField   = "#21262d"
	darkHeaderBorder  = "#30363d"
	darkOverlay       = "#161b22"
)

// The type scale. GitHub reads at 14 DIPs, with 16 for sheet titles and 20
// for the one thing a dialog or page is about.
const (
	TextCaption float32 = 12
	TextSmall   float32 = 12
	TextBody    float32 = 14
	TextTitle   float32 = 16
	TextDisplay float32 = 20
)

// uiFont is the interface and Markdown family. It is empty until a person
// chooses another installed family, which selects the window's system sans.
var uiFont string

// SetUIFont chooses the family used by the interface and Markdown. An empty
// family follows the platform's system sans.
func SetUIFont(name string) { uiFont = strings.TrimSpace(name) }

// UIFont returns the family in use, empty for the system sans.
func UIFont() string { return uiFont }

// ControlFontSize is the type size of the window's chrome — tab titles, status
// text, toolbar buttons — one step below the body so that the work area reads
// first, and large enough to stay crisp on the platform's text layout.
const ControlFontSize float32 = 13

// Light returns the GitHub theme for a light appearance.
func Light() *ui.Theme {
	return &ui.Theme{
		Background:     ui.Hex(lightCanvasDefault),
		Surface:        ui.Hex(lightCanvasSubtle),
		SurfaceHover:   ui.Hex("#eef1f4"),
		SurfacePressed: ui.Hex("#e6eaef"),
		Border:         ui.Hex(lightBorderDefault),
		Text:           ui.Hex(lightFgDefault),
		TextMuted:      ui.Hex(lightFgMuted),
		Accent:         ui.Hex(lightAccent),
		AccentHover:    ui.Hex(lightAccentHover),
		AccentPressed:  ui.Hex(lightAccentPressed),
		AccentText:     ui.Hex("#ffffff"),
		InactiveAccent: ui.Hex(lightBorderDefault),

		Danger:  ui.Hex(lightDanger),
		Warning: ui.Hex(lightAttention),
		Success: ui.Hex(lightSuccess),

		Selection:       ui.RGBA(0x09, 0x69, 0xda, 0.20),
		Focus:           ui.Hex(lightAccent),
		FocusRingWidth:  2,
		FocusRingOffset: 1,

		Inverse:     ui.Hex(lightHeader),
		InverseText: ui.Hex("#ffffff"),

		Scrollbar:      ui.RGBA(0x1f, 0x23, 0x28, 0.38),
		ScrollbarWidth: 6,
		ScrollbarStyle: ui.ScrollbarStyle{ThumbWidth: 6, TrackWidth: 12},

		Radius:   RadiusSmall,
		Spacing:  4,
		FontSize: TextBody,
		Font:     uiFont,
	}
}

// Dark returns the GitHub theme for a dark appearance.
func Dark() *ui.Theme {
	return &ui.Theme{
		Dark:           true,
		Background:     ui.Hex(darkCanvasDefault),
		Surface:        ui.Hex(darkCanvasSubtle),
		SurfaceHover:   ui.Hex("#1f242c"),
		SurfacePressed: ui.Hex("#262c36"),
		Border:         ui.Hex(darkBorderDefault),
		Text:           ui.Hex(darkFgDefault),
		TextMuted:      ui.Hex(darkFgMuted),

		Accent:      ui.Hex(darkAccent),
		AccentHover: ui.Hex(darkAccentHover),
		// Pressed keeps the contrast of hover with the dark on-accent ink.
		AccentPressed:  ui.Hex(darkAccentHover),
		AccentText:     ui.Hex(darkCanvasDefault),
		InactiveAccent: ui.Hex(darkBorderDefault),

		Danger:  ui.Hex(darkDanger),
		Warning: ui.Hex(darkAttention),
		Success: ui.Hex(darkSuccess),

		Selection:       ui.RGBA(0x38, 0x8b, 0xfd, 0.40),
		Focus:           ui.Hex(darkAccent),
		FocusRingWidth:  2,
		FocusRingOffset: 1,

		Inverse:     ui.Hex("#21262d"),
		InverseText: ui.Hex("#f0f6fc"),

		Scrollbar:      ui.RGBA(0x6e, 0x76, 0x81, 0.50),
		ScrollbarWidth: 6,
		ScrollbarStyle: ui.ScrollbarStyle{ThumbWidth: 6, TrackWidth: 12},

		Radius:   RadiusSmall,
		Spacing:  4,
		FontSize: TextBody,
		Font:     uiFont,
	}
}

// Background returns the color the window is filled with before its first
// frame.
func Background(dark bool) string {
	if dark {
		return darkCanvasDefault
	}
	return lightCanvasDefault
}

// For returns the GitHub theme of an appearance.
func For(dark bool) *ui.Theme {
	if dark {
		return Dark()
	}
	return Light()
}

// Primer's canvas, border, and subtle-accent roles.
func SurfaceLowest(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex(darkCanvasInset)
	}
	return ui.Hex(lightCanvasDefault)
}

func SurfaceLow(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex(darkCanvasSubtle)
	}
	return ui.Hex(lightCanvasSubtle)
}

func SurfaceContainer(t *ui.Theme) ui.Color { return SurfaceLow(t) }

func SurfaceHigh(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex(darkOverlay)
	}
	return ui.Hex(lightOverlay)
}

func SurfaceHighest(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex("#21262d")
	}
	return ui.Hex(lightCanvasInset)
}

// PrimaryContainer and OnPrimaryContainer color a subtle selected state.
func PrimaryContainer(t *ui.Theme) ui.Color { return SecondaryContainer(t) }

func OnPrimaryContainer(t *ui.Theme) ui.Color { return OnSecondaryContainer(t) }

// SecondaryContainer is Primer's accent.subtle: the fill of a selected
// navigation row, a label, or a highlighted count.
func SecondaryContainer(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.RGBA(0x38, 0x8b, 0xfd, 0.15)
	}
	return ui.Hex(lightAccentSubtle)
}

func OnSecondaryContainer(t *ui.Theme) ui.Color {
	if t.Dark {
		// The subtle accent fill is lighter than the canvas, so the accent
		// itself loses contrast on small selected labels; the brighter ink
		// keeps them readable while staying in the same blue family.
		return ui.Hex(darkAccentInk)
	}
	return ui.Hex(lightAccent)
}

// ErrorContainer colors a fault in Primer's danger.subtle.
func ErrorContainer(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex(darkDangerSubtle)
	}
	return ui.Hex(lightDangerSubtle)
}

func OnErrorContainer(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex(darkDangerInk)
	}
	return ui.Hex(lightDangerInk)
}

// Outline and OutlineVariant are Primer's default and muted borders.
func Outline(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex(darkBorderDefault)
	}
	return ui.Hex(lightBorderDefault)
}

func OutlineVariant(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex(darkBorderMuted)
	}
	return ui.Hex(lightBorderMuted)
}

// TabStrip is the face of the strip the tabs sit on: a step darker than the
// page in the light appearance, a step lighter than it in the dark, so that
// the tab shown — drawn on the page's own canvas — stands out of it rather
// than blending into it.
func TabStrip(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex("#21262d")
	}
	return ui.Hex("#eaeef2")
}

// Navigation is the face of Primer's side navigation.
func Navigation(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex(darkCanvasDefault)
	}
	return ui.Hex(lightCanvasSubtle)
}

// Header is the top bar: a light canvas above the tab strip in the light
// appearance, and GitHub's quiet dark bar in the dark one.
func Header(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex(darkHeader)
	}
	return ui.Hex(lightCanvasDefault)
}

func HeaderText(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex("#f0f6fc")
	}
	return ui.Hex(lightFgDefault)
}

func HeaderMuted(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex("#8b949e")
	}
	return ui.Hex(lightFgMuted)
}

func HeaderField(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex(darkHeaderField)
	}
	return ui.Hex(lightCanvasSubtle)
}

// HeaderFieldHover is the search field under the pointer.
func HeaderFieldHover(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex("#30363d")
	}
	return ui.Hex("#eef1f4")
}

func HeaderBorder(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex(darkHeaderBorder)
	}
	return ui.Hex(lightBorderDefault)
}

// Card is Primer's boxed canvas: a surface with a border rather than a
// tonal elevation.
func Card(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex(darkCanvasDefault)
	}
	return ui.Hex(lightCanvasDefault)
}

func CardBorder(t *ui.Theme) ui.Color { return Outline(t) }

// CardShadow is GitHub's quiet box shadow: an edge, not a lifted sheet.
func CardShadow(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.RGBA(0x01, 0x04, 0x09, 0.45)
	}
	return ui.RGBA(0x1f, 0x23, 0x28, 0.04)
}

func CardShadowLift(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.RGBA(0x01, 0x04, 0x09, 0.60)
	}
	return ui.RGBA(0x1f, 0x23, 0x28, 0.10)
}

// Field is Primer's input canvas; its border and focus ring are the primary
// cue.
func Field(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex(darkCanvasDefault)
	}
	return ui.Hex(lightCanvasDefault)
}

func FieldRadius(t *ui.Theme) float32 { return RadiusSmall }

func FieldBorder(t *ui.Theme) ui.Color { return Outline(t) }

// Link is Primer's accent foreground, used where a control is a link rather
// than a filled button.
func Link(t *ui.Theme) ui.Color { return t.Accent }

// CodeBackground is the wash behind inline code, as GitHub Markdown draws
// it: a neutral translucent gray rather than a card surface.
func CodeBackground(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.RGBA(0x6e, 0x76, 0x81, 0.40)
	}
	return ui.RGBA(0xaf, 0xb8, 0xc1, 0.20)
}
