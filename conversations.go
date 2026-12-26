package proroots

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strconv"
	"strings"
)

// GetConfig fetches GET /api/config.
func (c *Client) GetConfig(ctx context.Context) (ServerConfig, error) {
	var out ServerConfig
	err := c.doJSON(ctx, http.MethodGet, "/api/config", nil, &out)
	return out, err
}

// GetVersion fetches GET /api/public/version (unauthenticated version probe).
func (c *Client) GetVersion(ctx context.Context) (PublicVersion, error) {
	var out PublicVersion
	err := c.doJSON(ctx, http.MethodGet, "/api/public/version", nil, &out)
	return out, err
}

// ListModels fetches GET /api/models.
func (c *Client) ListModels(ctx context.Context) ([]ModelInfo, error) {
	var out []ModelInfo
	err := c.doJSON(ctx, http.MethodGet, "/api/models", nil, &out)
	return out, err
}

// ListAgents fetches GET /api/agents.
func (c *Client) ListAgents(ctx context.Context) ([]Agent, error) {
	var out []Agent
	err := c.doJSON(ctx, http.MethodGet, "/api/agents", nil, &out)
	return out, err
}

// GetAgent fetches GET /api/agents/{id}.
func (c *Client) GetAgent(ctx context.Context, id string) (Agent, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return Agent{}, err
	}
	var out Agent
	err = c.doJSON(ctx, http.MethodGet, "/api/agents/"+seg, nil, &out)
	return out, err
}

// CreateAgentYAML registers or updates an agent via POST /api/agents?id={id}.
func (c *Client) CreateAgentYAML(ctx context.Context, id string, yamlBytes []byte) (Agent, error) {
	path := "/api/agents"
	if id != "" {
		path += "?id=" + url.QueryEscape(id)
	}
	var out Agent
	err := c.doRaw(ctx, http.MethodPost, path, yamlBytes, "application/x-yaml", nil, &out)
	return out, err
}

// DeleteAgent removes an agent via DELETE /api/agents/{id}.
func (c *Client) DeleteAgent(ctx context.Context, id string) error {
	seg, err := escapeSegment(id)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodDelete, "/api/agents/"+seg, nil, nil)
}

// ReloadAgents triggers POST /api/agents/reload.
func (c *Client) ReloadAgents(ctx context.Context) (loaded, failed []string, err error) {
	var out struct {
		Loaded []string `json:"loaded"`
		Failed []string `json:"failed"`
	}
	err = c.doJSON(ctx, http.MethodPost, "/api/agents/reload", nil, &out)
	return out.Loaded, out.Failed, err
}

// CreateConversation creates a new conversation, optionally binding a workspace CWD.
func (c *Client) CreateConversation(ctx context.Context, title, cwd string) (Conversation, error) {
	var created Conversation
	if err := c.doJSON(ctx, http.MethodPost, "/api/conversations", map[string]string{"title": title}, &created); err != nil {
		return Conversation{}, err
	}
	if cwd != "" {
		if err := c.SetConversationCWD(ctx, created.ID, cwd); err != nil {
			_ = c.DeleteConversation(ctx, created.ID)
			return Conversation{}, err
		}
		created.CWD = cwd
	}
	return created, nil
}

// GetConversation fetches GET /api/conversations/{id} including its transcript.
func (c *Client) GetConversation(ctx context.Context, id string) (Conversation, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return Conversation{}, err
	}
	var out Conversation
	err = c.doJSON(ctx, http.MethodGet, "/api/conversations/"+seg, nil, &out)
	return out, err
}

// ListConversations fetches GET /api/conversations with optional cwd and cursor filters.
func (c *Client) ListConversations(ctx context.Context, cwd, cursor string) (ConversationList, error) {
	q := url.Values{}
	if cwd != "" {
		q.Set("cwd", cwd)
	}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	path := "/api/conversations"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var raw json.RawMessage
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &raw); err != nil {
		return ConversationList{}, err
	}
	var env ConversationList
	if err := json.Unmarshal(raw, &env); err == nil && env.Conversations != nil {
		return env, nil
	}
	var bare []Conversation
	if err := json.Unmarshal(raw, &bare); err != nil {
		return ConversationList{}, fmt.Errorf("proroots: decode conversations: %w", err)
	}
	return ConversationList{Conversations: bare}, nil
}

