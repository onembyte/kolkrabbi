package protocol

import (
	"encoding/json"
	"fmt"
)

// EventType is the language-neutral event name carried in Envelope.Type.
// Decoders retain syntactically valid unknown values for forward compatibility.
type EventType string

const (
	// EventHello announces the protocol, server identity, and capabilities.
	EventHello EventType = "hello"
	// EventMessageDelta carries display-ready assistant text as it streams.
	EventMessageDelta EventType = "message.delta"
	// EventMessageCompleted carries the authoritative final assistant-text snapshot.
	EventMessageCompleted EventType = "message.completed"
	// EventReasoningDelta carries display-ready reasoning text as it streams.
	EventReasoningDelta EventType = "reasoning.delta"
	// EventToolRequested announces one complete tool invocation.
	EventToolRequested EventType = "tool.requested"
	// EventToolStarted announces that one requested invocation began execution.
	EventToolStarted EventType = "tool.started"
	// EventToolOutput carries the complete display-ready output of one invocation.
	EventToolOutput EventType = "tool.output"
	// EventToolFinished carries one invocation's terminal outcome.
	EventToolFinished EventType = "tool.finished"
	// EventPermissionRequested asks a client to decide one Kolkrabbi-run action.
	EventPermissionRequested EventType = "permission.requested"
	// EventPermissionResolved records the decision for one permission request.
	EventPermissionResolved EventType = "permission.resolved"
	// EventSubagentStarted announces one child turn owned by a parent turn.
	EventSubagentStarted EventType = "subagent.started"
	// EventSubagentFinished records one child turn's terminal outcome.
	EventSubagentFinished EventType = "subagent.finished"
	// EventWorkUpdated records one observed main-agent or subagent work step.
	EventWorkUpdated EventType = "work.updated"
	// EventUsageReported carries one model row for one physical attempt.
	EventUsageReported EventType = "usage.reported"
	// EventScoreRecorded carries one typed evaluation of a protocol target.
	EventScoreRecorded EventType = "score.recorded"
	// EventCheckpointCreated announces one durable pre-write snapshot entry.
	EventCheckpointCreated EventType = "checkpoint.created"
	// EventError carries one terminal failure using the shared error entity.
	EventError EventType = "error"
	// EventLog carries one structured non-error diagnostic.
	EventLog EventType = "log"
	// EventSessionStarted announces the initial live-session projection.
	EventSessionStarted EventType = "session.started"
	// EventSessionUpdated carries a non-empty patch to the live-session projection.
	EventSessionUpdated EventType = "session.updated"
	// EventSessionEnded announces why a live session ended.
	EventSessionEnded EventType = "session.ended"
	// EventTurnStarted records the request projection used to begin a turn.
	EventTurnStarted EventType = "turn.started"
	// EventTurnFinished records why a turn completed.
	EventTurnFinished EventType = "turn.finished"
	// EventTurnCancelled records why a turn was cancelled.
	EventTurnCancelled EventType = "turn.cancelled"
	// EventProviderLimit records one classified limit a model hit and what kolk
	// did about it (plan 35 §2.1).
	EventProviderLimit EventType = "provider.limit"
	// EventRecoveryFailed reports a failed exceptional save on every live surface.
	EventRecoveryFailed EventType = "recovery.failed"
)

var knownEventTypes = []EventType{
	EventHello,
	EventMessageDelta,
	EventMessageCompleted,
	EventReasoningDelta,
	EventToolRequested,
	EventToolStarted,
	EventToolOutput,
	EventToolFinished,
	EventPermissionRequested,
	EventPermissionResolved,
	EventSubagentStarted,
	EventSubagentFinished,
	EventWorkUpdated,
	EventUsageReported,
	EventScoreRecorded,
	EventCheckpointCreated,
	EventError,
	EventLog,
	EventSessionStarted,
	EventSessionUpdated,
	EventSessionEnded,
	EventTurnStarted,
	EventTurnFinished,
	EventTurnCancelled,
	EventProviderLimit,
	EventRecoveryFailed,
}

// KnownEventTypes returns the ordered event vocabulary shipped by this
// protocol binding. The returned slice is a copy and may be modified freely.
func KnownEventTypes() []EventType {
	return append([]EventType(nil), knownEventTypes...)
}

// eventValidator checks one event's payload. It is given the event so that
// what it refuses is refused in that event's name.
type eventValidator func(event EventType, raw json.RawMessage) error

