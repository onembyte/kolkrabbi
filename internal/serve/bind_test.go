package serve

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/bus"
	"github.com/onembyte/kolkrabbi/internal/xid"
)

func testBus(t *testing.T) *bus.Bus {
	t.Helper()
	b, err := bus.New(xid.New(xid.Session), bus.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func shortUnixSocketPath(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "kolk-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Errorf("remove Unix socket test directory: %v", err)
		}
	})
	return filepath.Join(dir, "s")
}

func TestListenNeverDeletesARegularFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-a-socket")
	if err := os.WriteFile(path, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Listen("unix:" + path); err == nil {
		t.Fatal("Listen accepted a regular file as a stale Unix socket")
	}
	if body, err := os.ReadFile(path); err != nil || string(body) != "keep" {
		t.Fatalf("regular file was removed or changed: body=%q err=%v", body, err)
	}
}

func TestListenRemovesOnlyAStaleSocket(t *testing.T) {
	path := shortUnixSocketPath(t)
	old, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	unixOld, ok := old.(*net.UnixListener)
	if !ok {
		old.Close()
		t.Fatalf("net.Listen returned %T, want *net.UnixListener", old)
	}
	unixOld.SetUnlinkOnClose(false)
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(path); err != nil {
		t.Fatalf("stale Unix socket is missing: %v", err)
	} else if info.Mode()&os.ModeSocket == 0 {
		t.Fatalf("stale Unix socket has mode %v", info.Mode())
	}
	listener, err := Listen("unix:" + path)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
}

// No other machine can open a socket, and its file says who can on this one.
func TestASocketNeedsNoToken(t *testing.T) {
	for _, addr := range []string{"unix:/tmp/s", "unix:s", "/tmp/s", "./s", "tcp:127.0.0.1:4096", "tcp:localhost:4096"} {
		if NeedsToken(addr) {
			t.Errorf("%q needs a token", addr)
		}
	}
	// On Linux a name that begins with @ has no file, so every user can open it.
	for _, addr := range []string{"unix:@name", "tcp::4096", "tcp:0.0.0.0:4096", "tcp:192.0.2.5:4096", "s"} {
		if !NeedsToken(addr) {
			t.Errorf("%q needs no token", addr)
		}
	}
}

func TestASocketIsOpenToItsOwnUserAlone(t *testing.T) {
	path := shortUnixSocketPath(t)
	l, err := Listen("unix:" + path)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	info, err := os.Lstat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("%v %v", info, err)
	}
}

// The second server would take the place of the first one, which goes on and which nobody
// can reach any more.
func TestListenLeavesASocketThatAnswers(t *testing.T) {
	path := shortUnixSocketPath(t)
	first, err := Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if second, err := Listen("unix:" + path); err == nil {
		second.Close()
		t.Fatal("a second server took the socket")
	} else if !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "in use") {
		t.Errorf("%v", err)
	}
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatalf("the first one is gone: %v", err)
	}
	conn.Close()
}

// One of another kind does not answer a stream, and is not left over for that.
func TestListenLeavesASocketOfAnotherKind(t *testing.T) {
	path := shortUnixSocketPath(t)
	log, err := net.ListenPacket("unixgram", path)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	if l, err := Listen("unix:" + path); err == nil {
		l.Close()
		t.Fatal("a socket for messages was taken for a stale one")
	}
	if _, err := os.Lstat(path); err != nil {
		t.Errorf("it is gone: %v", err)
	}
}

// Go reads no address as every interface, on a port of its own choice. That is what
// --addr "$ADDR" gives when the variable is not set.
func TestNoAddressIsNotEveryAddress(t *testing.T) {
	for _, addr := range []string{"", "tcp:", "unix:"} {
		if !NeedsToken(addr) {
			t.Errorf("%q is served without a token", addr)
		}
		if l, err := Listen(addr); err == nil {
			l.Close()
			t.Errorf("%q listens on %s", addr, l.Addr())
		}
	}
}

func TestAWildcardBindIsNotLoopback(t *testing.T) {
	// ":8080" has no host, and no host means every interface. Reading that as
	// loopback is how an unauthenticated session ends up on the office wifi.
	for _, addr := range []string{":8080", ":0", "0.0.0.0:8080", "[::]:8080", "192.168.1.5:8080"} {
		if isLoopback(addr) {
			t.Fatalf("%q was treated as loopback", addr)
		}
	}
}

func TestRealLoopbackIsStillLoopback(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:8080", "localhost:8080", "[::1]:8080", "127.0.0.1:0"} {
		if !isLoopback(addr) {
			t.Fatalf("%q was not treated as loopback", addr)
		}
	}
}

func TestServingWideOpenWithoutATokenIsRefused(t *testing.T) {
	for _, addr := range []string{":8080", "0.0.0.0:8080", "[::]:8080"} {
		_, err := Mux(Options{Bus: testBus(t), Addr: addr})
		if err == nil {
			t.Fatalf("%q was served with no token", addr)
		}
		// The refusal has to say what to do, or it reads as a bug in kolk.
		if !strings.Contains(err.Error(), "token") {
			t.Fatalf("%q refused with %q, want the token named", addr, err)
		}
	}
}

func TestAnUnparseableAddressIsRefusedRatherThanGuessed(t *testing.T) {
	// Guessing "probably loopback" about an address nobody can parse is the
	// same mistake as the empty host, one step later.
	_, err := Mux(Options{Bus: testBus(t), Addr: "not a real address"})
	if err == nil {
		t.Fatal("an unparseable address was served with no token")
	}
}

func TestLoopbackStillNeedsNoToken(t *testing.T) {
	// The common case must stay frictionless: a local session should not have
	// to invent a secret to talk to its own dashboard.
	if _, err := Mux(Options{Bus: testBus(t), Addr: "127.0.0.1:8080"}); err != nil {
		t.Fatalf("loopback required a token: %v", err)
	}
	if _, err := Mux(Options{Bus: testBus(t)}); err != nil {
		t.Fatalf("an unset address required a token: %v", err)
	}
}

func TestAWideOpenBindWithATokenIsAllowed(t *testing.T) {
	if _, err := Mux(Options{Bus: testBus(t), Addr: ":8080", Token: "s3cret"}); err != nil {
		t.Fatalf("a token was not enough: %v", err)
	}
}
