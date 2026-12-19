package service

import (
	"errors"
	"github.com/YuanZhe-99/MyGo-Helper/bundlesig"
	"os"
	"path/filepath"
	"testing"
)

// TestCommitFailureRestoresAll simulates disk or permission failure during the last replacement.
func TestCommitFailureRestoresAll(t *testing.T) {
	dir := t.TempDir()
	files := []string{"a", "b", "c"}
	b := bundlesig.Bundle{Data: map[string][]byte{}}
	for _, name := range files {
		if name != "b" {
			if err := os.WriteFile(filepath.Join(dir, name), []byte("old-"+name), 0600); err != nil {
				t.Fatal(err)
			}
		}
		b.Data[name] = []byte("new-" + name)
	}
	err := installBundle(dir, b, files, nil, func(root *os.Root, from, to string) error {
		if from == "c.new" {
			return os.ErrPermission
		}
		return root.Rename(from, to)
	})
	if !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 {
		t.Fatalf("rollback debris %v %v", entries, err)
	}
	for _, name := range []string{"a", "c"} {
		if data, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(data) != "old-"+name {
			t.Fatalf("%s not restored: %v", name, err)
		}
	}
	if err := InstallBundle(dir, b, files, nil); err != nil {
		t.Fatal(err)
	}
}
