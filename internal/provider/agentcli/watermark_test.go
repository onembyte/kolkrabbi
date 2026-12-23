package agentcli

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// O4's delta watermark, at the backend seam. The watermark is the
// transcript that the vendor's conversation provably holds through the
// last turn the vendor itself closed; a later turn whose predecessor closed
// cleanly ships only the messages after it. Every doubt path keeps today's
// bytes — the full replay — and the vendor's own reply, which the engine
// appends to the transcript after a closed turn, is skipped rather than
// echoed back to the vendor that wrote it.

// claudeNamedTurnFrames is claudeTurnFrames with the result frame naming the
// conversation, so the turn both closes (the vendor's own result) and
// confirms the handle.
func claudeNamedTurnFrames(text, handle string) [][]byte {
	return [][]byte{
		[]byte(`{"type":"assistant","message":{"model":"opus","content":[{"type":"text","text":"` + text + `"}]}}`),
		[]byte(`{"type":"result","result":"` + text + `","subtype":"success","session_id":"` + handle + `"}`),
	}
}

// claudeInitFrame names the conversation without closing the turn: a vendor
// that has confirmed its handle but has not finished the request.
func claudeInitFrame(handle string) []byte {
	return []byte(`{"type":"system","subtype":"init","model":"opus","session_id":"` + handle + `"}`)
}

// recordingProcess notes every line it is fed, so a test can see exactly what
// each turn shipped to the vendor.
type recordingProcess struct {
	fakeLineProcess
	queued []string
}

func (p *recordingProcess) Queue(line []byte) bool {
	p.queued = append(p.queued, string(line))
	return p.fakeLineProcess.Queue(line)
}

// queuedPrompt is the prompt one queued request carried.
func queuedPrompt(t *testing.T, line string) string {
	t.Helper()
	var input claudeInput
	if err := json.Unmarshal([]byte(line), &input); err != nil {
		t.Fatalf("queued line is not a claudeInput envelope: %v", err)
	}
	return input.Message.Content
}

func watermarkBackend(start func(context.Context, string, []string) (lineProcess, error)) *ClaudeBackend {
	return &ClaudeBackend{Model: "opus", Mode: "code", Effort: "high", start: start}
}

// The happy path: a turn that the vendor closed on a confirmed conversation
// advances the watermark, and the next turn ships only its own new messages.
func TestAVendorClosedConversationReceivesOnlyTheDelta(t *testing.T) {
	t.Parallel()
	process := &recordingProcess{fakeLineProcess: fakeLineProcess{
		lines: append(claudeNamedTurnFrames("hello one", "h1"), claudeNamedTurnFrames("two", "h1")...),
	}}
	backend := watermarkBackend(func(context.Context, string, []string) (lineProcess, error) {
		return process, nil
	})

	first := []provider.Message{{Role: "user", Content: "one"}}
	if _, _, err := backend.StreamChat(context.Background(), "opus", first, nil, nil); err != nil {
		t.Fatal(err)
	}
	// The engine appends the vendor's own reply, then the next user message.
	second := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "assistant", Content: "hello one"},
		{Role: "user", Content: "two"},
	}
	if _, _, err := backend.StreamChat(context.Background(), "opus", second, nil, nil); err != nil {
		t.Fatal(err)
	}

	if len(process.queued) != 2 {
		t.Fatalf("queued %d turns, want the two the session ran", len(process.queued))
	}
	if got := queuedPrompt(t, process.queued[0]); got != "USER:\none" {
		t.Fatalf("turn 1 prompt = %q, want its whole (one-message) transcript", got)
	}
	if got := queuedPrompt(t, process.queued[1]); got != "USER:\ntwo" {
		t.Fatalf("turn 2 prompt = %q, want only the delta: the vendor already holds the rest", got)
	}
}

