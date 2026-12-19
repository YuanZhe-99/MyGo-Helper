package service

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// QueryService uses only connect and status-query rights and returns the current process ID.
func QueryService(name string) (windows.SERVICE_STATUS_PROCESS, error) {
	var st windows.SERVICE_STATUS_PROCESS
	ptr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return st, err
	}
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return st, err
	}
	defer windows.CloseServiceHandle(scm)
	h, err := windows.OpenService(scm, ptr, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return st, err
	}
	defer windows.CloseServiceHandle(h)
	var n uint32
	err = windows.QueryServiceStatusEx(h, windows.SC_STATUS_PROCESS_INFO, (*byte)(unsafe.Pointer(&st)), uint32(unsafe.Sizeof(st)), &n)
	return st, err
}

// Inspect reads SCM and bounded metadata without running a console process. Legacy installs may have no version file.
func (s Spec) Inspect() Status {
	q, err := QueryService(s.Name)
	if err != nil {
		return Status{}
	}
	out := Status{Installed: true, Active: q.CurrentState == windows.SERVICE_RUNNING}
	if data, err := fsutil.ReadRegularFileLimited(filepath.Join(s.BinDir, versionFile), 256); err == nil {
		out.Version = strings.TrimSpace(string(data))
	}
	return out
}

// RegisterWindows creates or repairs the automatic LocalSystem service and its recovery action.
// Inputs: ready may verify the host protocol before the installation returns.
func (s Spec) RegisterWindows(ready func(*mgr.Service, time.Duration) error) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	cfg := mgr.Config{DisplayName: s.DisplayName, Description: s.Description, StartType: mgr.StartAutomatic}
	h, err := m.OpenService(s.Name)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		h, err = m.CreateService(s.Name, s.Path(), cfg, "run", "--host", "helper")
		if err != nil {
			return err
		}
		defer h.Close()
	} else if err != nil {
		return err
	} else {
		defer h.Close()
		c, err := h.Config()
		if err != nil {
			return err
		}
		c.DisplayName, c.Description, c.StartType = cfg.DisplayName, cfg.Description, cfg.StartType
		c.BinaryPathName = syscall.EscapeArg(s.Path()) + " run --host helper"
		if err := h.UpdateConfig(c); err != nil {
			return err
		}
	}
	if err := h.SetRecoveryActions([]mgr.RecoveryAction{{Type: mgr.ServiceRestart, Delay: 2 * time.Second}}, 60); err != nil {
		return err
	}
	if err := h.Start(); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
		return err
	}
	if ready != nil {
		return ready(h, 15*time.Second)
	}
	return nil
}

// StopWindows waits for the service to stop and optionally removes its registration.
// Returns: nil for an absent service. Permission and timeout failures prevent deleting live files.
func (s Spec) StopWindows(remove bool) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	h, err := m.OpenService(s.Name)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return nil
	}
	if err != nil {
		return err
	}
	defer h.Close()
	st, err := h.Query()
	if err != nil {
		return err
	}
	if st.State != svc.Stopped && st.State != svc.StopPending {
		if _, err = h.Control(svc.Stop); err != nil && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
			return err
		}
	}
	for deadline := time.Now().Add(10 * time.Second); st.State != svc.Stopped; {
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out stopping %s", s.Name)
		}
		time.Sleep(200 * time.Millisecond)
		st, err = h.Query()
		if err != nil {
			return err
		}
	}
	if remove {
		return h.Delete()
	}
	return nil
}
