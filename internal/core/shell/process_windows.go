//go:build windows

package shell

import "os/exec"

// configureProcess retains exec.CommandContext's Process.Kill behavior.
// WaitDelay still bounds pipes inherited by descendants.
func configureProcess(cmd *exec.Cmd) {}
