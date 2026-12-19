//go:build !linux && !darwin && !windows

package localipc

import (
	"errors"
	"net"
	"time"
)

// PeerCredentials denies unsupported platforms without peer identity evidence.
func PeerCredentials(net.Conn, time.Time) (Peer, error) {
	return Peer{}, errors.New("peer credentials unavailable")
}

// ServerPeer refuses unverifiable service identities.
func ServerPeer(c net.Conn) (Peer, error) { return PeerCredentials(c, time.Time{}) }
