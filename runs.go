package proroots

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// RunAgent triggers a one-shot unattended run via POST /api/agents/{id}/run.
func (c *Client) RunAgent(ctx context.Context, agentID, input, conversationID string) (string, error) {
	seg, err := escapeSegment(agentID)
	if err != nil {
		return "", err
	}
	path := "/api/agents/" + seg + "/run"
	if conversationID != "" {
		path += "?conversation_id=" + url.QueryEscape(conversationID)
	}
	var out struct {
		RunID string `json:"run_id"`
	}
	if err := c.doRaw(ctx, http.MethodPost, path, []byte(input), "text/plain; charset=utf-8", nil, &out); err != nil {
		return "", err
	}
	return out.RunID, nil
}

// GetRun fetches GET /api/runs/{id}.
func (c *Client) GetRun(ctx context.Context, runID string) (RunRecord, error) {
	seg, err := escapeSegment(runID)
	if err != nil {
		return RunRecord{}, err
	}
	var out RunRecord
	err = c.doJSON(ctx, http.MethodGet, "/api/runs/"+seg, nil, &out)
	return out, err
}

// ListRuns fetches GET /api/runs.
func (c *Client) ListRuns(ctx context.Context) ([]RunRecord, error) {
	var out []RunRecord
	err := c.doJSON(ctx, http.MethodGet, "/api/runs", nil, &out)
	return out, err
}

// GetRunEvents fetches GET /api/runs/{id}/events (persisted transcript events).
func (c *Client) GetRunEvents(ctx context.Context, runID string) ([]RunEvent, error) {
	seg, err := escapeSegment(runID)
	if err != nil {
		return nil, err
	}
	var out []RunEvent
	err = c.doJSON(ctx, http.MethodGet, "/api/runs/"+seg+"/events", nil, &out)
	return out, err
}

// CancelRun requests cancellation via POST /api/runs/{id}/cancel.
func (c *Client) CancelRun(ctx context.Context, runID string) error {
	seg, err := escapeSegment(runID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodPost, "/api/runs/"+seg+"/cancel", nil, nil)
}

// ApproveToolCall resolves a pending approval_request or browser security permit
// via POST /api/runs/{id}/approve. scope may be "", "site", or "session".
func (c *Client) ApproveToolCall(ctx context.Context, runID, approvalID string, allowed bool, scope string) error {
	seg, err := escapeSegment(runID)
	if err != nil {
		return err
	}
	body := map[string]any{
		"approval_id": approvalID,
		"allowed":     allowed,
	}
	if scope != "" {
		body["scope"] = scope
	}
	return c.doJSON(ctx, http.MethodPost, "/api/runs/"+seg+"/approve", body, nil)
}

// AnswerQuestion delivers an answer to a pending question_request via
// POST /api/runs/{id}/answer-question.
func (c *Client) AnswerQuestion(ctx context.Context, runID, questionID, answer string) error {
	seg, err := escapeSegment(runID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodPost, "/api/runs/"+seg+"/answer-question", map[string]string{
		"question_id": questionID,
		"answer":      answer,
	}, nil)
}

// ResolveClientTool delivers the output or error of a client-contributed tool
// invocation via POST /api/runs/{id}/client-tool-result.
func (c *Client) ResolveClientTool(ctx context.Context, runID, requestID, output, errMsg string) error {
	seg, err := escapeSegment(runID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodPost, "/api/runs/"+seg+"/client-tool-result", map[string]string{
		"request_id": requestID,
		"output":     output,
		"error":      errMsg,
	}, nil)
}

// ResolveClientHook delivers a synchronous PreToolUse or PostToolUse hook
// decision via POST /api/runs/{id}/hook-result.
func (c *Client) ResolveClientHook(ctx context.Context, runID, hookID string, dec HookDecision) error {
	seg, err := escapeSegment(runID)
	if err != nil {
		return err
	}
	action := dec.Action
	if action == "" {
		action = "allow"
	}
	body := map[string]any{
		"hook_id": hookID,
		"action":  action,
	}
	if dec.Reason != "" {
		body["reason"] = dec.Reason
	}
	if dec.UpdatedInput != nil {
		body["updated_input"] = dec.UpdatedInput
	}
	if dec.UpdatedOutput != nil {
		body["updated_output"] = *dec.UpdatedOutput
	}
	if dec.InjectContext != "" {
		body["inject_context"] = dec.InjectContext
	}
	return c.doJSON(ctx, http.MethodPost, "/api/runs/"+seg+"/hook-result", body, nil)
}

func (c *Client) runStreamURL(runID string) (string, error) {
	seg, err := escapeSegment(runID)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return "", fmt.Errorf("proroots: invalid base URL: %w", err)
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "ws":
		u.Scheme = "ws"
	case "https", "wss":
		u.Scheme = "wss"
	default:
		return "", fmt.Errorf("proroots: unsupported scheme %q", u.Scheme)
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/api/runs/" + seg + "/stream"
	u.RawQuery = ""
	return u.String(), nil
}

