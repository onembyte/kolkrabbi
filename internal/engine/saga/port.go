// Package saga works a long goal as a series of small chapters, each verified
// by the project's own checks and committed before the next one starts. SAGA.md
// is the record a later run resumes from.
//
// It drives the engine through three calls on engine.Agent (RunTurn,
// FastLaneChat, SessionCostUSD). The engine knows only that a saga posture
// exists.
package saga

// QualityGate describes one auto-detected verification command.
type QualityGate struct {
	Name    string // human label, e.g. "go test"
	Command string // shell command, e.g. "go vet ./... && go test ./..."
}

// QualityGateDetector discovers project quality gates from repo markers.
type QualityGateDetector interface {
	// Detect inspects repoDir for project files and returns the gates
	// that apply. The order is deterministic: Go, Node, Rust, Make.
	Detect(repoDir string) []QualityGate
}

// GateResult is the outcome of running one quality gate.
type GateResult struct {
	Gate   QualityGate
	Passed bool
	Output string // combined stdout+stderr, truncated to a reasonable cap
}

// QualityGateRunner executes a set of quality gates against the repo.
type QualityGateRunner interface {
	RunGates(repoDir string, gates []QualityGate) []GateResult
}

// GitCheckpointer creates atomic saga commits and rollbacks.
type GitCheckpointer interface {
	// MarkChapter records the tree before a chapter's worker runs. It fails when that
	// is not possible, and then the chapter does not begin.
	MarkChapter(repoDir string) (ChapterMark, error)

	// CommitChapter commits the chapter's changes: everything dirty when the
	// mark shows the tree was clean at chapter start, and otherwise only what
	// differs from the mark plus the saga artifact, so the user's pre-existing
	// uncommitted work stays theirs (V34.3e.2). HasChanges answers over the
	// same set. Returns the short commit hash, which is the chapter's own when that
	// has committed all of its work by itself. Without a mark it does nothing.
	CommitChapter(repoDir string, chapterNum int, summary string, mark *ChapterMark) (string, error)

	// HeadMoved reports that HEAD is not the commit the mark was taken on: the
	// chapter was committed and only its record was lost, or somebody has made
	// commits. A resume only rolls those back that the mark knows to be the attempt's.
	HeadMoved(repoDir string, mark *ChapterMark) (bool, error)

	// RollbackChapter puts the tree back to the mark, and the branch. It goes on after
	// what kolk may not change, and returns the names of that. Without a mark it does
	// nothing.
	RollbackChapter(repoDir string, mark *ChapterMark) (left []string, err error)

	// HasChanges reports whether the chapter has changed anything, committed or not.
	HasChanges(repoDir string, mark *ChapterMark) (bool, error)
}
