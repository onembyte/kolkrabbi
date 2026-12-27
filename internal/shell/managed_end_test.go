//go:build !windows

package shell

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// said is what a server wrote, for a panel that takes its time.
type said struct {
	mu   sync.Mutex
	text strings.Builder
}

func (s *said) Write(p []byte) (int, error) {
	time.Sleep(20 * time.Millisecond)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.text.Write(p)
}

func (s *said) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.text.String()
}

const serverPath = "PATH=/usr/bin:/bin:/usr/local/bin:/opt/homebrew/bin"

// eachServer starts a shell script as kolk starts Ollama, in each of the three ways. The log
// is nil where nobody reads what it writes.
func eachServer(t *testing.T, script string, check func(t *testing.T, dir string, p *ManagedProcess, log *said)) {
	t.Helper()
	for name, start := range map[string]func(ctx context.Context, args, env []string, out io.Writer) (*ManagedProcess, error){
		"with its output in the panel": func(ctx context.Context, args, env []string, out io.Writer) (*ManagedProcess, error) {
			return StartManagedProcess(ctx, "sh", args, env, out)
		},
		"with no panel": func(ctx context.Context, args, env []string, _ io.Writer) (*ManagedProcess, error) {
			return StartManagedProcess(ctx, "sh", args, env, nil)
		},
		"one that stays when kolk ends": func(ctx context.Context, args, env []string, _ io.Writer) (*ManagedProcess, error) {
			return StartDetachedProcess(ctx, "sh", args, env)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			var log *said
			var out io.Writer
			if name == "with its output in the panel" {
				log = &said{}
				out = log
			}
			p, err := start(context.Background(), []string{"-c", `cd "$DIR"; ` + script}, []string{serverPath, "DIR=" + dir}, out)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if !p.Exited() {
					_ = syscall.Kill(-p.Pid(), syscall.SIGKILL)
				}
				_ = p.Close()
			})
			waitFor(t, filepath.Join(dir, "begun"))
			check(t, dir, p, log)
		})
	}
}

func leaves(t *testing.T, p *ManagedProcess, within time.Duration) {
	t.Helper()
	select {
	case <-p.ExitedChan():
	case <-time.After(within):
		t.Fatal("nobody noticed that it has left")
	}
}

// A server that crashes leaves its workers. They have its output, so the end of that never
// comes, and they have the machine's memory, which the next server needs.
func TestAServerThatCrashedHasLeft(t *testing.T) {
	t.Parallel()
	const says = "head -c 60000 /dev/zero | tr '\\0' x; echo it is broken"
	eachServer(t, `sleep 300 & echo $! > pid; `+says+`; touch begun; exit 2`, func(t *testing.T, dir string, p *ManagedProcess, log *said) {
		leaves(t, p, 5*time.Second)
		if how := p.HowItEnded(); how != "exit status 2" {
			t.Errorf("it ended with %q", how)
		}
		if worker := readPID(t, filepath.Join(dir, "pid")); worker <= 0 || !gone(t, worker) {
			t.Errorf("its worker %d is still there", worker)
		}
		if log != nil && log.String() != strings.Repeat("x", 60000)+"it is broken\n" {
			t.Errorf("the panel has %d bytes, and not why it crashed", len(log.String()))
		}
		if err := p.Close(); err != nil {
			t.Error(err)
		}
	})
}

// Nothing has its output then, so there is nothing to wait for.
func TestAServerThatEndedHasLeftAtOnce(t *testing.T) {
	t.Parallel()
	for range 5 {
		p, err := StartManagedProcess(context.Background(), "sh", []string{"-c", "exit 2"}, []string{serverPath}, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		leaves(t, p, 5*time.Second)
		if time.Since(start) < outputDrainTimeout/2 {
			return
		}
	}
	t.Fatalf("five servers that left nothing behind each took more than %s", outputDrainTimeout/2)
}

// What went off on its own is not kolk's to end, and not to be waited for either.
func TestAServerThatCrashedIsNotWaitedForLong(t *testing.T) {
	t.Parallel()
	eachServer(t, holder(t, "open('begun','w').close(); time.sleep(20)")+`while [ ! -f begun ]; do sleep 0.02; done; exit 2`, func(t *testing.T, _ string, p *ManagedProcess, log *said) {
		leaves(t, p, 5*time.Second)
		if log != nil && !strings.HasPrefix(log.String(), "held ") {
			t.Errorf("the panel has %q", log)
		}
	})
}

const serves = "touch begun; while :; do sleep 0.02; done"

// ends is each way in which kolk stops a server.
func ends(t *testing.T, script string, check func(t *testing.T, dir string)) {
	t.Helper()
	for name, end := range map[string]func(*ManagedProcess) error{
		"with the session": (*ManagedProcess).Close,
		"when asked to": func(p *ManagedProcess) error {
			return SignalManagedProcessGroup(context.Background(), p.Pid())
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			eachServer(t, script, func(t *testing.T, dir string, p *ManagedProcess, _ *said) {
				ended := make(chan error, 1)
				go func() { ended <- end(p) }()
				select {
				case err := <-ended:
					if err != nil {
						t.Error(err)
					}
				case <-time.After(cleanUpGrace + 4*time.Second):
					t.Fatal("it is waited for without end")
				}
				leaves(t, p, 5*time.Second)
				check(t, dir)
			})
		})
	}
}

// A server that is killed cannot put away what it has: older versions of Ollama unpack
// their libraries into the folder for temporary files, and remove them when they end.
func TestAServerThatIsStoppedCleansUp(t *testing.T) {
	t.Parallel()
	for name, script := range map[string]string{
		"the server":  "touch lock; trap 'sleep 0.2; rm lock; exit 0' TERM; " + serves,
		"its workers": `touch lock; sh -c 'trap "sleep 0.2; rm lock; exit 0" TERM; ` + serves + `' & wait`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ends(t, script, func(t *testing.T, dir string) {
				if _, err := os.Stat(filepath.Join(dir, "lock")); err == nil {
					t.Error("it had no time to clean up")
				}
			})
		})
	}
}

func TestAServerThatStaysIsKilled(t *testing.T) {
	t.Parallel()
	for name, script := range map[string]string{
		"the server":  `trap "" TERM; echo $$ > pid; ` + serves,
		"its workers": `sh -c 'trap "" TERM; echo $$ > pid; ` + serves + `' & wait`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ends(t, script, func(t *testing.T, dir string) {
				if pid := readPID(t, filepath.Join(dir, "pid")); pid <= 0 || syscall.Kill(pid, 0) == nil && !gone(t, pid) {
					t.Errorf("%d is still running", pid)
				}
			})
		})
	}
}
