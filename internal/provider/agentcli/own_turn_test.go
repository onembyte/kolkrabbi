package agentcli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// Claude starts turns of its own: when a command it left running ends, it
// answers that, with a result frame like any other. The frames below are as the
// vendor documents them (code.claude.com/docs/en/agent-sdk/typescript,
// SDKResultMessage and user_message_uuid): a turn that answers a prompt names
// it on its first reply and on its result, and a turn nobody asked for names
// none and says what started it.

// namingClaude is a Claude process that names prompts. Each prompt it is sent
// lets the next batch of frames out, with $ID standing for that prompt's id and
// $LAST for the one before.
type namingClaude struct {
	batches [][]string
	ids     []string
	lines   []string
	// onLine sees a frame just before it is handed over.
	onLine func(line string)
	// gone is a process that has left: what it wrote can still be read.
	gone bool
}

func (p *namingClaude) HardExit() bool      { return false }
func (p *namingClaude) Close() error        { return nil }
func (p *namingClaude) Send(b []byte) error { p.Queue(b); return nil }

func (p *namingClaude) Queue(line []byte) bool {
	if p.gone {
		return false
	}
	var sent struct {
		UUID string `json:"uuid"`
	}
	_ = json.Unmarshal(line, &sent)
	last := "none"
	if len(p.ids) > 0 {
		last = p.ids[len(p.ids)-1]
	}
	p.ids = append(p.ids, sent.UUID)
	if len(p.batches) > 0 {
		for _, frame := range p.batches[0] {
			p.lines = append(p.lines, strings.NewReplacer("$ID", sent.UUID, "$LAST", last).Replace(frame))
		}
		p.batches = p.batches[1:]
	}
	return true
}

func (p *namingClaude) Next(ctx context.Context) ([]byte, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if len(p.lines) == 0 {
		return nil, io.EOF
	}
	line := p.lines[0]
	p.lines = p.lines[1:]
	if p.onLine != nil {
		p.onLine(line)
	}
	return []byte(line), nil
}

// answer is a turn that answers the prompt just sent.
func answer(text string) []string {
	return []string{
		`{"type":"system","subtype":"init","model":"opus","session_id":"h1"}`,
		`{"type":"assistant","user_message_uuid":"$ID","user_message_uuids":["$ID"],"message":{"model":"opus","content":[{"type":"text","text":"` + text + `"}]}}`,
		`{"type":"result","subtype":"success","result":"` + text + `","session_id":"h1","user_message_uuid":"$ID","user_message_uuids":["$ID"]}`,
	}
}

// byItself is a turn Claude started because a command it had left running ended.
func byItself(text string) []string {
	return []string{
		`{"type":"system","subtype":"task_notification","task_id":"b1","status":"completed","summary":"done","session_id":"h1"}`,
		`{"type":"system","subtype":"init","model":"opus","session_id":"h1"}`,
		`{"type":"assistant","message":{"model":"opus","content":[{"type":"text","text":"` + text + `"}]}}`,
		`{"type":"result","subtype":"success","result":"` + text + `","session_id":"h1","origin":{"kind":"task-notification"}}`,
	}
}

func frames(parts ...[]string) []string {
	var all []string
	for _, part := range parts {
		all = append(all, part...)
	}
	return all
}

func ask(t *testing.T, session *ClaudeSession, prompt string) (answer, shown string) {
	t.Helper()
	message, _, err := session.Turn(context.Background(), []provider.Message{{Role: "user", Content: prompt}}, "opus", func(token string) { shown += token })
	if err != nil {
		t.Fatalf("%s: %v", prompt, err)
	}
	return message.Content, shown
}

