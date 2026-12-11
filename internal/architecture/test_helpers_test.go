package architecture_test

import (
	"path/filepath"
	"testing"
)

// releaseRoot returns the repository root from internal/architecture.
func releaseRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}
