package bus

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"crypto/sha256"

	"github.com/onembyte/kolkrabbi/protocol"
)

// benchDeltaPayload is one streamed content delta of ~1 KB, the shape
// engine.RunTurn publishes once per token.
func benchDeltaPayload(tb testing.TB) json.RawMessage {
	tb.Helper()
	data, err := json.Marshal(struct {
		Text string `json:"text"`
	}{Text: strings.Repeat("x", 1024)})
	if err != nil {
		tb.Fatalf("marshal delta payload: %v", err)
	}
	return data
}

// BenchmarkPublish is the O0.1 baseline for OPTIMIZATION_PLAN.md O1: the cost
// of one Publish with and without a spill file, so the fsync-per-token claim
// has a number attached before anything moves.
//
// One iteration is one Publish, not a whole turn: O1's success criterion is
// "spill within 3x of memory", which is a per-publish ratio, and a fixed batch
// of 10,000 publishes per op would make the spill variant take about half a
// minute per iteration. Multiply ns/op by the token count for a turn. The
// spill-bytes/op metric is what the file grows by per event, which is the
// second half of the finding: nothing rotates it.
func BenchmarkPublish(b *testing.B) {
	payload := benchDeltaPayload(b)

	b.Run("memory", func(b *testing.B) {
		bus, err := New(testSession, Options{})
		if err != nil {
			b.Fatalf("New: %v", err)
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := bus.Publish(Event{Turn: testTurn, Type: protocol.EventMessageDelta, Data: payload}); err != nil {
				b.Fatalf("Publish: %v", err)
			}
		}
		b.StopTimer()
		b.ReportMetric(0, "spill-bytes/op")
	})

	b.Run("spill", func(b *testing.B) {
		spill := filepath.Join(b.TempDir(), "events.ndjson")
		bus, err := New(testSession, Options{SpillPath: spill})
		if err != nil {
			b.Fatalf("New: %v", err)
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := bus.Publish(Event{Turn: testTurn, Type: protocol.EventMessageDelta, Data: payload}); err != nil {
				b.Fatalf("Publish: %v", err)
			}
		}
		b.StopTimer()
		if err := bus.Close(); err != nil {
			b.Fatalf("Close: %v", err)
		}
		info, err := os.Stat(spill)
		if err != nil {
			b.Fatalf("stat spill: %v", err)
		}
		b.ReportMetric(float64(info.Size())/float64(b.N), "spill-bytes/op")
	})
}

// BenchmarkPublishToken is the event a streamed answer really makes, thousands of
// times a turn: a few letters. BenchmarkPublish keeps the 1 KiB it began with.
func BenchmarkPublishToken(b *testing.B) {
	bus, err := New(testSession, Options{})
	if err != nil {
		b.Fatalf("New: %v", err)
	}
	event := Event{Turn: testTurn, Type: protocol.EventMessageDelta, Data: json.RawMessage(`{"text":" because"}`)}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := bus.Publish(event); err != nil {
			b.Fatalf("Publish: %v", err)
		}
	}
}

// fillSpillToJustUnderItsCap publishes ~1 KiB deltas until the spill file sits
// just under its cap without triggering the retained-window rewrite, so the
// file a resume actually faces is the largest one the existing cap admits.
func fillSpillToJustUnderItsCap(tb testing.TB, spillPath string) (frames int, size int64) {
	tb.Helper()
	bus, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		tb.Fatalf("New: %v", err)
	}
	defer func() {
		if err := bus.Close(); err != nil {
			tb.Fatalf("Close: %v", err)
		}
	}()
	payload := benchDeltaPayload(tb)
	for {
		bus.mu.Lock()
		next := bus.spillBytes + int64(len(payload)) + 200
		bus.mu.Unlock()
		if next > bus.maxSpillBytes {
			break
		}
		if _, err := bus.Publish(Event{Turn: testTurn, Type: protocol.EventMessageDelta, Data: payload}); err != nil {
			tb.Fatalf("Publish: %v", err)
		}
		frames++
	}
	if err := bus.flushSpill(); err != nil {
		tb.Fatalf("flushSpill: %v", err)
	}
	info, err := os.Stat(spillPath)
	if err != nil {
		tb.Fatalf("stat spill: %v", err)
	}
	if frames == 0 {
		tb.Fatal("no frames published")
	}
	return frames, info.Size()
}