func TestWhatClaudeSaysByItselfIsNotTheAnswer(t *testing.T) {
	t.Parallel()
	const empty = `{"type":"result","subtype":"success","result":"","num_turns":0,"session_id":"h1","origin":{"kind":"task-notification"}}`
	const pickedUp = `{"type":"result","subtype":"success","result":"second","session_id":"h1","origin":{"kind":"task-notification"},"user_message_uuid":"$ID","user_message_uuids":["$ID"]}`
	for name, second := range map[string][]string{
		"before the prompt was read":  frames(byItself("3 tests failed"), answer("second")),
		"several, answered in one":    frames([]string{empty, empty}, byItself("3 tests failed"), answer("second")),
		"with a result and no reply":  frames(byItself("3 tests failed")[3:], answer("second")),
		"twice":                       frames(byItself("3 tests failed"), byItself("4 tests failed"), answer("second")),
		"the prompt joined that turn": frames(byItself("3 tests failed")[:3], answer("second")[1:2], []string{pickedUp}),
		"a Claude that has no list": frames(byItself("3 tests failed")[:3], []string{
			strings.ReplaceAll(answer("second")[1], `"user_message_uuids":["$ID"],`, ""),
			strings.ReplaceAll(pickedUp, `,"user_message_uuids":["$ID"]`, "")}),
		"the prompt is only in the list": frames(byItself("3 tests failed"), []string{
			`{"type":"result","subtype":"success","result":"second","session_id":"h1","user_message_uuid":"later","user_message_uuids":["$ID","later"]}`}),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			session := &ClaudeSession{process: &namingClaude{batches: [][]string{answer("first"), second, answer("third")}}}
			if got, _ := ask(t, session, "one"); got != "first" {
				t.Fatalf("first answer = %q", got)
			}
			got, shown := ask(t, session, "two")
			if got != "second" {
				t.Fatalf("second answer = %q, want the one to the second prompt", got)
			}
			// It is said, once, before the answer, and as what it is.
			if strings.Count(shown, "3 tests failed") != 1 || !strings.Contains(shown, "claude had left running") ||
				strings.Index(shown, "left running") > strings.Index(shown, "3 tests failed") {
				t.Fatalf("what claude said by itself is not told apart: %q", shown)
			}
			if at := strings.Index(shown, "second"); at >= 0 && at < strings.Index(shown, "3 tests failed") {
				t.Fatalf("the answer came first: %q", shown)
			}
			if !session.TurnClosed() {
				t.Fatal("the answered turn is not closed")
			}
			if got, shown := ask(t, session, "three"); got != "third" || strings.Contains(shown, "left running") {
				t.Fatalf("third answer = %q, shown %q", got, shown)
			}
		})
	}
}

func TestATurnOfClaudesOwnThatSaysNothingIsNotMentioned(t *testing.T) {
	t.Parallel()
	quiet := []string{`{"type":"result","subtype":"success","result":"","num_turns":0,"session_id":"h1","origin":{"kind":"task-notification"}}`}
	session := &ClaudeSession{process: &namingClaude{batches: [][]string{answer("first"), frames(quiet, answer("second"))}}}
	ask(t, session, "one")
	if got, shown := ask(t, session, "two"); got != "second" || shown != "second" {
		t.Fatalf("answer = %q, shown %q", got, shown)
	}
}

// kolk asks some things without showing the answer, the session's name for one.
// What Claude said by itself in the meantime is shown with the next answer that is.
func TestWhatNobodyWasShownIsShownNext(t *testing.T) {
	t.Parallel()
	own := byItself("3 tests failed")
	own = frames(own[:2], []string{`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t9","name":"Read","input":{"path":"a.log"}}]}}`}, own[2:])
	session := &ClaudeSession{process: &namingClaude{batches: [][]string{answer("first"), frames(own, answer("a name")), answer("second"), answer("third")}}}
	ask(t, session, "one")
	if message, _, err := session.Turn(context.Background(), []provider.Message{{Role: "user", Content: "name this"}}, "opus", nil); err != nil || message.Content != "a name" {
		t.Fatalf("name = %q, %v", message.Content, err)
	}
	got, shown := ask(t, session, "two")
	if got != "second" || strings.Count(shown, "3 tests failed") != 1 || !strings.Contains(shown, "· Read") || strings.Index(shown, "second") < strings.Index(shown, "3 tests failed") {
		t.Fatalf("answer = %q, shown %q", got, shown)
	}
	if _, shown := ask(t, session, "three"); shown != "third" {
		t.Fatalf("shown again: %q", shown)
	}
}