// eventValidators holds one validator for each known event. Each is defined
// beside the payload it checks.
var eventValidators = map[EventType]eventValidator{
	EventHello:               validateHello,
	EventMessageDelta:        validateMessageDelta,
	EventMessageCompleted:    validateMessageCompleted,
	EventReasoningDelta:      validateReasoningDelta,
	EventToolRequested:       validateToolRequested,
	EventToolStarted:         validateToolStarted,
	EventToolOutput:          validateToolOutput,
	EventToolFinished:        validateToolFinished,
	EventPermissionRequested: validatePermissionRequested,
	EventPermissionResolved:  validatePermissionResolved,
	EventSubagentStarted:     validateSubagentStarted,
	EventSubagentFinished:    validateSubagentFinished,
	EventWorkUpdated:         validateWorkUpdated,
	EventUsageReported:       entityPayload(validateUsageEntity),
	EventScoreRecorded:       entityPayload(validateScoreEntity),
	EventCheckpointCreated:   validateCheckpointCreated,
	EventError:               entityPayload(validateErrorEntity),
	EventLog:                 validateLog,
	EventSessionStarted:      validateSessionStarted,
	EventSessionUpdated:      validateSessionUpdated,
	EventSessionEnded:        validateSessionEnded,
	EventTurnStarted:         validateTurnStarted,
	EventTurnFinished:        validateTurnFinished,
	EventTurnCancelled:       validateTurnCancelled,
	EventProviderLimit:       validateProviderLimit,
	EventRecoveryFailed:      validateRecoveryFailed,
}

// validateEventData checks a known event's payload. An unknown event is not an
// error: a newer producer stays readable by an older client.
func validateEventData(event EventType, raw json.RawMessage) error {
	validate, known := eventValidators[event]
	if !known {
		return nil
	}
	return validate(event, raw)
}

// entityPayload is the validator of an event whose data is a whole entity.
func entityPayload(validate func(json.RawMessage) error) eventValidator {
	return func(event EventType, raw json.RawMessage) error {
		if err := validate(raw); err != nil {
			return fmt.Errorf("protocol: %s data: %w", event, err)
		}
		return nil
	}
}

// HelloData is the payload of EventHello and the future /v1/hello response.
type HelloData struct {
	Protocol     string   `json:"protocol"`
	Server       string   `json:"server"`
	Capabilities []string `json:"capabilities"`
}

func validateHello(event EventType, raw json.RawMessage) error {
	var data HelloData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if data.Protocol != Version {
		return fmt.Errorf("protocol: %s data.protocol must be %q", event, Version)
	}
	if err := requireText(event, textField{"server", data.Server}); err != nil {
		return err
	}
	if data.Capabilities == nil {
		return fmt.Errorf("protocol: %s data.capabilities must be an array", event)
	}
	seen := make(map[string]struct{}, len(data.Capabilities))
	for _, capability := range data.Capabilities {
		if capability == "" {
			return fmt.Errorf("protocol: %s capability names must be non-empty", event)
		}
		if _, duplicate := seen[capability]; duplicate {
			return fmt.Errorf("protocol: %s capability %q is duplicated", event, capability)
		}
		seen[capability] = struct{}{}
	}
	return nil
}

// MessageDeltaData is the payload of EventMessageDelta.
type MessageDeltaData struct {
	Text string `json:"text"`
}

func validateMessageDelta(event EventType, raw json.RawMessage) error {
	var data MessageDeltaData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	return requireText(event, textField{"text", data.Text})
}

// MessageCompletedData is the payload of EventMessageCompleted.
type MessageCompletedData struct {
	Text string `json:"text"`
}

func validateMessageCompleted(event EventType, raw json.RawMessage) error {
	var data struct {
		Text *string `json:"text"`
	}
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if data.Text == nil {
		return fmt.Errorf("protocol: %s data.text must be present and string-valued", event)
	}
	return nil
}

// ReasoningDeltaData is the payload of EventReasoningDelta.
type ReasoningDeltaData struct {
	Text string `json:"text"`
}

func validateReasoningDelta(event EventType, raw json.RawMessage) error {
	var data ReasoningDeltaData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	return requireText(event, textField{"text", data.Text})
}

// ToolExecutor identifies who executes a requested tool.
type ToolExecutor string

