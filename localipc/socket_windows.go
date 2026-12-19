package localipc

import (
	"errors"
	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
	"golang.org/x/sys/windows"
	"os"
)

// CheckSocketDir checks for reparse points before the host applies its Windows DACL.
func CheckSocketDir(dir, _ string, _ bool) error {
	if link, err := fsutil.IsReparseOrSymlink(dir); err != nil {
		return err
	} else if link {
		return fsutil.ErrSymlink
	}
	st, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !st.IsDir() {
		return os.ErrInvalid
	}
	return nil
}

// connectionRefused recognizes a stale AF_UNIX listener on Windows.
func connectionRefused(err error) bool { return errors.Is(err, windows.WSAECONNREFUSED) }
