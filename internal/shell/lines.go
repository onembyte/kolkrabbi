package shell

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
)

// Provider CLI output is line-delimited JSON, but a tool result can put a
// large amount of text on one physical line. One MiB was an arbitrary
// Scanner ceiling, not a protocol limit, and it made a valid Codex turn fail
// with bufio.ErrTooLong. Keep a finite bound so a broken or hostile provider
// cannot make Kolkrabbi retain an unbounded line while allowing the large tool
// results these CLIs actually emit.
const maxProviderLineBytes = 16 * 1024 * 1024

var errProviderLineTooLarge = errors.New("provider output line exceeds 16 MiB")

// readProviderLine reads one provider line without Scanner's fixed token
// ceiling or ReadString's unbounded allocation. A final unterminated line is
// accepted for compatibility with Scanner's ScanLines split function.
func readProviderLine(reader *bufio.Reader) ([]byte, error) {
	var line []byte
	for {
		fragment, err := reader.ReadSlice('\n')
		switch {
		case err == nil:
			payload := fragment[:len(fragment)-1]
			if len(line)+len(payload) > maxProviderLineBytes {
				return nil, errProviderLineTooLarge
			}
			line = append(line, payload...)
			if n := len(line); n > 0 && line[n-1] == '\r' {
				line = line[:n-1]
			}
			return line, nil
		case errors.Is(err, bufio.ErrBufferFull):
			if len(line)+len(fragment) > maxProviderLineBytes {
				return nil, errProviderLineTooLarge
			}
			line = append(line, fragment...)
		case errors.Is(err, io.EOF):
			if len(line) == 0 && len(fragment) == 0 {
				return nil, io.EOF
			}
			if len(line)+len(fragment) > maxProviderLineBytes {
				return nil, errProviderLineTooLarge
			}
			line = append(line, fragment...)
			if n := len(line); n > 0 && line[n-1] == '\r' {
				line = line[:n-1]
			}
			return line, nil
		default:
			return nil, err
		}
	}
}

func readProviderLines(stdout io.Reader, onLine func([]byte) error) error {
	reader := bufio.NewReaderSize(stdout, 64*1024)
	for {
		line, err := readProviderLine(reader)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := onLine(line); err != nil {
			return err
		}
	}
}

// RunLines runs an executable with direct stdin and delivers stdout one line
// at a time. It is intended for provider-owned NDJSON protocols.
func RunLines(ctx context.Context, executable string, args []string, stdin io.Reader, onLine func([]byte) error) error {
	return RunLinesWithOptions(ctx, executable, args, stdin, onLine, ProcessOptions{})
}

// RunLinesWithOptions is RunLines with an explicit process working directory.
// The provider receives the same credential-scrubbed environment as a
// persistent provider process.
//
// It ends when the child does. What the child left running may keep its output
// open for as long as it likes; that is not the child's output (linesChild).
func RunLinesWithOptions(ctx context.Context, executable string, args []string, stdin io.Reader, onLine func([]byte) error, options ProcessOptions) error {
	options, err := normalizeProcessOptions(options)
	if err != nil {
		return err
	}
	path, err := LookPath(executable)
	if err != nil {
		return &NotStartedError{msg: err.Error(), err: err}
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = options.Dir
	cmd.Env = inheritedEnv(options.Dir, nil)
	// Bounded like Run's capture: a provider CLI that floods stderr must not
	// cost that much memory to report a failure from.
	child, err := startLinesChild(cmd, stdin, &capture{limit: maxCapture})
	if err != nil {
		return &NotStartedError{msg: fmt.Sprintf("starting %s: %v", executable, err), err: err}
	}
	if err := child.deliver(onLine); err != nil {
		child.stop()
		return fmt.Errorf("reading %s output: %w", executable, err)
	}
	said, err := child.finish(ctx)
	if err != nil {
		if said != "" {
			return fmt.Errorf("%s exited unsuccessfully: %s: %w", executable, said, err)
		}
		return fmt.Errorf("%s exited unsuccessfully: %w", executable, err)
	}
	return nil
}

// NotStartedError is a process that never ran: its executable could not be
// found, or it could not be started. Nothing it was given reached it. Its
// message is the one the failure always had.
type NotStartedError struct {
	msg string
	err error
}

func (e *NotStartedError) Error() string { return e.msg }
func (e *NotStartedError) Unwrap() error { return e.err }
