package engine

import (
	"context"
	"github.com/onembyte/kolkrabbi/internal/continuity"
	"time"

	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// SessionPort is the session handle interface consumed by the engine.
type SessionPort interface {
	SessionID() string
	SessionTitle() string
	ModelName() string
	SetModelName(string)
	// SetEffort and SetConnector keep the session file describing the run it
	// actually is: the dial level, and the subscription connector answering
	// for it, when one does. A resumed run reads both back.
	SetEffort(string)
	SetConnector(string)
	SessionEffort() string
	ConnectorName() string
	// Route and SetRoute read and write the model and the connector it runs
	// through as one pair, so a reader never sees a new model beside the old
	// connector. Every switch of the backend writes both.
	Route() (model, connector string)
	SetRoute(model, connector string)
	// SetMode and SessionMode do the same for the mode, so a resumed run opens
	// in the mode it was left in. The engine writes it on every switch.
	SetMode(string)
	SessionMode() string
	// ProviderState carries the provider-side state worth resuming across
	// Kolkrabbi restarts — for Claude, the vendor conversation handle. Empty
	// means "start a fresh one".
	ProviderStateName() string
	SetProviderStateName(string)
	SetTitleFromInput(string)
	// TitleIsAuto reports whether the title is still Kolkrabbi's own guess, and
	// so may be improved. It is asked before the improvement is generated,
	// because generating one costs a model call.
	TitleIsAuto() bool
	// SetAutoTitle offers a better derived title, and reports whether it was
	// taken. It must never overwrite a title the user chose.
	SetAutoTitle(string) bool
	GetMessages() []provider.Message
	SetMessages([]provider.Message)
	AppendMessage(provider.Message)
	// ArchiveMessages durably retains a full conversation before compaction.
	// Implementations must support concurrent children and return an immutable reference.
	ArchiveMessages([]provider.Message) (string, error)
	Save() error
	// SaveRecovery writes the complete compressed exceptional boundary. A
	// caller must not claim a durable pause or admit later work unless it
	// returns nil.
	SaveRecovery(reason string) error
	// SaveInterim writes the transcript between two boundaries: same bytes,
	// same atomic rename, without the directory fsync a boundary earns. The
	// engine's interval save is its only caller (OPTIMIZATION_PLAN.md O3); an
	// implementation with nothing cheaper to offer may just call Save.
	SaveInterim() error
	// Paused is the limit the session is stopped on, or nil; SetPaused records or
	// clears it. Persisted with the session (plan 35 §2.2).
	Paused() *continuity.Pause
	SetPaused(*continuity.Pause)
	// RunState returns an owned snapshot of the latest accepted execution.
	// SetRunState replaces that execution or appends a new one; older runs are
	// retained for their child history. A save persists it with the pause.
	RunState() *continuity.Run
	SetRunState(*continuity.Run)
}

// Checkpointer is the pre-write snapshot port.
//
// A turn is bracketed: what changes between BeginTurn or ResumeTurn and EndTurn
// is its doing, and what changes outside is the person's. EndTurn is safe to call
// twice. RewindLastTurn returns what it put back; what has only the later changes of
// somebody else left in it; and why each other file the turn changed was left. With
// all it puts everything back, the person's own changes included.
//
// The turn of a rewind is the last one that changed a file. UndoLastTurn does that
// for the last turn of the conversation, which the caller then takes that turn out
// of. When Unfinished says
// so, an undo of all is about the files an earlier one left, and the conversation
// has nothing to lose.
type Checkpointer interface {
	BeginTurn(context.Context)
	ResumeTurn(context.Context)
	EndTurn(context.Context)
	// Notice is what the person has to know about how much of the project the
	// store can put back. It is empty when that is all of it.
	Notice() string
	// Record comes before a tool writes or deletes files, all of them in one go.
	Record(ctx context.Context, tool string, paths ...string) error
	RewindLastTurn(ctx context.Context, all bool) (restored, parted []string, kept map[string]string, err error)
	// NextRewind is how many turns of the conversation came after the one that
	// RewindLastTurn takes back, whether there is one, and whether files may stay
	// changed that the store knows nothing of.
	NextRewind(ctx context.Context, all bool) (after int, found, unseen bool)
	UndoLastTurn(ctx context.Context, all bool) (restored, parted []string, kept map[string]string, err error)
	Unfinished() bool
	// LastTurnTasks are the numbers of the subagents that worked in the turn that
	// UndoLastTurn takes back.
	LastTurnTasks() []int
	// SawAll says, before EndTurn, that nothing in the turn can have changed files but
	// what went through Record. LastTurnUnseen is set when the turn that UndoLastTurn
	// takes back may have, and there is no snapshot of it.
	SawAll()
	LastTurnUnseen() bool
	// BeginTask and EndTask bracket one writing subagent, so a task that makes
	// a mess can be taken back without touching the tasks around it (A33.8).
	// A store that cannot snapshot the whole tree returns -1 and does nothing,
	// which is why neither returns an error: this must never fail a run.
	BeginTask(ctx context.Context, title string) int
	EndTask(ctx context.Context, handle int)
}

// CallRecord is the un-marshaled usage record passed to Recorder.
type CallRecord struct {
	Session          string
	Turn             string
	Mode             string
	Effort           string
	Role             string
	Model            string
	PromptTokens     int
	CompletionTokens int
	// Cache tokens, when the provider reports them.
	CacheReadTokens     int
	CacheCreationTokens int
	Cost                float64
	Billing             string
	Ms                  int64
	ToolCalls           int
}

// Recorder is the accounting port.
//
// Implementations must be safe for concurrent use: an orchestrated run records
// from several subagents at once. The shipped store appends one line per call
// with a single O_APPEND write, which is atomic for a regular file and so is
// already safe across goroutines and across processes.
type Recorder interface {
	RecordCall(r CallRecord) error
	RecordRating(session, turn string, rating int) error
}

// Clock is a monotonic timestamp source.
type Clock func() time.Time

// Isolator gives a writing subagent a tree of its own (plan 36), so that
// writers run together instead of one at a time on the shared tree.
//
// Isolate makes a tree for one task, seeded with what the user has not
// committed, and returns where it is. Land brings what happened in that tree
// back into root, and refuses — with the file named — rather than forces a
// patch that does not fit. What it could not bring back it names, refused or
// not. Release removes the tree; it is called on every path out of a task,
// including a cancelled run, but not while a pause or a Landing says that the
// tree has to stay. When the task moved files into the tree from elsewhere that
// are not in root, they may be the only ones: the tree stays, and Release
// returns their names. It does not return a failure to clean up, because there
// is nothing a caller could do about one.
//
// An Isolator that cannot isolate a given root says so from Isolate, and the
// task runs in the shared tree as it always has. A nil Isolator is that
// answer for every task.
type Isolator interface {
	Isolate(ctx context.Context, root, name string) (dir string, err error)
	// Resume verifies that a saved directory is still this task's worktree
	// in this project. A missing or replaced tree must never fall back to root.
	Resume(ctx context.Context, root, name, dir string) error
	// Land gives keep the files of root that it is about to write or delete, and writes
	// nothing when keep fails.
	Land(ctx context.Context, root, dir string, keep func(files []string) error) (shell.Landing, error)
	Release(ctx context.Context, root, dir string) (stays []string)
}
