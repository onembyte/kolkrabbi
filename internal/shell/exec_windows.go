//go:build windows

package shell

import (
	"context"
	"os"
	"os/exec"
	"sync"
)

// Windows is advisory until migration step 13. This is a real implementation
// rather than a stub, because the choice of interpreter changes what commands
// a model may safely emit — which is a product decision, not a porting detail.

// interpreter is resolved once. PowerShell is preferred because its command
// syntax is closer to what a model trained on Unix shells will produce, and
// because cmd.exe's quoting rules cannot express a command containing both
// kinds of quote at all.
var interpreter = sync.OnceValue(func() [2]string {
	// pwsh is PowerShell 7+: cross-platform, and present on developer machines.
	if p, err := exec.LookPath("pwsh"); err == nil {
		return [2]string{p, "pwsh"}
	}
	// powershell.exe is Windows PowerShell 5.1, shipped with every Windows.
	if p, err := exec.LookPath("powershell"); err == nil {
		return [2]string{p, "powershell"}
	}
	// cmd.exe always exists. It is the floor, not a choice.
	return [2]string{os.Getenv("ComSpec"), "cmd"}
})

func interpreterName() string { return interpreter()[1] }

func command(ctx context.Context, c Cmd, wrap *sandboxWrap) (*exec.Cmd, error) {
	if wrap != nil {
		// Unreachable while the probe refuses here; said out loud anyway.
		return nil, ErrSandboxUnsupported
	}
	path, kind := interpreter()[0], interpreter()[1]

	var cmd *exec.Cmd
	if kind == "cmd" {
		if path == "" {
			path = "cmd.exe"
		}
		cmd = exec.CommandContext(ctx, path, "/c", c.Command)
	} else {
		// -NoProfile: a developer's PowerShell profile can print banners, set
		// aliases, or take a second to load, and none of that belongs in the
		// output an agent reads back as a tool result.
		// -NonInteractive: a prompt an agent cannot answer must fail, not hang.
		cmd = exec.CommandContext(ctx, path, "-NoProfile", "-NonInteractive", "-Command", c.Command)
	}

	cmd.Dir = c.Dir
	cmd.Stdin = c.Stdin
	cmd.Env = inheritedEnv(c.Dir, c.Env)

	// Process-group teardown on Windows needs a job object, which is step 13
	// work. Until then a cancelled command kills the interpreter but may leave
	// a grandchild running — which is honest, and recorded here rather than
	// silently pretended away.
	return cmd, nil
}

// stopsAsAGroup does nothing here: a cancel ends the one process that kolk started.
func stopsAsAGroup(*exec.Cmd) {}

// groupChild is deliberately a no-op here, for exactly the reason command()
// gives above: grouping on Windows needs a job object, and step 13 owns that.
// A persistent provider child therefore leaks its own grandchildren on a
// cancelled session. That is worse than the Unix behaviour and is written down
// rather than papered over, so the port has a defect to fix rather than a
// silence to discover.
func groupChild(*exec.Cmd, <-chan struct{}) {}

// exitedHard is always false here. There is no signal ladder on Windows —
// groupChild is a documented no-op pending A13's job objects — so nothing this
// package does can leave a vendor turn unfinished the way §2.5 describes.
// Saying "no" is honest rather than conservative: with no ladder there is no
// hard exit of ours to report.
func exitedHard(error) bool { return false }

// groupAlive is always false here: a child has no group before A13's job objects,
// so nothing it started can be told from anything else.
func groupAlive(*exec.Cmd) bool { return false }

// killChild terminates the child alone. Everything it started survives, per the
// note above.
func killChild(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	return cmd.Process.Kill()
}