// The watermark belongs to the conversation, not the process: the vendor's
// process can exit once its turn closed, and the next turn's respawn on the
// same confirmed handle still ships only the delta — the retry included.
func TestTheWatermarkSurvivesAProcessReplacement(t *testing.T) {
	t.Parallel()
	processes := []*recordingProcess{
		// Closes turn 1, then exits idle: the next turn's queue cannot reach it.
		{fakeLineProcess: fakeLineProcess{lines: claudeNamedTurnFrames("hello one", "h1"), exitWhenDrained: true}},
		{fakeLineProcess: fakeLineProcess{lines: claudeNamedTurnFrames("two", "h1")}},
	}
	spawns := 0
	backend := watermarkBackend(func(context.Context, string, []string) (lineProcess, error) {
		p := processes[spawns]
		spawns++
		return p, nil
	})

	first := []provider.Message{{Role: "user", Content: "one"}}
	if _, _, err := backend.StreamChat(context.Background(), "opus", first, nil, nil); err != nil {
		t.Fatal(err)
	}
	// Turn 2 finds the dead process — its prompt provably never arrived —
	// and the never-delivered retry runs on the respawned one.
	second := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "assistant", Content: "hello one"},
		{Role: "user", Content: "two"},
	}
	if _, _, err := backend.StreamChat(context.Background(), "opus", second, nil, nil); err != nil {
		t.Fatal(err)
	}

	if spawns != 2 {
		t.Fatalf("spawned %d processes, want the respawn for the never-delivered retry", spawns)
	}
	if got := queuedPrompt(t, processes[1].queued[0]); got != "USER:\ntwo" {
		t.Fatalf("turn 2 prompt = %q, want only the delta on the resumed conversation", got)
	}
}

// A turn the vendor did not close proves no boundary, so the watermark does
// not advance and the next turn ships exactly today's bytes: the whole
// transcript. Naming the conversation is not enough — the init frame confirms
// the handle while the request is still unfinished.
func TestAnUnclosedTurnKeepsTheFullReplay(t *testing.T) {
	t.Parallel()
	processes := []*recordingProcess{
		// Confirms the handle, answers, then dies before any result frame.
		{fakeLineProcess: fakeLineProcess{lines: [][]byte{
			claudeInitFrame("h1"),
			[]byte(`{"type":"assistant","message":{"content":[{"type":"text","text":"part"}]}}`),
		}}},
		{fakeLineProcess: fakeLineProcess{lines: claudeNamedTurnFrames("two", "h1")}},
	}
	spawns := 0
	backend := watermarkBackend(func(context.Context, string, []string) (lineProcess, error) {
		p := processes[spawns]
		spawns++
		return p, nil
	})

	first := []provider.Message{{Role: "user", Content: "one"}}
	if _, _, err := backend.StreamChat(context.Background(), "opus", first, nil, nil); err == nil {
		t.Fatal("a turn that died without a result frame must fail")
	}
	second := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "user", Content: "two"},
	}
	if _, _, err := backend.StreamChat(context.Background(), "opus", second, nil, nil); err != nil {
		t.Fatal(err)
	}

	if got := queuedPrompt(t, processes[1].queued[0]); got != "USER:\none\n\nUSER:\ntwo" {
		t.Fatalf("turn 2 prompt = %q, want the full replay: the previous turn closed nothing", got)
	}
}

// /undo rewinds kolk's transcript below the watermark. The watermark then
// describes a transcript that no longer exists; the next turn replays the
// whole rewound transcript at the proven-closed boundary, never a slice of
// it.
func TestAnUndoBelowTheWatermarkReplaysTheWholeTranscript(t *testing.T) {
	t.Parallel()
	process := &recordingProcess{fakeLineProcess: fakeLineProcess{
		lines: append(claudeNamedTurnFrames("hello one", "h1"), claudeNamedTurnFrames("rewound", "h1")...),
	}}
	backend := watermarkBackend(func(context.Context, string, []string) (lineProcess, error) {
		return process, nil
	})

	// Turn 1's request carries a prior exchange, so its watermark sits at 2.
	first := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "assistant", Content: "hello one"},
	}
	if _, _, err := backend.StreamChat(context.Background(), "opus", first, nil, nil); err != nil {
		t.Fatal(err)
	}
	// The undo left one message: shorter than the watermark.
	rewound := []provider.Message{{Role: "user", Content: "rewound"}}
	if _, _, err := backend.StreamChat(context.Background(), "opus", rewound, nil, nil); err != nil {
		t.Fatal(err)
	}

	if got := queuedPrompt(t, process.queued[1]); got != "USER:\nrewound" {
		t.Fatalf("turn 2 prompt = %q, want the whole rewound transcript", got)
	}
}

