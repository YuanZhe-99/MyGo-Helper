package localipc

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// tokenIsAppContainer selects the sandbox flag in GetTokenInformation.
const tokenIsAppContainer = 29

// sioAFUnixGetPeerPID is SIO_AF_UNIX_GETPEERPID: the PID of the process on
// the other end of an AF_UNIX socket (Windows 10 1803 and later).
const sioAFUnixGetPeerPID = 0x58000100

// PeerCredentials identifies the caller by its process token: the user's
// SID, and whether the token belongs to the Administrators group.
// Inputs: accepted, when the server accepted conn.
// Notes: Windows reports the peer by PID alone. A process created after the
// connection was accepted cannot have made it: its PID was reused after the
// client exited, and it is refused rather than taken for the client.
func PeerCredentials(conn net.Conn, accepted time.Time) (Peer, error) {
	pid, err := peerPID(conn)
	if err != nil {
		return Peer{}, err
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return Peer{}, err
	}
	defer windows.CloseHandle(h)
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &created, &exited, &kernel, &user); err != nil {
		return Peer{}, err
	}
	if madeAfter(created, accepted) {
		return Peer{}, fmt.Errorf("peer process %d started after the connection: its PID was reused", pid)
	}
	return tokenIdentity(h, pid)
}

// madeAfter reports whether a process created at created started after t.
func madeAfter(created windows.Filetime, t time.Time) bool {
	return time.Unix(0, created.Nanoseconds()).After(t)
}

// ServerPeer identifies the engine at the far end of a client's
// connection: always its PID, and its SID when its token can be read (a
// user cannot read a SYSTEM service's token; the helper's check then
// compares the PID with its service's).
func ServerPeer(conn net.Conn) (Peer, error) {
	pid, err := peerPID(conn)
	if err != nil {
		return Peer{}, err
	}
	if p, err := ProcessIdentity(pid); err == nil {
		return p, nil
	}
	return Peer{PID: pid}, nil
}

// peerPID asks the socket for the PID of the process at its other end.
func peerPID(conn net.Conn) (uint32, error) {
	uc, ok := conn.(*net.UnixConn)
	if !ok {
		return 0, fmt.Errorf("not a unix connection: %T", conn)
	}
	raw, err := uc.SyscallConn()
	if err != nil {
		return 0, err
	}
	var pid uint32
	var ioErr error
	if err := raw.Control(func(fd uintptr) {
		var ret uint32
		ioErr = windows.WSAIoctl(windows.Handle(fd), sioAFUnixGetPeerPID, nil, 0,
			(*byte)(unsafe.Pointer(&pid)), uint32(unsafe.Sizeof(pid)), &ret, nil, 0)
	}); err != nil {
		return 0, err
	}
	if ioErr != nil || pid == 0 {
		return 0, fmt.Errorf("peer process unknown: %v", ioErr)
	}
	return pid, nil
}

// ProcessIdentity reads a process's user SID, Administrators membership and
// enabled groups.
func ProcessIdentity(pid uint32) (Peer, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return Peer{}, err
	}
	defer windows.CloseHandle(h)
	return tokenIdentity(h, pid)
}

// tokenIdentity reads the identity of the open process h (whose PID is pid)
// from its token.
func tokenIdentity(h windows.Handle, pid uint32) (Peer, error) {
	var tok windows.Token
	if err := windows.OpenProcessToken(h, windows.TOKEN_QUERY, &tok); err != nil {
		return Peer{}, err
	}
	defer tok.Close()
	user, err := tok.GetTokenUser()
	if err != nil {
		return Peer{}, err
	}
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return Peer{}, err
	}
	var groups []string
	g, err := tok.GetTokenGroups()
	if err != nil {
		return Peer{}, err
	}
	isAdmin := false
	for _, group := range g.AllGroups() {
		if group.Attributes&windows.SE_GROUP_ENABLED != 0 && group.Attributes&windows.SE_GROUP_USE_FOR_DENY_ONLY == 0 {
			groups = append(groups, group.Sid.String())
			isAdmin = isAdmin || group.Sid.Equals(admins)
		}
	}
	var elevation, size uint32
	if err := windows.GetTokenInformation(tok, windows.TokenElevation, (*byte)(unsafe.Pointer(&elevation)), uint32(unsafe.Sizeof(elevation)), &size); err != nil {
		return Peer{}, err
	}
	if size != uint32(unsafe.Sizeof(elevation)) {
		return Peer{}, fmt.Errorf("unexpected elevation record length %d", size)
	}
	elevated := elevation != 0
	sid := user.User.Sid.String()
	if sid == "" {
		return Peer{}, fmt.Errorf("missing token user SID")
	}
	if sid == "S-1-5-18" {
		elevated = true
		isAdmin = true
	}
	restricted, rErr := tok.IsRestricted()
	if rErr != nil {
		restricted = true // fail closed if restriction state cannot be read
	}
	if appContainer, acErr := tokenAppContainer(tok); acErr != nil || appContainer {
		restricted = true
	}
	il, ilErr := tokenIntegrityRID(tok)
	if ilErr != nil || il < IntegrityMedium {
		restricted = true
	}
	return Peer{
		PID:              pid,
		SID:              sid,
		Admin:            isAdmin && elevated,
		Elevated:         elevated,
		ElevationChecked: true,
		Restricted:       restricted,
		IntegrityLevel:   il,
		Known:            true,
		GroupSIDs:        groups,
	}, nil
}

// tokenAppContainer reports whether tok belongs to an AppContainer sandbox.
func tokenAppContainer(tok windows.Token) (bool, error) {
	var isAC uint32
	var n uint32
	err := windows.GetTokenInformation(tok, tokenIsAppContainer, (*byte)(unsafe.Pointer(&isAC)), uint32(unsafe.Sizeof(isAC)), &n)
	if err != nil {
		return false, err
	}
	return isAC != 0, nil
}

// tokenIntegrityRID returns the token's mandatory integrity level RID
// (e.g. 0x1000 Low, 0x2000 Medium, 0x3000 High, 0x4000 System).
func tokenIntegrityRID(tok windows.Token) (uint32, error) {
	var n uint32
	_ = windows.GetTokenInformation(tok, windows.TokenIntegrityLevel, nil, 0, &n)
	if n < uint32(unsafe.Sizeof(windows.Tokenmandatorylabel{})) {
		return 0, fmt.Errorf("missing token integrity level")
	}
	buf := make([]byte, n)
	if err := windows.GetTokenInformation(tok, windows.TokenIntegrityLevel, &buf[0], n, &n); err != nil {
		return 0, err
	}
	tml := (*windows.Tokenmandatorylabel)(unsafe.Pointer(&buf[0]))
	return integrityRID(tml.Label.Sid)
}

// integrityRID reads a single RID from the canonical Windows mandatory label.
// Avoid APIs returning interior pointers into a Go-allocated token buffer.
func integrityRID(sid *windows.SID) (uint32, error) {
	if sid == nil || !sid.IsValid() {
		return 0, fmt.Errorf("invalid integrity SID")
	}
	text, ok := strings.CutPrefix(sid.String(), "S-1-16-")
	if !ok {
		return 0, fmt.Errorf("unexpected integrity SID authority")
	}
	rid, err := strconv.ParseUint(text, 10, 32)
	return uint32(rid), err
}

// CurrentSID is this process's user SID (the owner of a user daemon).
func CurrentSID() string {
	p, err := ProcessIdentity(windows.GetCurrentProcessId())
	if err != nil {
		return ""
	}
	return p.SID
}
