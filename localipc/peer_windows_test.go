package localipc

import (
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// TestIntegrityRID accepts mandatory labels only, including medium plus.
func TestIntegrityRID(t *testing.T) {
	for label, want := range map[string]uint32{"S-1-16-4096": 4096, "S-1-16-8192": IntegrityMedium, "S-1-16-8448": 8448, "S-1-16-16384": 16384} {
		sid, err := windows.StringToSid(label)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := integrityRID(sid); err != nil || got != want {
			t.Errorf("%s returned %d, %v", label, got, err)
		}
	}
	for _, label := range []string{"S-1-5-18", "S-1-16-1-12288"} {
		sid, err := windows.StringToSid(label)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := integrityRID(sid); err == nil {
			t.Errorf("accepted %s as a mandatory label", label)
		}
	}
}

// TestProcessCredentials checks the real current process token and the PID reuse cutoff.
func TestProcessCredentials(t *testing.T) {
	p, err := ProcessIdentity(windows.GetCurrentProcessId())
	if err != nil {
		t.Fatal(err)
	}
	if !p.Known || p.SID == "" || p.SID != CurrentSID() || !p.ElevationChecked || p.IntegrityLevel == 0 {
		t.Fatal("incomplete process evidence")
	}
	if p.Elevated != windows.GetCurrentProcessToken().IsElevated() {
		t.Fatal("elevation mismatch")
	}
	now := time.Now()
	if !madeAfter(windows.NsecToFiletime(now.Add(time.Second).UnixNano()), now) || madeAfter(windows.NsecToFiletime(now.Add(-time.Second).UnixNano()), now) {
		t.Fatal("incorrect process age check")
	}
}
