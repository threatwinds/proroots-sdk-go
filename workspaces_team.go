package proroots

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// --- Workspaces ---

// ListWorkspaces fetches GET /api/workspaces.
func (c *Client) ListWorkspaces(ctx context.Context) ([]Workspace, error) {
	var out []Workspace
	err := c.doJSON(ctx, http.MethodGet, "/api/workspaces", nil, &out)
	return out, err
}

// GetWorkspace fetches GET /api/workspaces/{id}.
func (c *Client) GetWorkspace(ctx context.Context, workspaceID string) (Workspace, error) {
	seg, err := escapeSegment(workspaceID)
	if err != nil {
		return Workspace{}, err
	}
	var out Workspace
	err = c.doJSON(ctx, http.MethodGet, "/api/workspaces/"+seg, nil, &out)
	return out, err
}

// CreateWorkspace creates a project workspace via POST /api/workspaces.
func (c *Client) CreateWorkspace(ctx context.Context, opts WorkspaceOptions) (Workspace, error) {
	var out Workspace
	err := c.doJSON(ctx, http.MethodPost, "/api/workspaces", opts, &out)
	return out, err
}

// UpdateWorkspace updates a project workspace via PATCH /api/workspaces/{id}.
func (c *Client) UpdateWorkspace(ctx context.Context, workspaceID string, opts WorkspaceOptions) (Workspace, error) {
	seg, err := escapeSegment(workspaceID)
	if err != nil {
		return Workspace{}, err
	}
	var out Workspace
	err = c.doJSON(ctx, http.MethodPatch, "/api/workspaces/"+seg, opts, &out)
	return out, err
}

// DeleteWorkspace removes a project workspace reference via DELETE /api/workspaces/{id}.
func (c *Client) DeleteWorkspace(ctx context.Context, workspaceID string) error {
	seg, err := escapeSegment(workspaceID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodDelete, "/api/workspaces/"+seg, nil, nil)
}

// --- Team, Multi-Project Crew, Channels, Work Orders & Peer Threads ---

// HireTeammate hires a teammate onto the team via POST /api/team/teammates.
// Supports hiring from any of the 15 Crew categories (CategoryID / TemplateMember)
// or a direct AgentID, optionally bound to a WorkspaceID desk.
func (c *Client) HireTeammate(ctx context.Context, opts HireTeammateOptions) (Teammate, error) {
	var out Teammate
	err := c.doJSON(ctx, http.MethodPost, "/api/team/teammates", opts, &out)
	return out, err
}

// CloneTeammate clones an existing teammate under a new @handle (and optional
// target WorkspaceID desk) via POST /api/team/teammates/{id}/clone.
func (c *Client) CloneTeammate(ctx context.Context, teammateID string, opts CloneTeammateOptions) (Teammate, error) {
	seg, err := escapeSegment(teammateID)
	if err != nil {
		return Teammate{}, err
	}
	var out Teammate
	err = c.doJSON(ctx, http.MethodPost, "/api/team/teammates/"+seg+"/clone", opts, &out)
	return out, err
}

// GetTeammate fetches GET /api/team/teammates/{id}.
func (c *Client) GetTeammate(ctx context.Context, teammateID string) (Teammate, error) {
	seg, err := escapeSegment(teammateID)
	if err != nil {
		return Teammate{}, err
	}
	var out Teammate
	err = c.doJSON(ctx, http.MethodGet, "/api/team/teammates/"+seg, nil, &out)
	return out, err
}

// UpdateTeammate updates a teammate's fields (such as paused, workspace_id,
// instructions, skills, or org role) via PUT /api/team/teammates/{id}.
func (c *Client) UpdateTeammate(ctx context.Context, teammateID string, patch map[string]any) (Teammate, error) {
	seg, err := escapeSegment(teammateID)
	if err != nil {
		return Teammate{}, err
	}
	var out Teammate
	err = c.doJSON(ctx, http.MethodPut, "/api/team/teammates/"+seg, patch, &out)
	return out, err
}

