// Package service holds policies shared by privileged service backends.
package service

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// DropPending leaves out of Windows' pending file operations
// (PendingFileRenameOperations: source and destination in pairs, an empty
// destination deleting the source) the deletions of anything under dirs,
// which a retired helper scheduled for the next restart: a helper installed
// again before that restart would otherwise lose its files then.
// Returns: the pairs to keep, and whether any were left out.
func DropPending(ops []string, dirs []string) ([]string, bool) {
	if len(ops)%2 != 0 {
		return ops, false
	}
	under := func(p string) bool {
		p = strings.ToLower(strings.TrimPrefix(p, `\??\`))
		for _, d := range dirs {
			d = strings.ToLower(strings.TrimRight(d, `\`))
			if p == d || strings.HasPrefix(p, d+`\`) {
				return true
			}
		}
		return false
	}
	var keep []string
	dropped := false
	for i := 0; i+1 < len(ops); i += 2 {
		if ops[i+1] == "" && under(ops[i]) {
			dropped = true
			continue
		}
		keep = append(keep, ops[i], ops[i+1])
	}
	return keep, dropped
}

// UpdateSource is the folder SelfUpdate reads, as SYSTEM or root: the app
// folder recorded at install (helper.json), never one the request chooses.
// A request may still name the folder, which must then be that one. Only a
// helper without a recorded folder (an AppImage's, a mount that changes)
// takes the request's, which must be an absolute local path.
// Returns: the cleaned folder, or why it is refused.
// Notes: a folder on a share (\server\share, or a link to one) would make
// the service sign in to that server with the computer's account.
func UpdateSource(recorded, requested string) (string, error) {
	dir := requested
	if recorded != "" {
		if requested != "" && !samePath(requested, recorded) {
			return "", errors.New("the helper updates only from the app it was installed from")
		}
		dir = recorded
	}
	if dir == "" {
		return "", errors.New("no app folder to update from")
	}
	if strings.HasPrefix(dir, `\\`) || strings.HasPrefix(dir, `//`) || !filepath.IsAbs(dir) || !localPath(dir) {
		return "", fmt.Errorf("the app folder %s is not a local folder", dir)
	}
	return filepath.Clean(dir), nil
}

// samePath reports whether a and b name the same folder as written
// (ignoring case on Windows).
func samePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	return a == b || runtime.GOOS == "windows" && strings.EqualFold(a, b)
}
