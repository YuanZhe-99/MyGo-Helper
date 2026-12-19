package localipc

import "testing"

// TestDenyByDefault checks the group/owner split and invalid scope handling.
func TestDenyByDefault(t *testing.T) {
	p := ScopeTable[string]{"query": Read, "move": Owner}
	if p.Allows("future", Owner) || p.Allows("move", Write) || p.Allows("query", 99) || !p.Allows("query", Write) {
		t.Fatal("unexpected authorization")
	}
}

// TestIntegrityBoundary checks restricted and incomplete token evidence.
func TestIntegrityBoundary(t *testing.T) {
	p := Peer{Known: true, SID: "S-1-5-18", ElevationChecked: true, IntegrityLevel: IntegrityMedium}
	if !p.TrustedToken() {
		t.Fatal("medium token denied")
	}
	p.Restricted = true
	if p.TrustedToken() {
		t.Fatal("restricted token accepted")
	}
	p.Restricted = false
	p.IntegrityLevel--
	if p.TrustedToken() {
		t.Fatal("low integrity token accepted")
	}
}
