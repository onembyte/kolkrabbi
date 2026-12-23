package serve

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"syscall"
	"time"
)

// split reads an address: unix:<path>, a path that begins with / or ./, or a host and a
// port, with tcp: before it or not.
func split(addr string) (network, address string) {
	if path, ok := strings.CutPrefix(addr, "unix:"); ok {
		return "unix", path
	}
	if strings.HasPrefix(addr, "/") || strings.HasPrefix(addr, "./") {
		return "unix", addr
	}
	return "tcp", strings.TrimPrefix(addr, "tcp:")
}

// isFile reports whether the socket at path is a file, whose permissions say who can open
// it. On Linux a name that begins with @ is not: every user of the machine can.
func isFile(path string) bool { return path != "" && !strings.HasPrefix(path, "@") }

// NoAddress reports whether addr says nothing about where to listen, as one that is made
// from a variable which was not set does. Listen refuses it; a program can say so before.
func NoAddress(addr string) bool {
	_, address := split(addr)
	return address == ""
}

// Listen creates a net.Listener on addr, a Unix domain socket or a TCP port as split
// reads it. The file of a socket is open to the person's own user alone, because it is
// served without a token.
func Listen(addr string) (net.Listener, error) {
	network, address := split(addr)
	if address == "" {
		// Go takes no address for every interface, on a port of its own choice.
		return nil, errors.New("no address to listen on")
	}
	if network != "unix" || !isFile(address) {
		return net.Listen(network, address)
	}
	if err := removeSocket(address); err != nil {
		return nil, err
	}
	l, err := net.Listen(network, address)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(address, 0o600); err != nil {
		_ = l.Close()
		return nil, err
	}
	return l, nil
}

// removeSocket clears a stale Unix socket without turning a typo into an
// arbitrary file deletion. net.Listen cannot replace an existing socket, but
// regular files and directories must be left untouched, and so must a socket that a
// program is listening on: it would go on, and nobody could reach it any more. Only a
// stale one refuses a connection.
func removeSocket(path string) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSocket == 0 {
		return fmt.Errorf("refusing to remove non-socket Unix address %s", path)
	}
	conn, err := net.DialTimeout("unix", path, time.Second)
	if err == nil {
		_ = conn.Close()
		return fmt.Errorf("%s is in use: a program is listening on it", path)
	}
	if !errors.Is(err, syscall.ECONNREFUSED) {
		return fmt.Errorf("%s may be in use: %w", path, err)
	}
	return os.Remove(path)
}