const (
	// ToolExecutorKolk routes the invocation through Kolkrabbi's tool boundary.
	ToolExecutorKolk ToolExecutor = "kolk"
	// ToolExecutorProvider reports an invocation the backend already executed.
	ToolExecutorProvider ToolExecutor = "provider"
)

func validToolExecutor(executor ToolExecutor) bool {
	return executor == ToolExecutorKolk || executor == ToolExecutorProvider
}

// validateToolOrigin is what every tool event ends on: who ran the call, and
// for which task.
func validateToolOrigin(event EventType, executor ToolExecutor, taskID, childTurn string) error {
	if !validToolExecutor(executor) {
		return fmt.Errorf("protocol: %s data.executor must be %q or %q", event, ToolExecutorKolk, ToolExecutorProvider)
	}
	return validateToolWorkCorrelation(event, taskID, childTurn)
}

// ToolRequestedData is the payload of EventToolRequested. Arguments retains
// the provider's complete JSON text without normalization.
type ToolRequestedData struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	Arguments string       `json:"arguments"`
	Executor  ToolExecutor `json:"executor"`
	TaskID    string       `json:"task_id,omitempty"`
	ChildTurn string       `json:"child_turn,omitempty"`
}

func validateToolRequested(event EventType, raw json.RawMessage) error {
	var data ToolRequestedData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if err := requireText(event,
		textField{"id", data.ID},
		textField{"name", data.Name},
		textField{"arguments", data.Arguments},
	); err != nil {
		return err
	}
	if !json.Valid([]byte(data.Arguments)) {
		return fmt.Errorf("protocol: %s data.arguments must contain valid JSON", event)
	}
	return validateToolOrigin(event, data.Executor, data.TaskID, data.ChildTurn)
}

// ToolStartedData is the payload of EventToolStarted.
type ToolStartedData struct {
	ID        string       `json:"id"`
	Executor  ToolExecutor `json:"executor"`
	TaskID    string       `json:"task_id,omitempty"`
	ChildTurn string       `json:"child_turn,omitempty"`
}

func validateToolStarted(event EventType, raw json.RawMessage) error {
	var data ToolStartedData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if err := requireText(event, textField{"id", data.ID}); err != nil {
		return err
	}
	return validateToolOrigin(event, data.Executor, data.TaskID, data.ChildTurn)
}

// ToolOutputData is the payload of EventToolOutput. Output may be empty when
// the tool completed without display text.
type ToolOutputData struct {
	ID        string       `json:"id"`
	Output    string       `json:"output"`
	Executor  ToolExecutor `json:"executor"`
	TaskID    string       `json:"task_id,omitempty"`
	ChildTurn string       `json:"child_turn,omitempty"`
}

func validateToolOutput(event EventType, raw json.RawMessage) error {
	var data struct {
		ID        string       `json:"id"`
		Output    *string      `json:"output"`
		Executor  ToolExecutor `json:"executor"`
		TaskID    string       `json:"task_id"`
		ChildTurn string       `json:"child_turn"`
	}
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if err := requireText(event, textField{"id", data.ID}); err != nil {
		return err
	}
	if data.Output == nil {
		return fmt.Errorf("protocol: %s data.output must be present and string-valued", event)
	}
	return validateToolOrigin(event, data.Executor, data.TaskID, data.ChildTurn)
}

// ToolFinishedData is the payload of EventToolFinished. OK reports whether
// the invocation produced a valid tool result.
type ToolFinishedData struct {
	ID        string       `json:"id"`
	OK        bool         `json:"ok"`
	Executor  ToolExecutor `json:"executor"`
	TaskID    string       `json:"task_id,omitempty"`
	ChildTurn string       `json:"child_turn,omitempty"`
}

func validateToolFinished(event EventType, raw json.RawMessage) error {
	var data struct {
		ID        string       `json:"id"`
		OK        *bool        `json:"ok"`
		Executor  ToolExecutor `json:"executor"`
		TaskID    string       `json:"task_id"`
		ChildTurn string       `json:"child_turn"`
	}
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if err := requireText(event, textField{"id", data.ID}); err != nil {
		return err
	}
	if data.OK == nil {
		return fmt.Errorf("protocol: %s data.ok must be present and boolean-valued", event)
	}
	return validateToolOrigin(event, data.Executor, data.TaskID, data.ChildTurn)
}

