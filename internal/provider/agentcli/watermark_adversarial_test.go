package agentcli

import (
	"context"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// O4.3 — the adversarial matrix for the delta watermark, at the seam where its
// state lives: the real backend against the real turn state machine. Four
// cells the plan names — kill-mid-turn, handle expiry, kolk restart, /undo —
// plus the two the matrix owes V43 on its own: /new (the engine's
// ForgetConversation, the only retirement caller that can arrive after a turn
// the vendor closed, with the watermark armed) and the slice shapes that end
// at the watermark, which must never produce an empty send.
//
// Handle expiry is covered in watermark_test.go
// (TestAForgottenConversationResetsTheWatermark) — its expiring turn is itself
// a delta turn — and /undo below the watermark by
// TestAnUndoBelowTheWatermarkReplaysTheWholeTranscript. Nothing here repeats
// them; these are the cells that had no pin.
//
// The journal level. The proceed/refuse decision reads four facts from the
// backend — TurnNeverStarted, TurnClosed, ProviderHandleConfirmed,
// ResumesConversation — and O4.2 changed none of their setters (noteTurn is
// untouched) and no engine file at all, so the decision is byte-identical to
// the pre-watermark tree; the rounds 2–6 suites remain its guards. What the
// journal consumes from these states is pinned here at the source: the kill
// cell asserts the exact fact set rule 4 refuses on, and the restart cell the
// set rule 3 continues on.

// spawnRecorder notes the argv each process was started with, so a test can
// prove which conversation a spawn claimed: --resume names a known one,
// --session-id mints a fresh one.
type spawnRecorder struct {
	spawns [][]string
}

func (r *spawnRecorder) start(next func() lineProcess) func(context.Context, string, []string) (lineProcess, error) {
	return func(_ context.Context, _ string, args []string) (lineProcess, error) {
		r.spawns = append(r.spawns, args)
		return next(), nil
	}
}

// flagValue finds the value a slice carries after flag, for asserting which
// conversation a spawn opened.
func flagValue(args []string, flag string) (string, bool) {
	for i := 0; i < len(args)-1; i++ {
		if args[i] == flag {
			return args[i+1], true
		}
	}
	return "", false
}

// Kill-mid-turn, with the watermark armed: the delta turn's prompt was
// delivered, the vendor never closed it, and the process was killed — so the
// conversation is retired with its watermark, and the next turn opens a fresh
// one briefed with the whole transcript. The vendor facts at that moment are
// exactly the set the journal's rule 4 refuses on: the turn was delivered but
// not closed, and nothing about the retired conversation is confirmed.
func TestAKilledDeltaTurnRetiresTheConversationAndTheNextBriefsAFreshOneWhole(t *testing.T) {
	t.Parallel()
	recorder := &spawnRecorder{}
	// One process: it closes turn 1, then dies killed with turn 2's delta in
	// flight — an assistant frame, never a result.
	live := &recordingProcess{fakeLineProcess: fakeLineProcess{
		lines: append(
			claudeNamedTurnFrames("hello one", "h1"),
			[]byte(`{"type":"assistant","message":{"content":[{"type":"text","text":"part"}]}}`),
		),
		hardExit: true,
	}}
	fresh := &recordingProcess{fakeLineProcess: fakeLineProcess{lines: claudeNamedTurnFrames("three done", "h2")}}
	spawn := 0
	backend := watermarkBackend(recorder.start(func() lineProcess {
		spawn++
		if spawn == 1 {
			return live
		}
		return fresh
	}))

	first := []provider.Message{{Role: "user", Content: "one"}}
	if _, _, err := backend.StreamChat(context.Background(), "opus", first, nil, nil); err != nil {
		t.Fatal(err)
	}
	// Turn 2 ships only the delta — the premise of the cell: the kill caught a
	// turn the watermark had already slimmed.
	second := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "assistant", Content: "hello one"},
		{Role: "user", Content: "two"},
	}
	if _, _, err := backend.StreamChat(context.Background(), "opus", second, nil, nil); err == nil {
		t.Fatal("a killed turn must fail")
	}
	if got := queuedPrompt(t, live.queued[1]); got != "USER:\ntwo" {
		t.Fatalf("turn 2 prompt = %q, want the delta: the watermark must be armed when the kill lands", got)
	}
	// The journal's rule-4 input set, at the source: delivered but not closed,
	// and the retired conversation confirms nothing.
	if backend.TurnNeverStarted() {
		t.Fatal("the killed turn's prompt was delivered, so TurnNeverStarted must not claim otherwise")
	}
	if backend.TurnClosed() {
		t.Fatal("the vendor never closed the killed turn")
	}
	if backend.ProviderHandleConfirmed() {
		t.Fatal("a retired conversation must not report a confirmed handle")
	}
	if !backend.ProviderHandleRetired() {
		t.Fatal("the killed turn's conversation must be retired")
	}

	// The next turn briefs the fresh conversation with everything it missed.
	third := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "assistant", Content: "hello one"},
		{Role: "user", Content: "two"},
		{Role: "user", Content: "three"},
	}
	if _, _, err := backend.StreamChat(context.Background(), "opus", third, nil, nil); err != nil {
		t.Fatal(err)
	}
	if len(recorder.spawns) != 2 {
		t.Fatalf("%d spawns, want the killed one replaced", len(recorder.spawns))
	}
	if _, resumed := flagValue(recorder.spawns[1], "--resume"); resumed {
		t.Fatalf("turn 3 spawned %v, want a fresh --session-id conversation, not a resumed one", recorder.spawns[1])
	}
	minted, ok := flagValue(recorder.spawns[1], "--session-id")
	if !ok || minted == "" || minted == "h1" {
		t.Fatalf("turn 3 spawned %v, want a freshly minted --session-id handle", recorder.spawns[1])
	}
	want := "USER:\none\n\nASSISTANT:\nhello one\n\nUSER:\ntwo\n\nUSER:\nthree"
	if got := queuedPrompt(t, fresh.queued[0]); got != want {
		t.Fatalf("turn 3 prompt = %q, want the whole transcript: the fresh conversation has seen nothing", got)
	}
}

