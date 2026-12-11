package architecture_test

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const module = "github.com/Marlowick/DevTote/"

// TestLayerImports checks the dependency direction the architecture claims:
// tools do not know the shell, the pure core knows neither UI nor tools, and
// the workspace does not know concrete tools.
func TestLayerImports(t *testing.T) {
	root := releaseRoot(t)
	cmd := exec.Command("go", "list", "-f", `{{.ImportPath}}|{{join .Imports " "}}`, "./internal/...")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOWORK=off")
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			t.Fatalf("go list: %v\n%s", err, exit.Stderr)
		}
		t.Fatalf("go list: %v", err)
	}
	checks := []struct {
		prefix string
		forbid []string
		why    string
	}{
		{"internal/tools/", []string{"internal/app"}, "a tool must not import the shell"},
		{"internal/core/", []string{"internal/app", "internal/ui", "internal/tools"}, "core must stay below UI and tool layers"},
		{"internal/workspace", []string{"internal/tools"}, "workspace must not know concrete tools"},
		{"internal/plugin", []string{"internal/app", "internal/tools"}, "the plugin contract must not know the shell or tools"},
		{"internal/tool", []string{"internal/app", "internal/tools"}, "tool metadata must not know the shell or tools"},
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		importPath, imports, ok := strings.Cut(line, "|")
		if !ok {
			continue
		}
		rel := strings.TrimPrefix(importPath, module)
		for _, check := range checks {
			if !strings.HasPrefix(rel, check.prefix) {
				continue
			}
			for _, forbidden := range check.forbid {
				if hasImport(imports, forbidden) {
					t.Errorf("%s imports %s: %s", rel, forbidden, check.why)
				}
			}
		}
	}
}

func hasImport(imports, forbidden string) bool {
	for _, imp := range strings.Fields(imports) {
		if strings.TrimPrefix(imp, module) == forbidden {
			return true
		}
	}
	return false
}
