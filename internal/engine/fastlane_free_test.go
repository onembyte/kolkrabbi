package engine

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

const aFreeModel = "meta-llama/llama-3.3-70b-instruct:free"

// The case that is wrong today: a paid main model, a free tool-capable model
// discovered and available, and mechanical work — a session title, a commit
// draft, a boilerplate subtask — billed to the paid model for no benefit.
//
// Somebody who chose a strong model for their real work should not pay it to
// name a session.
func TestAFreeModelWinsTheFastLaneEvenWhenTheSessionModelIsPaid(t *testing.T) {
	t.Parallel()
	a := &Agent{Options: Options{
		Model:      "anthropic/claude-sonnet-4",
		FreeModels: []string{aFreeModel},
	}}
	if got := a.FastLaneModel(); got != aFreeModel {
		t.Errorf("fast lane chose %q while a free model was available, want %q", got, aFreeModel)
	}
}

// With no free model discovered, the lane is the session's own model. It is the
// one model known to answer here, and the one the person agreed to pay and to
// send their work to. A cheaper name written in the source would be neither.
func TestWithNoFreeModelTheLaneIsTheSessionsOwn(t *testing.T) {
	t.Parallel()
	a := &Agent{Options: Options{Model: "anthropic/claude-sonnet-4"}}
	if got := a.FastLaneModel(); got != "anthropic/claude-sonnet-4" {
		t.Errorf("fast lane chose %q with no free model available, want the session's model", got)
	}
}

// A free session keeps using its own model rather than a different free one:
// switching for no reason costs the prompt cache.
func TestAFreeSessionKeepsItsOwnModel(t *testing.T) {
	t.Parallel()
	a := &Agent{Options: Options{Model: aFreeModel, FreeModels: []string{"other/free:free"}}}
	if got := a.FastLaneModel(); got != aFreeModel {
		t.Errorf("fast lane switched away from the session's own free model to %q", got)
	}
}

// openrouter/auto is billed, so a session on it is a paid session: its title
// goes to the free model too.
func TestASessionOnTheAutoRouterIsAPaidOne(t *testing.T) {
	t.Parallel()
	a := &Agent{Options: Options{Model: "openrouter/auto", FreeModels: []string{aFreeModel}}}
	if got := a.FastLaneModel(); got != aFreeModel {
		t.Errorf("fast lane chose %q for a session on a billed router, want %q", got, aFreeModel)
	}
}

// slot.fast is the override, and it beats everything: somebody who disagrees
// with all of this says so once and is obeyed.
func TestTheFastSlotOverridesTheFreePreference(t *testing.T) {
	t.Parallel()
	a := &Agent{Options: Options{
		Model:      "anthropic/claude-sonnet-4",
		FreeModels: []string{aFreeModel},
		Slots:      map[string]string{SlotFast: "chosen/model"},
	}}
	if got := a.modelForKind(KindBoilerplate); got != "chosen/model" {
		t.Errorf("boilerplate went to %q, want the configured slot.fast", got)
	}
}

// Free tiers rate-limit, and FastLaneChat calls the backend directly rather
// than through the turn's rotation — so preferring free without a net would
// trade money for a session title that sometimes fails.
func TestAFastLaneCallFallsBackWhenTheFreeModelRefuses(t *testing.T) {
	t.Parallel()
	var tried []string
	a := &Agent{Options: Options{
		Model:      "anthropic/claude-sonnet-4",
		FreeModels: []string{aFreeModel},
		Backend: scriptedBackend(func(model string) (provider.Message, error) {
			tried = append(tried, model)
			if model == aFreeModel {
				return provider.Message{}, errors.New("rate limited")
			}
			return provider.Message{Content: "a title"}, nil
		}),
	}}

	got, err := a.FastLaneChat(context.Background(), "", "name this")
	if err != nil {
		t.Fatalf("FastLaneChat: %v", err)
	}
	if got != "a title" {
		t.Errorf("result = %q", got)
	}
	if len(tried) != 2 || tried[0] != aFreeModel || tried[1] != "anthropic/claude-sonnet-4" {
		t.Errorf("models tried = %v, want the free one then the session's own", tried)
	}
}

