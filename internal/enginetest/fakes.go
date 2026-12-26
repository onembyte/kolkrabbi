package enginetest

import (
	"context"
	"fmt"
	"github.com/onembyte/kolkrabbi/internal/continuity"
	"sync"
	"time"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// FakeSession is an in-memory session.
type FakeSession struct {
	mu            sync.Mutex
	id            string
	model         string
	title         string
	autoTitled    bool
	effort        string
	mode          string
	connector     string
	providerState string
	messages      []provider.Message
	paused        *continuity.Pause
	run           *continuity.Run
	saves         int
	interimSaves  int
	recoverySaves int
	recoveryWhy   []string
	archives      [][]provider.Message
}

// NewFakeSession creates an in-memory session.
func NewFakeSession(id, model string) *FakeSession {
	return &FakeSession{
		id:    id,
		model: model,
	}
}

func (s *FakeSession) SessionID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.id
}

func (s *FakeSession) SessionTitle() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.title
}

func (s *FakeSession) ModelName() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.model
}

func (s *FakeSession) SetModelName(m string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.model = m
}

func (s *FakeSession) SessionEffort() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.effort
}

func (s *FakeSession) SetEffort(level string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.effort = level
}

func (s *FakeSession) SessionMode() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.mode
}

func (s *FakeSession) SetMode(mode string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mode = mode
}

func (s *FakeSession) ConnectorName() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.connector
}

func (s *FakeSession) Route() (string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.model, s.connector
}

func (s *FakeSession) SetRoute(model, connector string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.model, s.connector = model, connector
}

func (s *FakeSession) SetConnector(n string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.connector = n
}

func (s *FakeSession) ProviderStateName() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.providerState
}

func (s *FakeSession) SetProviderStateName(v string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.providerState = v
}

func (s *FakeSession) SetTitleFromInput(t string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.title = t
}

func (s *FakeSession) TitleIsAuto() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.autoTitled
}

func (s *FakeSession) SetAutoTitle(t string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.autoTitled || t == "" {
		return false
	}
	s.title, s.autoTitled = t, true
	return true
}

func (s *FakeSession) GetMessages() []provider.Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]provider.Message, len(s.messages))
	copy(out, s.messages)
	return out
}

func (s *FakeSession) SetMessages(msgs []provider.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messages = make([]provider.Message, len(msgs))
	copy(s.messages, msgs)
}

func (s *FakeSession) AppendMessage(m provider.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messages = append(s.messages, m)
}

func (s *FakeSession) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saves++
	return nil
}

func (s *FakeSession) SaveRecovery(reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recoverySaves++
	s.recoveryWhy = append(s.recoveryWhy, reason)
	return nil
}

func (s *FakeSession) ArchiveMessages(messages []provider.Message) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	copy := (continuity.Task{Messages: messages}).Clone().Messages
	s.archives = append(s.archives, copy)
	return fmt.Sprintf("memory:%s/%d", s.id, len(s.archives)), nil
}

// SaveInterim is the engine's between-boundaries save. In memory there is
// nothing cheaper to do than Save, so this counts separately and does the same
// thing: what the tests care about is how many writes a turn asked for and
// which kind, not what a filesystem would have done with them.
func (s *FakeSession) SaveInterim() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.interimSaves++
	return nil
}

// SaveCounts reports durable saves and interval saves separately, which is how
// OPTIMIZATION_PLAN.md O3's "at most ten writes per fifty-round turn" is
// measured.
func (s *FakeSession) SaveCounts() (durable, interim int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saves, s.interimSaves
}

// RecoverySaves reports the exceptional writes independently from ordinary
// transcript persistence.
func (s *FakeSession) RecoverySaves() (int, []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.recoverySaves, append([]string(nil), s.recoveryWhy...)
}

// FakeCheckpointer is an in-memory checkpointer.
type FakeCheckpointer struct {
	mu           sync.Mutex
	Turns        int
	Recorded     []string
	RewoundPaths []string
	// Tasks are the subagent titles bracketed by BeginTask, and Ended the
	// handles returned to EndTask.
	Tasks []string
	Ended []int
	// RecordErr is what Record answers.
	RecordErr error
	// Seen are the turns that SawAll was said of.
	Seen []int
}

func (c *FakeCheckpointer) BeginTurn(context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Turns++
}

// ResumeTurn and EndTurn do nothing: what they are for is the store's business.
func (c *FakeCheckpointer) ResumeTurn(context.Context) {}
func (c *FakeCheckpointer) EndTurn(context.Context)    {}

// Notice is empty: nothing is wrong with a store that keeps nothing.
func (c *FakeCheckpointer) Notice() string { return "" }

func (c *FakeCheckpointer) Record(_ context.Context, tool string, paths ...string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, path := range paths {
		c.Recorded = append(c.Recorded, tool+":"+path)
	}
	return c.RecordErr
}

// BeginTask records the titles bracketed, so a test can assert which subagents
// were given a snapshot without needing a git store.
func (c *FakeCheckpointer) BeginTask(_ context.Context, title string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Tasks = append(c.Tasks, title)
	return len(c.Tasks) - 1
}

func (c *FakeCheckpointer) EndTask(_ context.Context, handle int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Ended = append(c.Ended, handle)
}

func (c *FakeCheckpointer) RewindLastTurn(context.Context, bool) (restored, parted []string, kept map[string]string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.RewoundPaths, nil, nil, nil
}

func (c *FakeCheckpointer) NextRewind(context.Context, bool) (after int, found, unseen bool) {
	return 0, len(c.RewoundPaths) > 0, false
}

func (c *FakeCheckpointer) UndoLastTurn(ctx context.Context, all bool) (restored, parted []string, kept map[string]string, err error) {
	return c.RewindLastTurn(ctx, all)
}

func (c *FakeCheckpointer) Unfinished() bool { return false }

func (c *FakeCheckpointer) LastTurnTasks() []int { return nil }

// SawAll notes the turn that it is said of.
func (c *FakeCheckpointer) SawAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Seen = append(c.Seen, c.Turns)
}

func (c *FakeCheckpointer) LastTurnUnseen() bool { return false }

// FakeClock returns a deterministic clock advancing on each call.
func FakeClock(start time.Time, step time.Duration) func() time.Time {
	var mu sync.Mutex
	current := start
	return func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		t := current
		current = current.Add(step)
		return t
	}
}

// Paused and SetPaused mirror the session port for the continuity tests.
func (s *FakeSession) Paused() *continuity.Pause {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.paused == nil {
		return nil
	}
	copyOfPause := *s.paused
	return &copyOfPause
}

func (s *FakeSession) SetPaused(p *continuity.Pause) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p == nil {
		s.paused = nil
		return
	}
	copyOfPause := *p
	s.paused = &copyOfPause
}

func (s *FakeSession) RunState() *continuity.Run {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.run.Clone()
}

func (s *FakeSession) SetRunState(run *continuity.Run) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.run = run.Clone()
}
