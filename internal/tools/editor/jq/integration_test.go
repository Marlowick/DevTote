package jq

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestRealJQ(t *testing.T) {
	if os.Getenv("DEVTOTE_INTEGRATION") == "" {
		t.Skip("set DEVTOTE_INTEGRATION=1 to run installed jq")
	}
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq is not installed")
	}
	state := State{Filter: ".items | map(.name) | join(\",\")", Mode: Raw}
	updates := make(chan func(), 1)
	state.RunContext(context.Background(), `{"items":[{"name":"DevTote"},{"name":"jq"}]}`, func(update func()) {
		updates <- update
	})
	select {
	case update := <-updates:
		update()
	case <-time.After(10 * time.Second):
		t.Fatal("jq did not return")
	}
	if got := state.result.Stdout; strings.TrimSpace(got) != "DevTote,jq" {
		t.Fatalf("jq answer = %q, error = %v, process = %q", got, state.err, state.result.Error())
	}
}