// DeleteTeammate deletes a paused teammate via DELETE /api/team/teammates/{id}.
func (c *Client) DeleteTeammate(ctx context.Context, teammateID string) error {
	seg, err := escapeSegment(teammateID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodDelete, "/api/team/teammates/"+seg, nil, nil)
}

// CreateChannel creates a team channel via POST /api/team/channels.
func (c *Client) CreateChannel(ctx context.Context, name, description, workspaceID string) (map[string]any, error) {
	body := map[string]any{
		"name":        name,
		"description": description,
	}
	if workspaceID != "" {
		body["workspace_id"] = workspaceID
	}
	var out map[string]any
	err := c.doJSON(ctx, http.MethodPost, "/api/team/channels", body, &out)
	return out, err
}

// GetChannel fetches GET /api/team/channels/{id}.
func (c *Client) GetChannel(ctx context.Context, channelID string) (map[string]any, error) {
	seg, err := escapeSegment(channelID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodGet, "/api/team/channels/"+seg, nil, &out)
	return out, err
}

// ListChannelMessages fetches messages in a channel via GET /api/team/channels/{id}/messages.
func (c *Client) ListChannelMessages(ctx context.Context, channelID string, limit int, beforeID int64) ([]ConversationMessage, error) {
	seg, err := escapeSegment(channelID)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if beforeID > 0 {
		q.Set("before_id", strconv.FormatInt(beforeID, 10))
	}
	path := "/api/team/channels/" + seg + "/messages"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var raw json.RawMessage
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &raw); err != nil {
		return nil, err
	}
	var page ConversationMessagesPage
	if err := json.Unmarshal(raw, &page); err == nil && page.Messages != nil {
		return page.Messages, nil
	}
	var list []ConversationMessage
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// SetChannelWorkspace binds a shared workspace to a channel via PUT /api/team/channels/{id}/workspace.
func (c *Client) SetChannelWorkspace(ctx context.Context, channelID, workspaceID string) (map[string]any, error) {
	seg, err := escapeSegment(channelID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodPut, "/api/team/channels/"+seg+"/workspace", map[string]string{"workspace_id": workspaceID}, &out)
	return out, err
}

// AddChannelMember seats a teammate in a channel via POST /api/team/channels/{id}/members.
func (c *Client) AddChannelMember(ctx context.Context, channelID, teammateID, role string) error {
	seg, err := escapeSegment(channelID)
	if err != nil {
		return err
	}
	body := map[string]string{
		"kind":   "teammate",
		"ref_id": teammateID,
	}
	if role != "" {
		body["role"] = role
	}
	return c.doJSON(ctx, http.MethodPost, "/api/team/channels/"+seg+"/members", body, nil)
}

// RemoveChannelMember unseats a teammate from a channel via DELETE /api/team/channels/{id}/members/teammate/{ref_id}.
func (c *Client) RemoveChannelMember(ctx context.Context, channelID, teammateID string) error {
	cSeg, err := escapeSegment(channelID)
	if err != nil {
		return err
	}
	tSeg, err := escapeSegment(teammateID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodDelete, "/api/team/channels/"+cSeg+"/members/teammate/"+tSeg, nil, nil)
}

// DeleteChannel deletes a channel via DELETE /api/team/channels/{id}.
func (c *Client) DeleteChannel(ctx context.Context, channelID string) error {
	seg, err := escapeSegment(channelID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodDelete, "/api/team/channels/"+seg, nil, nil)
}

// ListWorkOrders fetches delegated work orders via GET /api/team/work-orders.
func (c *Client) ListWorkOrders(ctx context.Context, status, teammateID, batchID string) ([]map[string]any, error) {
	q := url.Values{}
	if status != "" {
		q.Set("status", status)
	}
	if teammateID != "" {
		q.Set("teammate_id", teammateID)
	}
	if batchID != "" {
		q.Set("batch_id", batchID)
	}
	path := "/api/team/work-orders"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out struct {
		WorkOrders []map[string]any `json:"work_orders"`
	}
	err := c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out.WorkOrders, err
}

