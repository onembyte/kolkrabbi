//go:build windows

package atomicfile

// MayWriteIn has no answer on Windows that is worth having: it says no when it is asked
// to change something.
func MayWriteIn(string) bool { return true }

// IsLocked has none either.
func IsLocked(string) bool { return false }