// Each prompt has an id of its own, in the form the vendor asks for.
func TestEveryPromptHasAnIDOfItsOwn(t *testing.T) {
	t.Parallel()
	claude := &namingClaude{batches: [][]string{answer("first"), answer("second")}}
	session := &ClaudeSession{process: claude}
	ask(t, session, "one")
	ask(t, session, "two")
	form := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if len(claude.ids) != 2 || !form.MatchString(claude.ids[0]) || !form.MatchString(claude.ids[1]) || claude.ids[0] == claude.ids[1] {
		t.Fatalf("ids = %q", claude.ids)
	}
}

// The answer is shown as it comes, not when the turn is over: with a Claude that
// names prompts and with an older one that does not.
func TestTheAnswerIsShownAsItComes(t *testing.T) {
	t.Parallel()
	const more = `{"type":"assistant","message":{"model":"opus","content":[{"type":"text","text":" and more"}]}}`
	const limit = `{"type":"rate_limit_event","rate_limit_info":{"status":"allowed_warning","rateLimitType":"five_hour","utilization":0.9}}`
	named := func(text string) []string {
		whole := answer(text)
		return []string{whole[0], limit, whole[1], more, whole[2]}
	}
	unnamed := func(text string) []string {
		return []string{limit,
			`{"type":"assistant","message":{"model":"opus","content":[{"type":"text","text":"` + text + `"}]}}`, more,
			`{"type":"result","subtype":"success","result":"` + text + `"}`,
		}
	}
	for name, turn := range map[string]func(string) []string{"names prompts": named, "does not": unnamed} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			claude := &namingClaude{batches: [][]string{turn("first"), turn("second")}}
			session := &ClaudeSession{process: claude}
			ask(t, session, "one")
			shown, atResult := "", ""
			claude.onLine = func(line string) {
				if strings.Contains(line, `"type":"result"`) {
					atResult = shown
				}
			}
			_, meta, err := session.Turn(context.Background(), []provider.Message{{Role: "user", Content: "two"}}, "opus", func(token string) { shown += token })
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasSuffix(atResult, "second and more") || !strings.Contains(atResult, "plan limit: 90%") {
				t.Fatalf("shown before the result = %q", atResult)
			}
			if len(meta.Limits) != 1 {
				t.Fatalf("the plan's window is not read: %+v", meta.Limits)
			}
		})
	}
}

// A Claude that says what started a turn and names no prompt is still told apart.
func TestAnOriginAloneIsEnough(t *testing.T) {
	t.Parallel()
	plain := func(text string) string {
		return `{"type":"result","subtype":"success","result":"` + text + `"}`
	}
	session := &ClaudeSession{process: &namingClaude{batches: [][]string{
		{plain("first")}, frames(byItself("3 tests failed"), []string{plain("second")}),
		{strings.Replace(plain("third"), "{", `{"origin":{"kind":"human"},`, 1)},
	}}}
	ask(t, session, "one")
	for _, want := range []string{"second", "third"} {
		if got, _ := ask(t, session, want); got != want {
			t.Fatalf("answer = %q, want %q", got, want)
		}
	}
}

// A result that names nobody and gives no origin belongs to no turn of
// Claude's own: a worker that crashed, for one. It ends the turn; waiting for
// another would be waiting for ever.
func TestAResultThatNamesNobodyEndsTheTurn(t *testing.T) {
	t.Parallel()
	session := &ClaudeSession{process: &namingClaude{batches: [][]string{answer("first"), {
		`{"type":"assistant","message":{"model":"opus","content":[{"type":"text","text":"half an"}]}}`,
		`{"type":"result","subtype":"error_during_execution","is_error":true,"errors":["the worker crashed"]}`,
	}}}}
	ask(t, session, "one")
	shown := ""
	_, _, err := session.Turn(context.Background(), []provider.Message{{Role: "user", Content: "two"}}, "opus", func(token string) { shown += token })
	if err == nil || !strings.Contains(err.Error(), "the worker crashed") {
		t.Fatalf("error = %v", err)
	}
	if shown != "half an" {
		t.Fatalf("shown = %q", shown)
	}
	if session.Unusable() {
		t.Fatal("the session was given up")
	}
}

