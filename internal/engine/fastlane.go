package engine

import (
	"context"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// FastLaneModel returns the model chosen for fast, low-cost auxiliary work:
// titling, compaction summaries, commit and pull-request drafts, and the
// boilerplate slot in an orchestrated run.
//
// That work carries the conversation and the diff, so the lane only ever goes
// to a model the person chose or to a free one, and never off their own server.
// No model name is written here: one that was outlived the model it named.
//
// The order: the session's own model when it is on its own server, or already
// free (switching costs the prompt cache for nothing); the cheapest signed-in
// rung on a subscription; then the best discovered free model, whatever the
// session is running, because naming a session is not the work a strong model
// was chosen for; then the session's own model.
func (a *Agent) FastLaneModel() string {
	session := a.SessionModel()
	if a.hasOwnRoute(session) || provider.ModelIsFree(provider.ModelInfo{ID: session}) {
		return session
	}
	// A session on a plan connector is answered by that vendor's own child,
	// which runs its rungs and nothing else. A gateway free model sent there
	// is not refused: the child answers on the model it was spawned with, and
	// the outcome recorder verified the wrong name — seen live on 2026-09-03,
	// cohere/north-mini-code:free "answered" by claude-fable-5-1 while the
	// saga planner chose the next chapter. The fast lane on such a session is
	// the cheapest rung that is signed in, or the session model when nothing
	// cheaper is. The connector, not the ladder, is the test: a Claude model
	// reached through the gateway ranks on the same ladder and can run the
	// free pick below, because its backend is the gateway.
	if a.Sess != nil && strings.TrimSpace(a.Sess.ConnectorName()) != "" {
		return a.roster(a.RungAvailable).Cheapest().Model
	}
	if len(a.FreeModels) > 0 && provider.ModelIsFree(provider.ModelInfo{ID: a.FreeModels[0]}) {
		return a.FreeModels[0]
	}
	return session
}

// fastLaneFallback is the one other model a failed fast-lane call may ask, or
// nothing. A lane that was not on the session's own model goes back to it. A
// free session may try another free model, unless the person said to substitute
// nothing. Nobody chose a paid model by running a free one, so there is no way
// from here to a bill.
func (a *Agent) fastLaneFallback(failed string) string {
	session := a.SessionModel()
	if session != failed {
		return session
	}
	if a.hasOwnRoute(session) || !provider.ModelIsFree(provider.ModelInfo{ID: session}) {
		return ""
	}
	if policy, err := NormalizeFreeExhausted(a.OnFreeExhausted); err == nil && policy == OnFreeExhaustedStop {
		return ""
	}
	for _, candidate := range a.FreeModels {
		if candidate == failed || !provider.ModelIsFree(provider.ModelInfo{ID: candidate}) {
			continue
		}
		if _, cooling := a.Cooldowns.Cooling(provider.ScopeModel, a.connectorFor(candidate), candidate); cooling {
			continue
		}
		return candidate
	}
	return ""
}

// FastLaneChat performs an auxiliary, isolated chat completion with no tools
// and zero side-effects on session messages.
func (a *Agent) FastLaneChat(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	model := a.FastLaneModel()
	var messages []provider.Message
	if systemPrompt != "" {
		messages = append(messages, provider.Message{
			Role:    "system",
			Content: systemPrompt,
		})
	}
	messages = append(messages, provider.Message{
		Role:    "user",
		Content: userPrompt,
	})

	var buf strings.Builder
	onToken := func(tok string) {
		buf.WriteString(tok)
	}

	msg, _, err := a.fastLaneCall(ctx, model, messages, onToken)
	if err != nil {
		// Free tiers rate-limit, and this path calls the backend directly
		// rather than through the turn's free-model rotation. Preferring free
		// without a net would trade money for a session title that sometimes
		// fails, so one fallback — and only one, because a fast lane that keeps
		// trying is a fast lane that stalls the thing it was helping.
		if other := a.fastLaneFallback(model); other != "" {
			buf.Reset()
			msg, _, err = a.fastLaneCall(ctx, other, messages, onToken)
		}
	}
	if err != nil {
		return "", err
	}
	if msg.Content != "" {
		return msg.Content, nil
	}
	return buf.String(), nil
}

// fastLaneCall is one fast-lane request through the router, so a host model
// chosen for the lane reaches its own server rather than the gateway.
func (a *Agent) fastLaneCall(ctx context.Context, model string, messages []provider.Message, onToken func(string)) (provider.Message, provider.Meta, error) {
	backend, wire, err := a.backendFor(model)
	if err != nil {
		return provider.Message{}, provider.Meta{Model: model}, err
	}
	return backend.StreamChat(provider.WithEffort(ctx, a.Effort), wire, messages, nil, onToken)
}
