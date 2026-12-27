package local

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

const loadsModel = "waiting for Ollama to load the model"

// loader is an Ollama that has to load its model before it can answer. What it says of that is as
// its source has it: /api/ps does not name the model at first, and since 0.33 it does not answer
// while the model is loading.
type loader struct {
	*httptest.Server
	holds         bool          // /api/ps does not answer before the model is loaded
	fails         bool          // /api/ps answers with an error
	remote        bool          // the model is in the cloud
	unknown       bool          // /api/show does not know it
	name          string        // how /api/ps names it
	answer        string        // the stream, or empty for an error
	loaded, speak chan struct{} // closed when the model is loaded, and when it answers
	asked, left   atomic.Int32  // questions to /api/ps, and those that nobody waits for any more
	shown         atomic.Int32  // questions to /api/show
	once, twice   sync.Once
}

const (
	saysHello = "data: {\"choices\":[{\"delta\":{\"content\":\"hel\"}}]}\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"lo\"}}]}\n\ndata: [DONE]\n\n"
	callsTool = "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"c1\",\"function\":{\"name\":\"ls\",\"arguments\":\"{}\"}}]}}]}\n\ndata: [DONE]\n\n"
)

func newLoader(t *testing.T) *loader {
	t.Helper()
	l := &loader{name: "qwen3:4b", answer: saysHello, loaded: make(chan struct{}), speak: make(chan struct{})}
	l.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/show":
			l.shown.Add(1)
			if l.unknown {
				http.NotFound(w, r)
			} else if l.remote {
				_, _ = io.WriteString(w, `{"remote_host":"https://ollama.com:443"}`)
			} else {
				_, _ = io.WriteString(w, `{}`)
			}
		case "/api/ps":
			l.asked.Add(1)
			if l.fails {
				http.Error(w, "no", http.StatusInternalServerError)
				return
			}
			if l.holds {
				select {
				case <-l.loaded:
				case <-r.Context().Done():
					l.left.Add(1)
					return
				}
			}
			select {
			case <-l.loaded:
				_, _ = io.WriteString(w, `{"models":[{"name":"other:7b","model":"other:7b"},{"name":"`+l.name+`","model":"`+l.name+`","context_length":8192}]}`)
			default:
				_, _ = io.WriteString(w, `{"models":[{"name":"other:7b","model":"other:7b"}]}`)
			}
		case "/v1/chat/completions":
			_, _ = io.Copy(io.Discard, r.Body)
			select {
			case <-l.speak:
			case <-r.Context().Done():
				return
			}
			if l.answer == "" {
				http.Error(w, `{"error":{"message":"llama runner process has terminated"}}`, http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, l.answer)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(func() { l.load(); l.reply(); l.Close() })
	return l
}

func (l *loader) load()  { l.once.Do(func() { close(l.loaded) }) }
func (l *loader) reply() { l.twice.Do(func() { close(l.speak) }) }

func (l *loader) route(grace time.Duration) *hostBackend {
	b := NewHostBackend(addrOf(l.Server))
	b.grace, b.silence = grace, time.Hour
	if l.holds {
		b.silence = grace
	}
	return b
}

func (l *loader) askedAgain(t *testing.T, n int32) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); l.asked.Load() < n; time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("asked %d times, want %d", l.asked.Load(), n)
		}
	}
}

func asks(ctx context.Context, b provider.ObservedChatBackend, model string) *waiter {
	a := &waiter{said: make(chan provider.ProgressEvent, 100), over: make(chan error, 1)}
	go func() {
		msg, _, err := b.StreamChatObserved(ctx, model, nil, nil,
			func(string) { a.said <- provider.ProgressEvent{Kind: provider.ProgressMessage} },
			func(event provider.ProgressEvent) { a.said <- event })
		a.text = msg.Content
		a.over <- err
	}()
	return a
}

// rest is what was said until the message was answered, and how that ended.
func (a *waiter) rest(t *testing.T) (said []string, err error) {
	t.Helper()
	select {
	case err = <-a.over:
	case <-time.After(10 * time.Second):
		t.Fatal("no answer")
	}
	for len(a.said) > 0 {
		event := <-a.said
		said = append(said, string(event.Kind)+":"+event.Detail)
	}
	return said, err
}