// PermissionRequestedData is the payload of EventPermissionRequested. Diff is
// omitted when the action has no separate diff preview.
type PermissionRequestedData struct {
	ID     string `json:"id"`
	Tool   string `json:"tool"`
	Detail string `json:"detail"`
	Diff   string `json:"diff,omitempty"`
}

func validatePermissionRequested(event EventType, raw json.RawMessage) error {
	var fields map[string]json.RawMessage
	if err := eventPayload(event, raw, &fields); err != nil {
		return err
	}
	var data struct {
		ID     string  `json:"id"`
		Tool   string  `json:"tool"`
		Detail string  `json:"detail"`
		Diff   *string `json:"diff"`
	}
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if err := requireText(event,
		textField{"id", data.ID},
		textField{"tool", data.Tool},
		textField{"detail", data.Detail},
	); err != nil {
		return err
	}
	if _, present := fields["diff"]; present && data.Diff == nil {
		return fmt.Errorf("protocol: %s data.diff must be string-valued when present", event)
	}
	return nil
}

// PermissionDecision is the closed decision vocabulary for a permission
// round-trip.
type PermissionDecision string

const (
	// PermissionDecisionAllow approves only the correlated request.
	PermissionDecisionAllow PermissionDecision = "allow"
	// PermissionDecisionAllowSession approves with session-scoped retention.
	PermissionDecisionAllowSession PermissionDecision = "allow_session"
	// PermissionDecisionDeny rejects the correlated request.
	PermissionDecisionDeny PermissionDecision = "deny"
)

func validPermissionDecision(decision PermissionDecision) bool {
	return decision == PermissionDecisionAllow ||
		decision == PermissionDecisionAllowSession ||
		decision == PermissionDecisionDeny
}

// PermissionResolvedData is the payload of EventPermissionResolved. Reason is
// optional and explains decisions such as a timeout-driven deny.
type PermissionResolvedData struct {
	ID       string             `json:"id"`
	Decision PermissionDecision `json:"decision"`
	Reason   string             `json:"reason,omitempty"`
}

func validatePermissionResolved(event EventType, raw json.RawMessage) error {
	var fields map[string]json.RawMessage
	if err := eventPayload(event, raw, &fields); err != nil {
		return err
	}
	var data PermissionResolvedData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if err := requireText(event, textField{"id", data.ID}); err != nil {
		return err
	}
	if !validPermissionDecision(data.Decision) {
		return fmt.Errorf("protocol: %s data.decision must be %q, %q, or %q", event,
			PermissionDecisionAllow, PermissionDecisionAllowSession, PermissionDecisionDeny)
	}
	if _, present := fields["reason"]; present && data.Reason == "" {
		return fmt.Errorf("protocol: %s data.reason must be non-empty and string-valued when present", event)
	}
	return nil
}

// SubagentStartedData correlates a parent turn with one child task and turn.
// Index and Total are 1-based presentation coordinates, not scheduler state.
type SubagentStartedData struct {
	ID        string `json:"id"`
	ChildTurn string `json:"child_turn"`
	Task      string `json:"task"`
	Mode      string `json:"mode"`
	Index     int    `json:"index"`
	Total     int    `json:"total"`
	// Level is how much capability the planner judged this task to need, and
	// Model is the rung that answer resolved to. Both omitted when unstated: a
	// planner that says nothing and a run with no ladder are different from a
	// task that was judged trivial, and an empty string would flatten them.
	Level string `json:"level,omitempty"`
	Model string `json:"model,omitempty"`
}

func validateSubagentStarted(event EventType, raw json.RawMessage) error {
	var data SubagentStartedData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if err := validateSubagentCorrelation(event, data.ID, data.ChildTurn, data.Mode); err != nil {
		return err
	}
	if err := requireText(event, textField{"task", data.Task}); err != nil {
		return err
	}
	if data.Index < 1 {
		return fmt.Errorf("protocol: %s data.index must be at least 1", event)
	}
	if data.Total < 1 {
		return fmt.Errorf("protocol: %s data.total must be at least 1", event)
	}
	if data.Index > data.Total {
		return fmt.Errorf("protocol: %s data.index must not exceed data.total", event)
	}
	return nil
}

