//go:build !darwin && !linux

package term

import (
	"errors"
	"os"
)

// noCtty has no meaning where there is no pty to open.
const noCtty = 0

// openPTY reports that this platform has none. Windows has ConPTY, which is a
// different enough interface that pretending otherwise here would be worse than
// saying so.
func openPTY() (*os.File, string, error) { return nil, "", errors.ErrUnsupported }

// SetPTYSize has nothing to size.
func SetPTYSize(*PTY, int, int) error { return ErrNoPTY }
