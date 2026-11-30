// Package storage implements the core.Storage port on the local filesystem.
package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/fredrir/mistral-cli/internal/core"
)

const (
	dirPerm     fs.FileMode = 0o755
	tempPattern             = ".mistral-tmp-*"
)

// Store is the filesystem backed implementation of core.Storage.
type Store struct{}

var _ core.Storage = (*Store)(nil)

// New returns a core.Storage backed by the OS filesystem.
func New() core.Storage { return &Store{} }

// Exists reports whether path exists. Only fs.ErrNotExist means "no": callers
// use this to pick a free output name, so a permission or I/O error must not be
// mistaken for an available path.
func (s *Store) Exists(path string) (bool, error) {
	_, err := os.Stat(path)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	default:
		return false, fmt.Errorf("storage: inspect %s: %w", path, err)
	}
}

// Mkdir creates dir and every missing parent. Existing directories are left
// untouched, so callers can create an asset directory without checking first.
func (s *Store) Mkdir(dir string) error {
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("storage: create directory %s: %w", dir, err)
	}
	return nil
}

// WriteAtomic writes data to path without replacing an existing file.
//
// The bytes go to a private 0600 temporary file in the destination directory,
// which is fsync'ed and then published with a hard link. The link either creates
// path complete or fails with fs.ErrExist, so readers never observe a partially
// written document. Filesystems that cannot link fall back to an exclusive
// create, which still refuses to clobber but is only atomic on the name.
//
// perm is applied with chmod after publication: the temporary file must stay
// private until it is complete, and Windows only honors the write bit anyway.
// Missing parent directories are created with 0755. A failure after
// publication removes the file just created, so a failed call leaves nothing
// behind.
func (s *Store) WriteAtomic(path string, data []byte, perm fs.FileMode) error {
	if path == "" {
		return errors.New("storage: write: path is empty")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("storage: create parent directory of %s: %w", path, err)
	}

	tmp, err := os.CreateTemp(dir, tempPattern)
	if err != nil {
		return fmt.Errorf("storage: create temporary file for %s: %w", path, err)
	}
	tmpPath := tmp.Name()
	// Publishing copies the directory entry, not the data, so the temporary
	// name is safe to drop whether or not the link was created.
	defer func() { _ = os.Remove(tmpPath) }()

	if err := writeAndSync(tmp, data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("storage: write temporary file for %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("storage: close temporary file for %s: %w", path, err)
	}

	if err := os.Link(tmpPath, path); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("storage: create %s: %w", path, fs.ErrExist)
		}
		if !linkUnsupported(err) {
			return fmt.Errorf("storage: publish %s: %w", path, err)
		}
		if copyErr := createExclusive(path, data); copyErr != nil {
			return fmt.Errorf("storage: publish %s (hard link failed: %v): %w", path, err, copyErr)
		}
	}
	if err := os.Chmod(path, perm); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("storage: set mode %v on %s: %w", perm, path, err)
	}
	return nil
}

// RemoveAll removes path and everything below it. Removing a path that is
// already gone succeeds, which lets cleanup code retry safely.
func (s *Store) RemoveAll(path string) error {
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("storage: remove %s: %w", path, err)
	}
	return nil
}

// writeAndSync makes the data durable before the file becomes visible under its
// final name.
func writeAndSync(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		return err
	}
	return f.Sync()
}

// createExclusive is the portable fallback for filesystems that reject hard
// links. O_EXCL still guarantees that an existing destination is never
// replaced; only the atomicity of the publish is lost.
func createExclusive(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	writeErr := writeAndSync(f, data)
	closeErr := f.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}

// linkUnsupported classifies hard link failures that mean "this filesystem
// cannot link" rather than a real publishing error. Windows reports the
// condition through several Win32 codes, so any non-collision failure there is
// treated as unsupported; the exclusive-create fallback surfaces the real
// error if it is not.
func linkUnsupported(err error) bool {
	if errors.Is(err, fs.ErrExist) {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return errors.Is(err, errors.ErrUnsupported) ||
		errors.Is(err, fs.ErrPermission) ||
		errors.Is(err, syscall.EXDEV)
}
