package service

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
)

// InstallUnits installs the daemon and any requested socket or graphical user unit.
// Side effects: writes only the host's units. Activation is separate so the host may finish setup first.
func (s Spec) InstallUnits() error {
	if !fsutil.SafePathComponent(s.Name) {
		return os.ErrInvalid
	}
	for _, u := range []struct{ dir, name, body string }{
		{"/etc/systemd/system", s.Name + ".service", s.ServiceUnit()},
		{"/etc/systemd/system", s.Name + ".socket", s.SocketUnit()},
		{"/etc/systemd/user", s.Name + "-agent.service", s.AgentUnit()},
	} {
		if u.body == "" {
			continue
		}
		if err := fsutil.WriteFileAtomic(filepath.Join(u.dir, u.name), []byte(u.body), 0644); err != nil {
			return err
		}
	}
	return System("systemctl", "daemon-reload")
}

// RemoveUnits disables the host's service and socket before removing local unit definitions.
func (s Spec) RemoveUnits() error {
	if !fsutil.SafePathComponent(s.Name) {
		return os.ErrInvalid
	}
	names := []string{s.Name + ".service"}
	if s.Socket != "" {
		names = append(names, s.Name+".socket")
	}
	for _, name := range names {
		path := filepath.Join("/etc/systemd/system", name)
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		if err := System("systemctl", "disable", "--now", name); err != nil {
			return err
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if s.AgentSocket != "" {
		if err := os.Remove(filepath.Join("/etc/systemd/user", s.Name+"-agent.service")); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return System("systemctl", "daemon-reload")
}
