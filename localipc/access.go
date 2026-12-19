// Package localipc identifies socket peers and authorizes explicit request scopes.
package localipc

import (
	"slices"
	"strconv"
)

// IntegrityMedium is the minimum acceptable Windows mandatory integrity RID.
const IntegrityMedium = 0x2000

// Peer contains kernel credentials captured for a single connection.
type Peer struct {
	PID, UID, GID                                        uint32
	Groups                                               []uint32
	SID                                                  string
	GroupSIDs                                            []string
	Known, Admin, Elevated, ElevationChecked, Restricted bool
	IntegrityLevel                                       uint32
}

// TrustedToken rejects unknown, sandboxed or low-integrity Windows identities.
func (p Peer) TrustedToken() bool {
	return p.Known && p.SID != "" && p.ElevationChecked && !p.Restricted && p.IntegrityLevel >= IntegrityMedium
}

// valid rejects incomplete tokens, including Windows evidence with a missing SID.
func (p Peer) valid() bool {
	if p.SID != "" || p.ElevationChecked || p.IntegrityLevel != 0 || p.Admin || len(p.GroupSIDs) != 0 {
		return p.TrustedToken()
	}
	return p.Known && !p.Restricted
}

// IsAdmin requires root on Unix or explicit elevation and administrative membership on Windows.
func (p Peer) IsAdmin() bool {
	if !p.valid() {
		return false
	}
	if p.SID != "" {
		return p.Elevated && (p.Admin || p.SID == "S-1-5-18")
	}
	return p.UID == 0
}

// CallerKey is the stable account identifier for session ownership checks.
func (p Peer) CallerKey() string {
	if !p.valid() {
		return ""
	}
	if p.SID != "" {
		return "sid:" + p.SID
	}
	return "uid:" + strconv.FormatUint(uint64(p.UID), 10)
}

// inGroup checks primary and connect-time supplementary groups.
func (p Peer) inGroup(gids []uint32) bool {
	if slices.Contains(gids, p.GID) {
		return true
	}
	for _, g := range p.Groups {
		if slices.Contains(gids, g) {
			return true
		}
	}
	return false
}

// Permissions identifies the socket owner, additional operators and optional groups.
// Notes: only owners and explicit operators receive Owner. Private sockets have no additional grants.
type Permissions struct {
	OwnerUID                                 uint32
	OwnerSID                                 string
	WriteUIDs, WriteGIDs, ReadUIDs, ReadGIDs []uint32
	WriteSIDs, GroupSIDs                     []string
	Private, AllowOthersRead, AdminsWrite    bool
}

// Grant resolves the highest permitted scope without converting group rights to owner rights.
func (a Permissions) Grant(p Peer) Scope {
	if !p.valid() {
		return Denied
	}
	if p.SID != "" {
		if p.SID == a.OwnerSID {
			return Owner
		}
		if a.Private {
			return Denied
		}
		if slices.Contains(a.WriteSIDs, p.SID) {
			return Owner
		}
		if a.AdminsWrite && p.IsAdmin() {
			return Write
		}
		for _, sid := range p.GroupSIDs {
			if sid != "" && slices.Contains(a.GroupSIDs, sid) {
				return Write
			}
		}
		return Denied
	}
	if p.UID == a.OwnerUID {
		return Owner
	}
	if a.Private {
		return Denied
	}
	if slices.Contains(a.WriteUIDs, p.UID) {
		return Owner
	}
	if p.inGroup(a.WriteGIDs) {
		return Write
	}
	if a.AllowOthersRead || slices.Contains(a.ReadUIDs, p.UID) || p.inGroup(a.ReadGIDs) {
		return Read
	}
	return Denied
}

// Scope orders application-defined access from rejected through operator-only.
type Scope uint8

const (
	Denied Scope = iota
	Read
	Write
	Owner
)

// ScopeTable maps named protocol actions to the least privilege required.
type ScopeTable[T comparable] map[T]Scope

// Allows rejects unknown operations and malformed scope values.
func (table ScopeTable[T]) Allows(action T, grant Scope) bool {
	required := table[action]
	return required >= Read && required <= grant && grant <= Owner
}