// Kolk restart: a fresh backend resumes the saved conversation — the vendor's
// own handle, --resume and all — but replays the whole transcript for its
// first turn, because no process in this kolk has seen the vendor confirm
// anything. The delta re-arms only after a turn the vendor closes naming the
// handle here. This is the journal's rule-3 set at the source: a closed turn on
// a confirmed conversation, which the journal continues, and the bytes are
// still today's whole-transcript replay until the watermark is earned again.
func TestARestartedBackendReplaysTheWholeConversationBeforeTheVendorReconfirmsIt(t *testing.T) {
	t.Parallel()
	backend, err := NewClaudeBackendFromHandleWithOptions("opus", "code", "high", "h1", true, ExecutionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	recorder := &spawnRecorder{}
	// The process answers both turns on the resumed conversation.
	process := &recordingProcess{fakeLineProcess: fakeLineProcess{
		lines: append(claudeNamedTurnFrames("re done", "h1"), claudeNamedTurnFrames("done", "h1")...),
	}}
	backend.start = recorder.start(func() lineProcess { return process })

	// The engine after a restart replays its whole persisted transcript with
	// the new turn appended.
	first := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "assistant", Content: "hello one"},
		{Role: "user", Content: "two"},
	}
	if _, _, err := backend.StreamChat(context.Background(), "opus", first, nil, nil); err != nil {
		t.Fatal(err)
	}
	resumed, ok := flagValue(recorder.spawns[0], "--resume")
	if !ok || resumed != "h1" {
		t.Fatalf("restart spawned %v, want --resume on the saved handle", recorder.spawns[0])
	}
	want := "USER:\none\n\nASSISTANT:\nhello one\n\nUSER:\ntwo"
	if got := queuedPrompt(t, process.queued[0]); got != want {
		t.Fatalf("first turn after restart = %q, want the whole transcript: no process in this kolk has seen the vendor confirm anything", got)
	}
	// The journal's rule-3 set: a closed turn on a confirmed conversation.
	if !backend.TurnClosed() || !backend.ProviderHandleConfirmed() {
		t.Fatal("a turn the vendor closed naming the handle must report closed and confirmed")
	}

	second := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "assistant", Content: "hello one"},
		{Role: "user", Content: "two"},
		{Role: "assistant", Content: "re done"},
		{Role: "user", Content: "three"},
	}
	if _, _, err := backend.StreamChat(context.Background(), "opus", second, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got := queuedPrompt(t, process.queued[1]); got != "USER:\nthree" {
		t.Fatalf("turn 2 prompt = %q, want the delta: the vendor re-confirmed and re-closed a turn in this process", got)
	}
}

// /new (the engine's ForgetConversation) is the one retirement that can arrive
// after a turn the vendor closed, with the watermark armed and turnClosed still
// true. The fresh conversation it mints must be briefed whole: a minted handle
// is not a confirmed one, and the watermark of the retired conversation
// describes a conversation kolk no longer drives.
func TestANewSessionBriefsTheFreshConversationWholeAfterAClosedTurn(t *testing.T) {
	t.Parallel()
	recorder := &spawnRecorder{}
	live := &recordingProcess{fakeLineProcess: fakeLineProcess{lines: claudeNamedTurnFrames("hello one", "h1")}}
	fresh := &recordingProcess{fakeLineProcess: fakeLineProcess{lines: claudeNamedTurnFrames("re done", "h2")}}
	spawn := 0
	backend := watermarkBackend(recorder.start(func() lineProcess {
		spawn++
		if spawn == 1 {
			return live
		}
		return fresh
	}))

	if _, _, err := backend.StreamChat(context.Background(), "opus", []provider.Message{{Role: "user", Content: "one"}}, nil, nil); err != nil {
		t.Fatal(err)
	}
	backend.ForgetConversation()

	second := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "assistant", Content: "hello one"},
		{Role: "user", Content: "two"},
	}
	if _, _, err := backend.StreamChat(context.Background(), "opus", second, nil, nil); err != nil {
		t.Fatal(err)
	}
	if len(recorder.spawns) != 2 {
		t.Fatalf("%d spawns, want the old session's process replaced", len(recorder.spawns))
	}
	minted, ok := flagValue(recorder.spawns[1], "--session-id")
	if !ok || minted == "" || minted == "h1" {
		t.Fatalf("turn 2 spawned %v, want a freshly minted --session-id handle", recorder.spawns[1])
	}
	want := "USER:\none\n\nASSISTANT:\nhello one\n\nUSER:\ntwo"
	if got := queuedPrompt(t, fresh.queued[0]); got != want {
		t.Fatalf("turn 2 prompt = %q, want the whole transcript: the fresh conversation has seen nothing, whatever the retired one held", got)
	}
}

