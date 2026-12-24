package cli

import (
	"bytes"
	"context"

	"github.com/onembyte/kolkrabbi/internal/engine/saga"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

type sagaCommandRunner struct{ shell shell.Shell }

func (r sagaCommandRunner) Run(ctx context.Context, command, dir string) (saga.CommandResult, error) {
	result, err := r.shell.Run(ctx, shell.Cmd{Command: command, Dir: dir})
	return ranAs(result, result.Output), err
}

func (r sagaCommandRunner) Answer(ctx context.Context, command, dir string) (saga.CommandResult, error) {
	var out bytes.Buffer
	result, err := r.shell.Run(ctx, shell.Cmd{Command: command, Dir: dir, Stdout: &out})
	return ranAs(result, out.String()), err
}

func ranAs(result shell.Result, output string) saga.CommandResult {
	return saga.CommandResult{Output: output, ExitCode: result.ExitCode, Failure: result.Failure, Said: result.Output}
}