// BenchmarkSpillReopen is the O7 measurement: what a resume pays to open a
// spill file at the existing cap, before and after the tail scan. The fallback
// sub-benchmark is the old world — the index removed, so New decodes every
// frame from byte zero to rebuild latest, lastTime and the retained window
// (and rebuilds the index beside them). The open sub-benchmark is the shipped
// path: one digest pass over the whole file (the hash sub-benchmark) plus a
// decode of only the retained window (the tail sub-benchmark), which is what
// the validated frame index buys. The two reference sub-benchmarks stay as
// the design data points of docs/spill-index-design.md.
func BenchmarkSpillReopen(b *testing.B) {
	spill := filepath.Join(b.TempDir(), "events.ndjson")
	frames, size := fillSpillToJustUnderItsCap(b, spill)
	b.Logf("spill file at the cap: %d frames, %d bytes (%.1f MiB)", frames, size, float64(size)/(1<<20))
	b.ReportMetric(float64(size)/(1<<20), "file-MiB")
	b.ReportMetric(float64(frames), "frames-total")

	b.Run("open", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			bus, err := New(testSession, Options{SpillPath: spill, Clock: fixedClock()})
			if err != nil {
				b.Fatalf("New: %v", err)
			}
			if err := bus.Close(); err != nil {
				b.Fatalf("Close: %v", err)
			}
		}
	})

	b.Run("fallback", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			if err := os.Remove(spillIndexPath(spill)); err != nil && !os.IsNotExist(err) {
				b.Fatalf("remove index: %v", err)
			}
			b.StartTimer()
			bus, err := New(testSession, Options{SpillPath: spill, Clock: fixedClock()})
			if err != nil {
				b.Fatalf("New: %v", err)
			}
			if err := bus.Close(); err != nil {
				b.Fatalf("Close: %v", err)
			}
		}
	})

	b.Run("hash", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			f, err := os.Open(spill)
			if err != nil {
				b.Fatalf("Open: %v", err)
			}
			digest := sha256.New()
			if _, err := io.Copy(digest, f); err != nil {
				b.Fatalf("hash: %v", err)
			}
			_ = f.Close()
			if digest.Size() == 0 {
				b.Fatal("no digest")
			}
		}
	})

	b.Run("tail", func(b *testing.B) {
		window := int64(DefaultMaxBytes)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			f, err := os.Open(spill)
			if err != nil {
				b.Fatalf("Open: %v", err)
			}
			info, err := f.Stat()
			if err != nil {
				b.Fatalf("Stat: %v", err)
			}
			offset := info.Size() - window
			if offset < 0 {
				offset = 0
			}
			if _, err := f.Seek(offset, io.SeekStart); err != nil {
				b.Fatalf("Seek: %v", err)
			}
			decoded, err := decodeTailWindow(f)
			if err != nil {
				b.Fatalf("decodeTailWindow: %v", err)
			}
			_ = f.Close()
			if decoded == 0 {
				b.Fatal("the tail window decoded no frames")
			}
		}
	})
}

// decodeTailWindow decodes the frames that start after the reader's current
// position, dropping the partial first line a mid-frame seek lands on. It is
// the tail shape open jumps to through the index.
func decodeTailWindow(r io.Reader) (int, error) {
	buffered := bufio.NewReader(r)
	if _, err := buffered.ReadString('\n'); err != nil && err != io.EOF {
		return 0, err
	}
	decoded := 0
	err := protocol.DecodeStream(buffered, protocol.StreamNDJSON, func(protocol.Envelope) error {
		decoded++
		return nil
	})
	if err != nil && !errors.Is(err, io.EOF) {
		return 0, err
	}
	return decoded, nil
}

// BenchmarkPublishTurn is the same cost expressed the way a person feels it:
// one op is a 10,000-delta answer, which is what OPTIMIZATION_PLAN.md O1 means
// by "a 2,000-token answer spends seconds in fsync". Skipped by default under
// -short because the spill variant is tens of seconds per iteration.
func BenchmarkPublishTurn(b *testing.B) {
	const deltas = 10_000
	payload := benchDeltaPayload(b)

	for _, tc := range []struct{ name, spillDir string }{{name: "memory"}, {name: "spill", spillDir: b.TempDir()}} {
		b.Run(tc.name, func(b *testing.B) {
			if testing.Short() {
				b.Skip("a 10,000-publish turn against a spill file is tens of seconds")
			}
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				options := Options{}
				if tc.spillDir != "" {
					options.SpillPath = filepath.Join(tc.spillDir, fmt.Sprintf("turn-%d.ndjson", i))
				}
				bus, err := New(testSession, options)
				if err != nil {
					b.Fatalf("New: %v", err)
				}
				b.StartTimer()
				for d := 0; d < deltas; d++ {
					if _, err := bus.Publish(Event{Turn: testTurn, Type: protocol.EventMessageDelta, Data: payload}); err != nil {
						b.Fatalf("Publish: %v", err)
					}
				}
				b.StopTimer()
				if err := bus.Close(); err != nil {
					b.Fatalf("Close: %v", err)
				}
				b.StartTimer()
			}
		})
	}
}
