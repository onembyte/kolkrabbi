package agentcli

import (
	"context"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

func TestPromptFromMessagesPreservesConversationRoles(t *testing.T) {
	t.Parallel()
	got, err := promptFromMessages([]provider.Message{
		{Role: "system", Content: "be concise"},
		{Role: "user", Content: "hello"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "SYSTEM:\nbe concise\n\nUSER:\nhello"
	if got != want {
		t.Fatalf("prompt = %q, want %q", got, want)
	}
}

// The gateway seam's tool schemas are deliberately ignored on this backend:
// the vendor owns tool execution, and its argv takes names, not JSON Schema.
// They must neither error the turn nor reach the process.
func TestClaudeBackendIgnoresEngineToolSchemas(t *testing.T) {
	t.Parallel()
	backend := ClaudeBackend{
		start: func(context.Context, string, []string) (lineProcess, error) {
			return &fakeLineProcess{lines: claudeTurnFrames("hello")}, nil
		},
	}
	message, _, err := backend.StreamChat(context.Background(), "opus", []provider.Message{{Role: "user", Content: "hi"}}, []provider.Tool{{Function: provider.FunctionDef{Name: "bash"}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if message.Content != "hello" {
		t.Fatalf("message = %q", message.Content)
	}
}

// §2.5's starred rule, and the most dangerous thing in this adapter. A
// SIGTERM/SIGKILL exit leaves the vendor's turn unfinished with nothing
// recorded, and the vendor *continues that turn* on the next --resume. So
// resuming after a hard exit makes the vendor silently execute the tool calls
// kolk already told the user were cancelled — editing files after a
// "cancelled" turn, and permanently diverging kolk's transcript from the
// vendor's. The handle has to be retired instead.
//
// Nothing is lost by retiring it: the watermark resets with the conversation,
// so the next turn replays kolk's whole transcript to the fresh one.
// killedMidTurn is a process killed while its turn ran: it has answered part
// of the turn and dies before the vendor's result frame closes it.
func killedMidTurn(text string) *fakeLineProcess {
	return &fakeLineProcess{lines: claudeTurnFrames(text)[:1], hardExit: true}
}

func TestAHardExitRetiresTheVendorConversation(t *testing.T) {
	t.Parallel()
	var argvs [][]string
	backend := ClaudeBackend{
		Model: "opus", Mode: "code", Effort: "high",
		start: func(_ context.Context, _ string, args []string) (lineProcess, error) {
			argvs = append(argvs, args)
			return killedMidTurn("answered"), nil
		},
	}
	messages := []provider.Message{{Role: "user", Content: "hi"}}

	for turn := range 2 {
		if _, _, err := backend.StreamChat(context.Background(), "opus", messages, nil, nil); err == nil {
			t.Fatalf("turn %d: a killed turn answered", turn+1)
		}
	}

	if len(argvs) != 2 {
		t.Fatalf("spawned %d processes, want one per turn after the first was killed", len(argvs))
	}
	if slices.Contains(argvs[1], "--resume") {
		t.Fatalf("the second turn resumed a conversation the vendor left unfinished: %v", argvs[1])
	}
	if !slices.Contains(argvs[1], "--session-id") {
		t.Fatalf("the second turn must claim a fresh conversation: %v", argvs[1])
	}
	first := argvs[0][slices.Index(argvs[0], "--session-id")+1]
	second := argvs[1][slices.Index(argvs[1], "--session-id")+1]
	if first == second {
		t.Fatalf("both turns used handle %q; the invalidated one was not retired", first)
	}
}

// Retiring the conversation (S10.1d4) is silent, and silence is the wrong
// default here: the vendor has lost its own record of the session, later turns
// will behave subtly differently, and nothing told the user. kolk's transcript
// is intact — the watermark resets with the conversation, so the next turn
// replays it whole to the fresh one — and the message says what actually
// changed rather than raising an alarm about data loss.
func TestARetiredConversationIsAnnounced(t *testing.T) {
	t.Parallel()
	backend := ClaudeBackend{
		Model: "opus", Mode: "code", Effort: "high",
		start: func(context.Context, string, []string) (lineProcess, error) {
			return killedMidTurn("answered"), nil
		},
	}
	var streamed string
	_, _, err := backend.StreamChat(context.Background(), "opus",
		[]provider.Message{{Role: "user", Content: "hi"}}, nil,
		func(token string) { streamed += token })
	if err == nil {
		t.Fatal("a killed turn answered")
	}
	if !strings.Contains(streamed, "answered") {
		t.Fatalf("the turn's own output went missing: %q", streamed)
	}
	if !strings.Contains(streamed, "provider") || !strings.Contains(streamed, "fresh") {
		t.Fatalf("streamed = %q, want the retirement explained to the user", streamed)
	}
}

// §2.5 marks Ctrl-C `Silent:true`. A person who just cancelled their own turn
// knows why the provider stopped; telling them the conversation was retired is
// noise attached to the thing they deliberately did, and it would appear on
// every single cancellation.
func TestAUserCancelledTurnRetiresQuietly(t *testing.T) {
	t.Parallel()
	backend := ClaudeBackend{
		Model: "opus", Mode: "code", Effort: "high",
		start: func(context.Context, string, []string) (lineProcess, error) {
			return killedMidTurn("answered"), nil
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var streamed string
	_, _, _ = backend.StreamChat(ctx, "opus",
		[]provider.Message{{Role: "user", Content: "hi"}}, nil,
		func(token string) { streamed += token })

	if strings.Contains(streamed, "fresh") {
		t.Fatalf("streamed = %q, want silence on a cancellation the user asked for", streamed)
	}
}

func TestClaudeBackendStreamsTextThroughEngineCallback(t *testing.T) {
	t.Parallel()
	backend := ClaudeBackend{
		run: func(_ context.Context, executable string, _ []string, stdin io.Reader, onLine func([]byte) error) error {
			if executable != "claude" {
				t.Fatalf("executable = %q", executable)
			}
			_, _ = io.ReadAll(stdin)
			return onLine([]byte(`{"type":"assistant","message":{"model":"opus","content":[{"type":"text","text":"hello"}]}}`))
		},
	}
	var tokens string
	message, meta, err := backend.StreamChat(context.Background(), "opus", []provider.Message{{Role: "user", Content: "hi"}}, nil, func(token string) {
		tokens += token
	})
	if err != nil {
		t.Fatal(err)
	}
	if message.Content != "hello" || tokens != "hello" || meta.Model != "opus" {
		t.Fatalf("message=%+v tokens=%q meta=%+v", message, tokens, meta)
	}
}

func TestClaudeBackendObservedOneShotKeepsProviderToolIdentity(t *testing.T) {
	t.Parallel()
	backend := ClaudeBackend{
		run: func(_ context.Context, _ string, _ []string, _ io.Reader, onLine func([]byte) error) error {
			for _, line := range [][]byte{
				[]byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"toolu_1","name":"Read","input":{"path":"README.md"}}]}}`),
				[]byte(`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"toolu_1","content":"README.md: 12 lines"}]}}`),
				[]byte(`{"type":"result","result":"done","subtype":"success"}`),
			} {
				if err := onLine(line); err != nil {
					return err
				}
			}
			return nil
		},
	}
	var observed []provider.ProgressEvent
	if _, _, err := backend.StreamChatObserved(context.Background(), "opus",
		[]provider.Message{{Role: "user", Content: "read it"}}, nil, nil,
		func(event provider.ProgressEvent) { observed = append(observed, event) }); err != nil {
		t.Fatal(err)
	}
	if len(observed) < 2 || observed[0].Kind != provider.ProgressToolStarted ||
		observed[1].Kind != provider.ProgressToolFinished || observed[0].ID != observed[1].ID ||
		observed[0].Name != "Read" || observed[1].Name != "Read" {
		t.Fatalf("provider progress = %+v", observed)
	}
}

func TestClaudeBackendReusesPersistentSession(t *testing.T) {
	t.Parallel()
	process := &fakeLineProcess{lines: [][]byte{
		[]byte(`{"type":"assistant","message":{"model":"opus","content":[{"type":"text","text":"one"}]}}`),
		[]byte(`{"type":"result","result":"one","subtype":"success"}`),
		[]byte(`{"type":"assistant","message":{"model":"opus","content":[{"type":"text","text":"two"}]}}`),
		[]byte(`{"type":"result","result":"two","subtype":"success"}`),
	}}
	starts := 0
	backend := ClaudeBackend{
		Effort: "high",
		start: func(context.Context, string, []string) (lineProcess, error) {
			starts++
			return process, nil
		},
	}
	for _, want := range []string{"one", "two"} {
		message, _, err := backend.StreamChat(context.Background(), "opus", []provider.Message{{Role: "user", Content: want}}, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if message.Content != want {
			t.Fatalf("message = %q, want %q", message.Content, want)
		}
	}
	if starts != 1 {
		t.Fatalf("session starts = %d, want one process", starts)
	}
}

// A persistent provider process must belong to the Kolkrabbi session, not to
// whichever turn happened to start it. Binding it to a turn context means the
// first Ctrl+C kills Claude for the rest of the session.
func TestClaudeBackendSessionOutlivesOneTurnContext(t *testing.T) {
	t.Parallel()
	turn := func(text string) [][]byte {
		return [][]byte{
			[]byte(`{"type":"assistant","message":{"model":"opus","content":[{"type":"text","text":"` + text + `"}]}}`),
			[]byte(`{"type":"result","result":"` + text + `","subtype":"success"}`),
		}
	}
	process := &fakeLineProcess{lines: append(turn("one"), turn("two")...)}
	starts := 0
	var processContext context.Context
	backend := &ClaudeBackend{start: func(ctx context.Context, _ string, _ []string) (lineProcess, error) {
		starts++
		processContext = ctx
		return process, nil
	}}

	first, cancelFirst := context.WithCancel(context.Background())
	if _, _, err := backend.StreamChat(first, "opus", []provider.Message{{Role: "user", Content: "hi"}}, nil, nil); err != nil {
		t.Fatal(err)
	}
	cancelFirst()

	if processContext.Err() != nil {
		t.Fatalf("the provider process died with its first turn: %v", processContext.Err())
	}
	if _, _, err := backend.StreamChat(context.Background(), "opus", []provider.Message{{Role: "user", Content: "again"}}, nil, nil); err != nil {
		t.Fatalf("second turn after the first was cancelled: %v", err)
	}
	if starts != 1 {
		t.Fatalf("started %d provider processes, want exactly one per session", starts)
	}

	if err := backend.Close(); err != nil {
		t.Fatal(err)
	}
	if processContext.Err() == nil {
		t.Fatal("closing the backend must also release the process context")
	}
}

// An interrupt the session cannot recover from must not end Claude for the rest
// of the Kolkrabbi session: the backend replaces the process and the next turn
// works normally.
func TestClaudeBackendReplacesAnUnusableSession(t *testing.T) {
	t.Parallel()
	starts := 0
	backend := &ClaudeBackend{start: func(context.Context, string, []string) (lineProcess, error) {
		starts++
		if starts == 1 {
			return &stallingLineProcess{lines: claudeTurnFrames("one")[:1], stallAt: 1}, nil
		}
		return &fakeLineProcess{lines: claudeTurnFrames("two")}, nil
	}}

	interrupted, cancel := context.WithCancel(context.Background())
	go cancel()
	if _, _, err := backend.StreamChat(interrupted, "opus", []provider.Message{{Role: "user", Content: "hi"}}, nil, nil); err == nil {
		t.Fatal("an interrupted turn must report the interruption")
	}

	message, _, err := backend.StreamChat(context.Background(), "opus", []provider.Message{{Role: "user", Content: "again"}}, nil, nil)
	if err != nil {
		t.Fatalf("the turn after an unrecoverable interrupt failed: %v", err)
	}
	if message.Content != "two" {
		t.Fatalf("message = %q, want the new session's answer", message.Content)
	}
	if starts != 2 {
		t.Fatalf("started %d processes, want the unusable one replaced exactly once", starts)
	}
}
