package plugins

import (
	"slices"
	"testing"

	"github.com/Marlowick/DevTote/internal/plugin"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestCoreMountsTheCoreModesAndTools(t *testing.T) {
	host := plugin.Mount(workspace.New(workspace.NewRegistry()), nil, Core()...)
	modeNames := make([]string, 0, 4)
	for _, mode := range host.Modes() {
		modeNames = append(modeNames, mode.Name)
	}
	if want := []string{"plain", "json", "markdown", "calc"}; !slices.Equal(modeNames, want) {
		t.Fatalf("modes = %v, want %v", modeNames, want)
	}
	toolNames := make([]string, 0, 8)
	for _, d := range host.Tools().All() {
		toolNames = append(toolNames, d.Name)
	}
	want := []string{"plain", "json", "markdown", "calc", "diff", "diff.preview", "time", "notes.notebook"}
	if !slices.Equal(toolNames, want) {
		t.Fatalf("tools = %v, want %v", toolNames, want)
	}
	if got := len(host.Factories()); got != len(want) {
		t.Fatalf("factories = %d, want %d", got, len(want))
	}
}
