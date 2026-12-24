//go:build !windows

package atomicfile

import (
	"errors"
	"syscall"
)

// MayWriteIn reports whether kolk may look into a folder and change what is in it.
func MayWriteIn(folder string) bool { return syscall.Access(folder, 7) == nil }

// IsLocked reports whether a file cannot be changed by anybody, whatever its permissions
// say. Those do not matter: another file can take its place.
func IsLocked(path string) bool { return errors.Is(syscall.Access(path, 2), syscall.EPERM) }
