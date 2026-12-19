package bundlesig

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestMalformedPolicyRejectsDevelopmentInstall ensures a malformed configured key never enables fallback.
func TestMalformedPolicyRejectsDevelopmentInstall(t *testing.T) {
	dir := t.TempDir()
	_, bad := ParsePQ("broken")
	if bad == nil {
		t.Fatal("malformed key parsed")
	}
	if _, _, err := (Verifier{}).ReadInstall(dir, true, false, bad); !errors.Is(err, bad) {
		t.Errorf("invalid key permitted development install: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bundle.pqsig"), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := (Verifier{}).ReadInstall(dir, true, false, nil); err == nil {
		t.Fatal("a lone secondary signature enabled unsigned fallback")
	}
}
