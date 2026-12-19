//go:build linux || darwin

package service

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
)

// System runs a system service tool from a fixed path with a bounded runtime.
func System(name string, args ...string) error {
	path, err := fsutil.SystemBin(name)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = []string{"PATH=" + fsutil.TrustedPATH(), "LANG=C"}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Inspect reports socket activation or persistent registration without changing service state.
func (s Spec) Inspect() Status {
	var out Status
	if runtime.GOOS == "darwin" {
		if _, err := os.Stat(filepath.Join("/Library/LaunchDaemons", s.Label+".plist")); err != nil {
			return out
		}
		out.Active = System("launchctl", "print", "system/"+s.Label) == nil
	} else {
		unit := s.Name + ".service"
		if s.Socket != "" {
			unit = s.Name + ".socket"
		}
		if _, err := os.Stat(filepath.Join("/etc/systemd/system", unit)); err != nil {
			return out
		}
		out.Active = System("systemctl", "is-active", "--quiet", unit) == nil
		out.Background = System("systemctl", "is-enabled", "--quiet", s.Name+".service") == nil
	}
	out.Installed = true
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if data, err := exec.CommandContext(ctx, s.Path(), "version").Output(); err == nil {
		out.Version = strings.TrimSpace(string(data))
	}
	return out
}
