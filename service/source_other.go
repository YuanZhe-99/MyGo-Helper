//go:build !windows

package service

import (
	"os"
	"path/filepath"
	"strings"
)

// localPath rejects foreign path forms. Unix callers also verify signed staged bytes.
func localPath(p string) bool {
	if strings.ContainsAny(p, "\\\x00") || filepath.Clean(p) == "/" {
		return false
	}
	dir := "/"
	for _, name := range strings.Split(strings.TrimPrefix(filepath.Clean(p), "/"), "/") {
		dir = filepath.Join(dir, name)
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return false
		}
	}
	return true
}
