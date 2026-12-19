package storemove

import (
	"context"
	"errors"
	"testing"
)

// TestMoveConfirmation simulates lost replies, disk errors, identity substitution and a successful move.
func TestMoveConfirmation(t *testing.T) {
	for _, fail := range []string{"build", "import", "reply", "other", "memory", "park", ""} {
		t.Run(fail, func(t *testing.T) {
			var pass string
			var imported, parked bool
			status := Status{"1.2.3", "a", "id", "os-store"}
			src := Endpoint{Status: func(context.Context) (Status, error) { return status, nil }, Export: func(_ context.Context, p string) (string, error) { pass = p; return "sealed", nil }, Park: func(_ context.Context, expected Status) error {
				if fail == "park" {
					return errors.New("disk full")
				}
				parked = expected == status
				return nil
			}}
			dst := Endpoint{Status: func(context.Context) (Status, error) {
				s := status
				if fail == "build" {
					s.Build = "b"
				}
				if imported {
					switch fail {
					case "reply":
						return Status{}, context.DeadlineExceeded
					case "other":
						s.DeviceID = "other"
					case "memory":
						s.Persistence = "memory-only"
					}
				}
				return s, nil
			}, Import: func(_ context.Context, d, p string, replace bool) error {
				if pass == "" || p != pass || d != "sealed" || replace {
					t.Fatal("handoff mismatch")
				}
				imported = true
				if fail == "import" {
					return errors.New("read only")
				}
				return nil
			}}
			id, err := Move(t.Context(), src, dst, false)
			if (err == nil) != (fail == "") || parked != (fail == "") || parked && id != "id" || fail == "build" && imported {
				t.Fatalf("id=%q parked=%t err=%v", id, parked, err)
			}
		})
	}
}
