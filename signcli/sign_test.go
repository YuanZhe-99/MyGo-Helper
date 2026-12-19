package signcli

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestKeyPairFailure leaves the existing secondary key intact and removes any unpaired primary file.
func TestKeyPairFailure(t *testing.T) {
	dir := t.TempDir()
	primary := filepath.Join(dir, "primary")
	secondary := filepath.Join(dir, "secondary")
	if err := os.WriteFile(secondary, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := (Config{}).Run([]string{"keygen", "-out", primary, "-pq-out", secondary}); err == nil {
		t.Fatal("existing secondary overwritten")
	}
	if b, err := os.ReadFile(secondary); err != nil || string(b) != "fixture" {
		t.Fatal("existing key lost")
	}
	if _, err := os.Stat(primary); !errors.Is(err, os.ErrNotExist) {
		t.Error("unpaired primary left behind")
	}
}
