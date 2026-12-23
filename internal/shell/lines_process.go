package shell

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"
)

// closeGrace is how long a provider process may take to exit after its stdin
// closes before Kolkrabbi terminates it.
// closeGrace is how long Close gives the child to leave on its own after its
// stdin is closed, before the group is killed. A variable so a test can walk
// the whole shutdown without spending the real five seconds.
var closeGrace = 5 * time.Second

// stderrRingBytes is how much of a provider's stderr is kept. This process
// lives for the whole session, so its stderr is not a transcript to retain —
// it is a diagnostic to retain the end of, and the end is the part that says
// why it stopped. 8 KiB holds a stack trace or a login refusal comfortably.
const stderrRingBytes = 8 << 10

var errLinesProcessClosed = errors.New("provider output delivery stopped")

// stderrRing keeps the last stderrRingBytes of a child's stderr and discards
// the rest. os/exec writes to it from its own goroutine while the reader
// goroutine may be reading it at exit, so it carries its own mutex: a
// bytes.Buffer shared across that boundary is a data race the race detector
// only catches when a child happens to be chatty at the wrong moment.
type stderrRing struct {
	mu   sync.Mutex
	buf  []byte
	over bool // true once anything has been discarded
}

func (r *stderrRing) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf = append(r.buf, p...)
	if len(r.buf) > stderrRingBytes {
		r.buf = append(r.buf[:0], r.buf[len(r.buf)-stderrRingBytes:]...)
		r.over = true
	}
	return len(p), nil
}

// String reports the retained tail, saying so when there was more. Naming the
// elision matters: "the last 8 KiB" and "all of it" lead to different next
// questions, and a reader cannot tell them apart from the text alone.
func (r *stderrRing) String() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.over {
		return "…(earlier stderr discarded)… " + string(r.buf)
	}
	return string(r.buf)
}

// LinesProcess is one long-lived child process with line-delimited stdin and
// stdout. It is suitable for a provider session that accepts NDJSON requests.
type LinesProcess struct {
	cmd        *exec.Cmd
	executable string
	ctx        context.Context
	child      *linesChild
	stdin      io.WriteCloser
	lines      chan []byte
	stop       chan struct{}
	// writes carries outbound lines to the single writer goroutine. Buffered so
	// a Send does not wait on a child that is busy answering the last one.
	writes chan []byte
	// exited closes once the reader has finished and exitErr is final, so the
	// terminal result can be observed any number of times from any caller.
	exited  chan struct{}
	exitErr error
	// hardExit records that the child was killed rather than allowed to finish.
	// Written before exited closes, so any reader that has observed the close
	// sees it.
	hardExit bool
	// leftovers records that the child left because kolk closed it, and that
	// something it started still had its output open. Written before exited
	// closes, like hardExit.
	leftovers bool
	once      sync.Once
}

// HardExit reports that the child was terminated by a signal that left its work
// unfinished — anything but SIGINT, which the vendor answers by completing the
// turn. A caller that resumes a conversation after this is asking the vendor to
// continue a turn nobody is waiting for. False until the child has actually
// exited, because "not dead" is not "died gracefully".
func (p *LinesProcess) HardExit() bool {
	if p == nil {
		return false
	}
	select {
	case <-p.exited:
		return p.hardExit
	default:
		return false
	}
}

// StartLinesProcess starts an executable without exposing its process details
// to provider adapters. The caller owns Close and must drain responses with
// Next.
func StartLinesProcess(ctx context.Context, executable string, args []string) (*LinesProcess, error) {
	return StartLinesProcessWithOptions(ctx, executable, args, ProcessOptions{})
}

// StartLinesProcessWithOptions is StartLinesProcess with an explicit process
// working directory. The directory is validated and canonicalized before the
// child is started, so a provider never silently falls back to the parent's
// directory after a bad capability handoff.
func StartLinesProcessWithOptions(ctx context.Context, executable string, args []string, options ProcessOptions) (*LinesProcess, error) {
	options, err := normalizeProcessOptions(options)
	if err != nil {
		return nil, err
	}
	path, err := LookPath(executable)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = options.Dir
	// Provider-owned CLIs are still untrusted from Kolkrabbi's perspective:
	// they can run vendor tools and report output back into the session. Keep
	// the normal environment, but do not give them Kolkrabbi's ambient keys.
	cmd.Env = inheritedEnv(options.Dir, nil)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("opening %s stdin: %w", executable, err)
	}
	child, err := startLinesChild(cmd, nil, &stderrRing{})
	if err != nil {
		_ = stdin.Close()
		return nil, fmt.Errorf("starting %s: %w", executable, err)
	}
	process := &LinesProcess{
		cmd: cmd, executable: executable, ctx: ctx, child: child, stdin: stdin, lines: make(chan []byte),
		stop: make(chan struct{}), exited: make(chan struct{}),
		writes: make(chan []byte, 8),
	}
	go process.read()
	go process.write()
	return process, nil
}

