package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/selfupdate"
	"github.com/onembyte/kolkrabbi/internal/session"
)

func (a *app) runUpdate(ctx context.Context, args []string) error {
	if len(args) != 0 {
		return usagef("usage: kolk update")
	}
	return a.applyUpdate(ctx, false)
}

func (a *app) applyUpdate(ctx context.Context, inSession bool) error {
	if a.update == nil {
		return fmt.Errorf("updater is not configured")
	}
	current := "unknown"
	if a.currentVersion != nil {
		current = a.currentVersion()
	}
	fmt.Fprintf(a.stdout, "Current version: %s\n", current)
	fmt.Fprintln(a.stdout, "Checking for updates to latest version...")
	result, err := a.update(ctx)
	if err != nil {
		return err
	}
	a.printUpdateResult(result, inSession)
	if inSession && result.Updated {
		a.armRestart(result.Latest)
	}
	return nil
}

// armRestart records that the session should hand over to the new binary, when
// the user has asked for that. It only records: the exec happens after the
// screen is down.
func (a *app) armRestart(version string) {
	d, err := a.resolve()
	if err != nil {
		return
	}
	cfg, err := config.Load(d.ConfigFile())
	if err != nil || cfg.AutoRestartAfterUpdate == nil || !*cfg.AutoRestartAfterUpdate {
		return
	}
	a.restartInto = version
	fmt.Fprintf(a.stdout, "Restarting into %s — this session continues.\n", version)
}

// restartArgs rebuilds the command line that puts the user back where they
// were: the same session, mode, effort and permission tier. The conversation
// itself is on disk already — sessions save after every step — so resuming by
// id restores the history without kolk having to carry it across the exec.
//
// A session with no step yet was never saved, and there is no file to resume:
// naming it would send the new binary to "cannot load session". That restart
// starts fresh instead and carries the chosen model, which is the only thing
// such a session held. onDisk answers whether the id has a file.
func restartArgs(ag *engine.Agent, onDisk func(id string) bool) []string {
	args := []string{}
	if ag == nil {
		return args
	}
	if ag.Sess != nil {
		switch id := ag.Sess.SessionID(); {
		case id != "" && onDisk != nil && onDisk(id):
			args = append(args, "--session", id)
		case ag.Sess.ModelName() != "":
			args = append(args, "--model", ag.Sess.ModelName())
		}
	}
	if ag.Mode != "" {
		args = append(args, "--mode", ag.Mode)
	}
	if ag.Effort != "" {
		args = append(args, "--effort", ag.Effort)
	}
	if ag.Permission != "" {
		args = append(args, "--permission", string(ag.Permission))
	}
	return args
}

// finishSession runs whatever the session asked for once the screen is down
// and the terminal is nobody else's: a provider login, a restart into a new
// version, or a login followed by coming straight back to the same session.
//
// Everything here needs an unshared terminal, which is exactly what a live
// session cannot offer, and is why these are deferred rather than done in the
// slash handler that requested them.
func (a *app) finishSession(ctx context.Context, ag *engine.Agent) {
	if a.pendingLogin != nil {
		selected := *a.pendingLogin
		a.pendingLogin = nil
		if d, err := a.resolve(); err == nil {
			if err := a.runConnectorLoginWith(ctx, d.ConnectorsFile(), selected, a.terminalHandover()); err != nil {
				fmt.Fprintf(a.stderr, "%s login did not complete: %v\n", selected.Connector, err)
			}
		}
		// Back to where they were, with the connector now recorded — the point
		// of signing in mid-session is not having to start the session again.
		if a.restartInto == "" {
			a.restartInto = "this session"
		}
	}
	a.performRestart(ag)
}

// performRestart replaces this process with the updated binary. It runs only
// after the terminal has been restored, and any failure is reported rather
// than swallowed: a restart that silently did not happen would leave the user
// on the old version believing they were on the new one.
func (a *app) performRestart(ag *engine.Agent) {
	if a.restartInto == "" || a.replaceSelf == nil || a.executablePath == nil {
		return
	}
	path, err := a.executablePath()
	if err != nil {
		fmt.Fprintf(a.stderr, "could not restart into %s: %v\nRun kolk again to use it.\n", a.restartInto, err)
		return
	}
	// exec replaces this process, so nothing the run defers happens after it.
	// A runtime this session started, and any host server or vendor process
	// behind the backends, would run on with no owner. Release them first.
	backendErr, runtimeErr := a.releaseRun(ag)
	for _, closeErr := range []error{backendErr, runtimeErr} {
		if closeErr != nil {
			fmt.Fprintf(a.stderr, "warning: %v\n", closeErr)
		}
	}
	if err := a.replaceSelf(path, restartArgs(ag, a.sessionOnDisk), os.Environ()); err != nil {
		fmt.Fprintf(a.stderr, "could not restart into %s: %v\nRun kolk again to use it.\n", a.restartInto, err)
	}
}

// releaseRun frees what a run holds, once: at the end of run, or before a
// restart replaces the process. It returns the backend's and the local
// runtime's close errors for the caller to report.
func (a *app) releaseRun(ag *engine.Agent) (backendErr, runtimeErr error) {
	if a.runReleased {
		return nil, nil
	}
	a.runReleased = true
	// Every goroutine this run started is joined before it returns; a
	// background refresh is cancelled rather than waited for.
	a.joinBackground()
	// Named last, after everything else has had its say, so the line a
	// person needs to attach to a bug report is the final thing on screen.
	if path := a.debugLog.Path(); path != "" {
		_ = a.debugLog.Close()
		fmt.Fprintf(a.stderr, "debug log: %s\n", path)
	}
	// Released before the backend so a crash in Close still frees the
	// session for the next process.
	if a.sessionHold != nil {
		_ = a.sessionHold.Close()
		a.sessionHold = nil
	}
	backendErr = ag.Close()
	// Ollama may have appeared after startup, when there was no local route
	// to close. The session still owns a runtime started by a pull. Close is
	// idempotent when the route already released it.
	if a.localRuntime != nil {
		runtimeErr = a.localRuntime.Close()
	}
	return backendErr, runtimeErr
}

func (a *app) printUpdateResult(result selfupdate.Result, inSession bool) {
	if result.Updated {
		fmt.Fprintf(a.stdout, "Kolk updated successfully (%s → %s)\nInstalled to: %s\n", result.Current, result.Latest, result.Path)
		if inSession {
			fmt.Fprintf(a.stdout, "Restart kolk to use %s\n", result.Latest)
		}
	} else if result.Current == result.Latest {
		fmt.Fprintf(a.stdout, "Kolk is up to date (%s)\n", result.Current)
	} else {
		fmt.Fprintf(a.stdout, "Kolk is newer than the latest release (current %s; latest %s)\n", result.Current, result.Latest)
	}
	if result.Warning != "" {
		fmt.Fprintf(a.stderr, "warning: %s\n", result.Warning)
	}
}

// sessionOnDisk reports whether a session id has a file to resume from. It
// loads rather than stats so that a file which exists but cannot be read is
// treated the same way: the restart must not name it.
func (a *app) sessionOnDisk(id string) bool {
	d, err := a.resolve()
	if err != nil {
		return false
	}
	_, err = session.Load(d.Sessions(), id)
	return err == nil
}
