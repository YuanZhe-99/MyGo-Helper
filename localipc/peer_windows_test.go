package localipc

import (
	"golang.org/x/sys/windows"
	"testing"
	"time"
)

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
