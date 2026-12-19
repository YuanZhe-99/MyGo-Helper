package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/YuanZhe-99/MyGo-Helper/bundlesig"
	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
)

// stagedFile tracks one change until every file is committed or rolled back.
type stagedFile struct {
	name, temporary, backup   string
	exists, parked, installed bool
}

// InstallBundle replaces a set of verified files in a protected directory.
// Inputs: prepare can apply ownership or signature checks to each private staged copy.
// Side effects: stages all files before replacement and restores predecessors on any commit error.
// Notes: serialize updates and restrict the destination directory to administrators before calling.
func InstallBundle(dir string, b bundlesig.Bundle, allowed []string, prepare func(string) error) error {
	return installBundle(dir, b, allowed, prepare, (*os.Root).Rename)
}

// installBundle takes the rename operation explicitly for deterministic I/O failure tests.
func installBundle(dir string, b bundlesig.Bundle, allowed []string, prepare func(string) error, rename func(*os.Root, string, string) error) error {
	if len(b.Data) == 0 {
		return errors.New("empty update")
	}
	if link, err := fsutil.IsReparseOrSymlink(dir); err != nil {
		return err
	} else if link {
		return fsutil.ErrSymlink
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	var files []*stagedFile
	defer func() {
		for _, f := range files {
			if !f.installed {
				_ = root.Remove(f.temporary)
			}
		}
	}()
	for _, name := range b.Names() {
		if !fsutil.SafePathComponent(name) || !slices.Contains(allowed, name) || strings.HasSuffix(name, ".old") || strings.HasSuffix(name, ".new") {
			return fmt.Errorf("disallowed bundle file %q", name)
		}
		f := &stagedFile{name: name, temporary: name + ".new", backup: name + ".old"}
		for _, path := range []string{f.name, f.temporary, f.backup} {
			if link, err := fsutil.IsReparseOrSymlink(filepath.Join(dir, path)); err != nil {
				return err
			} else if link {
				return fsutil.ErrSymlink
			}
			fi, err := root.Lstat(path)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return err
			}
			if !fi.Mode().IsRegular() {
				return fmt.Errorf("%s: %w", path, fsutil.ErrNotRegular)
			}
			if path == name {
				f.exists = true
			} else if path == f.backup && !f.exists {
				return fmt.Errorf("recover %q before installing", path)
			}
		}
		if err := fsutil.WriteFileAtomicInRoot(root, f.temporary, b.Data[name], 0755); err != nil {
			return err
		}
		files = append(files, f)
		if prepare != nil {
			if err := prepare(filepath.Join(dir, f.temporary)); err != nil {
				return err
			}
		}
	}
	rollback := func(cause error) error {
		for _, f := range slices.Backward(files) {
			if f.installed {
				if err := root.Remove(f.name); err != nil {
					cause = errors.Join(cause, fmt.Errorf("remove replacement: %w", err))
					continue
				}
			}
			if f.parked {
				if err := rename(root, f.backup, f.name); err != nil {
					cause = errors.Join(cause, fmt.Errorf("restore %s: %w", f.name, err))
				}
			}
		}
		return cause
	}
	for _, f := range files {
		if f.exists {
			if err := root.Remove(f.backup); err != nil && !errors.Is(err, os.ErrNotExist) {
				return rollback(err)
			}
			if err := rename(root, f.name, f.backup); err != nil {
				return rollback(err)
			}
			f.parked = true
		}
		if err := rename(root, f.temporary, f.name); err != nil {
			return rollback(err)
		}
		f.installed = true
	}
	for _, f := range files {
		if f.parked {
			_ = root.Remove(f.backup)
		}
	} // Windows may keep a running image until restart.
	return nil
}
