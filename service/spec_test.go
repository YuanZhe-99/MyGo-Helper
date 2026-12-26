package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

// TestRetirementEventBurst checks that a burst never generates a filesystem scan per event.
func TestRetirementEventBurst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		checks := 0
		events := make(chan struct{}, 1000)
		for range cap(events) {
			events <- struct{}{}
		}
		go watchAbsence(ctx, events, func() bool { checks++; return false })
		synctest.Wait()
		time.Sleep(time.Second)
		synctest.Wait()
		if checks < 1 || checks > 2 {
			t.Fatalf("burst caused %d scans", checks)
		}
	})
}

// TestRetirementEventsRequireIndependentConfirmation rejects rapid duplicate events.
func TestRetirementEventsRequireIndependentConfirmation(t *testing.T) {
	dir := localTestDir(t)
	s := Spec{Executable: "service", SelfDisable: true}
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		events := make(chan struct{}, 2)
		done := make(chan bool, 1)
		go func() { done <- s.WatchAppGoneOnChange(ctx, dir, events) }()
		events <- struct{}{}
		events <- struct{}{}
		synctest.Wait()
		time.Sleep(59 * time.Second)
		synctest.Wait()
		select {
		case <-done:
			t.Fatal("duplicate events counted as confirmations")
		default:
		}
		time.Sleep(time.Second)
		synctest.Wait()
		select {
		case ok := <-done:
			if !ok {
				t.Fatal("missing confirmation")
			}
		default:
			t.Fatal("event did not advance the first check")
		}
	})
}

// TestVersionRules rejects replay, malformed fields and unsigned build exceptions.
func TestVersionRules(t *testing.T) {
	for _, bad := range []string{"1.2.3", "1.2.3+new", "1.2.3-rc.1", "1.2.2", "01.2.4", "1.3", "1.3.0+", "1.3.0-01", "1.3.0-!"} {
		if CheckVersion(bad, "1.2.3", false, "", "") == nil {
			t.Error(bad)
		}
	}
	if CheckVersion("v1.2.4", "1.2.3", false, "", "") != nil || CheckVersion("1.2.3", "1.2.3", true, "a", "b") != nil {
		t.Fatal("refused a permitted upgrade")
	}
}

// TestRetirementRequiresConfirmation checks the opt-in policy and recovery between samples.
func TestRetirementRequiresConfirmation(t *testing.T) {
	dir := localTestDir(t)
	exe := filepath.Join(dir, "service")
	s := Spec{Executable: "service"}
	if s.WatchAppGone(t.Context(), dir) {
		t.Fatal("retired without opt-in")
	}
	s.SelfDisable = true
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done := make(chan bool, 1)
		go func() { done <- s.WatchAppGone(ctx, dir) }()
		synctest.Wait()
		time.Sleep(time.Minute + time.Second)
		synctest.Wait()
		if err := os.WriteFile(exe, []byte("restored"), 0600); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		if err := os.Remove(exe); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		select {
		case <-done:
			t.Fatal("retired too soon")
		default:
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		select {
		case ok := <-done:
			if !ok {
				t.Fatal("no confirmation")
			}
		default:
			t.Fatal("missed confirmed absence")
		}
	})
}
