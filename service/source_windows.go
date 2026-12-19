package service

import (
	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
	"golang.org/x/sys/windows"
	"path/filepath"
	"strings"
)

// localPath checks the volume before probing any potentially remote component.
// Notes: visit parents first so a junction cannot cause an intermediate network lookup.
func localPath(p string) bool {
	vol := filepath.VolumeName(p)
	if len(vol) != 2 || vol[1] != ':' {
		return false
	}
	base := vol + `\`
	if len(filepath.Clean(p)) <= len(base) {
		return false
	}
	ptr, err := windows.UTF16PtrFromString(base)
	if err != nil {
		return false
	}
	switch windows.GetDriveType(ptr) {
	case windows.DRIVE_FIXED, windows.DRIVE_REMOVABLE, windows.DRIVE_RAMDISK:
	default:
		return false
	}
	for _, component := range strings.Split(filepath.Clean(p)[len(base):], `\`) {
		if !fsutil.SafePathComponent(component) {
			return false
		}
		base = filepath.Join(base, component)
		link, err := fsutil.IsReparseOrSymlink(base)
		if err != nil || link {
			return false
		}
	}
	return true
}
