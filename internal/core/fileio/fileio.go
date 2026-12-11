// Package fileio contains the small, durable filesystem operations shared
// by DevTote's editors and settings.
package fileio

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ErrTooLarge identifies input rejected before it was read in full.
var ErrTooLarge = errors.New("file exceeds size limit")

// ReadFileLimited reads at most limit bytes. It refuses oversize files rather
// than returning a prefix that a caller could mistake for complete content.
func ReadFileLimited(path string, limit int64) (data []byte, err error) {
	if limit <= 0 {
		return nil, fmt.Errorf("read %s: invalid size limit %d", path, limit)
	}
	// Callers intentionally choose user documents and helper output paths.
	f, err := os.Open(path) //nolint:gosec // Reading the caller's chosen path is the operation.
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := f.Close(); err == nil && closeErr != nil {
			data = nil
			err = fmt.Errorf("close %s: %w", path, closeErr)
		}
	}()
	data, err = io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("read %s (%d bytes): %w", path, limit, ErrTooLarge)
	}
	return data, nil
}

// WriteFileAtomic writes data beside path and renames it into place. An
// existing file keeps its permission bits; a new file uses perm. The old
// file remains untouched if writing or syncing the replacement fails.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) (err error) {
	if path == "" {
		return fmt.Errorf("write file: empty path")
	}
	mode := perm.Perm()
	if info, statErr := os.Stat(path); statErr == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("write %s: not a regular file", path)
		}
		mode = info.Mode().Perm()
	} else if !os.IsNotExist(statErr) {
		return fmt.Errorf("stat %s: %w", path, statErr)
	}

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".devtote-save-*")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}
	name := tmp.Name()
	defer func() {
		_ = tmp.Close()
		if err != nil {
			_ = os.Remove(name)
		}
	}()
	if err = tmp.Chmod(mode); err != nil {
		return fmt.Errorf("set file permissions: %w", err)
	}
	if _, err = tmp.Write(data); err != nil {
		return fmt.Errorf("write temporary file: %w", err)
	}
	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("sync temporary file: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("close temporary file: %w", err)
	}
	if err = os.Rename(name, path); err != nil {
		return fmt.Errorf("replace %s: %w", path, err)
	}
	return nil
}