// What the lane tries when a call fails, session by session. Nothing here may
// reach a model the person neither chose nor would get for free.
func TestWhatTheFastLaneFallsBackTo(t *testing.T) {
	t.Parallel()
	onPlan := enginetest.NewFakeSession("s", "claude-opus")
	onPlan.SetConnector("claude")
	haiku := func(_, model string) bool { return model == "claude-haiku" }
	capped := OpenCooldowns(filepath.Join(t.TempDir(), "session.json"), filepath.Join(t.TempDir(), "shared.json"))
	if _, ok := capped.Mark(provider.Limit{Kind: provider.LimitEndpointCapacity, Scope: provider.ScopeModel, Connector: "openrouter", Model: "two/b:free", RetryAfter: 10 * time.Minute, Source: "status"}); !ok {
		t.Fatal("the cooldown was not recorded")
	}
	for name, tc := range map[string]struct {
		options Options
		want    []string
	}{
		"a free session tries another free model": {
			Options{Model: "one/a:free", FreeModels: []string{"one/a:free", "two/b:free", "three/c:free"}},
			[]string{"one/a:free", "two/b:free"}},
		"a free session with nowhere free to go stops": {
			Options{Model: "one/a:free", FreeModels: []string{"one/a:free"}},
			[]string{"one/a:free"}},
		"paid is allowed, and still nobody chose a paid model": {
			Options{Model: "one/a:free", FreeModels: []string{"one/a:free"}, OnFreeExhausted: OnFreeExhaustedPaid},
			[]string{"one/a:free"}},
		"a free model known to be capped is passed over": {
			Options{Model: "one/a:free", FreeModels: []string{"one/a:free", "two/b:free", "three/c:free"}, Cooldowns: capped},
			[]string{"one/a:free", "three/c:free"}},
		"a paid name among the free ones is passed over": {
			Options{Model: "one/a:free", FreeModels: []string{"one/a:free", "vendor/paid", "three/c:free"}},
			[]string{"one/a:free", "three/c:free"}},
		"stop substitutes nothing": {
			Options{Model: "one/a:free", FreeModels: []string{"one/a:free", "two/b:free"}, OnFreeExhausted: OnFreeExhaustedStop},
			[]string{"one/a:free"}},
		"a paid session pays for its own model": {
			Options{Model: "vendor/paid", FreeModels: []string{"one/a:free", "two/b:free"}},
			[]string{"one/a:free", "vendor/paid"}},
		"a paid session with no free model asks once": {
			Options{Model: "vendor/paid"},
			[]string{"vendor/paid"}},
		"a subscription stays on its own vendor": {
			Options{Model: "claude-opus", Sess: onPlan, FreeModels: []string{"one/a:free"}, RungAvailable: haiku},
			[]string{"claude-haiku", "claude-opus"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var tried []string
			tc.options.Backend = scriptedBackend(func(model string) (provider.Message, error) {
				tried = append(tried, model)
				return provider.Message{}, errors.New("refused")
			})
			if _, err := (&Agent{Options: tc.options}).FastLaneChat(context.Background(), "", "name this"); err == nil {
				t.Error("a lane that nobody answered reported success")
			}
			if !slices.Equal(tried, tc.want) {
				t.Errorf("models tried = %v, want %v", tried, tc.want)
			}
		})
	}
}

// A model on the person's own machine, or on an endpoint they attached, is where
// they chose to keep the work. Its transcript does not go to a gateway model to
// be titled or summarised, free or not, and not when the local one fails either.
func TestALocalSessionsLaneNeverLeavesItsServer(t *testing.T) {
	t.Parallel()
	for _, model := range []string{"ollama/qwen2.5-coder:7b", "studio/llama", "studio/llama:free"} {
		prefix, wire, _ := strings.Cut(model, "/")
		var asked []string
		a := &Agent{Options: Options{
			Model:           model,
			FreeModels:      []string{aFreeModel},
			OnFreeExhausted: OnFreeExhaustedPaid,
			Backend: scriptedBackend(func(model string) (provider.Message, error) {
				t.Errorf("the gateway was sent a local session's transcript, for %s", model)
				return provider.Message{Content: "a title"}, nil
			}),
			Routes: map[string]ChatBackend{prefix: scriptedBackend(func(model string) (provider.Message, error) {
				asked = append(asked, model)
				return provider.Message{}, errors.New("the server is busy")
			})},
		}}
		if _, err := a.FastLaneChat(context.Background(), "", "name this"); err == nil {
			t.Errorf("%s: a lane that nobody answered reported success", model)
		}
		if !slices.Equal(asked, []string{wire}) {
			t.Errorf("%s: its own server was asked for %v, want one call for %s", model, asked, wire)
		}
	}
	// The same with no server attached: refused by name, not sent elsewhere.
	if got := (&Agent{Options: Options{Model: "ollama/gone", FreeModels: []string{aFreeModel}}}).FastLaneModel(); got != "ollama/gone" {
		t.Errorf("with the server away the lane went to %q", got)
	}
}

