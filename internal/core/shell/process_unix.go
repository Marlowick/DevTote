//go:build darwin || linux

package shell

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// configureProcess isolates the helper in a process group so cancellation
// also reaches renderer children such as Chromium.
func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
}
