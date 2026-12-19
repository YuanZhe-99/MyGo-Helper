package fsutil

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestRootBoundary exercises bounded reads and refusal of aliases and escapes.
func TestRootBoundary(t *testing.T) {
	dir := t.TempDir()
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := WriteFileAtomicInRoot(r, "item", []byte("value"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadRegularFileInRoot(r, "item", 4); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
	if _, err := ReadRegularFileInRoot(r, "../item", 8); err == nil {
		t.Fatal("traversal")
	}
	if err := os.Symlink("item", filepath.Join(dir, "link")); err != nil {
		t.Skip(err)
	}
	if _, err := ReadRegularFileInRoot(r, "link", 8); err == nil {
		t.Fatal("link followed")
	}
	if err := WriteFileAtomicInRoot(r, "link", nil, 0600); err == nil {
		t.Fatal("link replaced")
	}
}