// ListPeerThreads fetches 1:1 teammate-to-teammate threads via GET /api/team/peer-threads.
func (c *Client) ListPeerThreads(ctx context.Context) ([]map[string]any, error) {
	var out struct {
		PeerThreads []map[string]any `json:"peer_threads"`
	}
	err := c.doJSON(ctx, http.MethodGet, "/api/team/peer-threads", nil, &out)
	return out.PeerThreads, err
}

// GetPeerThreadMessages fetches messages from a 1:1 teammate peer thread via GET /api/team/peer-threads/{id}/messages.
func (c *Client) GetPeerThreadMessages(ctx context.Context, threadID string, limit int) (map[string]any, error) {
	seg, err := escapeSegment(threadID)
	if err != nil {
		return nil, err
	}
	path := "/api/team/peer-threads/" + seg + "/messages"
	if limit > 0 {
		path += "?limit=" + strconv.Itoa(limit)
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// GetCrewCatalog fetches all 15 built-in Crew categories and bench personas via GET /api/admin/crew.
func (c *Client) GetCrewCatalog(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]any
	err := c.doJSON(ctx, http.MethodGet, "/api/admin/crew", nil, &out)
	return out, err
}

// ProvisionCrew provisions Crew categories and bench teammates via POST /api/admin/crew/provision.
func (c *Client) ProvisionCrew(ctx context.Context, opts CrewProvisionOptions) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodPost, "/api/admin/crew/provision", opts, &out)
	return out, err
}

// HireCrewTeammate hires a specific Crew bench persona (optionally with a project suffix or custom name)
// via POST /api/admin/crew/teammates/{name}/hire.
func (c *Client) HireCrewTeammate(ctx context.Context, templateName string, opts HireCrewTeammateOptions) (map[string]any, error) {
	seg, err := escapeSegment(templateName)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodPost, "/api/admin/crew/teammates/"+seg+"/hire", opts, &out)
	return out, err
}

// --- Cognitive Memory, Profile & Hybrid Knowledge Graph ---

// GetUserProfile fetches GET /api/user-profile.
func (c *Client) GetUserProfile(ctx context.Context) (UserProfile, error) {
	var out UserProfile
	err := c.doJSON(ctx, http.MethodGet, "/api/user-profile", nil, &out)
	return out, err
}

// SaveUserProfile updates POST /api/user-profile.
func (c *Client) SaveUserProfile(ctx context.Context, content string) (UserProfile, error) {
	var out UserProfile
	err := c.doJSON(ctx, http.MethodPost, "/api/user-profile", map[string]string{"content": content}, &out)
	return out, err
}

// ListMemories lists global standing memories via GET /api/memories.
func (c *Client) ListMemories(ctx context.Context) ([]Memory, error) {
	var out []Memory
	err := c.doJSON(ctx, http.MethodGet, "/api/memories", nil, &out)
	return out, err
}

// CreateMemory creates an active global standing memory via POST /api/memories.
func (c *Client) CreateMemory(ctx context.Context, content string) (Memory, error) {
	var out Memory
	err := c.doJSON(ctx, http.MethodPost, "/api/memories", map[string]string{"content": content}, &out)
	return out, err
}

// ApproveMemory approves a pending memory draft via POST /api/memories/{id}/approve.
func (c *Client) ApproveMemory(ctx context.Context, memoryID string) (Memory, error) {
	seg, err := escapeSegment(memoryID)
	if err != nil {
		return Memory{}, err
	}
	var out Memory
	err = c.doJSON(ctx, http.MethodPost, "/api/memories/"+seg+"/approve", nil, &out)
	return out, err
}

// DeleteMemory deletes a global standing memory via DELETE /api/memories/{id}.
func (c *Client) DeleteMemory(ctx context.Context, memoryID string) error {
	seg, err := escapeSegment(memoryID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodDelete, "/api/memories/"+seg, nil, nil)
}