// DeleteConversation deletes DELETE /api/conversations/{id}.
func (c *Client) DeleteConversation(ctx context.Context, id string) error {
	seg, err := escapeSegment(id)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodDelete, "/api/conversations/"+seg, nil, nil)
}

// SetConversationTitle updates PATCH /api/conversations/{id}/title.
func (c *Client) SetConversationTitle(ctx context.Context, id, title string) error {
	seg, err := escapeSegment(id)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodPatch, "/api/conversations/"+seg+"/title", map[string]string{"title": title}, nil)
}

// SetConversationCWD updates PATCH /api/conversations/{id}/cwd.
func (c *Client) SetConversationCWD(ctx context.Context, id, cwd string) error {
	seg, err := escapeSegment(id)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodPatch, "/api/conversations/"+seg+"/cwd", map[string]string{"cwd": cwd}, nil)
}

// SetConversationToolMode updates PATCH /api/conversations/{id}/tool-mode ("auto" or "ask").
func (c *Client) SetConversationToolMode(ctx context.Context, id, mode string) error {
	seg, err := escapeSegment(id)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodPatch, "/api/conversations/"+seg+"/tool-mode", map[string]string{"tool_mode": mode}, nil)
}

// SetConversationReasoningEffort updates PATCH /api/conversations/{id}/reasoning-effort.
func (c *Client) SetConversationReasoningEffort(ctx context.Context, id, effort string) error {
	seg, err := escapeSegment(id)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodPatch, "/api/conversations/"+seg+"/reasoning-effort", map[string]string{"reasoning_effort": effort}, nil)
}

// SetConversationRunMode updates PATCH /api/conversations/{id}/run-mode.
// Valid values are "" (follow workspace default), "sandbox", or "full".
func (c *Client) SetConversationRunMode(ctx context.Context, id, mode string) error {
	seg, err := escapeSegment(id)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodPatch, "/api/conversations/"+seg+"/run-mode", map[string]string{"run_mode": mode}, nil)
}

// SetConversationWorkspace binds a conversation to a workspace ID via PATCH /api/conversations/{id}/workspace.
// Passing "" unbinds the conversation back to an ephemeral workspace.
func (c *Client) SetConversationWorkspace(ctx context.Context, id, workspaceID string) error {
	seg, err := escapeSegment(id)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodPatch, "/api/conversations/"+seg+"/workspace", map[string]string{"workspace_id": workspaceID}, nil)
}

// SetConversationModel arms (or clears with "") the conversation's selected model
// via PATCH /api/conversations/{id}/model.
func (c *Client) SetConversationModel(ctx context.Context, id, modelRef string) error {
	seg, err := escapeSegment(id)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodPatch, "/api/conversations/"+seg+"/model", map[string]string{"model_ref": modelRef}, nil)
}

// SetConversationAgent selects an agent for the conversation via PATCH /api/conversations/{id}/agent.
func (c *Client) SetConversationAgent(ctx context.Context, id, agentID string) error {
	seg, err := escapeSegment(id)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodPatch, "/api/conversations/"+seg+"/agent", map[string]string{"agent_id": agentID}, nil)
}

// ListConversationMessages fetches paginated messages via GET /api/conversations/{id}/messages.
func (c *Client) ListConversationMessages(ctx context.Context, id string, limit int, beforeID int64) (ConversationMessagesPage, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return ConversationMessagesPage{}, err
	}
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if beforeID > 0 {
		q.Set("before_id", strconv.FormatInt(beforeID, 10))
	}
	path := "/api/conversations/" + seg + "/messages"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out ConversationMessagesPage
	err = c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// GetConversationTabs inspects Stateful Workspace tabs and context mode via GET /api/conversations/{id}/tabs.
func (c *Client) GetConversationTabs(ctx context.Context, id string) (ConversationTabsState, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return ConversationTabsState{}, err
	}
	var out ConversationTabsState
	err = c.doJSON(ctx, http.MethodGet, "/api/conversations/"+seg+"/tabs", nil, &out)
	return out, err
}

