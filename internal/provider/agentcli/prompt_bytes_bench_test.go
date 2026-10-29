package agentcli

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// What O4 measures: the bytes a happy-path vendor-CLI turn ships before the
// model is asked, against the bytes the delta-watermark alternative would
// ship instead. The persistent Claude process is opened --resume on a
// conversation the vendor already holds (backend.go: resume := b.started ||
// b.resume), and still every turn serialises the whole transcript and writes
// it over the child's stdin (session.go TurnObserved: promptFromMessages over
// the full slice the engine passes, agent.go requestMessages =
// a.Sess.GetMessages()). Per turn that is O(N) in session length; over a
// session the stdin bytes are O(N²) — and for a metered gateway, O(N²)
// tokens read. The backend pays the same serialisation a second time per turn
// at backend.go:170 and discards it on the persistent path; that one costs
// CPU, not wire bytes, and is not the O4 trade.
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

// TestPromptBytesGrowQuadratically pins the law O4 exists to break: doubling
// a session more than doubles the stdin bytes it ships, while the delta
// alternative scales exactly linearly and is strictly cheaper. When the
// watermark lands, this pin stays the abnormal path's record.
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
