package proroots

import (
	"encoding/json"
	"time"
)

// ServerConfig is returned by GET /api/config.
type ServerConfig struct {
	Version         string `json:"version"`
	APIContract     int    `json:"api_contract"`
	DefaultAgent    string `json:"default_agent"`
	Channel         string `json:"channel,omitempty"`
	UpdateAvailable bool   `json:"update_available,omitempty"`
	LatestVersion   string `json:"latest_version,omitempty"`
}

// PublicVersion is returned by GET /api/public/version.
type PublicVersion struct {
	Version     string `json:"version"`
	APIContract int    `json:"api_contract"`
}

// Agent describes an agent registered on the Proroots server.
type Agent struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description,omitempty"`
	Model        string   `json:"model,omitempty"`
	ModelRef     string   `json:"model_ref,omitempty"`
	SystemPrompt string   `json:"system_prompt,omitempty"`
	Tools        []string `json:"tools,omitempty"`
}

// ModelInfo describes an available model from GET /api/models.
type ModelInfo struct {
	Ref           string `json:"ref"`
	Provider      string `json:"provider,omitempty"`
	Name          string `json:"name,omitempty"`
	ContextWindow int    `json:"context_window,omitempty"`
}

// ConversationMessage is one persisted message in a conversation transcript.
type ConversationMessage struct {
	ID        int64     `json:"id,omitempty"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	AgentID   string    `json:"agent_id,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

// Conversation describes a conversation thread.
type Conversation struct {
	ID              string                `json:"id"`
	Title           string                `json:"title"`
	CWD             string                `json:"cwd,omitempty"`
	Kind            string                `json:"kind,omitempty"`
	ForkOf          string                `json:"fork_of,omitempty"`
	ToolMode        string                `json:"tool_mode,omitempty"`
	ReasoningEffort string                `json:"reasoning_effort,omitempty"`
	RunMode         string                `json:"run_mode,omitempty"`
	CreatedAt       time.Time             `json:"created_at,omitempty"`
	UpdatedAt       time.Time             `json:"updated_at,omitempty"`
	Messages        []ConversationMessage `json:"messages,omitempty"`
}

// ConversationList is returned by ListConversations.
type ConversationList struct {
	Conversations []Conversation `json:"conversations"`
	NextCursor    string         `json:"next_cursor,omitempty"`
}

// SlashCommandInfo describes a server or workspace slash command template.
type SlashCommandInfo struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ArgumentHint string `json:"argument_hint,omitempty"`
}

// CompactResult is returned by POST /api/conversations/{id}/compact.
type CompactResult struct {
	Summary   string `json:"summary"`
	Compacted int    `json:"compacted"`
}

// SnapshotStepResult is returned by /undo and /redo.
type SnapshotStepResult struct {
	Tool  string   `json:"tool"`
	Paths []string `json:"paths"`
}

// ClientToolDef defines a conversation-scoped tool contributed by SDK code.
type ClientToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Schema      map[string]any `json:"schema,omitempty"`
}

// EventType identifies a run stream event kind.
type EventType string

const (
	EventRunStarted             EventType = "run_started"
	EventModelChunk             EventType = "model_chunk"
	EventModelThinking          EventType = "thinking_chunk"
	EventToolCall               EventType = "tool_call"
	EventToolResult             EventType = "tool_result"
	EventRunCompleted           EventType = "run_completed"
	EventRunFailed              EventType = "run_failed"
	EventDelegateStarted        EventType = "delegate_started"
	EventDelegateCompleted      EventType = "delegate_completed"
	EventDelegateFailed         EventType = "delegate_failed"
	EventApprovalRequest        EventType = "approval_request"
	EventApprovalGranted        EventType = "approval_granted"
	EventApprovalDenied         EventType = "approval_denied"
	EventQuestionRequest        EventType = "question_request"
	EventQuestionAnswered       EventType = "question_answered"
	EventClientToolRequest      EventType = "client_tool_request"
	EventQueuedMessageDelivered EventType = "queued_message_delivered"
	EventMemoryRetrieved        EventType = "memory_retrieved"
	EventHookRequest            EventType = "hook_request"
)

