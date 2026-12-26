package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/YuanZhe-99/MyGo-Helper/bundlesig"
	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
	"golang.org/x/mod/semver"
)

// Spec identifies the service and its trusted inputs. Construct it from host constants.
// Notes: do not populate identifiers, destination paths or trust anchors from an IPC request.
type Spec struct {
	Name, Description, Executable, BinDir, StateDir string
	DisplayName, Documentation, Label, AgentLabel   string
	Required, Optional, Drivers                     []string
	Socket, IdleExit, ExecStopPost, AgentSocket     string
	BundleName, FirewallRule                        string
	Verifier                                        bundlesig.Verifier
	RequireSigned, SelfDisable                      bool
	KeyError                                        error
}

// CheckVersion enforces SemVer precedence. Equal versions require explicit opt-in and a different build.
func CheckVersion(next, running string, allowRebuild bool, nextBuild, runningBuild string) error {
	canon := func(v string) string { return "v" + strings.TrimPrefix(v, "v") }
	a, b := canon(next), canon(running)
	for _, v := range []string{a, b} {
		if !semver.IsValid(v) || strings.Count(strings.SplitN(strings.SplitN(v, "+", 2)[0], "-", 2)[0], ".") != 2 {
			return fmt.Errorf("invalid service version %q", v)
		}
	}
	switch semver.Compare(a, b) {
	case 1:
		return nil
	case 0:
		if allowRebuild && nextBuild != "" && runningBuild != "" && nextBuild != runningBuild {
			return nil
		}
	}
	return fmt.Errorf("bundle %s is not newer than the running helper %s", next, running)
}

// Validate checks required executable bytes before installing or updating the service.
func (s Spec) Validate(b bundlesig.Bundle) error {
	return s.ValidateWith(b, bundlesig.VerifyExecutablePlatform)
}

// ValidateWith applies the host's executable format check after enforcing required files.
func (s Spec) ValidateWith(b bundlesig.Bundle, check func([]byte, string, string) error) error {
	for _, name := range s.Required {
		if len(b.Data[name]) == 0 {
			return fmt.Errorf("missing required binary %s", name)
		}
	}
	return check(b.Data[s.Executable], runtime.GOOS, runtime.GOARCH)
}

// ReadSource binds an update to the installed location, with a signed legacy fallback.
// Inputs: allowTransient is for a changing application mount or a pre-binding installation.
func (s Spec) ReadSource(requested string, allowTransient bool) (string, error) {
	var state struct {
		AppDir string `json:"app_dir"`
	}
	data, err := fsutil.ReadRegularFileLimited(filepath.Join(s.StateDir, "helper.json"), 1<<20)
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return "", err
	}
	if state.AppDir == "" && !allowTransient {
		return "", errors.New("missing installed application path")
	}
	return UpdateSource(state.AppDir, requested)
}

// Manager serializes installation, upgrade and removal for one service instance.
// Inputs: the host supplies platform registration and cleanup, including application-specific privileges.
type Manager struct {
	Spec       Spec
	mu         sync.Mutex
	restarting bool
}

// Install validates the source and policy before passing verified bytes to the platform registration step.
func (m *Manager) Install(from string, allowUnsigned bool, register func(string, bundlesig.Bundle) error) error {
	if !m.mu.TryLock() {
		return ErrBusy
	}
	defer m.mu.Unlock()
	dir, err := UpdateSource("", from)
	if err != nil {
		return err
	}
	b, signed, err := m.Spec.Verifier.ReadInstall(dir, allowUnsigned, m.Spec.RequireSigned, m.Spec.KeyError)
	if err != nil {
		return err
	}
	if !signed {
		b, err = m.Spec.ReadFiles(dir)
		if err != nil {
			return err
		}
	}
	if err := m.Spec.Validate(b); err != nil {
		return err
	}
	return register(dir, b)
}

// ReadFiles captures required and optional files once for a native signature check or explicit development install.
func (s Spec) ReadFiles(dir string) (bundlesig.Bundle, error) {
	var b bundlesig.Bundle
	root, err := os.OpenRoot(dir)
	if err != nil {
		return b, err
	}
	defer root.Close()
	b.Data = make(map[string][]byte)
	for i, names := range [][]string{s.Required, s.Optional, s.Drivers} {
		for _, name := range names {
			data, err := fsutil.ReadRegularFileInRoot(root, name, 256<<20)
			if i > 0 && errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return bundlesig.Bundle{}, err
			}
			b.Data[name] = data
		}
	}
	return b, nil
}

const versionFile = "service.version"

// Replace stages verified bytes and an optional installed-version record in one transaction.
// Notes: Windows can inspect this record without launching an executable from the GUI.
func (s Spec) Replace(b bundlesig.Bundle, prepare func(string) error) error {
	allowed := s.Verifier.AllowedFiles
	if runtime.GOOS == "windows" && b.Version != "" {
		if !semver.IsValid("v" + strings.TrimPrefix(b.Version, "v")) {
			return errors.New("invalid version record")
		}
		if _, ok := b.Data[versionFile]; ok {
			return errors.New("reserved metadata name")
		}
		b.Data = maps.Clone(b.Data)
		b.Data[versionFile] = []byte(b.Version + "\n")
		allowed = append(slices.Clone(allowed), versionFile)
	}
	return InstallBundle(s.BinDir, b, allowed, prepare)
}

