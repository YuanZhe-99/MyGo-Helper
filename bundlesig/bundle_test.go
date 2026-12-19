package bundlesig

import (
	"crypto/ed25519"
	"crypto/rand"
	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestHybridBinding checks signed bytes, allowlists, key substitution and stripping.
func TestHybridBinding(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pq, sk, err := mldsa65.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	v := Verifier{Key: pub, PQ: pq, AllowedFiles: []string{"service"}}
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "service"), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("one")
	if err := Sign(dir, "1.2.3", v.AllowedFiles, priv, sk); err != nil {
		t.Fatal(err)
	}
	b, err := v.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	wrong := v
	wrong.AllowedFiles = []string{"other"}
	if _, err := wrong.Read(dir); err == nil {
		t.Fatal("foreign file accepted")
	}
	wrong = v
	wrong.Key, _, _ = ed25519.GenerateKey(rand.Reader)
	if _, err := wrong.Read(dir); err == nil {
		t.Fatal("foreign key accepted")
	}
	write("two")
	if _, err := v.Read(dir); err == nil || string(b.Data["service"]) != "one" {
		t.Fatal("verified bytes changed")
	}
	write("one")
	if err := os.Remove(filepath.Join(dir, "bundle.pqsig")); err != nil {
		t.Fatal(err)
	}
	if _, err := v.Read(dir); err == nil {
		t.Fatal("stripped signature accepted")
	}
	v.PQ = nil
	if _, err := v.Read(dir); err != nil {
		t.Fatalf("legacy verification: %v", err)
	}
}

// TestExecutableTarget verifies the running test image against two targets.
func TestExecutableTarget(t *testing.T) {
	p, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyExecutablePlatform(data, runtime.GOOS, runtime.GOARCH); err != nil {
		t.Fatal(err)
	}
	if err := VerifyExecutablePlatform(data, runtime.GOOS, "invalid"); err == nil {
		t.Fatal("accepted wrong architecture")
	}
}