// SubagentFinishedData records the outcome of one correlated child turn. The
// child turn's completed message and diagnostics own result and error text.
type SubagentFinishedData struct {
	ID        string `json:"id"`
	ChildTurn string `json:"child_turn"`
	Mode      string `json:"mode"`
	OK        bool   `json:"ok"`
	// Reason distinguishes a paused attempt from a failed task. Empty retains
	// the original completed/failed interpretation of OK.
	Reason string `json:"reason,omitempty"`
	// Model is the rung that actually ran it, which is not always the rung it
	// started on: a cheaper one that would not spawn falls back to the ceiling.
	Model string `json:"model,omitempty"`
}

func validateSubagentFinished(event EventType, raw json.RawMessage) error {
	var data struct {
		ID        string `json:"id"`
		ChildTurn string `json:"child_turn"`
		Mode      string `json:"mode"`
		OK        *bool  `json:"ok"`
	}
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if err := validateSubagentCorrelation(event, data.ID, data.ChildTurn, data.Mode); err != nil {
		return err
	}
	if data.OK == nil {
		return fmt.Errorf("protocol: %s data.ok must be present and boolean-valued", event)
	}
	return nil
}

// WorkRole identifies which execution scope owns one observed work step.
type WorkRole string

const (
	WorkRoleMain     WorkRole = "main"
	WorkRoleSubagent WorkRole = "subagent"
)

func validWorkRole(role WorkRole) bool {
	return role == WorkRoleMain || role == WorkRoleSubagent
}

// WorkState is observed task state, never an estimated completion value.
type WorkState string

const (
	WorkStateQueued  WorkState = "queued"
	WorkStateWaiting WorkState = "waiting"
	WorkStateWorking WorkState = "working"
	WorkStateDone    WorkState = "done"
	WorkStateFailed  WorkState = "failed"
	WorkStateBlocked WorkState = "blocked"
)

func validWorkState(state WorkState) bool {
	switch state {
	case WorkStateQueued, WorkStateWaiting, WorkStateWorking,
		WorkStateDone, WorkStateFailed, WorkStateBlocked:
		return true
	default:
		return false
	}
}

// WorkPhase says which broad execution boundary owns the observed step.
type WorkPhase string

const (
	WorkPhasePlanning   WorkPhase = "planning"
	WorkPhaseSchedule   WorkPhase = "schedule"
	WorkPhaseProvider   WorkPhase = "provider"
	WorkPhaseTool       WorkPhase = "tool"
	WorkPhaseCheckpoint WorkPhase = "checkpoint"
	WorkPhaseSynthesis  WorkPhase = "synthesis"
	WorkPhaseComplete   WorkPhase = "complete"
)

func validWorkPhase(phase WorkPhase) bool {
	switch phase {
	case WorkPhasePlanning, WorkPhaseSchedule, WorkPhaseProvider, WorkPhaseTool,
		WorkPhaseCheckpoint, WorkPhaseSynthesis, WorkPhaseComplete:
		return true
	default:
		return false
	}
}

// WorkUpdatedData is one ordered, durable step. Main work uses the parent turn
// as ID and omits child coordinates. Subagent work uses its task ID and repeats
// child-turn/index/total correlation so a standalone journal row is useful.
type WorkUpdatedData struct {
	ID        string    `json:"id"`
	ChildTurn string    `json:"child_turn,omitempty"`
	Role      WorkRole  `json:"role"`
	State     WorkState `json:"state"`
	Phase     WorkPhase `json:"phase"`
	Step      string    `json:"step"`
	Sequence  uint64    `json:"sequence"`
	Index     int       `json:"index,omitempty"`
	Total     int       `json:"total,omitempty"`
	Model     string    `json:"model,omitempty"`
	Effort    string    `json:"effort,omitempty"`
}

func validateWorkUpdated(event EventType, raw json.RawMessage) error {
	var data WorkUpdatedData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if !validWorkRole(data.Role) {
		return fmt.Errorf("protocol: %s data.role is not defined", event)
	}
	if !validWorkState(data.State) {
		return fmt.Errorf("protocol: %s data.state is not defined", event)
	}
	if !validWorkPhase(data.Phase) {
		return fmt.Errorf("protocol: %s data.phase is not defined", event)
	}
	terminal := data.State == WorkStateDone || data.State == WorkStateFailed || data.State == WorkStateBlocked
	if terminal != (data.Phase == WorkPhaseComplete) {
		return fmt.Errorf("protocol: %s data.state %q is incompatible with phase %q", event, data.State, data.Phase)
	}
	if err := requireText(event, textField{"step", data.Step}); err != nil {
		return err
	}
	if data.Sequence < 1 {
		return fmt.Errorf("protocol: %s data.sequence must be at least 1", event)
	}
	return validateWorkCorrelation(event, data)
}