// The slice shapes that end at the watermark must never produce an empty send:
// skip equal to the slice length keeps the full replay, so the vendor is never
// handed a prompt with nothing in it. The engine does not hand these shapes
// today — every turn carries a new user message — but the guard is what makes
// that true for whatever comes next, and an empty send fails the turn with
// "claude requires at least one non-empty message".
func TestSlicesThatEndAtTheWatermarkNeverProduceAnEmptySend(t *testing.T) {
	t.Parallel()
	// One armed watermark: two messages seen, one reply recorded. The process
	// answers the boundary turn too, so the slice is judged on what shipped,
	// not on a turn that failed.
	arm := func(t *testing.T) (*ClaudeBackend, *recordingProcess) {
		t.Helper()
		process := &recordingProcess{fakeLineProcess: fakeLineProcess{
			lines: append(claudeNamedTurnFrames("hello one", "h1"), claudeNamedTurnFrames("second", "h1")...),
		}}
		backend := watermarkBackend(func(context.Context, string, []string) (lineProcess, error) {
			return process, nil
		})
		first := []provider.Message{
			{Role: "user", Content: "one"},
			{Role: "assistant", Content: "prior"},
		}
		if _, _, err := backend.StreamChat(context.Background(), "opus", first, nil, nil); err != nil {
			t.Fatal(err)
		}
		return backend, process
	}

	// A slice that ends exactly at the watermark: nothing after what the vendor
	// holds, and no truncation of it either.
	at := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "assistant", Content: "prior"},
	}
	backend, process := arm(t)
	if _, _, err := backend.StreamChat(context.Background(), "opus", at, nil, nil); err != nil {
		t.Fatalf("a slice ending at the watermark must not fail: %v", err)
	}
	if got := queuedPrompt(t, process.queued[1]); got != "USER:\none\n\nASSISTANT:\nprior" {
		t.Fatalf("slice at the watermark sent %q, want the full replay, never an empty send", got)
	}

	// One message past the watermark: the vendor's own reply and nothing else.
	past := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "assistant", Content: "prior"},
		{Role: "assistant", Content: "hello one"},
	}
	backend, process = arm(t)
	if _, _, err := backend.StreamChat(context.Background(), "opus", past, nil, nil); err != nil {
		t.Fatalf("a slice one past the watermark must not fail: %v", err)
	}
	if got := queuedPrompt(t, process.queued[1]); !strings.Contains(got, "hello one") {
		t.Fatalf("slice one past the watermark sent %q, want the full replay — the vendor's reply is not a delta to swallow", got)
	}
}

// The skip is a positional content match, not a blind index: when the message
// at the watermark is not the vendor's own reply, it rides the delta instead
// of being swallowed. No engine path produces the shape today — the engine
// appends the vendor's reply exactly — but the match is the conservative half
// of the skip, and whatever produces a different message there must not lose it.
func TestAMessageThatIsNotTheVendorsReplyRidesTheDelta(t *testing.T) {
	t.Parallel()
	process := &recordingProcess{fakeLineProcess: fakeLineProcess{
		lines: append(claudeNamedTurnFrames("hello one", "h1"), claudeNamedTurnFrames("second", "h1")...),
	}}
	backend := watermarkBackend(func(context.Context, string, []string) (lineProcess, error) {
		return process, nil
	})
	if _, _, err := backend.StreamChat(context.Background(), "opus", []provider.Message{{Role: "user", Content: "one"}}, nil, nil); err != nil {
		t.Fatal(err)
	}
	// The assistant message at the watermark position is not the reply the
	// vendor produced, so it is sent, not skipped.
	next := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "assistant", Content: "different"},
	}
	if _, _, err := backend.StreamChat(context.Background(), "opus", next, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got := queuedPrompt(t, process.queued[1]); got != "ASSISTANT:\ndifferent" {
		t.Fatalf("turn 2 prompt = %q, want the delta carrying the non-reply message", got)
	}
}
