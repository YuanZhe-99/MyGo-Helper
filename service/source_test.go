package service

import (
	"path/filepath"
	"testing"
)

// localTestDir resolves the system temporary directory alias before adding test links.
func localTestDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestSourceBinding refuses substitutions, network names and relative updates.
func TestSourceBinding(t *testing.T) {
	root := localTestDir(t)
	if p, err := UpdateSource(root, ""); err != nil || p != root {
		t.Fatalf("recorded update: %q %v", p, err)
	}
	for _, p := range []string{`\\server\share`, "//server/share", ".", "../bin", ""} {
		if _, err := UpdateSource("", p); err == nil {
			t.Errorf("accepted %q", p)
		}
	}
	if _, err := UpdateSource(root, localTestDir(t)); err == nil {
		t.Fatal("source substitution")
	}
}
