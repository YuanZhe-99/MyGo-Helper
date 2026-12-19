package sealedkey

import (
	"bytes"
	"crypto/rand"
	"os"
	"testing"
)

// TestCredentialBounds rejects invalid names and sizes before invoking system tools.
func TestCredentialBounds(t *testing.T) {
	for _, n := range []int{0, 31, 33, 4096} {
		if out, err := Seal(t.Context(), "fixture", make([]byte, n)); err == nil || len(out) != 0 {
			t.Fatalf("accepted %d bytes", n)
		}
	}
	for _, name := range []string{"", "..", "a/b"} {
		if out, err := Seal(t.Context(), name, make([]byte, 32)); err == nil || len(out) != 0 {
			t.Error("accepted invalid name")
		}
	}
	if _, err := Open(t.Context(), "fixture", make([]byte, (1<<20)+1)); err == nil {
		t.Error("accepted oversized credential")
	}
}

// TestSystemCredentials exercises real systemd-creds in an explicitly isolated Linux test environment.
func TestSystemCredentials(t *testing.T) {
	if os.Getenv("MYGO_TEST_SYSTEMD_CREDS") != "1" {
		t.Skip("requires an isolated host credential store")
	}
	key := make([]byte, 32)
	rand.Read(key)
	defer clear(key)
	sealed, err := Seal(t.Context(), "fixture", key)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Open(t.Context(), "fixture", sealed)
	defer clear(got)
	if err != nil || !bytes.Equal(got, key) {
		t.Fatalf("round trip failed: %v", err)
	}
	if b, err := Open(t.Context(), "another", sealed); err == nil || b != nil {
		t.Fatal("accepted a different credential name")
	}
	if b, err := Open(t.Context(), "fixture", sealed[:len(sealed)/2]); err == nil || b != nil {
		t.Fatal("accepted truncated credential")
	}
}
