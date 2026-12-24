package saga

import (
	"context"
	"strings"
)

// CommandResult is the engine-facing result of a project command.
type CommandResult struct {
	Output   string
	ExitCode int
	Failure  string // how it ended, when that was not well
	// Said is what a person would have seen, also when Output is only the answer.
	Said string
}

func (r CommandResult) failed() bool { return r.Failure != "" || r.ExitCode != 0 }

// why is what a command that failed has said, the beginning of it, or else how it ended.
func (r CommandResult) why() string {
	said := strings.TrimSpace(r.Said)
	if said == "" {
		return r.Failure
	}
	const most = 600
	if len(said) > most {
		end := strings.LastIndexByte(said[:most], '\n')
		if end < 0 {
			end = most
		}
		said = strings.ToValidUTF8(said[:end], "") + "\n..."
	}
	return said
}

// CommandRunner is implemented by the platform shell adapter. Keeping this
// port small prevents saga orchestration from importing the platform layer.
type CommandRunner interface {
	// Run gives what a person would see: everything the command wrote, up to a limit.
	Run(ctx context.Context, command, dir string) (CommandResult, error)
	// Answer gives what the command wrote to its standard output, all of it and nothing
	// else. Use it for what is read here: git can complain before every answer, and a
	// list that is cut makes a file of the person look like the chapter's.
	Answer(ctx context.Context, command, dir string) (CommandResult, error)
}