// validateWorkCorrelation holds main work to the parent turn alone, and
// subagent work to its task, its child turn and its place among them.
func validateWorkCorrelation(event EventType, data WorkUpdatedData) error {
	switch data.Role {
	case WorkRoleMain:
		if !validID(data.ID, 't') {
			return fmt.Errorf("protocol: %s main data.id must be a canonical t_ ULID", event)
		}
		if data.ChildTurn != "" || data.Index != 0 || data.Total != 0 {
			return fmt.Errorf("protocol: %s main work must omit child correlation", event)
		}
	case WorkRoleSubagent:
		if !validID(data.ID, 'k') {
			return fmt.Errorf("protocol: %s subagent data.id must be a canonical k_ ULID", event)
		}
		if !validID(data.ChildTurn, 't') {
			return fmt.Errorf("protocol: %s subagent data.child_turn must be a canonical t_ ULID", event)
		}
		if data.Index < 1 || data.Total < 1 || data.Index > data.Total {
			return fmt.Errorf("protocol: %s subagent index/total must be valid one-based coordinates", event)
		}
	}
	return nil
}

// CheckpointCreatedData identifies one durable pre-write snapshot without
// exposing backup storage details or file content.
type CheckpointCreatedData struct {
	ID      string `json:"id"`
	Reason  string `json:"reason"`
	Tool    string `json:"tool"`
	Path    string `json:"path"`
	Existed bool   `json:"existed"`
}

func validateCheckpointCreated(event EventType, raw json.RawMessage) error {
	var data struct {
		ID      string `json:"id"`
		Reason  string `json:"reason"`
		Tool    string `json:"tool"`
		Path    string `json:"path"`
		Existed *bool  `json:"existed"`
	}
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if err := requireText(event,
		textField{"id", data.ID},
		textField{"reason", data.Reason},
		textField{"tool", data.Tool},
		textField{"path", data.Path},
	); err != nil {
		return err
	}
	if data.Existed == nil {
		return fmt.Errorf("protocol: %s data.existed must be present and boolean-valued", event)
	}
	return nil
}

// LogLevel is the closed severity vocabulary for non-error diagnostics.
type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
)

func validLogLevel(level LogLevel) bool {
	return level == LogLevelDebug || level == LogLevelInfo || level == LogLevelWarn
}

// LogCode is the closed machine-readable diagnostic vocabulary.
type LogCode string

const (
	LogCodeToolsDropped      LogCode = "tools_dropped"
	LogCodeToolsUnverified   LogCode = "tools_unverified"
	LogCodeModelIgnored      LogCode = "model_ignored"
	LogCodeModelRotated      LogCode = "model_rotated"
	LogCodeEffortClamped     LogCode = "effort_clamped"
	LogCodeEffortUnsupported LogCode = "effort_unsupported"
	LogCodeCacheUnsupported  LogCode = "cache_unsupported"
	LogCodeHistoryTruncated  LogCode = "history_truncated"
	LogCodeHistoryLost       LogCode = "history_lost"
	LogCodeFallbackIgnored   LogCode = "fallback_ignored"
	LogCodeUsageUnavailable  LogCode = "usage_unavailable"
	LogCodeCostUnavailable   LogCode = "cost_unavailable"
	LogCodeParamDropped      LogCode = "param_dropped"
	LogCodeToolCallTruncated LogCode = "tool_call_truncated"
	LogCodeToolIDRewritten   LogCode = "tool_id_rewritten"
	LogCodeDeltasDropped     LogCode = "deltas_dropped"
)

func validLogCode(code LogCode) bool {
	switch code {
	case LogCodeToolsDropped, LogCodeToolsUnverified, LogCodeModelIgnored, LogCodeModelRotated,
		LogCodeEffortClamped, LogCodeEffortUnsupported, LogCodeCacheUnsupported,
		LogCodeHistoryTruncated, LogCodeHistoryLost, LogCodeFallbackIgnored,
		LogCodeUsageUnavailable, LogCodeCostUnavailable, LogCodeParamDropped,
		LogCodeToolCallTruncated, LogCodeToolIDRewritten, LogCodeDeltasDropped:
		return true
	default:
		return false
	}
}

