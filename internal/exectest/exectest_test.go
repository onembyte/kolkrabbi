package exectest

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

// Many at once is what goes wrong, and only on Linux.
func TestWhatIsWrittenCanBeRunAtOnce(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("shell scripts")
	}
	dir := t.TempDir()
	var tests sync.WaitGroup
	for i := range 16 {
		tests.Go(func() {
			for n := range 25 {
				path := filepath.Join(dir, fmt.Sprintf("program-%d-%d", i, n))
				Write(t, path, "#!/bin/sh\nexit 0\n")
				if err := exec.Command(path).Run(); err != nil {
					t.Errorf("%s: %v", filepath.Base(path), err)
				}
			}
		})
	}
	tests.Wait()
}