// RunEvent is one event received from GET /api/runs/{id}/stream or /events.
type RunEvent struct {
	Type             EventType `json:"type"`
	RunID            string    `json:"run_id,omitempty"`
	Agent            string    `json:"agent,omitempty"`
	DelegationID     string    `json:"delegation_id,omitempty"`
	ParentID         string    `json:"parent_delegation_id,omitempty"`
	Content          string    `json:"content,omitempty"`
	Tool             string    `json:"tool,omitempty"`
	ToolCallID       string    `json:"tool_call_id,omitempty"`
	Input            any       `json:"input,omitempty"`
	Output           string    `json:"output,omitempty"`
	ApprovalID       string          `json:"approval_id,omitempty"`
	QuestionID       string          `json:"question_id,omitempty"`
	HookID           string          `json:"hook_id,omitempty"`
	HookEvent        string          `json:"hook_event,omitempty"`
	MessageID        int64           `json:"message_id,omitempty"`
	PromptTokens     int             `json:"prompt_tokens,omitempty"`
	CompletionTokens int             `json:"completion_tokens,omitempty"`
	TotalTokens      int             `json:"total_tokens,omitempty"`
	CostUSD          float64         `json:"cost_usd,omitempty"`
	Turns            int             `json:"turns,omitempty"`
	StructuredOutput json.RawMessage `json:"structured_output,omitempty"`
	Error            string          `json:"error,omitempty"`
	DurationMS       int64           `json:"duration_ms,omitempty"`
}

// HookDecision is returned by a PreToolUse or PostToolUse hook handler and
// delivered via POST /api/runs/{id}/hook-result.
type HookDecision struct {
	// Action is "allow" (default when empty), "deny", or "modify".
	Action string `json:"action"`
	// Reason explains why the call was denied when Action == "deny".
	Reason string `json:"reason,omitempty"`
	// UpdatedInput replaces tool arguments on pre_tool_use when Action == "modify".
	UpdatedInput map[string]any `json:"updated_input,omitempty"`
	// UpdatedOutput replaces model-facing output on post_tool_use when Action == "modify".
	UpdatedOutput *string `json:"updated_output,omitempty"`
	// InjectContext appends extra deterministic context onto the tool result sent to the model.
	InjectContext string `json:"inject_context,omitempty"`
}

// SendMessageOptions configures POST /api/conversations/{id}/messages with
// optional per-turn overrides, structured outputs, budgets, and client hooks.
type SendMessageOptions struct {
	ConversationID  string
	AgentID         string
	Content         string
	AttachmentIDs   []string
	OutputSchema    map[string]any
	SystemPrompt    string
	ModelRef        string
	AllowedTools    []string
	HasAllowedTools bool
	MaxTurns        int
	MaxCostUSD      float64
	ClientHooks     []string
}

// RunRecord describes a persisted run from GET /api/runs or /api/runs/{id}.
type RunRecord struct {
	ID             string    `json:"id"`
	AgentID        string    `json:"agent_id"`
	ConversationID string    `json:"conversation_id,omitempty"`
	Trigger        string    `json:"trigger,omitempty"`
	Status         string    `json:"status"`
	Input          string    `json:"input,omitempty"`
	Output         string    `json:"output,omitempty"`
	Error          string    `json:"error,omitempty"`
	StartedAt      time.Time `json:"started_at,omitempty"`
	FinishedAt     time.Time `json:"finished_at,omitempty"`
}

// AutomationRun describes one execution of a Proroots multi-step automation.
type AutomationRun struct {
	ID           string          `json:"id"`
	AutomationID string          `json:"automation_id"`
	Status       string          `json:"status"`
	TriggerKind  string          `json:"trigger_kind,omitempty"`
	DryRun       bool            `json:"dry_run,omitempty"`
	Error        string          `json:"error,omitempty"`
	StartedAt    time.Time       `json:"started_at,omitempty"`
	FinishedAt   time.Time       `json:"finished_at,omitempty"`
	Output       json.RawMessage `json:"output,omitempty"`
}

// AutomationStepRun describes one step inside an AutomationRun.
type AutomationStepRun struct {
	ID         string          `json:"id,omitempty"`
	RunID      string          `json:"run_id,omitempty"`
	StepID     string          `json:"step_id"`
	Type       string          `json:"type,omitempty"`
	Status     string          `json:"status"`
	Output     json.RawMessage `json:"output,omitempty"`
	Error      string          `json:"error,omitempty"`
	StartedAt  time.Time       `json:"started_at,omitempty"`
	FinishedAt time.Time       `json:"finished_at,omitempty"`
}

// AutomationRunDetail combines an AutomationRun and its step runs.
type AutomationRunDetail struct {
	Run   AutomationRun       `json:"run"`
	Steps []AutomationStepRun `json:"steps"`
}

// AutomationEvent is one SSE event from GET /api/automation-runs/{runID}/events.
type AutomationEvent struct {
	Type   string              `json:"type"`
	Run    *AutomationRun      `json:"run,omitempty"`
	Steps  []AutomationStepRun `json:"steps,omitempty"`
	StepID string              `json:"step_id,omitempty"`
	Status string              `json:"status,omitempty"`
	Raw    json.RawMessage     `json:"-"`
}

// RecallHit is one search hit from GET /api/recall.
type RecallHit struct {
	ConversationID string    `json:"conversation_id"`
	Title          string    `json:"title,omitempty"`
	Role           string    `json:"role,omitempty"`
	Snippet        string    `json:"snippet,omitempty"`
	Score          float64   `json:"score,omitempty"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
}
