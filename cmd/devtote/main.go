// DevTote is a developer's toolbox: a window of tabs, each an editor or a
// tool, with a command palette that reaches them all.
//
//	go run ./cmd/devtote
//
// A diff made in a terminal opens in the window:
//
//	diff a.txt b.txt | go run ./cmd/devtote diff
//	go run ./cmd/devtote diff a.txt b.txt
package main

import (
	"fmt"
	"io"
	"log"
	"os"

	"github.com/egoist/mygo"

	"github.com/Marlowick/DevTote/internal/app"
	"github.com/Marlowick/DevTote/internal/core/cli"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// appName is the product name the desktop reads: the menu role labels and
// the user-data directory use it.
const appName = "DevTote"

// version is what the About window shows, kept in step with the version in
// mygo.json that names the bundle.
const version = "0.2.0"

func main() {
	command := cli.Read(os.Args[1:], os.Stdin, version)
	if command.Immediate {
		code := writeImmediate(command, os.Stdout, os.Stderr)
		if code != 0 {
			os.Exit(code)
		}
		return
	}

	mygo.App.SetName(appName)
	mygo.App.SetVersion(version)
	app.SetVersion(version)
	a := app.New(app.Options{
		Title:   appName,
		AppName: appName,
		Width:   1080,
		Height:  720,
		BarStyles: workspace.BarStyles{
			ShowClose: true,
		},
		// The window takes the desktop's appearance, light or dark, and
		// follows it as the desktop changes: GitHub is a look in both.
		FollowSystemTheme: true,
		// What the program was asked for is read before the window: the
		// diff on the input is there only until process start ends.
		Startup: command,
	})
	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}

func writeImmediate(command cli.Command, stdout, stderr io.Writer) int {
	if command.Output != "" {
		if _, err := fmt.Fprintln(stdout, command.Output); err != nil {
			return 1
		}
	}
	if command.Err != nil {
		if _, err := fmt.Fprintf(stderr, "devtote: %v\n", command.Err); err != nil {
			return 1
		}
	}
	return command.ExitCode
}
