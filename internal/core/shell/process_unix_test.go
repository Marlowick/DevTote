//go:build darwin || linux

package shell

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestCancellationKillsDescendantProcesses(t *testing.T) {
	dir := t.TempDir()
	ready := filepath.Join(dir, "ready")
	marker := filepath.Join(dir, "descendant-survived")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := Run(ctx, Command{
			Name:    os.Args[0],
			Args:    []string{"-test.run=^TestProcessTreeHelperProcess$", "--", "parent", ready, marker},
			Env:     []string{"DEVTOTE_PROCESS_TREE_HELPER=1"},
			Timeout: 5 * time.Second,
		})
		done <- err
	}()

	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if time.Now().After(deadline) {
			t.Fatal("descendant did not become ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancellation error = %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("canceling the process tree blocked")
	}

	// Without group cancellation the leaf writes this marker after 250 ms.
	time.Sleep(700 * time.Millisecond)
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("descendant survived group cancellation: %v", err)
	}
}

// TestProcessTreeHelperProcess runs only in subprocesses started above.
func TestProcessTreeHelperProcess(t *testing.T) {
	if os.Getenv("DEVTOTE_PROCESS_TREE_HELPER") != "1" {
		return
	}
	args := os.Args
	separator := len(args) - 1
	for separator >= 0 && args[separator] != "--" {
		separator--
	}
	if separator < 0 || len(args)-separator != 4 {
		os.Exit(64)
	}
	mode, ready, marker := args[separator+1], args[separator+2], args[separator+3]
	switch mode {
	case "parent":
		cmd := exec.Command(os.Args[0], "-test.run=^TestProcessTreeHelperProcess$", "--", "leaf", ready, marker)
		cmd.Env = append(os.Environ(), "DEVTOTE_PROCESS_TREE_HELPER=1")
		if err := cmd.Run(); err != nil {
			os.Exit(65)
		}
		time.Sleep(time.Minute)
	case "leaf":
		if err := os.WriteFile(ready, []byte(fmt.Sprint(os.Getpid())), 0o600); err != nil {
			os.Exit(66)
		}
		time.Sleep(250 * time.Millisecond)
		if err := os.WriteFile(marker, []byte("survived"), 0o600); err != nil {
			os.Exit(67)
		}
	}
	os.Exit(0)
}
