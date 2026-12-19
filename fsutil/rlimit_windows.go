//go:build windows

package fsutil

// RaiseFileLimit is a no-op on Windows, which has no POSIX 256-FD soft limit.
func RaiseFileLimit(func(string, ...any)) {}