var (
	waits   = string(provider.ProgressWaiting) + ":" + loadsModel
	isOver  = string(provider.ProgressWaiting) + ":"
	speaks  = string(provider.ProgressMessage) + ":"
	answers = []string{speaks, speaks}
)

// While Ollama loads the model a message says so. When the model is loaded it does not say so any
// more, also before the first word: from then on the model is thinking.
func TestAMessageSaysThatOllamaLoadsTheModel(t *testing.T) {
	t.Parallel()
	for name, holds := range map[string]bool{"the model is not named yet": false, "0.33 does not answer meanwhile": true} {
		for _, asked := range []string{"qwen3:4b", "Qwen3:4B"} {
			t.Run(name+" "+asked, func(t *testing.T) {
				t.Parallel()
				l := newLoader(t)
				l.holds = holds
				a := asks(context.Background(), l.route(10*time.Millisecond), asked)
				if got := a.next(t); got != (provider.ProgressEvent{Kind: provider.ProgressWaiting, Detail: loadsModel}) {
					t.Fatalf("said %+v", got)
				}
				if !holds {
					l.askedAgain(t, 4) // it is said once, however often it is asked
				}
				l.load()
				if got := a.next(t); got != (provider.ProgressEvent{Kind: provider.ProgressWaiting}) {
					t.Fatalf("when it is loaded: %+v", got)
				}
				asked := l.asked.Load()
				l.reply()
				said, err := a.rest(t)
				if err != nil || a.text != "hello" || !slices.Equal(said, answers) {
					t.Errorf("answered %q, %v, and said %q", a.text, err, said)
				}
				if holds && asked != 1 {
					t.Errorf("asked %d times for one answer", asked)
				}
			})
		}
	}
}

// Whatever is not known to be loading is not said to be: a model that is there and thinks for long,
// one in the cloud, which Ollama never names, and a server that does not say.
func TestOnlyAModelThatLoadsIsSaidToLoad(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		is    func(*loader)
		asked int32
	}{
		"it is loaded":            {func(l *loader) { l.load() }, 1},
		"it is in the cloud":      {func(l *loader) { l.remote = true }, 0},
		"the server knows it not": {func(l *loader) { l.unknown = true }, 0},
		"the server does not say": {func(l *loader) { l.fails = true }, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			l := newLoader(t)
			tc.is(l)
			a := asks(context.Background(), l.route(5*time.Millisecond), "qwen3:4b")
			l.askedAgain(t, tc.asked)
			time.Sleep(60 * time.Millisecond) // long enough to ask some times more
			if asked := l.asked.Load(); asked != tc.asked {
				t.Errorf("asked %d times, want %d", asked, tc.asked)
			}
			l.reply()
			if said, err := a.rest(t); err != nil || !slices.Equal(said, answers) {
				t.Errorf("said %q, %v", said, err)
			}
		})
	}
}

// A model without a tag is the one that is called latest.
func TestAModelWithoutATagIsTheLatest(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		one, other string
		same       bool
	}{
		{"qwen3", "qwen3:latest", true},
		{"qwen3:latest", "qwen3", true},
		{"hf.co/Org/Model", "hf.co/org/model:latest", true},
		{"localhost:5000/org/model", "localhost:5000/org/model:latest", true},
		{"qwen3", "qwen3:4b", false},
		{"qwen3:4b", "qwen3:4", false},
		{"", "qwen3", false},
		{"library/qwen3:4b", "qwen3:4b", true},
		{"registry.ollama.ai/library/qwen3", "qwen3:latest", true},
		{"someone/qwen3", "qwen3", false},
	} {
		if got := sameModel(tc.one, tc.other); got != tc.same {
			t.Errorf("%q and %q: %v", tc.one, tc.other, got)
		}
	}
	server, _, _ := windowServer(t, `{"models":[{"name":"qwen3:latest","model":"qwen3:latest","context_length":16384}]}`, nil)
	backend := NewHostBackend(addrOf(server))
	backend.Warm(context.Background(), "qwen3")
	if got := backend.ContextWindow("qwen3"); got != 16384 {
		t.Errorf("window = %d", got)
	}
}