// ErrBusy reports a concurrent install, removal or update of the same service.
var ErrBusy = errors.New("a service operation is already in progress")

// Uninstall serializes explicit removal with updates. Only the caller can request a purge.
func (m *Manager) Uninstall(purge bool, remove func(bool) error) error {
	if !m.mu.TryLock() {
		return ErrBusy
	}
	defer m.mu.Unlock()
	return remove(purge)
}

// SelfUpdate checks the installed path and delegates staged native signing when supplied.
// Inputs: native verifies its staged copies and version. Without it the signed manifest is mandatory.
func (m *Manager) SelfUpdate(requested, running string, allowTransient bool, native func(string, string) error, prepare func(string) error) error {
	if !m.mu.TryLock() {
		return ErrBusy
	}
	defer m.mu.Unlock()
	if m.restarting {
		return ErrBusy
	}
	s := m.Spec
	if err := fsutil.VerifyAdminOnlyPath(s.BinDir, true); err != nil {
		return fmt.Errorf("unsafe service directory: %w", err)
	}
	dir, err := s.ReadSource(requested, allowTransient)
	if err != nil {
		return err
	}
	if native != nil {
		if err := native(dir, running); err != nil {
			return err
		}
		m.restarting = true
		return nil
	}
	if s.KeyError != nil {
		return s.KeyError
	}
	b, err := s.Verifier.Read(dir)
	if err != nil {
		return err
	}
	if err := CheckVersion(b.Version, running, false, "", ""); err != nil {
		return err
	}
	if err := s.Validate(b); err != nil {
		return err
	}
	if err := s.Replace(b, prepare); err != nil {
		return err
	}
	m.restarting = true
	return nil
}

// RestartFailed permits a retry when the native service manager could not restart the old process.
func (m *Manager) RestartFailed() { m.mu.Lock(); m.restarting = false; m.mu.Unlock() }

// Missing distinguishes missing files from permission failures, links and other filesystem errors.
func Missing(dir, exe string) bool {
	if !fsutil.SafePathComponent(exe) || !filepath.IsAbs(dir) || strings.HasPrefix(dir, `\\`) || strings.HasPrefix(dir, "//") {
		return false
	}
	parent := filepath.Dir(dir)
	if !localPath(parent) {
		return false
	}
	if fi, err := os.Lstat(dir); err != nil {
		return errors.Is(err, os.ErrNotExist)
	} else if !fi.IsDir() || !localPath(dir) {
		return false
	}
	_, err := os.Lstat(filepath.Join(dir, exe))
	return errors.Is(err, os.ErrNotExist)
}

// WatchAppGone reports confirmed absence after two consecutive minute-spaced checks.
// Returns: false on cancellation or for hosts that require explicit uninstall.
func (s Spec) WatchAppGone(ctx context.Context, dir string) bool {
	return s.WatchAppGoneOnChange(ctx, dir, nil)
}

// WatchAppGoneOnChange checks a local installation after directory changes and
// confirms absence at least a minute later. Hosts own the event source. A nil
// or closed source falls back to the original one-minute sampling contract.
func (s Spec) WatchAppGoneOnChange(ctx context.Context, dir string, events <-chan struct{}) bool {
	if !s.SelfDisable || dir == "" {
		return false
	}
	return watchAbsence(ctx, events, func() bool { return Missing(dir, s.Executable) })
}

// watchAbsence performs an immediate first check and coalesces additional events for 250 ms.
func watchAbsence(ctx context.Context, events <-chan struct{}, missing func() bool) bool {
	interval := func() time.Duration {
		if events != nil {
			return 15 * time.Minute
		}
		return time.Minute
	}
	timer := time.NewTimer(interval())
	defer timer.Stop()
	var confirm, nextScan time.Time
	for {
		select {
		case <-ctx.Done():
			return false
		case _, ok := <-events:
			if !ok {
				events = nil
			}
			deadline := nextScan
			if !confirm.IsZero() && confirm.Before(deadline) {
				deadline = confirm
			}
			if left := time.Until(deadline); left > 0 {
				timer.Reset(left)
				continue
			}
		case <-timer.C:
		}
		if ctx.Err() != nil {
			return false
		}
		nextScan = time.Now().Add(250 * time.Millisecond)
		if !missing() {
			confirm = time.Time{}
			timer.Reset(interval())
			continue
		}
		if confirm.IsZero() {
			confirm = time.Now().Add(time.Minute)
		}
		if remaining := time.Until(confirm); remaining > 0 {
			timer.Reset(remaining)
		} else {
			return ctx.Err() == nil
		}
	}
}
