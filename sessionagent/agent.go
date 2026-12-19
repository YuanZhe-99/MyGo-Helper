// Package sessionagent validates session boundaries before dispatch to a native desktop bridge.
package sessionagent

import (
	"errors"
	"io"
	"path/filepath"
	"strconv"
	"strings"
)

// SeatUID reads the active non-root console user from a single system seat record.
func SeatUID(record string) (uint32, bool) {
	var result uint32
	for line := range strings.Lines(record) {
		if value, ok := strings.CutPrefix(line, "ACTIVE_UID="); ok {
			n, err := strconv.ParseUint(strings.TrimSpace(value), 10, 32)
			if err != nil || n == 0 || result != 0 {
				return 0, false
			}
			result = uint32(n)
		}
	}
	return result, result != 0
}

// Bridge carries the single authenticated helper connection used by one desktop session.
type Bridge struct {
	Down, Up, Socket string
	HelperPID        uint64
}

// Arguments validates the host's two unidirectional local pipe names or its fixed Unix socket.
// Notes: the native peer still checks kernel credentials, session ID and the helper process.
func (b Bridge) Arguments(goos, prefix, socket string) (map[string]any, error) {
	if goos == "windows" && b.Socket == "" && prefix != "" && b.HelperPID > 0 && b.HelperPID <= 1<<32-1 {
		base := `\\.\pipe\` + prefix + ".agent."
		tag, ok := strings.CutPrefix(b.Down, base)
		tag, down := strings.CutSuffix(tag, ".down")
		if ok && down && len(tag) > 0 && len(tag) <= 128 && strings.Trim(tag, "0123456789abcdefABCDEF") == "" && b.Up == base+tag+".up" {
			return map[string]any{"down": b.Down, "up": b.Up, "helper_pid": b.HelperPID}, nil
		}
	} else if (goos == "darwin" || goos == "linux") && filepath.IsAbs(socket) && b.Socket == socket && b.Down == "" && b.Up == "" && b.HelperPID == 0 {
		return map[string]any{"socket": socket}, nil
	}
	return nil, errors.New("invalid session agent transport")
}

// ReadBounded reads one input to EOF without allocating more than the configured protocol budget.
func ReadBounded(r io.Reader, limit int64) ([]byte, error) {
	if limit <= 0 || limit > 1<<30 {
		return nil, errors.New("invalid input limit")
	}
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, errors.New("session input exceeds limit")
	}
	return b, nil
}
