package agentcli

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// What O4 measured, and what the watermark changed. The persistent Claude
// process is opened --resume on a conversation the vendor already holds
// (backend.go: resume := b.started || b.resume), and before O4.2 every turn
// serialised the whole transcript the engine passes (agent.go
// requestMessages = a.Sess.GetMessages()) and wrote it over the child's
// stdin: O(N) per turn in session length, O(N²) bytes over a session — and
// for a metered gateway, O(N²) tokens read. The delta watermark (backend.go,
// the send slice) now ships only the messages after the proven boundary on
// the happy path — the delta-bytes/op line below. The resend numbers remain
// the honest cost of every fallback path: a fresh conversation, an /undo
// rewind, a restart that never learned the watermark. The backend also
// serialises the whole transcript a second time per turn at backend.go's
// promptFromMessages call and discards it on the persistent path; that one
// costs CPU, not wire bytes, and is not the O4 trade.
//
// The per-turn contribution sizes below are assumptions and the law does not
// depend on them — they only set where the curve sits. A vendor-CLI turn adds
// one user message and one assistant reply: the vendor owns the tool loop, so
// kolk's transcript gains no tool traffic from it.
const (
	benchUserBytes      = 200     // a typed prompt
	benchAssistantBytes = 3 << 10 // a code answer
)

func benchContent(size int) string {
	return strings.Repeat("x", size)
}

// scriptedRequest is the slice the engine hands the backend on the given
// turn: that turn's user message plus everything before it — one user message
// and one assistant reply per earlier turn.
func scriptedRequest(turn int) []provider.Message {
	messages := make([]provider.Message, 0, 2*turn-1)
	for k := 1; k <= turn; k++ {
		messages = append(messages, provider.Message{Role: "user", Content: benchContent(benchUserBytes)})
		if k < turn {
			messages = append(messages, provider.Message{Role: "assistant", Content: benchContent(benchAssistantBytes)})
		}
	}
	return messages
}

// wireBytes is what TurnObserved writes to the child's stdin for one turn:
// the serialised transcript wrapped in the claudeInput envelope.
func wireBytes(messages []provider.Message) int {
	prompt, err := promptFromMessages(messages)
	if err != nil {
		panic(err)
	}
	request, err := json.Marshal(claudeInput{Type: "user", Message: provider.Message{Role: "user", Content: prompt}})
	if err != nil {
		panic(err)
	}
	return len(request)
}

// sessionWireTotal sums the per-turn stdin bytes over a whole session: the
// O(N²) area. deltaWireTotal sums what the watermark would send instead —
// each turn's own user message on a conversation the vendor already holds —
// which is O(N).
func sessionWireTotal(turns int) int {
	total := 0
	for k := 1; k <= turns; k++ {
		total += wireBytes(scriptedRequest(k))
	}
	return total
}

func deltaWireTotal(turns int) int {
	total := 0
	for k := 1; k <= turns; k++ {
		total += wireBytes([]provider.Message{{Role: "user", Content: benchContent(benchUserBytes)}})
	}
	return total
}

// TestPromptBytesGrowQuadratically pins the law of the full replay — the
// fallback the watermark leaves behind: doubling a session more than doubles
// the stdin bytes it ships, while the delta alternative scales exactly
// linearly and is strictly cheaper. promptFromMessages keeps this law for
// every transcript it is handed; the watermark decides which slices it sees.
func TestPromptBytesGrowQuadratically(t *testing.T) {
	t.Parallel()
	small, large := sessionWireTotal(12), sessionWireTotal(24)
	if large <= 2*small {
		t.Fatalf("wire bytes over 24 turns = %d, want more than twice the 12-turn total %d: the resend is not superlinear", large, small)
	}
	deltaSmall, deltaLarge := deltaWireTotal(12), deltaWireTotal(24)
	if deltaLarge != 2*deltaSmall {
		t.Fatalf("delta bytes over 24 turns = %d, want exactly twice the 12-turn total %d", deltaLarge, deltaSmall)
	}
	if large <= deltaLarge {
		t.Fatalf("full resend over 24 turns = %d bytes, delta alternative = %d bytes: no saving to design for", large, deltaLarge)
	}
}

