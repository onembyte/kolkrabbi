package shell

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

// linesChild is a running child whose output is read a line at a time, and
// which is over when it leaves, not when its output ends.
//
// The two are not the same. A process the child started inherits its output,
// and one that outlives it keeps that output open: a server a vendor's tool
// started, for one. Reading to the end then waits for a stranger with the answer
// complete, and no kill ends that wait when the stranger is outside the child's
// group. So kolk owns the pipes, waits for the child beside reading them, and
// gives what may still be on its way outputDrainTimeout once the child has left.
type linesChild struct {
	cmd            *exec.Cmd
	stdout, stderr *os.File
	patience       time.Duration // how long output is still waited for after it left
	held           bool          // something else still had its output open when that was over

	left    chan struct{} // closed when the child has left
	waitErr error         // final once left is closed

	lines    chan []byte
	readErr  error         // final once lines is closed
	released chan struct{} // closed when nobody takes lines any more

	said     childSaid     // what it wrote to stderr; final once saidDone is closed
	saidDone chan struct{} // closed when stderr has been read
}

// childSaid keeps what a child writes to stderr, or the part of it that matters.
type childSaid interface {
	io.Writer
	fmt.Stringer
}

// startLinesChild starts cmd with its output going to kolk, its stderr to said,
// and stdin going to it when there is one. An error means that nothing ran.
//
// cmd.WaitDelay must stay unset. It would bound the pipes too, but it runs from
// a cancel as well, and Go kills the child when it is over: in the middle of the
// time the interrupt ladder gives it to end its turn.
func startLinesChild(cmd *exec.Cmd, stdin io.Reader, said childSaid) (*linesChild, error) {
	stdout, stdoutEnd, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	stderr, stderrEnd, err := os.Pipe()
	if err != nil {
		closeFiles(stdout, stdoutEnd)
		return nil, err
	}
	var prompt io.WriteCloser
	if stdin != nil {
		// Not cmd.Stdin: Wait would then also wait until all of it is written,
		// and whoever inherited the other end may never read it.
		if prompt, err = cmd.StdinPipe(); err != nil {
			closeFiles(stdout, stdoutEnd, stderr, stderrEnd)
			return nil, err
		}
	}
	c := &linesChild{
		cmd: cmd, stdout: stdout, stderr: stderr, patience: outputDrainTimeout,
		left: make(chan struct{}), lines: make(chan []byte), released: make(chan struct{}),
		said: said, saidDone: make(chan struct{}),
	}
	cmd.Stdout, cmd.Stderr = stdoutEnd, stderrEnd
	groupChild(cmd, c.left)
	err = cmd.Start()
	closeFiles(stdoutEnd, stderrEnd)
	if err != nil {
		closeFiles(stdout, stderr)
		return nil, err
	}
	go c.read()
	go func() {
		defer close(c.saidDone)
		_, _ = io.Copy(c.said, stderr)
	}()
	if prompt != nil {
		go func() {
			// A prompt the child did not take is not the diagnosis: its exit
			// and its stderr say why. Wait closes this pipe when the child has
			// left, which ends a write that nobody reads.
			_, _ = io.Copy(prompt, stdin)
			_ = prompt.Close()
		}()
	}
	go func() {
		defer close(c.left)
		c.waitErr = cmd.Wait()
	}()
	return c, nil
}

func (c *linesChild) read() {
	defer close(c.lines)
	c.readErr = readProviderLines(c.stdout, func(line []byte) error {
		select {
		case c.lines <- line:
			return nil
		case <-c.released:
			return errLinesProcessClosed
		}
	})
}

// deliver hands the child's output to onLine, on the caller's own goroutine,
// until it ends. Once the child has left, it also ends when its patience does.
// Only time spent waiting counts against that: what the child wrote is there to
// be read without waiting, however long onLine takes over it, and whoever goes
// on writing uses the patience up.
func (c *linesChild) deliver(onLine func([]byte) error) error {
	left := c.left
	for {
		var enough <-chan time.Time
		if left == nil {
			enough = time.After(c.patience)
		}
		since := time.Now()
		select {
		case line, ok := <-c.lines:
			if !ok {
				return c.readErr
			}
			if left == nil {
				c.patience -= time.Since(since)
			}
			if err := onLine(line); err != nil {
				return err
			}
		case <-left:
			left = nil
		case <-enough:
			c.patience, c.held = 0, true
			return nil
		}
	}
}

// finish waits for the child to leave and reports what it wrote to stderr and
// how it ended. What it left running is not touched, unless ctx was cancelled: a
// cancelled run leaves nothing of its group behind.
func (c *linesChild) finish(ctx context.Context) (string, error) {
	<-c.left
	select {
	case <-c.saidDone:
	case <-time.After(c.patience):
		c.held = true
	}
	if ctx.Err() != nil {
		_ = killChild(c.cmd)
	}
	c.release()
	return c.said.String(), c.waitErr
}

// stop ends a child whose output is not wanted any more.
func (c *linesChild) stop() {
	_ = killChild(c.cmd)
	<-c.left
	c.release()
}

// release gives the pipes up, which ends whoever reads them.
func (c *linesChild) release() {
	close(c.released)
	closeFiles(c.stdout, c.stderr)
	<-c.saidDone
}

func closeFiles(files ...*os.File) {
	for _, file := range files {
		_ = file.Close()
	}
}
