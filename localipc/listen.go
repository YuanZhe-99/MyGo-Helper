package localipc

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
)

// Socket specifies filesystem access and the host's per-socket ACL callback.
type Socket struct {
	Path, RuntimeDir string
	Mode, DirMode    os.FileMode
	Group            int
	Secure           func(string, os.FileMode, int) error
}

// Listen checks ownership before adjusting directory access or removing stale state.
// Side effects: creates a local socket. Only an unchanged socket with a refused probe is removed.
func (s Socket) Listen() (net.Listener, error) {
	if s.Mode == 0 {
		s.Mode = 0600
	}
	if s.Secure == nil || s.Mode&^0666 != 0 || s.DirMode&^0755 != 0 || s.Group < 0 {
		return nil, os.ErrInvalid
	}
	dir := filepath.Dir(s.Path)
	if link, err := fsutil.IsReparseOrSymlink(dir); err != nil {
		return nil, err
	} else if link {
		return nil, fsutil.ErrSymlink
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := CheckSocketDir(dir, s.RuntimeDir, s.Mode&0077 == 0); err != nil {
		return nil, err
	}
	if runtime.GOOS != "windows" {
		if s.Group != 0 {
			if err := os.Chown(dir, -1, s.Group); err != nil {
				return nil, err
			}
			if s.DirMode == 0 {
				s.DirMode = 0750
			}
		} else if s.Mode&0006 != 0 {
			s.DirMode = 0755
		}
		if s.DirMode != 0 {
			if err := os.Chmod(dir, s.DirMode); err != nil {
				return nil, err
			}
		}
	}
	if err := clearStale(s.Path); err != nil {
		return nil, err
	}
	ln, err := net.Listen("unix", s.Path)
	if err != nil {
		return nil, err
	}
	if err := s.Secure(s.Path, s.Mode, s.Group); err != nil {
		ln.Close()
		return nil, err
	}
	return ln, nil
}

// clearStale preserves live, inaccessible, busy or replaced sockets.
func clearStale(path string) error {
	before, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if before.Mode().Type() != os.ModeSocket {
		return fmt.Errorf("refusing to replace non-socket path %s", path)
	}
	conn, err := net.DialTimeout("unix", path, time.Second)
	if err == nil {
		conn.Close()
		return fmt.Errorf("management service already running on %s", path)
	}
	if !connectionRefused(err) {
		return fmt.Errorf("probe existing socket: %w", err)
	}
	after, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if after.Mode().Type() != os.ModeSocket || !os.SameFile(before, after) {
		return fmt.Errorf("socket changed during probe")
	}
	return os.Remove(path)
}
