package service

import (
	"os"
	"path/filepath"
	"testing"
)

// TestUpdateCannotTraverseLocalLink checks every component of the update path.
func TestUpdateCannotTraverseLocalLink(t *testing.T) {
	root := t.TempDir()
	link := filepath.Join(root, "linked")
	target := t.TempDir()
	if err := os.Mkdir(filepath.Join(target, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	if _, err := UpdateSource("", filepath.Join(link, "bin")); err == nil {
		t.Fatal("accepted a linked ancestor")
	}
}
