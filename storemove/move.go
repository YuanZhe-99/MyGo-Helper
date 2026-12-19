package storemove

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
)

// Status identifies an engine and its durable storage mode at a point in time.
type Status struct{ Version, Build, DeviceID, Persistence string }

// Endpoint adapts authenticated host operations to a one-time transfer.
// Notes: Export and Import use host-compatible sealed documents. Park must check the expected source identity.
type Endpoint struct {
	Status func(context.Context) (Status, error)
	Export func(context.Context, string) (string, error)
	Import func(ctx context.Context, document, passphrase string, replace bool) error
	Park   func(context.Context, Status) error
}

// Move verifies both sides and hands off a sealed identity before parking the original.
// Side effects: sends an import once. Uncertain delivery never clears the source automatically.
func Move(ctx context.Context, src, dst Endpoint, replace bool) (string, error) {
	if src.Status == nil || dst.Status == nil || src.Export == nil || dst.Import == nil || src.Park == nil {
		return "", errors.New("incomplete storage endpoints")
	}
	before, err := src.Status(ctx)
	if err != nil {
		return "", err
	}
	other, err := dst.Status(ctx)
	if err != nil {
		return "", err
	}
	if before.Version == "" || before.Version != other.Version || before.Build != other.Build {
		return "", ErrBuild
	}
	if err := CheckPersistence(before.Persistence, other.Persistence); err != nil {
		return "", err
	}
	if before.DeviceID == "" {
		return "", ErrIdentity
	}
	var nonce [24]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	pass := hex.EncodeToString(nonce[:])
	clear(nonce[:])
	doc, err := src.Export(ctx, pass)
	if err != nil {
		return "", err
	}
	if doc == "" {
		return "", errors.New("empty identity export")
	}
	if err := dst.Import(ctx, doc, pass, replace); err != nil {
		return "", err
	}
	after, err := dst.Status(ctx)
	if err != nil {
		return "", err
	}
	if after.Version != before.Version || after.Build != before.Build {
		return "", ErrBuild
	}
	if after.DeviceID != before.DeviceID {
		return "", ErrIdentity
	}
	if after.Persistence != "os-store" {
		return "", errors.New("destination did not confirm durable storage")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := src.Park(ctx, before); err != nil {
		return "", err
	}
	return after.DeviceID, nil
}

// ErrBuild reports an incompatible or changed endpoint during handoff.
var ErrBuild = errors.New("the two engines run different builds")

// ErrIdentity reports a missing or mismatched identity confirmation.
var ErrIdentity = errors.New("device identity was not confirmed")
