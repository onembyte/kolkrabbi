package bus

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/protocol"
)

// The journal writes its own frames, checked once, and every one of them must be
// byte for byte what the protocol would have encoded: for every event there is,
// and for payloads whose bytes change on the way out.
func TestTheJournalHoldsExactlyWhatTheProtocolEncodes(t *testing.T) {
	t.Parallel()
	var events []Event
	for _, kind := range protocol.KnownEventTypes() {
		golden, err := os.ReadFile(filepath.Join("..", "..", "spec", "testdata", "events", string(kind)+".json"))
		if err != nil {
			t.Fatal(err)
		}
		envelope, err := protocol.Decode(golden)
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		events = append(events, Event{Turn: envelope.Turn, Type: envelope.Type, Data: envelope.Data})
	}
	for _, data := range []string{
		"  {\n  \"text\" : \"spread\\tout\"\n}  ",
		`{"text":"<b>&\u2028é` + "\u2028" + `","extra":[1.50,{"a":null}]}`,
		`{"text":"key sk-ant-api03-abcdefghijklmnopqrstuvwxyz0123456789 and <more>"}`,
	} {
		events = append(events, Event{Turn: testTurn, Type: protocol.EventMessageDelta, Data: json.RawMessage(data)})
	}
	events = append(events, Event{Turn: testTurn, Type: "future.event", Data: json.RawMessage(`{ "any": "<thing>" }`)})

	path := filepath.Join(t.TempDir(), "events.ndjson")
	b := mustBus(t, Options{SpillPath: path, SubscriberBuffer: len(events), Clock: func() time.Time {
		return time.Date(2026, 12, 22, 16, 0, 0, 123456789, time.FixedZone("here", -3*60*60))
	}})
	sub := mustSubscribe(t, b, 0)
	var want bytes.Buffer
	for _, event := range events {
		published, err := b.Publish(event)
		if err != nil {
			t.Fatalf("%s: %v", event.Type, err)
		}
		frame, err := protocol.EncodeNDJSON(published)
		if err != nil {
			t.Fatalf("%s: %v", event.Type, err)
		}
		want.Write(frame)
		if live, err := protocol.EncodeNDJSON(<-sub.Events()); err != nil || !bytes.Equal(live, frame) {
			t.Errorf("%s: a subscriber got %s, %v; Publish returned %s", event.Type, live, err, frame)
		}
	}
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want.Bytes()) {
		t.Errorf("the file holds\n%s\nthe protocol encodes\n%s", got, want.Bytes())
	}
}

// A bad event is refused for what is wrong with it, whatever else is wrong at the
// time. A caller told that the disk failed would not look for its own mistake.
func TestABadEventIsRefusedAsItself(t *testing.T) {
	t.Parallel()
	bad := []Event{
		{Turn: "not-a-turn", Type: protocol.EventMessageDelta, Data: json.RawMessage(`{"text":"x"}`)},
		{Turn: testTurn, Type: "Not A Type", Data: json.RawMessage(`{"text":"x"}`)},
		{Turn: testTurn, Type: protocol.EventMessageDelta, Data: json.RawMessage(`{"text":""}`)},
	}
	for name, spoil := range map[string]func(*Bus){
		"the disk failed": func(b *Bus) {
			b.spill.mu.Lock()
			defer b.spill.mu.Unlock()
			b.spill.err = errDiskGone
		},
		"no numbers left": func(b *Bus) { b.latest = math.MaxUint64 },
		"no clock":        func(b *Bus) { b.clock = func() time.Time { panic("the clock was read for a bad event") } },
	} {
		b := mustBus(t, Options{SpillPath: filepath.Join(t.TempDir(), "events.ndjson")})
		spoil(b)
		for _, event := range bad {
			_, err := b.Publish(event)
			if err == nil || errors.Is(err, errDiskGone) || errors.Is(err, ErrSequenceExhausted) {
				t.Errorf("%s: %+v refused with %v", name, event, err)
			}
		}
		_ = b.Close()
	}
}

var errDiskGone = errors.New("the disk is gone")

// A good event is refused when it could not be kept, or could not be read back,
// and the refusal changes nothing.
func TestAGoodEventIsRefusedWhenItCannotBeKept(t *testing.T) {
	t.Parallel()
	refuse := func(t *testing.T, b *Bus, event Event, want error) {
		t.Helper()
		before, kept := b.latest, len(b.retained)
		if _, err := b.Publish(event); !errors.Is(err, want) {
			t.Errorf("refused with %v, want %v", err, want)
		}
		if b.latest != before || len(b.retained) != kept {
			t.Errorf("the refusal moved the journal from %d to %d", before, b.latest)
		}
	}
	t.Run("the disk failed", func(t *testing.T) {
		b := mustBus(t, Options{SpillPath: filepath.Join(t.TempDir(), "events.ndjson")})
		b.spill.mu.Lock()
		b.spill.err = errDiskGone
		b.spill.mu.Unlock()
		refuse(t, b, delta("x"), errDiskGone)
		_ = b.Close()
	})
	t.Run("no numbers left", func(t *testing.T) {
		b := mustBus(t, Options{})
		b.latest = math.MaxUint64
		refuse(t, b, delta("x"), ErrSequenceExhausted)
	})
	t.Run("a frame no stream would carry", func(t *testing.T) {
		b := mustBus(t, Options{Clock: fixedClock()})
		empty, err := protocol.Encode(publishText(t, b, "x"))
		if err != nil {
			t.Fatal(err)
		}
		largest := protocol.MaxStreamFrameBytes - len(empty) + 1
		publishText(t, b, strings.Repeat("x", largest))
		refuse(t, b, delta(strings.Repeat("x", largest+1)), ErrEventTooLarge)
	})
}

// One token of an answer is one event. It is checked once, encoded once, and
// copied once for the caller; encoding it twice, the first time only to see
// whether it could be, was most of what a token cost. Not parallel, because the
// count is the whole process's.
func TestATokenIsCheckedAndEncodedOnce(t *testing.T) {
	b := mustBus(t, Options{Clock: fixedClock()})
	event := delta(" because")
	allocations := testing.AllocsPerRun(500, func() {
		if _, err := b.Publish(event); err != nil {
			t.Fatal(err)
		}
	})
	// It takes 13, or up to 17 under the race detector, which drops some of the
	// buffers encoding/json reuses. A second encode adds nine.
	if allocations > 18 {
		t.Errorf("%.0f allocations to publish one token", allocations)
	}
}
