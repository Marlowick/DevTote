package architecture_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSourcePackageStaysSelfDescribing checks that the release's identity and
// packaging do not point at the old project name or a directory this source
// package does not carry. Third-party licenses belong to their upstream
// modules, not to a licenses directory copied into this repository.
func TestSourcePackageStaysSelfDescribing(t *testing.T) {
	root := releaseRoot(t)
	if _, err := os.Stat(filepath.Join(root, "licenses")); !os.IsNotExist(err) {
		t.Errorf("the source package should not carry a licenses directory")
	}
	if _, err := os.Stat(filepath.Join(root, "cmd", "comb")); !os.IsNotExist(err) {
		t.Error("the old cmd/comb entry point is still present")
	}
	if _, err := os.Stat(filepath.Join(root, "cmd", "devtote")); err != nil {
		t.Errorf("cmd/devtote is missing: %v", err)
	}
	for _, name := range []string{"README.md", "THIRD_PARTY_NOTICES.md", "docs/ARCHITECTURE.md"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "Marlowick/Comb") {
			t.Errorf("%s still links to the old repository", name)
		}
		if strings.Contains(string(data), "[`licenses/`]") || strings.Contains(string(data), "licenses/") {
			t.Errorf("%s still refers to the removed licenses directory", name)
		}
	}
}
