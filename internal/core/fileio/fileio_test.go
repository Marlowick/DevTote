package fileio

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadFileLimited(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.txt")
	if err := os.WriteFile(path, []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := ReadFileLimited(path, 5)
	if err != nil || string(data) != "12345" {
		t.Fatalf("ReadFileLimited = %q, %v", data, err)
	}
	data, err = ReadFileLimited(path, 4)
	if !errors.Is(err, ErrTooLarge) || !strings.Contains(err.Error(), "exceeds") || data != nil {
		t.Fatalf("oversize read = %q, %v", data, err)
	}
}
