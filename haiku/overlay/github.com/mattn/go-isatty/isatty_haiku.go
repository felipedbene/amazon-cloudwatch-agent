//go:build haiku && !appengine && !tinygo
// +build haiku,!appengine,!tinygo

package isatty

import "golang.org/x/sys/unix"

// IsTerminal return true if the file descriptor is terminal.
// Haiku: libroot isatty(3) via the haiku overlay of x/sys/unix.
func IsTerminal(fd uintptr) bool {
	return unix.Isatty(int(fd))
}

// IsCygwinTerminal return true if the file descriptor is a cygwin or msys2
// terminal. This is also always false on this environment.
func IsCygwinTerminal(fd uintptr) bool {
	return false
}
