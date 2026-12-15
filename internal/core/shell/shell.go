// Package shell runs the helper programs the tools use. Commands are passed
// as an executable plus an argument vector, never through a command shell.
package shell

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"
)

const (
	// DefaultTimeout stops a helper that does not answer. A caller can choose
	// a shorter or longer deadline, but not an unbounded run.
	DefaultTimeout = 15 * time.Second
	// DefaultOutputLimit bounds each of stdout and stderr. Output beyond the
	// limit is discarded, and Run reports ErrOutputLimit instead of treating
	// incomplete output as a successful result.
	DefaultOutputLimit = 4 << 20 // 4 MiB
	// waitDelay bounds the time Wait can remain blocked on pipes inherited by
	// a child after the requested process exits or is canceled.
	waitDelay = 2 * time.Second
)

// ErrOutputLimit reports that a helper produced more than the allowed output.
var ErrOutputLimit = errors.New("command output limit exceeded")

// Command describes one helper invocation.
type Command struct {
	Name string
	Args []string
	// Stdin is the complete standard input for the helper.
	Stdin string
	// Env contains optional KEY=VALUE additions to the current environment.
	Env []string
	// Timeout defaults to DefaultTimeout. Non-positive values do not disable
	// the deadline; they select the default.
	Timeout time.Duration
	// OutputLimit is the maximum number of bytes retained from each output
	// stream. Non-positive values select DefaultOutputLimit.
	OutputLimit int
}

// Result is a helper's bounded output and exit status.
type Result struct {
	Stdout, Stderr                   string
	Code                             int
	Took                             time.Duration
	StdoutTruncated, StderrTruncated bool
}

// OK reports whether the process exited successfully and neither output
// stream was truncated.
func (r Result) OK() bool {
	return r.Code == 0 && !r.StdoutTruncated && !r.StderrTruncated
}

// Error returns the useful diagnostic for a failed process. Stderr is often
// the only explanation offered by jq and diagram tools.
func (r Result) Error() string {
	if r.StdoutTruncated || r.StderrTruncated {
		return ErrOutputLimit.Error()
	}
	if r.Stderr != "" {
		return r.Stderr
	}
	if r.Stdout != "" {
		return r.Stdout
	}
	return fmt.Sprintf("exit status %d", r.Code)
}

// Run executes a command with a deadline and bounded output. The returned
// result retains the allowed prefix even when execution or a limit fails.
func Run(ctx context.Context, c Command) (Result, error) {
	var res Result
	if ctx == nil {
		ctx = context.Background()
	}
	if c.Timeout <= 0 {
		c.Timeout = DefaultTimeout
	}
	if c.OutputLimit <= 0 {
		c.OutputLimit = DefaultOutputLimit
	}
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()

	// The executable and argument vector are configured explicitly; no shell
	// parses document text, and every UI entry point requires user action.
	cmd := exec.CommandContext(ctx, c.Name, c.Args...) //nolint:gosec
	configureProcess(cmd)
	cmd.Stdin = bytes.NewBufferString(c.Stdin)
	if len(c.Env) > 0 {
		cmd.Env = append(os.Environ(), c.Env...)
	}
	// A canceled parent can leave grandchildren holding the output pipes.
	// WaitDelay ensures those descriptors cannot keep the UI task blocked.
	cmd.WaitDelay = waitDelay
	stdout := &boundedBuffer{limit: c.OutputLimit}
	stderr := &boundedBuffer{limit: c.OutputLimit}
	cmd.Stdout, cmd.Stderr = stdout, stderr

	started := time.Now()
	runErr := cmd.Run()
	res.Took = time.Since(started)
	res.Stdout, res.Stderr = stdout.String(), stderr.String()
	res.StdoutTruncated, res.StderrTruncated = stdout.truncated, stderr.truncated
	if cmd.ProcessState != nil {
		res.Code = cmd.ProcessState.ExitCode()
	} else if runErr != nil {
		res.Code = 126 // command could not start
	}
	if ctx.Err() != nil {
		return res, ctx.Err()
	}
	if res.StdoutTruncated || res.StderrTruncated {
		return res, fmt.Errorf("%w: %d bytes per stream", ErrOutputLimit, c.OutputLimit)
	}
	if runErr != nil && (errors.Is(runErr, os.ErrNotExist) || errors.Is(runErr, exec.ErrNotFound)) {
		return res, fmt.Errorf("%w: %s", ErrNotFound, c.Name)
	}
	return res, runErr
}

// boundedBuffer retains at most limit bytes while reporting every write as
// consumed. Discarding the excess avoids an unbounded buffer without blocking
// a helper that continues writing.
// The buffer is a named field, not embedded: promoting bytes.Buffer.ReadFrom
// would let io.Copy bypass the bounded Write method.
type boundedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (b *boundedBuffer) String() string { return b.buf.String() }

func (b *boundedBuffer) Write(p []byte) (int, error) {
	original := len(p)
	remaining := b.limit - b.buf.Len()
	if remaining > 0 {
		keep := min(len(p), remaining)
		_, _ = b.buf.Write(p[:keep])
		p = p[keep:]
	}
	if len(p) > 0 {
		b.truncated = true
	}
	return original, nil
}
