package shell

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

// Probe is what a helper program turned out to be, as the tools explain it
// to a person whose computer does not have one on its path.
type Probe struct {
	// Name is the program as it was asked for: "jq", or a path.
	Name string
	// Path is where it was found, empty when it was not.
	Path string
	// Version is what the program said when asked for it, empty when it
	// does not answer that way.
	Version string
	// Err says why it is not usable: not found, or it could not be run.
	Err error
}

// Found reports whether the program is usable.
func (p Probe) Found() bool { return p.Err == nil && p.Path != "" }

// ErrNotFound is what Probe reports when nothing of that name is on the
// path: the message the tools turn into an installation hint.
var ErrNotFound = errors.New("shell: program not found")

// ProbeVersion asks a program where it is and which version it is, with the
// flag its version takes. It never runs through a shell, and gives up on a
// program that hangs.
func ProbeVersion(ctx context.Context, name, versionFlag string) Probe {
	probe := Probe{Name: name}
	if strings.TrimSpace(name) == "" {
		probe.Err = ErrNotFound
		return probe
	}
	path, err := exec.LookPath(name)
	if err != nil {
		probe.Err = ErrNotFound
		return probe
	}
	probe.Path = path
	if versionFlag == "" {
		return probe
	}
	res, runErr := Run(ctx, Command{
		Name:    path,
		Args:    []string{versionFlag},
		Timeout: time.Second * 5,
	})
	if runErr != nil {
		// A program that cannot say its version is still usable: the
		// version is an explanation, not a requirement.
		probe.Version = ""
		return probe
	}
	probe.Version = strings.TrimSpace(firstLine(res.Stdout + res.Stderr))
	return probe
}

// firstLine returns the first line of s, which is all a hint line holds.
func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