// read delivers the child's lines until it is over, and settles how it ended.
func (p *LinesProcess) read() {
	defer close(p.exited)
	defer close(p.lines)
	readErr := p.child.deliver(func(line []byte) error {
		select {
		case p.lines <- line:
			return nil
		case <-p.stop:
			return errLinesProcessClosed
		case <-p.ctx.Done():
			return p.ctx.Err()
		}
	})
	cancelled := errors.Is(readErr, context.Canceled) || errors.Is(readErr, context.DeadlineExceeded)
	if readErr != nil && !cancelled {
		// In particular, a provider that exceeded the line bound must not go
		// on while nobody reads it.
		p.child.stop()
		p.hardExit = exitedHard(p.child.waitErr)
		if !errors.Is(readErr, errLinesProcessClosed) {
			p.exitErr = fmt.Errorf("reading %s output: %w", p.executable, readErr)
		}
		return
	}
	// A cancel is not a kill here: os/exec answers it with the SIGINT ->
	// SIGTERM -> SIGKILL ladder, and finish waits for whichever rung ends the
	// child.
	said, waitErr := p.child.finish(p.ctx)
	p.hardExit = exitedHard(waitErr)
	select {
	case <-p.stop:
		p.leftovers = p.child.held
	default:
	}
	switch {
	case cancelled:
		p.exitErr = fmt.Errorf("reading %s output: %w", p.executable, readErr)
	case waitErr != nil && said != "":
		p.exitErr = fmt.Errorf("provider process exited unsuccessfully: %s: %w", said, waitErr)
	default:
		p.exitErr = waitErr
	}
}

// Send hands one line to the provider process.
//
// The write is asynchronous, and a failed write is deliberately never returned
// to the caller. A prompt is routinely larger than the 64 KiB pipe buffer, so a
// synchronous write to a child that has already died blocks and then fails with
// EPIPE — and reporting that makes "broken pipe" the diagnosis while the
// child's real explanation ("unknown flag --nope") sits unread in stderr. The
// write error may never outrank the exit code and stderr, and the surest way to
// guarantee that is for it never to become an error here at all: the reader
// owns diagnosis, and a child that did not take this prompt is a child whose
// exit already says why.
func (p *LinesProcess) Send(line []byte) error {
	if p == nil || p.stdin == nil {
		return fmt.Errorf("provider process is not running")
	}
	p.Queue(line)
	return nil
}

// Exited reports, without waiting, whether the child has exited and been
// reaped.
func (p *LinesProcess) Exited() bool {
	if p == nil {
		return true
	}
	select {
	case <-p.exited:
		return true
	default:
		return false
	}
}

// ExitedChan returns the close-once channel of the process's death, so a
// caller can block for the exit instead of polling Exited.
func (p *LinesProcess) ExitedChan() <-chan struct{} {
	if p == nil {
		closed := make(chan struct{})
		close(closed)
		return closed
	}
	return p.exited
}

// Queue is Send that says whether the line was handed over. It is false only
// when the child had already exited, so the line provably never reached it;
// true says the line was queued for a live child, which may still die before
// reading it. Like Send, it never makes a write failure the diagnosis: Next
// still reports why the child is gone.
func (p *LinesProcess) Queue(line []byte) bool {
	if p == nil || p.stdin == nil {
		return false
	}
	select {
	case <-p.child.left:
		return false
	default:
	}
	payload := append(append([]byte(nil), line...), '\n')
	select {
	case p.writes <- payload:
		return true
	case <-p.child.left:
		// The child is already gone. Dropping the line is right: Next is about
		// to report why, and that report is worth more than this one.
		return false
	}
}

// write is the single writer, so lines reach a line-delimited protocol in the
// order they were sent. One goroutine per Send would not guarantee that.
func (p *LinesProcess) write() {
	for {
		select {
		case payload := <-p.writes:
			if _, err := p.stdin.Write(payload); err != nil {
				return // the reader owns diagnosis; see Send
			}
		case <-p.child.left:
			return
		}
	}
}

// Next waits for the next output line or process termination.
func (p *LinesProcess) Next(ctx context.Context) ([]byte, error) {
	select {
	case line, ok := <-p.lines:
		if ok {
			return line, nil
		}
		<-p.exited
		if p.exitErr != nil {
			return nil, p.exitErr
		}
		// A caller loop must be able to tell "no more lines" from "keep going".
		return nil, io.EOF
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Close closes stdin and waits for the provider process to terminate.
func (p *LinesProcess) Close() error {
	if p == nil {
		return nil
	}
	p.once.Do(func() {
		close(p.stop)
		_ = p.stdin.Close()
	})
	// A provider CLI is expected to exit once its stdin closes. If one does not,
	// Kolkrabbi still owns the process and must not hang the session on exit.
	grace := time.NewTimer(closeGrace)
	defer grace.Stop()
	select {
	case <-p.exited:
	case <-grace.C:
		// The group, not the leader: a provider that will not exit on stdin
		// close is exactly the one likely to be sitting on a running tool.
		// After that the reader is back within outputDrainTimeout, whatever a
		// grandchild outside the group holds open (V34.2a).
		_ = killChild(p.cmd)
		<-p.exited
		return p.exitErr
	}
	// It left when asked, and what it started still has its output open: a
	// server behind a wrapper, saving its work. That gets the rest of the grace.
	for p.leftovers && groupAlive(p.cmd) {
		select {
		case <-grace.C:
			_ = killChild(p.cmd)
			return p.exitErr
		case <-time.After(20 * time.Millisecond):
		}
	}
	return p.exitErr
}
