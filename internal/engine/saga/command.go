package saga

import "context"

// CommandResult is the engine-facing result of a project command.
type CommandResult struct {
	Output   string
	ExitCode int
	Failure  string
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
