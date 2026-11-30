package storage_test

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"

	"github.com/fredrir/mistral-cli/internal/storage"
)

func TestExists(t *testing.T) {
	t.Parallel()
	store := storage.New()
	root := t.TempDir()

	cases := []struct {
		name string
		path string
		want bool
	}{
		{"missing file", filepath.Join(root, "missing.md"), false},
		{"missing nested path", filepath.Join(root, "missing", "nested.md"), false},
		{"directory", root, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := store.Exists(tc.path)
			if err != nil {
				t.Fatalf("Exists(%q): %v", tc.path, err)
			}
			if got != tc.want {
				t.Fatalf("Exists(%q) = %t, want %t", tc.path, got, tc.want)
			}
		})
	}

	file := filepath.Join(root, "file.md")
	if err := os.WriteFile(file, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := store.Exists(file)
	if err != nil {
		t.Fatalf("Exists(%q): %v", file, err)
	}
	if !got {
		t.Fatalf("Exists(%q) = false, want true", file)
	}
}

func TestMkdirCreatesNestedDirectories(t *testing.T) {
	t.Parallel()
	store := storage.New()
	dir := filepath.Join(t.TempDir(), "one", "two", "three")

	if err := store.Mkdir(dir); err != nil {
		t.Fatalf("Mkdir(%q): %v", dir, err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat created directory: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("%s is not a directory", dir)
	}

	// Mkdir is idempotent, matching os.MkdirAll.
	if err := store.Mkdir(dir); err != nil {
		t.Fatalf("Mkdir on existing directory: %v", err)
	}
}

func TestWriteAtomicCreatesParentsAndWritesExactBytes(t *testing.T) {
	t.Parallel()
	store := storage.New()
	path := filepath.Join(t.TempDir(), "nested", "deeper", "doc.md")
	want := []byte("# Title\n\nline one\nline two\n")

	if err := store.WriteAtomic(path, want, 0o640); err != nil {
		t.Fatalf("WriteAtomic(%q): %v", path, err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read written file: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("content = %q, want %q", got, want)
	}

	// Windows has no POSIX permission bits; os.Chmod only toggles read-only.
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm != 0o640 {
			t.Fatalf("mode = %04o, want 0640", perm)
		}
	}

	assertDirEntries(t, filepath.Dir(path), "doc.md")
}

func TestWriteAtomicRefusesToOverwrite(t *testing.T) {
	t.Parallel()
	store := storage.New()
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.md")

	if err := store.WriteAtomic(path, []byte("original"), 0o644); err != nil {
		t.Fatalf("first write: %v", err)
	}
	err := store.WriteAtomic(path, []byte("replacement"), 0o644)
	if !errors.Is(err, fs.ErrExist) {
		t.Fatalf("second write error = %v, want fs.ErrExist", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "original" {
		t.Fatalf("content = %q, want the original to survive", got)
	}
	assertDirEntries(t, dir, "doc.md")
}

func TestWriteAtomicLeavesNothingBehindWhenParentIsInvalid(t *testing.T) {
	t.Parallel()
	store := storage.New()
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := store.WriteAtomic(filepath.Join(blocker, "doc.md"), []byte("data"), 0o644)
	if err == nil {
		t.Fatal("WriteAtomic under a regular file succeeded, want an error")
	}
	assertDirEntries(t, dir, "blocker")
}

func TestWriteAtomicRejectsEmptyPath(t *testing.T) {
	t.Parallel()
	if err := storage.New().WriteAtomic("", []byte("data"), 0o644); err == nil {
		t.Fatal("WriteAtomic(\"\") succeeded, want an error")
	}
}

func TestWriteAtomicConcurrentWritersNeverClobber(t *testing.T) {
	t.Parallel()
	store := storage.New()
	dir := t.TempDir()
	path := filepath.Join(dir, "race.md")

	const writers = 8
	contents := make(map[string]bool, writers)
	for i := range writers {
		contents[fmt.Sprintf("writer-%d", i)] = true
	}
	errs := make(chan error, writers)
	var wg sync.WaitGroup
	for i := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- store.WriteAtomic(path, fmt.Appendf(nil, "writer-%d", i), 0o644)
		}()
	}
	wg.Wait()
	close(errs)

	succeeded, refused := 0, 0
	for err := range errs {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, fs.ErrExist):
			refused++
		default:
			t.Errorf("unexpected write error: %v", err)
		}
	}
	if succeeded != 1 || refused != writers-1 {
		t.Fatalf("succeeded = %d, refused = %d; want 1 and %d", succeeded, refused, writers-1)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !contents[string(got)] {
		t.Fatalf("content = %q, want exactly one writer's data", got)
	}
	assertDirEntries(t, dir, "race.md")
}

func TestRemoveAll(t *testing.T) {
	t.Parallel()
	store := storage.New()
	root := t.TempDir()

	file := filepath.Join(root, "file.md")
	if err := os.WriteFile(file, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := store.RemoveAll(file); err != nil {
		t.Fatalf("RemoveAll(file): %v", err)
	}
	if _, err := os.Stat(file); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("file still present after RemoveAll: %v", err)
	}

	tree := filepath.Join(root, "tree")
	nested := filepath.Join(tree, "nested")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "asset.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := store.RemoveAll(tree); err != nil {
		t.Fatalf("RemoveAll(tree): %v", err)
	}
	if _, err := os.Stat(tree); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("tree still present after RemoveAll: %v", err)
	}

	if err := store.RemoveAll(filepath.Join(root, "missing")); err != nil {
		t.Fatalf("RemoveAll(missing): %v", err)
	}
}

// assertDirEntries checks that dir contains exactly want, which catches
// temporary files that were not cleaned up.
func assertDirEntries(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read directory %s: %v", dir, err)
	}
	got := make([]string, 0, len(entries))
	for _, entry := range entries {
		got = append(got, entry.Name())
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("directory %s contains %q, want %q", dir, got, want)
	}
}