// LogData is one structured non-error diagnostic. Was and Became describe a
// transition only when Field names the affected request or runtime field.
type LogData struct {
	Level   LogLevel `json:"level"`
	Code    LogCode  `json:"code"`
	Field   string   `json:"field,omitempty"`
	Was     string   `json:"was,omitempty"`
	Became  string   `json:"became,omitempty"`
	Message string   `json:"message,omitempty"`
}

func validateLog(event EventType, raw json.RawMessage) error {
	var fields map[string]json.RawMessage
	if err := eventPayload(event, raw, &fields); err != nil {
		return err
	}
	var data LogData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if !validLogLevel(data.Level) {
		return fmt.Errorf("protocol: %s data.level is not defined", event)
	}
	if !validLogCode(data.Code) {
		return fmt.Errorf("protocol: %s data.code is not defined", event)
	}
	for _, field := range []textField{
		{"field", data.Field},
		{"was", data.Was},
		{"became", data.Became},
		{"message", data.Message},
	} {
		if _, present := fields[field.name]; present && field.value == "" {
			return fmt.Errorf("protocol: %s data.%s must be non-empty and string-valued when present", event, field.name)
		}
	}
	_, fieldPresent := fields["field"]
	if _, present := fields["was"]; present && !fieldPresent {
		return fmt.Errorf("protocol: %s data.was requires data.field", event)
	}
	if _, present := fields["became"]; present && !fieldPresent {
		return fmt.Errorf("protocol: %s data.became requires data.field", event)
	}
	return nil
}

// SessionStartedData is the payload of EventSessionStarted.
type SessionStartedData struct {
	Model  string `json:"model"`
	Mode   string `json:"mode"`
	Effort string `json:"effort"`
	CWD    string `json:"cwd"`
}

func validateSessionStarted(event EventType, raw json.RawMessage) error {
	var data SessionStartedData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	return requireText(event,
		textField{"model", data.Model},
		textField{"mode", data.Mode},
		textField{"effort", data.Effort},
		textField{"cwd", data.CWD},
	)
}

// SessionUpdatedData is the payload of EventSessionUpdated. At least one
// known or future field must be present in its wire object.
type SessionUpdatedData struct {
	Model  string `json:"model,omitempty"`
	Mode   string `json:"mode,omitempty"`
	Effort string `json:"effort,omitempty"`
	Title  string `json:"title,omitempty"`
}

func validateSessionUpdated(event EventType, raw json.RawMessage) error {
	var fields map[string]json.RawMessage
	if err := eventPayload(event, raw, &fields); err != nil {
		return err
	}
	if len(fields) == 0 {
		return fmt.Errorf("protocol: %s data must contain at least one field", event)
	}
	var data SessionUpdatedData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	for _, field := range []textField{
		{"model", data.Model},
		{"mode", data.Mode},
		{"effort", data.Effort},
		{"title", data.Title},
	} {
		if _, present := fields[field.name]; present && field.value == "" {
			return fmt.Errorf("protocol: %s data.%s must be non-empty", event, field.name)
		}
	}
	return nil
}

// SessionEndedData is the payload of EventSessionEnded.
type SessionEndedData struct {
	Reason string `json:"reason"`
}

func validateSessionEnded(event EventType, raw json.RawMessage) error {
	var data SessionEndedData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	return requireText(event, textField{"reason", data.Reason})
}

// TurnStartedData is the payload of EventTurnStarted.
type TurnStartedData struct {
	Input  string `json:"input"`
	Model  string `json:"model"`
	Mode   string `json:"mode"`
	Effort string `json:"effort"`
}

func validateTurnStarted(event EventType, raw json.RawMessage) error {
	var data TurnStartedData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	return requireText(event,
		textField{"input", data.Input},
		textField{"model", data.Model},
		textField{"mode", data.Mode},
		textField{"effort", data.Effort},
	)
}

// TurnFinishedData is the payload of EventTurnFinished. RawReason preserves an
// optional provider-specific finish reason without restricting future values.
type TurnFinishedData struct {
	Reason    string `json:"reason"`
	RawReason string `json:"raw_reason,omitempty"`
}

