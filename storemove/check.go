// Package storemove protects the handoff between user and service identities.
package storemove

import (
	"errors"
	"fmt"
)

// CheckPersistence refuses to move a locked/unreadable source store (which
// would strand the real secrets.bin behind moved.json) or move into a
// destination engine that cannot persist to its OS store.
func CheckPersistence(src, dst string) error {
	if src == "denied" || src == "unreadable" {
		return errors.New("unlock the saved credential store before switching run modes")
	}
	if dst != "" && dst != "os-store" {
		return fmt.Errorf("the other engine cannot save its store (%s)", dst)
	}
	return nil
}