// GetConversationTabContent reads one Stateful Workspace tab's live viewport via
// GET /api/conversations/{id}/tabs/content?tab_id=...
func (c *Client) GetConversationTabContent(ctx context.Context, id, tabID string) (map[string]any, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(tabID) == "" {
		return nil, fmt.Errorf("proroots: tabID is required")
	}
	path := "/api/conversations/" + seg + "/tabs/content?tab_id=" + url.QueryEscape(tabID)
	var out map[string]any
	err = c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// UpdateConversationTabs performs a tab lifecycle or context-mode operation via
// POST /api/conversations/{id}/tabs and returns the updated ConversationTabsState.
func (c *Client) UpdateConversationTabs(ctx context.Context, id string, req TabActionRequest) (ConversationTabsState, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return ConversationTabsState{}, err
	}
	var out ConversationTabsState
	err = c.doJSON(ctx, http.MethodPost, "/api/conversations/"+seg+"/tabs", req, &out)
	return out, err
}

// SetConversationContextMode sets the per-conversation context engine mode
// ("" for instance default, "classic", or "stateful") via POST /api/conversations/{id}/tabs.
func (c *Client) SetConversationContextMode(ctx context.Context, id, mode string) (ConversationTabsState, error) {
	return c.UpdateConversationTabs(ctx, id, TabActionRequest{
		Action:      "set_mode",
		ContextMode: &mode,
	})
}

// CompactConversation calls POST /api/conversations/{id}/compact.
func (c *Client) CompactConversation(ctx context.Context, id string) (CompactResult, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return CompactResult{}, err
	}
	var out CompactResult
	err = c.doJSON(ctx, http.MethodPost, "/api/conversations/"+seg+"/compact", map[string]any{}, &out)
	return out, err
}

// UndoConversation reverts the most recent file-mutating step in the conversation.
func (c *Client) UndoConversation(ctx context.Context, id string) (SnapshotStepResult, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return SnapshotStepResult{}, err
	}
	var out SnapshotStepResult
	err = c.doJSON(ctx, http.MethodPost, "/api/conversations/"+seg+"/undo", map[string]any{}, &out)
	return out, err
}

// RedoConversation reapplies the most recently undone file step in the conversation.
func (c *Client) RedoConversation(ctx context.Context, id string) (SnapshotStepResult, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return SnapshotStepResult{}, err
	}
	var out SnapshotStepResult
	err = c.doJSON(ctx, http.MethodPost, "/api/conversations/"+seg+"/redo", map[string]any{}, &out)
	return out, err
}

// ForkConversation forks a git-backed conversation into an isolated worktree.
func (c *Client) ForkConversation(ctx context.Context, id string) (Conversation, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return Conversation{}, err
	}
	var out Conversation
	err = c.doJSON(ctx, http.MethodPost, "/api/conversations/"+seg+"/fork", nil, &out)
	return out, err
}

// SendMessage appends a user message to a conversation and starts an agent run,
// returning the new run ID.
func (c *Client) SendMessage(ctx context.Context, conversationID, agentID, content string, attachmentIDs []string) (string, error) {
	return c.SendMessageWithOptions(ctx, SendMessageOptions{
		ConversationID: conversationID,
		AgentID:        agentID,
		Content:        content,
		AttachmentIDs:  attachmentIDs,
	})
}

