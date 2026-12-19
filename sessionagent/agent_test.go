package sessionagent

import (
	"strings"
	"testing"
)

// TestBridge requires two matching local pipes and refuses mixed modes or oversized input.
func TestBridge(t *testing.T) {
	b := Bridge{Down: `\\.\pipe\Example.agent.1a.down`, Up: `\\.\pipe\Example.agent.1a.up`, HelperPID: 21}
	if _, err := b.Arguments("windows", "Example", ""); err != nil {
		t.Fatal(err)
	}
	b.Up = `\\.\pipe\Example.agent.1b.up`
	if _, err := b.Arguments("windows", "Example", ""); err == nil {
		t.Fatal("different tag")
	}
	if _, ok := SeatUID("ACTIVE_UID=0\n"); ok {
		t.Fatal("root seat accepted")
	}
	if u, ok := SeatUID("ACTIVE=1\nACTIVE_UID=1000\n"); !ok || u != 1000 {
		t.Fatal(u)
	}
	if _, err := ReadBounded(strings.NewReader("input"), 4); err == nil {
		t.Fatal("oversized input")
	}
}