// BenchmarkPromptBytesPerTurn reports, per session length, what the turn
// ships and what the watermark would ship instead. The loop measures the
// serialisation itself (the CPU every turn pays before the wire); the byte
// metrics are the O4 decision's data.
func BenchmarkPromptBytesPerTurn(b *testing.B) {
	for _, turns := range []int{10, 30, 60, 120} {
		b.Run(fmt.Sprintf("turns=%d", turns), func(b *testing.B) {
			messages := scriptedRequest(turns)
			b.ReportAllocs()
			for b.Loop() {
				prompt, err := promptFromMessages(messages)
				if err != nil {
					b.Fatal(err)
				}
				if _, err := json.Marshal(claudeInput{Type: "user", Message: provider.Message{Role: "user", Content: prompt}}); err != nil {
					b.Fatal(err)
				}
			}
			delta := messages[len(messages)-1:]
			b.ReportMetric(float64(wireBytes(messages)), "resend-bytes/op")
			b.ReportMetric(float64(wireBytes(delta)), "delta-bytes/op")
			b.ReportMetric(float64(sessionWireTotal(turns))/1024, "session-resend-KiB/op")
			b.ReportMetric(float64(deltaWireTotal(turns))/1024, "session-delta-KiB/op")
		})
	}
}

// endlessTurnProcess answers every turn with the same vendor-closed pair, so
// a benchmark can drive one long-lived session without bound.
type endlessTurnProcess struct {
	assistant, result []byte
	first             bool
	lastSend          int
}

func (p *endlessTurnProcess) HardExit() bool { return false }

func (p *endlessTurnProcess) Send(line []byte) error {
	p.Queue(line)
	return nil
}

func (p *endlessTurnProcess) Queue(line []byte) bool {
	p.lastSend = len(line)
	return true
}

func (p *endlessTurnProcess) Next(context.Context) ([]byte, error) {
	p.first = !p.first
	if p.first {
		return p.assistant, nil
	}
	return p.result, nil
}

func (p *endlessTurnProcess) Close() error { return nil }

// BenchmarkHappyPathDeltaTurn is O4.2's success criterion, measured: one
// long-lived session driven to three lengths, then one more delta turn per
// iteration. The wire metric is the bytes the last turn shipped — flat in
// session length, where the full-replay law above grows linearly. ns/op
// still grows with length: the promptFromMessages call at the top of
// StreamChatObserved serialises the whole transcript for the one-shot path
// on every turn and discards it on the persistent one — CPU, not wire
// bytes, and not the O4 trade. Iterations are capped because each grows the
// transcript, and that discarded serialisation is O(N) per iteration.
func BenchmarkHappyPathDeltaTurn(b *testing.B) {
	reply := benchContent(benchAssistantBytes)
	ask := benchContent(benchUserBytes)
	assistant := []byte(`{"type":"assistant","message":{"content":[{"type":"text","text":"` + reply + `"}]}}`)
	result := []byte(`{"type":"result","result":"` + reply + `","subtype":"success","session_id":"h1"}`)
	for _, turns := range []int{10, 30, 60} {
		b.Run(fmt.Sprintf("turns=%d", turns), func(b *testing.B) {
			process := &endlessTurnProcess{assistant: assistant, result: result}
			backend := &ClaudeBackend{Model: "opus", Mode: "code", Effort: "high",
				start: func(context.Context, string, []string) (lineProcess, error) {
					return process, nil
				}}
			messages := []provider.Message{{Role: "user", Content: ask}}
			for range turns - 1 {
				if _, _, err := backend.StreamChat(context.Background(), "opus", messages, nil, nil); err != nil {
					b.Fatal(err)
				}
				messages = append(messages,
					provider.Message{Role: "assistant", Content: reply},
					provider.Message{Role: "user", Content: ask},
				)
			}
			b.ResetTimer()
			for i := 0; b.Loop(); i++ {
				if i >= 200 {
					break
				}
				if _, _, err := backend.StreamChat(context.Background(), "opus", messages, nil, nil); err != nil {
					b.Fatal(err)
				}
				messages = append(messages,
					provider.Message{Role: "assistant", Content: reply},
					provider.Message{Role: "user", Content: ask},
				)
			}
			b.ReportMetric(float64(process.lastSend), "wire-bytes/op")
		})
	}
}