// ListAgentMemories lists direct-agent standing memories via GET /api/agents/{id}/memories.
func (c *Client) ListAgentMemories(ctx context.Context, agentID string) ([]Memory, error) {
	seg, err := escapeSegment(agentID)
	if err != nil {
		return nil, err
	}
	var out []Memory
	err = c.doJSON(ctx, http.MethodGet, "/api/agents/"+seg+"/memories", nil, &out)
	return out, err
}

// CreateAgentMemory creates a direct-agent standing memory via POST /api/agents/{id}/memories.
func (c *Client) CreateAgentMemory(ctx context.Context, agentID, content string) (Memory, error) {
	seg, err := escapeSegment(agentID)
	if err != nil {
		return Memory{}, err
	}
	var out Memory
	err = c.doJSON(ctx, http.MethodPost, "/api/agents/"+seg+"/memories", map[string]string{"content": content}, &out)
	return out, err
}

// SearchKnowledge queries the Hybrid Knowledge Graph (FTS5 + sqlite-vec) via GET /api/knowledge.
func (c *Client) SearchKnowledge(ctx context.Context, opts KnowledgeSearchOptions) (map[string]any, error) {
	q := url.Values{}
	if opts.Query != "" {
		q.Set("q", opts.Query)
	}
	if opts.Domain != "" {
		q.Set("domain", opts.Domain)
	}
	if opts.Language != "" {
		q.Set("language", opts.Language)
	}
	if opts.Kind != "" {
		q.Set("kind", opts.Kind)
	}
	if opts.Tag != "" {
		q.Set("tag", opts.Tag)
	}
	if opts.Space != "" {
		q.Set("space", opts.Space)
	}
	if opts.WorkspaceID != "" {
		q.Set("workspace_id", opts.WorkspaceID)
	}
	if opts.TeammateID != "" {
		q.Set("teammate_id", opts.TeammateID)
	}
	if opts.AgentID != "" {
		q.Set("agent_id", opts.AgentID)
	}
	if opts.VerifiedOnly {
		q.Set("verified", "true")
	}
	if opts.IncludeSuperseded {
		q.Set("include_superseded", "true")
	}
	if opts.ExpandRelated {
		q.Set("expand_related", "true")
	}
	if opts.Limit > 0 {
		q.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.Offset > 0 {
		q.Set("offset", strconv.Itoa(opts.Offset))
	}
	path := "/api/knowledge"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out map[string]any
	err := c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// GetKnowledgeStats fetches GET /api/knowledge/stats.
func (c *Client) GetKnowledgeStats(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodGet, "/api/knowledge/stats", nil, &out)
	return out, err
}

// GetKnowledge fetches one knowledge entry via GET /api/knowledge/{id}.
func (c *Client) GetKnowledge(ctx context.Context, entryID string) (map[string]any, error) {
	seg, err := escapeSegment(entryID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodGet, "/api/knowledge/"+seg, nil, &out)
	return out, err
}

// CreateKnowledge saves a knowledge entry via POST /api/knowledge.
func (c *Client) CreateKnowledge(ctx context.Context, payload map[string]any) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodPost, "/api/knowledge", payload, &out)
	return out, err
}

// DeleteKnowledge deletes a knowledge entry via DELETE /api/knowledge/{id}.
func (c *Client) DeleteKnowledge(ctx context.Context, entryID string) error {
	seg, err := escapeSegment(entryID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodDelete, "/api/knowledge/"+seg, nil, nil)
}

// GetKnowledgeGraph fetches nodes and edges from GET /api/knowledge/graph.
func (c *Client) GetKnowledgeGraph(ctx context.Context, space string, limit int) (map[string]any, error) {
	q := url.Values{}
	if space != "" {
		q.Set("space", space)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	path := "/api/knowledge/graph"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out map[string]any
	err := c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out, err
}
