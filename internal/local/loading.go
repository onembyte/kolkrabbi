package local

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// A model that is not in memory has to be loaded before it can answer, which takes from seconds to
// minutes. Ollama says nothing about that in the answer itself, so whoever waits is told by what it
// says beside it: /api/ps names the models that are loaded. Since 0.33 it does not answer at all
// while one is loading, and before that it names a model as soon as the loading has begun.

var _ provider.ObservedChatBackend = (*hostBackend)(nil)

// loadSilence is a long time for /api/ps, which takes less than a millisecond otherwise.
const loadSilence = 250 * time.Millisecond

// StreamChatObserved is StreamChat for whoever wants to know that a message waits for its model to
// be loaded, and when the model has it.
func (b *hostBackend) StreamChatObserved(ctx context.Context, model string, messages []provider.Message, tools []provider.Tool, onToken func(string), observe func(provider.ProgressEvent)) (provider.Message, provider.Meta, error) {
	client, addr, err := b.ensureClient(ctx)
	if err != nil {
		return provider.Message{}, provider.Meta{Model: model}, err
	}
	return b.streamFrom(ctx, client, addr, model, messages, tools, onToken, observe)
}

// watchLoading tells observe while model is loading. end stops that, and waits until nothing more
// is said; with answered, the model has the message, and that is said if it was not yet.
func (b *hostBackend) watchLoading(ctx context.Context, addr, model string, observe func(provider.ProgressEvent)) (end func(answered bool)) {
	ctx, cancel := context.WithCancel(ctx)
	loading, ended, done := false, false, make(chan struct{})
	say := func(now bool) {
		if now == loading {
			return
		}
		loading = now
		event := provider.ProgressEvent{Kind: provider.ProgressWaiting}
		if now {
			event.Detail = "waiting for Ollama to load the model"
		}
		observe(event)
	}
	go func() {
		defer close(done)
		b.untilLoaded(ctx, "http://"+addr, model, say)
	}()
	return func(answered bool) {
		if ended {
			return
		}
		ended = true
		cancel()
		<-done
		if answered {
			say(false)
		}
	}
}

// untilLoaded asks the server about model until it is loaded, and says what it finds. A message
// that is answered within the grace asks nothing.
func (b *hostBackend) untilLoaded(ctx context.Context, base, model string, say func(loading bool)) {
	pause := func() bool {
		select {
		case <-time.After(b.grace):
			return true
		case <-ctx.Done():
			return false
		}
	}
	if !pause() {
		return
	}
	client := &http.Client{} // ctx ends what it asks: an answer can take as long as the loading
	// A model in the cloud is never named among the loaded ones.
	if shown, ok := showHostModel(ctx, client, base, model); !ok || shown.remote {
		return
	}
	type answer struct{ loaded, known bool }
	for {
		asked := make(chan answer, 1)
		go func() {
			var is answer
			var models []runningModel
			models, is.known = runningModels(ctx, client, base)
			for _, m := range models {
				is.loaded = is.loaded || m.is(model)
			}
			asked <- is
		}()
		var is answer
		select {
		case is = <-asked:
		case <-time.After(b.silence):
			say(true)
			is = <-asked
		}
		if ctx.Err() != nil {
			return
		}
		if is.loaded || !is.known {
			say(false)
			return
		}
		say(true)
		if !pause() {
			return
		}
	}
}

// runningModel is one row of /api/ps.
type runningModel struct {
	Name          string `json:"name"`
	Model         string `json:"model"`
	ContextLength int    `json:"context_length"`
}

func (m runningModel) is(name string) bool {
	return sameModel(m.Name, name) || sameModel(m.Model, name)
}

// runningModels is what the server has loaded, and whether it said so.
func runningModels(ctx context.Context, client *http.Client, base string) ([]runningModel, bool) {
	body, ok := hostGet(ctx, client, base+"/api/ps")
	var running struct {
		Models []runningModel `json:"models"`
	}
	if !ok || json.Unmarshal(body, &running) != nil {
		return nil, false
	}
	return running.Models, true
}

// sameModel reports whether two names are one model to Ollama. It writes a name in its shortest
// form, does not tell capitals apart, and takes a name without a tag for the latest.
func sameModel(a, b string) bool { return shortestName(a) == shortestName(b) }

func shortestName(name string) string {
	name = strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(name), "registry.ollama.ai/"), "library/")
	if name != "" && !strings.Contains(name[strings.LastIndexByte(name, '/')+1:], ":") {
		name += ":latest"
	}
	return name
}
