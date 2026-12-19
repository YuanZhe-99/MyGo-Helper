//go:build linux || darwin

package localipc

import (
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestSocketReplacement verifies live refusal, stale replacement and real kernel credentials.
func TestSocketReplacement(t *testing.T) {
	s := Socket{Path: filepath.Join(t.TempDir(), "private", "ctl.sock"), Secure: SecureSocket}
	first, err := s.Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if duplicate, err := s.Listen(); err == nil {
		duplicate.Close()
		t.Fatal("stole live socket")
	}
	first.(*net.UnixListener).SetUnlinkOnClose(false)
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	ln, err := s.Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	c, err := net.Dial("unix", s.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	accepted, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer accepted.Close()
	p, err := PeerCredentials(accepted, time.Now())
	if err != nil || !p.Known || p.UID != uint32(os.Geteuid()) {
		t.Fatalf("missing peer: %v", err)
	}
}
