package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/fredrir/dot-docs/internal/core"
)

const (
	dirPerm     fs.FileMode = 0o755
	tempPattern             = ".mistral-tmp-*"
)

type Store struct{}

var _ core.Storage = (*Store)(nil)

func New() core.Storage { return &Store{} }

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

func (s *Store) Mkdir(dir string) error {
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("storage: create directory %s: %w", dir, err)
	}
	return nil
}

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

func (s *Store) RemoveAll(path string) error {
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("storage: remove %s: %w", path, err)
	}
	return nil
}

func writeAndSync(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		return err
	}
	return f.Sync()
}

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