// A conversation the vendor forgot is retired with its watermark, so the
// fresh conversation that replaces it is briefed with the whole transcript —
// it has seen nothing.
func TestAForgottenConversationResetsTheWatermark(t *testing.T) {
	t.Parallel()
	closed := func(handle, reply string) *recordingProcess {
		return &recordingProcess{fakeLineProcess: fakeLineProcess{lines: claudeNamedTurnFrames(reply, handle)}}
	}
	// Turn 1's process exits idle after closing its turn; turn 2's
	// never-delivered retry lands on a respawn that takes nothing and exits,
	// so the resumed conversation never answered and the handle is retired.
	var spawned []*recordingProcess
	backend := watermarkBackend(func(context.Context, string, []string) (lineProcess, error) {
		n := len(spawned)
		var p *recordingProcess
		switch n {
		case 0:
			p = closed("h1", "hello one")
			p.exitWhenDrained = true
		case 1:
			// The retry's respawn: the vendor no longer knows h1.
			p = &recordingProcess{fakeLineProcess: fakeLineProcess{exitWhenDrained: true}}
		default:
			p = closed("h2", "three")
		}
		spawned = append(spawned, p)
		return p, nil
	})

	first := []provider.Message{{Role: "user", Content: "one"}}
	if _, _, err := backend.StreamChat(context.Background(), "opus", first, nil, nil); err != nil {
		t.Fatal(err)
	}
	second := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "assistant", Content: "hello one"},
		{Role: "user", Content: "two"},
	}
	if _, _, err := backend.StreamChat(context.Background(), "opus", second, nil, nil); err == nil {
		t.Fatal("a turn whose process took nothing and exited must fail")
	}
	third := []provider.Message{
		{Role: "user", Content: "one"},
		{Role: "assistant", Content: "hello one"},
		{Role: "user", Content: "three"},
	}
	if _, _, err := backend.StreamChat(context.Background(), "opus", third, nil, nil); err != nil {
		t.Fatal(err)
	}

	if len(spawned) != 3 {
		t.Fatalf("spawned %d processes, want 3 (turn 1, turn 2's never-delivered retry, turn 3)", len(spawned))
	}
	want := "USER:\none\n\nASSISTANT:\nhello one\n\nUSER:\nthree"
	if got := queuedPrompt(t, spawned[2].queued[0]); got != want {
		t.Fatalf("turn 3 prompt = %q, want the whole transcript on the fresh conversation", got)
	}
}

// What the vendor holds is told by what was sent, not by how much of it. After an
// undo the conversation can grow past its old length before the next turn, with what
// `/undo task` tells the model, and Claude would hear of neither.
func TestATranscriptThatIsNotTheOneTheVendorSawIsReplayedWhole(t *testing.T) {
	t.Parallel()
	say := func(role, content string) provider.Message { return provider.Message{Role: role, Content: content} }
	sent := []provider.Message{say("system", "you are kolk"), say("user", "one"), say("assistant", "uno"), say("user", "two")}
	const whole = "SYSTEM:\nyou are kolk\n\nUSER:\none\n\nASSISTANT:\nuno\n\n"
	for name, c := range map[string]struct {
		next []provider.Message
		want string
	}{
		"nothing was undone":       {append(sent[:4:4], say("assistant", "dos"), say("user", "three")), "USER:\nthree"},
		"another system prompt":    {append([]provider.Message{say("system", "plan")}, append(sent[1:4:4], say("assistant", "dos"), say("user", "three"))...), "USER:\nthree"},
		"undone, with a note":      {append(sent[:3:3], say("user", "note"), say("user", "three")), whole + "USER:\nnote\n\nUSER:\nthree"},
		"undone, with three notes": {append(sent[:3:3], say("user", "a"), say("user", "b"), say("user", "c"), say("user", "three")), whole + "USER:\na\n\nUSER:\nb\n\nUSER:\nc\n\nUSER:\nthree"},
		"said by somebody else":    {append(sent[:3:3], say("assistant", "two"), say("user", "three")), whole + "ASSISTANT:\ntwo\n\nUSER:\nthree"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			process := &recordingProcess{fakeLineProcess: fakeLineProcess{
				lines: append(claudeNamedTurnFrames("dos", "h1"), claudeNamedTurnFrames("tres", "h1")...),
			}}
			backend := watermarkBackend(func(context.Context, string, []string) (lineProcess, error) { return process, nil })
			mine := append([]provider.Message(nil), sent...)
			if _, _, err := backend.StreamChat(context.Background(), "opus", mine, nil, nil); err != nil {
				t.Fatal(err)
			}
			// The slice is the caller's, who may use it for the next conversation.
			copy(mine, c.next)
			if _, _, err := backend.StreamChat(context.Background(), "opus", c.next, nil, nil); err != nil {
				t.Fatal(err)
			}
			if got := queuedPrompt(t, process.queued[1]); got != c.want {
				t.Errorf("sent %q, want %q", got, c.want)
			}
		})
	}
}