// An answer that comes at once has nothing asked beside it.
func TestAQuickAnswerIsNotWatched(t *testing.T) {
	t.Parallel()
	l := newLoader(t)
	a := asks(context.Background(), l.route(time.Hour), "qwen3:4b")
	time.Sleep(60 * time.Millisecond) // long enough to ask something
	if l.shown.Load() != 0 || l.asked.Load() != 0 {
		t.Error("the server is asked before anybody has waited")
	}
	l.reply()
	if said, err := a.rest(t); err != nil || !slices.Equal(said, answers) {
		t.Errorf("said %q, %v", said, err)
	}
	if b := NewHostBackend("x"); b.grace != waitGrace || b.silence != loadSilence || loadSilence < 100*time.Millisecond || loadSilence > time.Second {
		t.Errorf("asked after %v, and said after %v", b.grace, b.silence)
	}
}

// However a message ends while the model is loading, nothing is said after it, and nothing is left
// waiting at the server.
func TestAMessageThatEndsWhileTheModelLoads(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		end  func(l *loader, cancel func())
		want func(error) bool
		said []string
	}{
		"interrupted":            {func(_ *loader, cancel func()) { cancel() }, func(err error) bool { return errors.Is(err, context.Canceled) }, nil},
		"it could not load":      {func(l *loader, _ func()) { l.answer = ""; l.reply() }, func(err error) bool { return err != nil && strings.Contains(err.Error(), "terminated") }, nil},
		"it answers all at once": {func(l *loader, _ func()) { l.reply() }, func(err error) bool { return err == nil }, append([]string{isOver}, answers...)},
		"it only calls a tool":   {func(l *loader, _ func()) { l.answer = callsTool; l.reply() }, func(err error) bool { return err == nil }, []string{isOver}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			l := newLoader(t)
			l.holds = true
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			a := asks(ctx, l.route(5*time.Millisecond), "qwen3:4b")
			if got := a.next(t); string(got.Kind)+":"+got.Detail != waits {
				t.Fatalf("said %+v", got)
			}
			l.askedAgain(t, 1) // on a slow machine it is said before the question is at the server
			tc.end(l, cancel)
			if said, err := a.rest(t); !tc.want(err) || !slices.Equal(said, tc.said) {
				t.Errorf("said %q, %v", said, err)
			}
			for end := time.Now().Add(10 * time.Second); l.left.Load() == 0; time.Sleep(time.Millisecond) {
				if time.Now().After(end) {
					t.Fatal("the question still waits at the server")
				}
			}
		})
	}
}

// An Ollama that kolk starts and that then loads the model has both said, one after the other. One
// that was added with /localia add is told of as well.
func TestEveryWayToAnOllamaSaysThatItLoads(t *testing.T) {
	t.Parallel()
	l := newLoader(t)
	added, ok := EndpointBackend(KindOllama, l.URL+"/v1").(provider.ObservedChatBackend)
	if !ok {
		t.Fatal("an added Ollama cannot say what a message waits for")
	}
	added.(*hostBackend).grace = 5 * time.Millisecond
	h := hold(t, false)
	started := NewLazyHostBackend(h.HostStarter)
	started.grace = 5 * time.Millisecond
	started.addr = func(ctx context.Context) (string, error) {
		if _, err := h.Ensure(ctx); err != nil {
			return "", err
		}
		return addrOf(l.Server), nil
	}
	defer func() { _ = started.Close() }()
	one, two := asks(context.Background(), added, "qwen3:4b"), asks(context.Background(), started, "qwen3:4b")
	if got := two.next(t); got.Detail != "waiting for Ollama to start" {
		t.Errorf("said %+v", got)
	}
	close(h.let)
	if got := two.next(t); got != (provider.ProgressEvent{Kind: provider.ProgressWaiting}) {
		t.Errorf("then %+v", got)
	}
	for _, a := range []*waiter{one, two} {
		if got := a.next(t); got.Detail != loadsModel {
			t.Errorf("said %+v", got)
		}
	}
	l.load()
	l.reply()
	for _, a := range []*waiter{one, two} {
		if said, err := a.rest(t); err != nil || !slices.Equal(said, append([]string{isOver}, answers...)) {
			t.Errorf("said %q, %v", said, err)
		}
	}
}
