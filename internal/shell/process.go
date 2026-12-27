package shell

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

// ManagedProcess is a child process whose environment and lifecycle are
// explicitly owned by Kolk.
type ManagedProcess struct {
	cmd    *exec.Cmd
	left   chan struct{} // closed when the process has been reaped
	done   chan error    // its result, once its workers have left too
	exited chan struct{}
	once   sync.Once
	err    error
}

// StartManagedProcess starts an executable with exactly the supplied
// environment. It is intended for isolated local runtimes, not user tools.
func StartManagedProcess(ctx context.Context, executable string, args, env []string) (*ManagedProcess, error) {
	return startRuntimeProcess(ctx, executable, args, env, false, nil)
}

// StartManagedProcessLogged is StartManagedProcess with the child's combined
// stdout and stderr streamed to out — the live surface a managed runtime's
// own terminal output belongs on. nil keeps the discarded default.
func StartManagedProcessLogged(ctx context.Context, executable string, args, env []string, out io.Writer) (*ManagedProcess, error) {
	return startRuntimeProcess(ctx, executable, args, env, false, out)
}

// StartDetachedProcess starts a runtime that may outlive Kolk. Close remains
// available to roll back a failed startup. Its stdio is attached to the null
// device, never pipes serviced by the parent, and it has no parent-death signal.
func StartDetachedProcess(ctx context.Context, executable string, args, env []string) (*ManagedProcess, error) {
	return startRuntimeProcess(ctx, executable, args, env, true, nil)
}

func startRuntimeProcess(ctx context.Context, executable string, args, env []string, detached bool, out io.Writer) (*ManagedProcess, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	path, err := LookPath(executable)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, path, args...)
	if detached {
		cmd = exec.Command(path, args...)
	}
	cmd.Env = append([]string(nil), env...)
	// Its own process group, so stopping it stops the workers it spawned —
	// an inference server forks runners, and a Kill on the parent alone
	// leaves them holding the GPU. On Linux the group also dies with kolk.
	cmd.SysProcAttr = managedProcAttr()
	if detached {
		cmd.SysProcAttr = detachedProcAttr()
	}
	// Output that nobody reads goes to the null device, which is what os/exec takes when it
	// is given nothing. The rest goes through a pipe of kolk's own. One of os/exec's would
	// have Wait wait for its end, and that does not come while a worker has it.
	var read, write *os.File
	if out != nil && !detached {
		if read, write, err = os.Pipe(); err != nil {
			return nil, err
		}
		cmd.Stdout, cmd.Stderr = write, write
	}
	err = cmd.Start()
	if write != nil {
		_ = write.Close()
	}
	if err != nil {
		if read != nil {
			_ = read.Close()
		}
		return nil, fmt.Errorf("starting managed process %s: %w", executable, err)
	}
	process := &ManagedProcess{cmd: cmd, left: make(chan struct{}), done: make(chan error, 1), exited: make(chan struct{})}
	copied := make(chan struct{})
	go func() {
		defer close(copied)
		if read != nil {
			_, _ = io.Copy(out, read)
		}
	}()
	go func() {
		err := cmd.Wait()
		close(process.left)
		// A server that crashed leaves its workers, with the memory that the next one needs.
		_ = endManaged(cmd)
		// What it said last is why it crashed. Something outside its group can have its
		// output too, and that is not waited for longer than for a command.
		select {
		case <-copied:
		case <-time.After(outputDrainTimeout):
		}
		if read != nil {
			_ = read.Close()
		}
		process.done <- err
		close(process.exited)
	}()
	return process, nil
}

// Exited reports a reaped process without consuming its completion result.
func (p *ManagedProcess) Exited() bool {
	select {
	case <-p.exited:
		return true
	default:
		return false
	}
}

// ExitedChan returns the close-once channel of the process's death, so a
// caller can block for the exit instead of polling Exited.
func (p *ManagedProcess) ExitedChan() <-chan struct{} { return p.exited }

// Close asks the process and its workers to leave, kills what stays, and waits for the exit.
// It is idempotent.
func (p *ManagedProcess) Close() error {
	if p == nil {
		return nil
	}
	p.once.Do(func() {
		var killErr error
		select {
		case <-p.left:
			// Wait has already reaped this process. Its old PID/group may now
			// belong to somebody else, so it is not signalled any more.
		default:
			if p.cmd.Process != nil {
				killErr = endManaged(p.cmd)
			}
		}
		waitErr := <-p.done
		if killErr == nil {
			return
		}
		p.err = waitErr
	})
	return p.err
}

// Pid is the process id, for a transcript line that names what was started.
func (p *ManagedProcess) Pid() int {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return 0
	}
	return p.cmd.Process.Pid
}