// StreamRun subscribes to a run's live WebSocket event stream and yields events
// until run_completed, run_failed, socket EOF, or ctx cancellation.
func (c *Client) StreamRun(ctx context.Context, runID string) (<-chan RunEvent, <-chan error, error) {
	if err := c.checkTransportSecurity(); err != nil {
		return nil, nil, err
	}
	endpoint, err := c.runStreamURL(runID)
	if err != nil {
		return nil, nil, err
	}
	var dialOpts *websocket.DialOptions
	if c.authToken != "" {
		dialOpts = &websocket.DialOptions{
			HTTPHeader: http.Header{"Authorization": []string{"Bearer " + c.authToken}},
		}
	}
	conn, _, err := websocket.Dial(ctx, endpoint, dialOpts)
	if err != nil {
		return nil, nil, fmt.Errorf("proroots: dial run stream %s: %w", runID, err)
	}
	conn.SetReadLimit(wsReadLimit)

	evCh := make(chan RunEvent, 64)
	errCh := make(chan error, 1)

	go func() {
		defer close(evCh)
		defer close(errCh)
		defer conn.Close(websocket.StatusNormalClosure, "")
		for {
			var ev RunEvent
			if err := wsjson.Read(ctx, conn, &ev); err != nil {
				if websocket.CloseStatus(err) != websocket.StatusNormalClosure && ctx.Err() == nil {
					errCh <- err
				}
				return
			}
			select {
			case evCh <- ev:
			case <-ctx.Done():
				return
			}
			if ev.Type == EventRunCompleted || ev.Type == EventRunFailed {
				return
			}
		}
	}()
	return evCh, errCh, nil
}

// ToolHandler executes a client-contributed tool locally and returns its output.
type ToolHandler func(ctx context.Context, input map[string]any) (string, error)

// ApprovalDecision is returned by an ApprovalHandler.
type ApprovalDecision struct {
	Allowed bool
	Scope   string // "", "site", or "session"
}

// ApprovalHandler decides whether to allow a pending approval_request.
type ApprovalHandler func(ctx context.Context, ev RunEvent) ApprovalDecision

// QuestionHandler answers a pending question_request (plain text or JSON).
type QuestionHandler func(ctx context.Context, ev RunEvent) (string, error)

// HookHandler intercepts a pre_tool_use or post_tool_use hook_request event.
type HookHandler func(ctx context.Context, ev RunEvent) HookDecision

// TurnOptions configures high-level RunTurn orchestration.
type TurnOptions struct {
	ConversationID string
	AgentID        string
	Content        string
	AttachmentIDs  []string
	// TypedTools registers strongly-typed Go functions (built via NewTypedTool)
	// automatically before the turn and clears them on return.
	TypedTools []TypedTool
	// ToolHandlers maps client-contributed tool names to local Go functions.
	ToolHandlers map[string]ToolHandler
	// OutputSchema requests schema-constrained JSON output (use SchemaFor[T]()).
	OutputSchema map[string]any
	// SystemPrompt overrides the agent's base system prompt for this run only.
	SystemPrompt string
	// ModelRef overrides the agent's model ("provider/model") for this run only.
	ModelRef string
	// AllowedTools narrows the tools available for this run (intersection only).
	// Set HasAllowedTools=true with an empty slice to disable all tools.
	AllowedTools    []string
	HasAllowedTools bool
	// MaxTurns bounds model iterations for this run when > 0.
	MaxTurns int
	// MaxCostUSD bounds cumulative estimated USD spend for this run when > 0.
	MaxCostUSD float64
	// OnPreToolUse intercepts every tool call before permissions and execution.
	OnPreToolUse HookHandler
	// OnPostToolUse intercepts every tool result after execution.
	OnPostToolUse HookHandler
	// OnApproval handles approval_request events (defaults to deny when nil).
	OnApproval ApprovalHandler
	// OnQuestion handles question_request events.
	OnQuestion QuestionHandler
	// OnEvent receives every RunEvent in real time (optional).
	OnEvent func(RunEvent)
}

// TurnResult summarizes a completed agentic turn.
type TurnResult struct {
	RunID            string
	Status           string // "completed" | "failed" | "cancelled"
	Text             string
	Thinking         string
	StructuredOutput json.RawMessage
	Error            string
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	CostUSD          float64
	Turns            int
	DurationMS       int64
	Events           []RunEvent
}

