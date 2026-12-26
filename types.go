package proroots

import (
	"encoding/json"
	"time"
)

// Standard built-in agent IDs on a Proroots runtime.
const (
	AgentGeneral = "crew-general"
	AgentPlan    = "plan"
	AgentExplore = "explore"
)

// ServerConfig is returned by GET /api/config.
type ServerConfig struct {
	Version            string `json:"version"`
	APIContract        int    `json:"api_contract"`
	DefaultAgent       string `json:"default_agent"`
	DefaultModel       string `json:"default_model,omitempty"`
	NeedsSetup         bool   `json:"needs_setup,omitempty"`
	CrewDone           bool   `json:"crew_done,omitempty"`
	Channel            string `json:"channel,omitempty"`
	UpdateAvailable    bool   `json:"update_available,omitempty"`
	LatestVersion      string `json:"latest_version,omitempty"`
	BrowserEngine      string `json:"browser_engine,omitempty"`
	BrowserProfileMode string `json:"browser_profile_mode,omitempty"`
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

// ActiveRunInfo identifies an in-flight run attached to a conversation.
type ActiveRunInfo struct {
	RunID   string `json:"run_id"`
	AgentID string `json:"agent_id"`
}

// Conversation describes a conversation thread.
type Conversation struct {
	ID                 string                `json:"id"`
	Title              string                `json:"title"`
	CWD                string                `json:"cwd,omitempty"`
	WorkspaceID        string                `json:"workspace_id,omitempty"`
	EphemeralWorkspace string                `json:"ephemeral_workspace,omitempty"`
	Kind               string                `json:"kind,omitempty"`
	ForkOf             string                `json:"fork_of,omitempty"`
	AgentID            string                `json:"agent_id,omitempty"`
	ModelRef           string                `json:"model_ref,omitempty"`
	ContextMode        string                `json:"context_mode,omitempty"`
	ToolMode           string                `json:"tool_mode,omitempty"`
	ReasoningEffort    string                `json:"reasoning_effort,omitempty"`
	RunMode            string                `json:"run_mode,omitempty"`
	Archived           bool                  `json:"archived,omitempty"`
	Bookmarked         bool                  `json:"bookmarked,omitempty"`
	Tags               []string              `json:"tags,omitempty"`
	CreatedAt          time.Time             `json:"created_at,omitempty"`
	UpdatedAt          time.Time             `json:"updated_at,omitempty"`
	Messages           []ConversationMessage `json:"messages,omitempty"`
	HasMoreMessages    bool                  `json:"has_more_messages,omitempty"`
	TotalMessages      int                   `json:"total_messages,omitempty"`
	ActiveRun          *ActiveRunInfo        `json:"active_run,omitempty"`
}

// ConversationMessagesPage is returned by GET /api/conversations/{id}/messages.
type ConversationMessagesPage struct {
	Messages      []ConversationMessage `json:"messages"`
	HasMore       bool                  `json:"has_more"`
	TotalMessages int                   `json:"total_messages"`
}

// TabDescriptor describes one live Stateful Workspace tab (editor, terminal,
// Python REPL, web reader, or browser).
type TabDescriptor struct {
	TabID      string `json:"tab_id"`
	Kind       string `json:"kind"`
	Title      string `json:"title,omitempty"`
	Path       string `json:"path,omitempty"`
	URL        string `json:"url,omitempty"`
	OffsetLine int    `json:"offset_line,omitempty"`
	LimitLines int    `json:"limit_lines,omitempty"`
	TotalLines int    `json:"total_lines,omitempty"`
	Pinned     bool   `json:"pinned,omitempty"`
	UpdatedAt  string `json:"updated_at,omitempty"`
}

// ConversationTabsState is returned by GET/POST /api/conversations/{id}/tabs.
type ConversationTabsState struct {
	Enabled         bool            `json:"enabled"`
	ContextMode     string          `json:"context_mode"`
	EffectiveMode   string          `json:"effective_mode"`
	Tabs            []TabDescriptor `json:"tabs"`
	EstimatedTokens int             `json:"estimated_tokens"`
	Limits          map[string]any  `json:"limits,omitempty"`
}

// TabActionRequest configures POST /api/conversations/{id}/tabs.
type TabActionRequest struct {
	// Action is one of "set_mode", "open_file", "scroll", "pin", "unpin",
	// "close", "clear", "reset_terminal", or "reset_repl".
	Action      string  `json:"action"`
	ContextMode *string `json:"context_mode,omitempty"`
	TabID       string  `json:"tab_id,omitempty"`
	Path        string  `json:"path,omitempty"`
	Offset      int     `json:"offset,omitempty"`
	Limit       int     `json:"limit,omitempty"`
	Pinned      bool    `json:"pinned,omitempty"`
	Kind        string  `json:"kind,omitempty"`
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
	EventTabUpdated             EventType = "tab_updated"
)

// RunEvent is one event received from GET /api/runs/{id}/stream or /events.
type RunEvent struct {
	Sequence         int             `json:"sequence,omitempty"`
	Type             EventType       `json:"type"`
	RunID            string          `json:"run_id,omitempty"`
	Agent            string          `json:"agent,omitempty"`
	DelegationID     string          `json:"delegation_id,omitempty"`
	ParentID         string          `json:"parent_delegation_id,omitempty"`
	Content          string          `json:"content,omitempty"`
	Tool             string          `json:"tool,omitempty"`
	ToolCallID       string          `json:"tool_call_id,omitempty"`
	Input            any             `json:"input,omitempty"`
	Output           string          `json:"output,omitempty"`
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
	Receipt          string          `json:"receipt,omitempty"`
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

// Workspace describes a registered project workspace from /api/workspaces.
type Workspace struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	Path              string    `json:"path"`
	Sandbox           bool      `json:"sandbox,omitempty"`
	SandboxImage      string    `json:"sandbox_image,omitempty"`
	SandboxSetup      string    `json:"sandbox_setup,omitempty"`
	ConversationCount int       `json:"conversation_count,omitempty"`
	IsRepo            bool      `json:"is_repo,omitempty"`
	CreatedAt         time.Time `json:"created_at,omitempty"`
	UpdatedAt         time.Time `json:"updated_at,omitempty"`
}

// WorkspaceOptions configures POST /api/workspaces or PATCH /api/workspaces/{id}.
type WorkspaceOptions struct {
	Name         string  `json:"name,omitempty"`
	Path         string  `json:"path,omitempty"`
	Sandbox      *bool   `json:"sandbox,omitempty"`
	SandboxImage *string `json:"sandbox_image,omitempty"`
	SandboxSetup *string `json:"sandbox_setup,omitempty"`
}

// Teammate describes an autonomous Crew teammate from /api/team/teammates.
type Teammate struct {
	ID                 string           `json:"id"`
	Name               string           `json:"name"`
	AgentID            string           `json:"agent_id"`
	WorkspaceID        string           `json:"workspace_id,omitempty"`
	HomeConversationID string           `json:"home_conversation_id,omitempty"`
	Paused             bool             `json:"paused,omitempty"`
	StructureAccess    string           `json:"structure_access,omitempty"`
	Instructions       string           `json:"instructions,omitempty"`
	Skills             []string         `json:"skills,omitempty"`
	ReportsTo          string           `json:"reports_to,omitempty"`
	Tier               string           `json:"tier,omitempty"`
	Role               string           `json:"role,omitempty"`
	Department         string           `json:"department,omitempty"`
	CanNotifyHuman     string           `json:"can_notify_human,omitempty"`
	Schedules          []map[string]any `json:"schedules,omitempty"`
}

// HireTeammateOptions configures POST /api/team/teammates.
type HireTeammateOptions struct {
	Name            string `json:"name"`
	AgentID         string `json:"agent_id,omitempty"`
	CategoryID      string `json:"category_id,omitempty"`
	TemplateMember  string `json:"template_member,omitempty"`
	ModelRef        string `json:"model_ref,omitempty"`
	WorkspaceID     string `json:"workspace_id,omitempty"`
	StructureAccess string `json:"structure_access,omitempty"`
	ReportsTo       string `json:"reports_to,omitempty"`
	Tier            string `json:"tier,omitempty"`
	Role            string `json:"role,omitempty"`
	Department      string `json:"department,omitempty"`
	CanNotifyHuman  string `json:"can_notify_human,omitempty"`
}

// CloneTeammateOptions configures POST /api/team/teammates/{id}/clone.
type CloneTeammateOptions struct {
	Name        string  `json:"name"`
	WorkspaceID *string `json:"workspace_id,omitempty"`
	Role        *string `json:"role,omitempty"`
}

// CrewProvisionOptions configures POST /api/admin/crew/provision.
type CrewProvisionOptions struct {
	Categories        []string `json:"categories"`
	Teammates         []string `json:"teammates,omitempty"`
	ModelRef          string   `json:"model_ref,omitempty"`
	WorkspaceID       string   `json:"workspace_id,omitempty"`
	NameSuffix        string   `json:"name_suffix,omitempty"`
	SkipAlwaysGeneral bool     `json:"skip_always_general,omitempty"`
}

// HireCrewTeammateOptions configures POST /api/admin/crew/teammates/{name}/hire.
type HireCrewTeammateOptions struct {
	ModelRef    string `json:"model_ref,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty"`
	NameSuffix  string `json:"name_suffix,omitempty"`
	CustomName  string `json:"custom_name,omitempty"`
}

// Memory describes a standing global or agent-scoped memory.
type Memory struct {
	ID        string    `json:"id"`
	AgentID   string    `json:"agent_id,omitempty"`
	Content   string    `json:"content"`
	Status    string    `json:"status,omitempty"`
	Source    string    `json:"source,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// UserProfile describes the standing owner profile at /api/user-profile.
type UserProfile struct {
	Content      string    `json:"content"`
	DraftContent string    `json:"draft_content,omitempty"`
	UpdatedAt    time.Time `json:"updated_at,omitempty"`
}

// KnowledgeSearchOptions filters GET /api/knowledge.
type KnowledgeSearchOptions struct {
	Query             string
	Domain            string
	Language          string
	Kind              string
	Tag               string
	Space             string
	WorkspaceID       string
	TeammateID        string
	AgentID           string
	VerifiedOnly      bool
	IncludeSuperseded bool
	ExpandRelated     bool
	Limit             int
	Offset            int
}

// CodeAuditOptions configures POST /api/workspaces/{id}/audits.
type CodeAuditOptions struct {
	ScanMode          string   `json:"scan_mode,omitempty"`
	TargetBranch      string   `json:"target_branch,omitempty"`
	BaseRef           string   `json:"base_ref,omitempty"`
	ProfileID         string   `json:"profile_id,omitempty"`
	QualityGateID     string   `json:"quality_gate_id,omitempty"`
	Subpath           string   `json:"subpath,omitempty"`
	Paths             []string `json:"paths,omitempty"`
	ModelRef          string   `json:"model_ref,omitempty"`
	AgentID           string   `json:"agent_id,omitempty"`
	RunCoverage       *bool    `json:"run_coverage,omitempty"`
	UseCache          *bool    `json:"use_cache,omitempty"`
	VerifyPaths       *bool    `json:"verify_paths,omitempty"`
	SynthesizeChains  *bool    `json:"synthesize_chains,omitempty"`
	IncludeTests      *bool    `json:"include_tests,omitempty"`
	UseWorktree       *bool    `json:"use_worktree,omitempty"`
	FailOnQualityGate *bool    `json:"fail_on_quality_gate,omitempty"`
}

// CodeAuditFindingFilter filters GET /api/audits/{scanId}/findings.
type CodeAuditFindingFilter struct {
	Pillar       string
	Severity     string
	Verdict      string
	TriageStatus string
	Path         string
	CWE          string
	Query        string
	IncludeFP    bool
	OnlyNew      bool
	Limit        int
	Offset       int
}

// RemediateCodeAuditOptions configures POST /api/audits/{scanId}/remediate.
type RemediateCodeAuditOptions struct {
	ChainID     string   `json:"chain_id,omitempty"`
	FindingIDs  []string `json:"finding_ids,omitempty"`
	AgentID     string   `json:"agent_id,omitempty"`
	ModelRef    string   `json:"model_ref,omitempty"`
	UseWorktree *bool    `json:"use_worktree,omitempty"`
}

// SpecimenIngestOptions configures JSON ingestion at POST /api/relab/specimens.
type SpecimenIngestOptions struct {
	WorkspaceID    string `json:"workspace_id,omitempty"`
	ConversationID string `json:"conversation_id,omitempty"`
	RelPath        string `json:"rel_path,omitempty"`
	AttachmentID   string `json:"attachment_id,omitempty"`
	RawHex         string `json:"raw_hex,omitempty"`
	Name           string `json:"name,omitempty"`
	OpsecMode      string `json:"opsec_mode,omitempty"`
	ForceFormat    string `json:"force_format,omitempty"`
	ShellcodeArch  string `json:"shellcode_arch,omitempty"`
	BaseVA         string `json:"base_va,omitempty"`
}

// SpecimenScanOptions configures POST /api/relab/specimens/{id}/scans.
type SpecimenScanOptions struct {
	ModelRef         string `json:"model_ref,omitempty"`
	Focus            string `json:"focus,omitempty"`
	MaxAIFunctions   int    `json:"max_ai_functions,omitempty"`
	UseCache         *bool  `json:"use_cache,omitempty"`
	RunEnhancers     *bool  `json:"run_enhancers,omitempty"`
	AutoUnpack       *bool  `json:"auto_unpack,omitempty"`
	GenerateYARA     *bool  `json:"generate_yara,omitempty"`
	DistillKnowledge *bool  `json:"distill_knowledge,omitempty"`
}

// ProxyExchangeFilter filters GET /api/proxy/exchanges.
type ProxyExchangeFilter struct {
	SessionID       string
	ConversationID  string
	InScopeOnly     bool
	Method          string
	StatusClass     string
	MIMECategory    string
	HideStatic      bool
	Source          string
	ModifiedOnly    bool
	InterceptedOnly bool
	Query           string
	Limit           int
	Offset          int
}