// The answer to a prompt that was given up is not the answer to the next one.
func TestTheAnswerToAnEarlierPromptIsNotThisOnes(t *testing.T) {
	t.Parallel()
	late := `{"type":"result","subtype":"success","result":"late","session_id":"h1","user_message_uuid":"$LAST","user_message_uuids":["$LAST"]}`
	session := &ClaudeSession{process: &namingClaude{batches: [][]string{answer("first"), frames([]string{late}, answer("second"))}}}
	ask(t, session, "one")
	if got, _ := ask(t, session, "two"); got != "second" {
		t.Fatalf("answer = %q", got)
	}
}

// A cancelled turn waits for its own end, so that what comes after it is the
// next turn's.
func TestACancelledTurnWaitsForItsOwnEnd(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		rest   []string
		closed bool
	}{
		"which comes":         {frames(byItself("3 tests failed"), answer("second")), true},
		"which does not come": {byItself("3 tests failed"), false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			claude := &namingClaude{batches: [][]string{answer("first"), test.rest, answer("third")}}
			session := &ClaudeSession{process: claude}
			ask(t, session, "one")
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, _, err := session.Turn(ctx, []provider.Message{{Role: "user", Content: "two"}}, "opus", nil); !errors.Is(err, context.Canceled) {
				t.Fatalf("error = %v", err)
			}
			if session.TurnClosed() != test.closed || session.Unusable() == test.closed {
				t.Fatalf("closed = %v, unusable = %v", session.TurnClosed(), session.Unusable())
			}
			if test.closed {
				got, shown := ask(t, session, "three")
				if got != "third" {
					t.Fatalf("the next answer = %q", got)
				}
				if strings.Count(shown, "3 tests failed") != 1 {
					t.Fatalf("what came while the turn was cancelled is lost: %q", shown)
				}
			}
		})
	}
}

// What Claude ran in a turn of its own is recorded like anything else it runs:
// the record is what says whether a turn may be repeated.
func TestWhatClaudeRunsByItselfIsRecorded(t *testing.T) {
	t.Parallel()
	own := byItself("fixed")
	own = frames(own[:2], []string{
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t9","name":"Edit","input":{"path":"a.go"}}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t9","content":"edited"}]}}`,
	}, own[2:])
	for name, test := range map[string]struct{ observed, onRecord bool }{
		"nobody records": {false, false}, "recorded and shown": {true, false}, "shown from the record": {true, true},
	} {
		observed := test.observed
		session := &ClaudeSession{process: &namingClaude{batches: [][]string{answer("first"), frames(own, answer("second"))}}}
		ask(t, session, "one")
		var ran []string
		var observe func(provider.ProgressEvent)
		if observed {
			observe = func(event provider.ProgressEvent) {
				if event.Kind == provider.ProgressToolStarted || event.Kind == provider.ProgressToolFinished {
					ran = append(ran, event.Name)
				}
			}
		}
		shown := ""
		ctx := context.Background()
		if test.onRecord {
			ctx = provider.WithToolProgress(ctx)
		}
		_, meta, err := session.TurnObserved(ctx, []provider.Message{{Role: "user", Content: "two"}}, "opus", func(token string) { shown += token }, observe)
		if err != nil {
			t.Fatal(err)
		}
		if observed && strings.Join(ran, " ") != "Edit Edit" {
			t.Errorf("%s: recorded = %q", name, ran)
		}
		if strings.Contains(shown, "· Edit") == test.onRecord {
			t.Errorf("%s: shown %q", name, shown)
		}
		if meta.ToolCalls != 0 {
			t.Errorf("the answer is said to have run %d tools", meta.ToolCalls)
		}
	}
}

// The end of Claude's own turn is not the end of the person's: a prompt with no
// answer when the process leaves is an unfinished turn.
func TestTheEndOfClaudesOwnTurnDoesNotCloseThePersons(t *testing.T) {
	t.Parallel()
	session := &ClaudeSession{process: &namingClaude{batches: [][]string{answer("first"), byItself("3 tests failed")}}}
	ask(t, session, "one")
	if _, _, err := session.Turn(context.Background(), []provider.Message{{Role: "user", Content: "two"}}, "opus", nil); err == nil {
		t.Fatal("a prompt nobody answered was answered")
	}
	if session.TurnClosed() || !session.Delivered() || !session.Unusable() {
		t.Fatalf("closed %v, delivered %v, unusable %v", session.TurnClosed(), session.Delivered(), session.Unusable())
	}
}

// So is what it ran in a turn that never ended.
func TestWhatClaudeRanBeforeItLeftIsRecorded(t *testing.T) {
	t.Parallel()
	session := &ClaudeSession{process: &namingClaude{batches: [][]string{answer("first"), {
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t9","name":"Edit","input":{"path":"a.go"}}]}}`,
	}}}}
	ask(t, session, "one")
	var ran []string
	_, _, err := session.TurnObserved(context.Background(), []provider.Message{{Role: "user", Content: "two"}}, "opus", nil, func(event provider.ProgressEvent) { ran = append(ran, event.Name) })
	if err == nil || strings.Join(ran, " ") != "Edit" {
		t.Fatalf("recorded = %q, %v", ran, err)
	}
}

