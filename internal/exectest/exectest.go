// Package exectest writes the programs that tests run in place of real ones.
package exectest

import (
	"os"
	"syscall"
	"testing"
)

// Write puts an executable at path, and fails the test when it cannot.
//
// Linux refuses to run a file that somebody has open for writing: "text file
// busy". A test that writes a script and runs it closes it in between, but the
// tests around it start programs too, and a child has every open file of its
// parent until it has become the other program. Holding the lock that starting a
// child takes means that there is none while the file is open. os.WriteFile alone
// fails about once in forty times when sixteen goroutines do this at once.
func Write(t testing.TB, path, body string) {
	t.Helper()
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	if err := os.WriteFile(path, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
}