// SendMessageWithOptions appends a user message and starts a run with optional
// per-turn overrides (OutputSchema, SystemPrompt, ModelRef, AllowedTools,
// MaxTurns, MaxCostUSD, ClientHooks).
func (c *Client) SendMessageWithOptions(ctx context.Context, opts SendMessageOptions) (string, error) {
	seg, err := escapeSegment(opts.ConversationID)
	if err != nil {
		return "", err
	}
	body := map[string]any{
		"agent_id": opts.AgentID,
		"content":  opts.Content,
	}
	if len(opts.AttachmentIDs) > 0 {
		body["attachment_ids"] = opts.AttachmentIDs
	}
	if len(opts.OutputSchema) > 0 {
		body["output_schema"] = opts.OutputSchema
	}
	if opts.SystemPrompt != "" {
		body["system_prompt"] = opts.SystemPrompt
	}
	if opts.ModelRef != "" {
		body["model_ref"] = opts.ModelRef
	}
	if opts.HasAllowedTools || len(opts.AllowedTools) > 0 {
		list := opts.AllowedTools
		if list == nil {
			list = []string{}
		}
		body["allowed_tools"] = list
	}
	if opts.MaxTurns > 0 {
		body["max_turns"] = opts.MaxTurns
	}
	if opts.MaxCostUSD > 0 {
		body["max_cost_usd"] = opts.MaxCostUSD
	}
	if len(opts.ClientHooks) > 0 {
		body["client_hooks"] = opts.ClientHooks
	}
	var out struct {
		RunID string `json:"run_id"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/api/conversations/"+seg+"/messages", body, &out); err != nil {
		return "", err
	}
	if out.RunID == "" {
		return "", fmt.Errorf("proroots: message accepted but server returned no run_id")
	}
	return out.RunID, nil
}

var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, "\\\"")

// UploadAttachment uploads a file attachment to POST /api/conversations/{id}/attachments
// and returns the attachment ID.
func (c *Client) UploadAttachment(ctx context.Context, conversationID, filename, mimeType string, data []byte) (string, error) {
	seg, err := escapeSegment(conversationID)
	if err != nil {
		return "", err
	}
	if err := c.checkTransportSecurity(); err != nil {
		return "", err
	}
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	for i := 0; i < len(mimeType); i++ {
		if (mimeType[i] < 0x20 && mimeType[i] != '\t') || mimeType[i] == 0x7f {
			return "", fmt.Errorf("proroots: invalid mime type %q", mimeType)
		}
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.uploadTimeout)
		defer cancel()
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, quoteEscaper.Replace(filename)))
	h.Set("Content-Type", mimeType)
	part, err := mw.CreatePart(h)
	if err != nil {
		return "", fmt.Errorf("proroots: build upload: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return "", fmt.Errorf("proroots: write upload: %w", err)
	}
	if err := mw.Close(); err != nil {
		return "", fmt.Errorf("proroots: finalize upload: %w", err)
	}

	path := "/api/conversations/" + seg + "/attachments"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, &buf)
	if err != nil {
		return "", fmt.Errorf("proroots: build upload request: %w", err)
	}
	if c.authToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.authToken)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("proroots: POST %s: %w", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", &APIError{Method: http.MethodPost, Path: path, StatusCode: resp.StatusCode, Body: strings.TrimSpace(string(detail))}
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxJSONResponseBytes)).Decode(&out); err != nil {
		return "", fmt.Errorf("proroots: decode attachment response: %w", err)
	}
	return out.ID, nil
}

// ListCommands lists slash commands available for a conversation.
func (c *Client) ListCommands(ctx context.Context, conversationID string) ([]SlashCommandInfo, error) {
	path := "/api/commands"
	if conversationID != "" {
		path += "?conversation_id=" + url.QueryEscape(conversationID)
	}
	var out []SlashCommandInfo
	err := c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// RunSlashCommand invokes POST /api/conversations/{id}/commands and returns the run ID.
func (c *Client) RunSlashCommand(ctx context.Context, conversationID, name, argument string) (string, error) {
	seg, err := escapeSegment(conversationID)
	if err != nil {
		return "", err
	}
	var out struct {
		RunID string `json:"run_id"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/api/conversations/"+seg+"/commands", map[string]string{
		"name":     name,
		"argument": argument,
	}, &out); err != nil {
		return "", err
	}
	return out.RunID, nil
}

// DeclareClientTools registers conversation-scoped custom tools implemented by
// SDK caller code. When an agent invokes one, the run stream emits a
// client_tool_request event that the caller answers via ResolveClientTool (or
// automatically via RunTurn).
func (c *Client) DeclareClientTools(ctx context.Context, conversationID string, defs []ClientToolDef) error {
	seg, err := escapeSegment(conversationID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodPost, "/api/conversations/"+seg+"/client-tools", map[string]any{"tools": defs}, nil)
}

// ClearClientTools removes any client-contributed tools registered on a conversation.
func (c *Client) ClearClientTools(ctx context.Context, conversationID string) error {
	seg, err := escapeSegment(conversationID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodDelete, "/api/conversations/"+seg+"/client-tools", nil, nil)
}