// A turn of Claude's own that failed says so and does not fail the person's.
func TestAFailureOfClaudesOwnTurnIsNotThePersons(t *testing.T) {
	t.Parallel()
	failed := []string{
		`{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","rateLimitType":"five_hour","utilization":1,"resetsAt":1}}`,
		`{"type":"result","subtype":"error_during_execution","is_error":true,"errors":["out of allowance"],"session_id":"h1","origin":{"kind":"task-notification"}}`,
	}
	session := &ClaudeSession{process: &namingClaude{batches: [][]string{answer("first"), frames(failed, answer("second")), frames(failed, []string{
		`{"type":"result","subtype":"error_during_execution","is_error":true,"errors":["no such file"],"session_id":"h1","user_message_uuid":"$ID"}`,
	})}}}
	ask(t, session, "one")
	if got, shown := ask(t, session, "two"); got != "second" || !strings.Contains(shown, "out of allowance") {
		t.Fatalf("answer = %q, shown %q", got, shown)
	}
	_, _, err := session.Turn(context.Background(), []provider.Message{{Role: "user", Content: "three"}}, "opus", nil)
	if err == nil || !strings.Contains(err.Error(), "no such file") || strings.Contains(err.Error(), "plan limit") {
		t.Fatalf("error = %v, want the person's own failure", err)
	}
}

// Fields in a shape nobody documented cost the tag, never the frame.
func TestAnUnreadableTagDoesNotCostTheFrame(t *testing.T) {
	t.Parallel()
	session := &ClaudeSession{process: &namingClaude{batches: [][]string{{
		`{"type":"assistant","origin":"main","user_message_uuids":{"a":1},"message":{"model":"opus","content":[{"type":"text","text":"fine"}]}}`,
		`{"type":"result","subtype":"success","result":"fine","origin":null,"user_message_uuid":7,"user_message_uuids":null}`,
	}}}}
	if got, shown := ask(t, session, "one"); got != "fine" || shown != "fine" {
		t.Fatalf("answer = %q, shown %q", got, shown)
	}
}

// A process that ended while idle may have had a last word. The prompt never
// reached it, so the turn is still tried again on the same conversation.
func TestALastWordDoesNotStopTheRetry(t *testing.T) {
	t.Parallel()
	first := &namingClaude{batches: [][]string{answer("first")}}
	processes := []*namingClaude{first, {batches: [][]string{answer("second")}}}
	backend := watermarkBackend(func(context.Context, string, []string) (lineProcess, error) {
		next := processes[0]
		processes = processes[1:]
		return next, nil
	})
	messages := []provider.Message{{Role: "user", Content: "one"}}
	if _, _, err := backend.StreamChat(context.Background(), "opus", messages, nil, nil); err != nil {
		t.Fatal(err)
	}
	first.lines, first.gone = byItself("3 tests failed"), true
	messages = append(messages, provider.Message{Role: "assistant", Content: "first"}, provider.Message{Role: "user", Content: "two"})
	shown := ""
	message, _, err := backend.StreamChat(context.Background(), "opus", messages, nil, func(token string) { shown += token })
	if err != nil || message.Content != "second" {
		t.Fatalf("answer = %q, %v", message.Content, err)
	}
	if !strings.Contains(shown, "3 tests failed") || !strings.Contains(shown, "second") {
		t.Fatalf("shown = %q", shown)
	}
}