// RunTurn sends a message in a conversation, streams live events, executes any
// registered client-side tool callbacks, handles hook/approval/question callbacks,
// and returns the accumulated TurnResult when the run completes.
func (c *Client) RunTurn(ctx context.Context, opts TurnOptions) (TurnResult, error) {
	handlers := make(map[string]ToolHandler, len(opts.ToolHandlers)+len(opts.TypedTools))
	for k, v := range opts.ToolHandlers {
		handlers[k] = v
	}
	if len(opts.TypedTools) > 0 {
		defs := make([]ClientToolDef, 0, len(opts.TypedTools))
		for _, tt := range opts.TypedTools {
			defs = append(defs, tt.Def)
			handlers[tt.Def.Name] = tt.Handler
		}
		if err := c.DeclareClientTools(ctx, opts.ConversationID, defs); err != nil {
			return TurnResult{}, err
		}
		defer c.ClearClientTools(context.Background(), opts.ConversationID)
	}

	var clientHooks []string
	if opts.OnPreToolUse != nil {
		clientHooks = append(clientHooks, "pre_tool_use")
	}
	if opts.OnPostToolUse != nil {
		clientHooks = append(clientHooks, "post_tool_use")
	}

	runID, err := c.SendMessageWithOptions(ctx, SendMessageOptions{
		ConversationID:  opts.ConversationID,
		AgentID:         opts.AgentID,
		Content:         opts.Content,
		AttachmentIDs:   opts.AttachmentIDs,
		OutputSchema:    opts.OutputSchema,
		SystemPrompt:    opts.SystemPrompt,
		ModelRef:        opts.ModelRef,
		AllowedTools:    opts.AllowedTools,
		HasAllowedTools: opts.HasAllowedTools,
		MaxTurns:        opts.MaxTurns,
		MaxCostUSD:      opts.MaxCostUSD,
		ClientHooks:     clientHooks,
	})
	if err != nil {
		return TurnResult{}, err
	}
	evCh, errCh, err := c.StreamRun(ctx, runID)
	if err != nil {
		return TurnResult{RunID: runID}, err
	}

	res := TurnResult{RunID: runID, Status: "cancelled"}
	var textBuf, thinkBuf strings.Builder
	var wg sync.WaitGroup

	for ev := range evCh {
		res.Events = append(res.Events, ev)
		if opts.OnEvent != nil {
			opts.OnEvent(ev)
		}
		switch ev.Type {
		case EventModelChunk:
			textBuf.WriteString(ev.Content)
		case EventModelThinking:
			thinkBuf.WriteString(ev.Content)
		case EventClientToolRequest:
			wg.Add(1)
			go func(ev RunEvent) {
				defer wg.Done()
				var out, errMsg string
				if handler := handlers[ev.Tool]; handler != nil {
					inMap, _ := ev.Input.(map[string]any)
					if inMap == nil {
						if b, merr := json.Marshal(ev.Input); merr == nil {
							_ = json.Unmarshal(b, &inMap)
						}
					}
					var herr error
					out, herr = handler(ctx, inMap)
					if herr != nil {
						errMsg = herr.Error()
					}
				} else {
					errMsg = fmt.Sprintf("no client tool handler registered for %q", ev.Tool)
				}
				_ = c.ResolveClientTool(ctx, runID, ev.ApprovalID, out, errMsg)
			}(ev)
		case EventHookRequest:
			wg.Add(1)
			go func(ev RunEvent) {
				defer wg.Done()
				dec := HookDecision{Action: "allow"}
				switch ev.HookEvent {
				case "pre_tool_use":
					if opts.OnPreToolUse != nil {
						dec = opts.OnPreToolUse(ctx, ev)
					}
				case "post_tool_use":
					if opts.OnPostToolUse != nil {
						dec = opts.OnPostToolUse(ctx, ev)
					}
				}
				_ = c.ResolveClientHook(ctx, runID, ev.HookID, dec)
			}(ev)
		case EventApprovalRequest:
			wg.Add(1)
			go func(ev RunEvent) {
				defer wg.Done()
				dec := ApprovalDecision{Allowed: false}
				if opts.OnApproval != nil {
					dec = opts.OnApproval(ctx, ev)
				}
				_ = c.ApproveToolCall(ctx, runID, ev.ApprovalID, dec.Allowed, dec.Scope)
			}(ev)
		case EventQuestionRequest:
			wg.Add(1)
			go func(ev RunEvent) {
				defer wg.Done()
				ans := ""
				if opts.OnQuestion != nil {
					if a, qerr := opts.OnQuestion(ctx, ev); qerr == nil {
						ans = a
					}
				}
				_ = c.AnswerQuestion(ctx, runID, ev.QuestionID, ans)
			}(ev)
		case EventRunCompleted:
			res.Status = "completed"
			res.PromptTokens = ev.PromptTokens
			res.CompletionTokens = ev.CompletionTokens
			res.TotalTokens = ev.TotalTokens
			res.CostUSD = ev.CostUSD
			res.Turns = ev.Turns
			res.StructuredOutput = ev.StructuredOutput
			res.DurationMS = ev.DurationMS
		case EventRunFailed:
			res.Status = "failed"
			res.Error = ev.Error
		}
	}
	wg.Wait()

	res.Text = textBuf.String()
	res.Thinking = thinkBuf.String()
	if streamErr := <-errCh; streamErr != nil && res.Status == "cancelled" {
		return res, streamErr
	}
	return res, nil
}
