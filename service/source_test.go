package service

import "testing"

// TestSourceBinding refuses substitutions, network names and relative updates.
func TestSourceBinding(t *testing.T) {
	root := t.TempDir()
	if p, err := UpdateSource(root, ""); err != nil || p != root {
		t.Fatalf("recorded update: %q %v", p, err)
	}
	for _, p := range []string{`\\server\share`, "//server/share", ".", "../bin", ""} {
		if _, err := UpdateSource("", p); err == nil {
			t.Errorf("accepted %q", p)
		}
	}
	if _, err := UpdateSource(root, t.TempDir()); err == nil {
		t.Fatal("source substitution")
	}
}