func validateTurnFinished(event EventType, raw json.RawMessage) error {
	var fields map[string]json.RawMessage
	if err := eventPayload(event, raw, &fields); err != nil {
		return err
	}
	var data TurnFinishedData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if err := requireText(event, textField{"reason", data.Reason}); err != nil {
		return err
	}
	if _, present := fields["raw_reason"]; present && data.RawReason == "" {
		return fmt.Errorf("protocol: %s data.raw_reason must be non-empty when present", event)
	}
	return nil
}

// TurnCancelledData is the payload of EventTurnCancelled.
type TurnCancelledData struct {
	Reason string `json:"reason"`
}

func validateTurnCancelled(event EventType, raw json.RawMessage) error {
	var data TurnCancelledData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	return requireText(event, textField{"reason", data.Reason})
}

// ProviderLimitData is the payload of EventProviderLimit: which limit, keyed on
// what, when it lifts if known, and the action kolk took. Kind, scope and
// action are closed vocabularies; the message is already scrubbed.
type ProviderLimitData struct {
	Kind         string `json:"kind"`
	Scope        string `json:"scope"`
	Action       string `json:"action"`
	Model        string `json:"model,omitempty"`
	Connector    string `json:"connector,omitempty"`
	ResetAt      string `json:"reset_at,omitempty"`       // RFC 3339, UTC; absent when unknown
	RetryAfterMs int64  `json:"retry_after_ms,omitempty"` // the provider's own answer, when given
	Message      string `json:"message,omitempty"`
	Source       string `json:"source,omitempty"`
}

var providerLimitKinds = map[string]bool{"subscription_allowance": true, "account_quota": true, "endpoint_capacity": true, "budget_stop": true, "model_refusal": true, "transport": true}
var providerLimitScopes = map[string]bool{"model": true, "account": true, "endpoint": true}
var providerLimitActions = map[string]bool{"retry": true, "rotate": true, "recommend": true, "ask": true, "switch": true, "pause": true, "resume": true, "stop": true}

func validateProviderLimit(event EventType, raw json.RawMessage) error {
	var data ProviderLimitData
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if !providerLimitKinds[data.Kind] {
		return fmt.Errorf("protocol: %s data.kind %q is not a limit kind", event, data.Kind)
	}
	if !providerLimitScopes[data.Scope] {
		return fmt.Errorf("protocol: %s data.scope %q is not a limit scope", event, data.Scope)
	}
	if !providerLimitActions[data.Action] {
		return fmt.Errorf("protocol: %s data.action %q is not a continuity action", event, data.Action)
	}
	return nil
}

// eventPayload decodes one event's data into data, which decides how strictly
// each field is read: a pointer field tells absent from empty.
func eventPayload(event EventType, raw json.RawMessage, data any) error {
	if err := json.Unmarshal(raw, data); err != nil {
		return fmt.Errorf("protocol: %s data: %w", event, err)
	}
	return nil
}

// textField is one string of a payload, under its wire name.
type textField struct{ name, value string }

// requireText refuses the first field that is absent or empty.
func requireText(event EventType, fields ...textField) error {
	for _, field := range fields {
		if field.value == "" {
			return fmt.Errorf("protocol: %s data.%s must be non-empty", event, field.name)
		}
	}
	return nil
}

func validateSubagentCorrelation(event EventType, id, childTurn, mode string) error {
	if !validID(id, 'k') {
		return fmt.Errorf("protocol: %s data.id must be a canonical k_ ULID", event)
	}
	if !validID(childTurn, 't') {
		return fmt.Errorf("protocol: %s data.child_turn must be a canonical t_ ULID", event)
	}
	if mode == "" {
		return fmt.Errorf("protocol: %s data.mode must be non-empty", event)
	}
	return nil
}

// validateToolWorkCorrelation keeps tool events attributable when they belong
// to a concurrent child. Main-tool frames omit both coordinates; a subagent
// frame always carries the task and its child turn together.
func validateToolWorkCorrelation(event EventType, taskID, childTurn string) error {
	if taskID == "" && childTurn == "" {
		return nil
	}
	if taskID == "" || childTurn == "" {
		return fmt.Errorf("protocol: %s tool work correlation requires task_id and child_turn together", event)
	}
	if !validID(taskID, 'k') {
		return fmt.Errorf("protocol: %s data.task_id must be a canonical k_ ULID", event)
	}
	if !validID(childTurn, 't') {
		return fmt.Errorf("protocol: %s data.child_turn must be a canonical t_ ULID", event)
	}
	return nil
}
