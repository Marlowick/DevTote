package app

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"
)

// The app icon is DevTote's own drawing: a grid of tools, which is what the
// window holds. The SVG beside the PNG is the editable source; the runtime
// uses the PNG because native window and Dock APIs take raster images.
//
//go:embed assets/devtote-icon.png
var appIconPNG []byte

// installAppIcon gives the window and the macOS Dock the same embedded
// drawing.
func (a *App) installAppIcon() { installIcon(a.win, appIconPNG) }

// installIcon gives a window and the macOS Dock the same PNG.
func installIcon(win *mygo.Window, png []byte) {
	if win != nil {
		if err := win.SetIcon(png); err != nil {
			log.Printf("app: set window icon: %v", err)
		}
	}
	if err := mygo.App.Dock.SetIcon(png); err != nil {
		log.Printf("app: set Dock icon: %v", err)
	}
}