// The turn itself keeps the same promise when that server is rate-limited, even
// for a model whose name says free: that is the server's own word for it, not a
// place in the gateway's rotation.
func TestALocalSessionsTurnNeverLeavesItsServer(t *testing.T) {
	t.Parallel()
	for _, model := range []string{"ollama/qwen2.5-coder:7b", "studio/llama:free"} {
		prefix, _, _ := strings.Cut(model, "/")
		asked := 0
		a := New(Options{
			Model:           model,
			Sess:            enginetest.NewFakeSession("s", model),
			Out:             io.Discard,
			FreeModels:      []string{aFreeModel, "two/b:free"},
			OnFreeExhausted: OnFreeExhaustedPaid,
			MeteredModel:    func() string { return "vendor/paid" },
			RetryWait:       func(context.Context, time.Duration) error { return nil },
			Backend: scriptedBackend(func(sent string) (provider.Message, error) {
				t.Errorf("%s: the gateway was sent the conversation, for %s", model, sent)
				return provider.Message{Content: "hello"}, nil
			}),
			Routes: map[string]ChatBackend{prefix: scriptedBackend(func(string) (provider.Message, error) {
				asked++
				return provider.Message{}, &provider.HTTPError{StatusCode: http.StatusTooManyRequests}
			})},
		})
		_ = a.RunTurn(context.Background(), "hello")
		if asked < 2 || a.SessionModel() != model {
			t.Errorf("%s: its server was asked %d times and the session ended on %s", model, asked, a.SessionModel())
		}
	}
}

// A model that dies part way has already sent some words. The next one's answer
// is the answer, not the tail of both.
func TestAFailedModelsHalfAnswerIsDropped(t *testing.T) {
	t.Parallel()
	a := &Agent{Options: Options{Model: "vendor/paid", FreeModels: []string{aFreeModel}, Backend: streamedBackend(func(model string, say func(string)) error {
		if model == aFreeModel {
			say("Fix the")
			return errors.New("connection reset")
		}
		say("Rename the config loader")
		return nil
	})}}
	got, err := a.FastLaneChat(context.Background(), "", "name this")
	if err != nil || got != "Rename the config loader" {
		t.Errorf("the lane answered %q (%v), want only the second model's words", got, err)
	}
}

// One retry, not a loop: if the session's own model fails too, the caller hears about
// it rather than the session stalling.
func TestAFastLaneCallGivesUpAfterOneFallback(t *testing.T) {
	t.Parallel()
	calls := 0
	a := &Agent{Options: Options{
		Model:      "anthropic/claude-sonnet-4",
		FreeModels: []string{aFreeModel},
		Backend: scriptedBackend(func(string) (provider.Message, error) {
			calls++
			return provider.Message{}, errors.New("still refusing")
		}),
	}}
	if _, err := a.FastLaneChat(context.Background(), "", "name this"); err == nil {
		t.Fatal("a fast lane that could not answer reported success")
	}
	if calls != 2 {
		t.Errorf("made %d attempts, want the free model and one fallback", calls)
	}
}

// scriptedBackend answers a fast-lane call however the test says, so the
// fallback can be exercised without a network.
type scriptedBackend func(model string) (provider.Message, error)

func (f scriptedBackend) StreamChat(_ context.Context, model string, _ []provider.Message, _ []provider.Tool, _ func(string)) (provider.Message, provider.Meta, error) {
	msg, err := f(model)
	return msg, provider.Meta{}, err
}

// streamedBackend answers only through the token callback, as a backend does
// when the reply is not repeated in the final message.
type streamedBackend func(model string, say func(string)) error

func (f streamedBackend) StreamChat(_ context.Context, model string, _ []provider.Message, _ []provider.Tool, say func(string)) (provider.Message, provider.Meta, error) {
	return provider.Message{}, provider.Meta{}, f(model, say)
}
