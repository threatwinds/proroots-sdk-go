package proroots

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ListAutomations fetches GET /api/automations.
func (c *Client) ListAutomations(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]any
	err := c.doJSON(ctx, http.MethodGet, "/api/automations", nil, &out)
	return out, err
}

// GetAutomation fetches GET /api/automations/{id}.
func (c *Client) GetAutomation(ctx context.Context, id string) (map[string]any, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodGet, "/api/automations/"+seg, nil, &out)
	return out, err
}

// CreateAutomation creates an automation via POST /api/automations.
func (c *Client) CreateAutomation(ctx context.Context, payload map[string]any) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodPost, "/api/automations", payload, &out)
	return out, err
}

// UpdateAutomation updates an automation via PUT /api/automations/{id}.
func (c *Client) UpdateAutomation(ctx context.Context, id string, payload map[string]any) (map[string]any, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodPut, "/api/automations/"+seg, payload, &out)
	return out, err
}

// DeleteAutomation deletes DELETE /api/automations/{id}.
func (c *Client) DeleteAutomation(ctx context.Context, id string) error {
	seg, err := escapeSegment(id)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodDelete, "/api/automations/"+seg, nil, nil)
}

// PublishAutomation publishes the draft of an automation via POST /api/automations/{id}/publish.
func (c *Client) PublishAutomation(ctx context.Context, id string) (map[string]any, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodPost, "/api/automations/"+seg+"/publish", nil, &out)
	return out, err
}

// RunAutomationOptions configures POST /api/automations/{id}/run.
type RunAutomationOptions struct {
	Inputs   map[string]any `json:"inputs,omitempty"`
	DryRun   bool           `json:"dry_run,omitempty"`
	UseDraft bool           `json:"use_draft,omitempty"`
}

// RunAutomation triggers an automation run and returns the created AutomationRun.
func (c *Client) RunAutomation(ctx context.Context, id string, opts RunAutomationOptions) (AutomationRun, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return AutomationRun{}, err
	}
	var out AutomationRun
	err = c.doJSON(ctx, http.MethodPost, "/api/automations/"+seg+"/run", opts, &out)
	return out, err
}

// ListAutomationRuns lists runs for an automation via GET /api/automations/{id}/runs.
func (c *Client) ListAutomationRuns(ctx context.Context, id, status string, limit int) ([]AutomationRun, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if status != "" {
		q.Set("status", status)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	path := "/api/automations/" + seg + "/runs"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out []AutomationRun
	err = c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// GetAutomationRun fetches GET /api/automation-runs/{runID}.
func (c *Client) GetAutomationRun(ctx context.Context, runID string) (AutomationRunDetail, error) {
	seg, err := escapeSegment(runID)
	if err != nil {
		return AutomationRunDetail{}, err
	}
	var out AutomationRunDetail
	err = c.doJSON(ctx, http.MethodGet, "/api/automation-runs/"+seg, nil, &out)
	return out, err
}

// CancelAutomationRun cancels a running automation via POST /api/automation-runs/{runID}/cancel.
func (c *Client) CancelAutomationRun(ctx context.Context, runID string) error {
	seg, err := escapeSegment(runID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodPost, "/api/automation-runs/"+seg+"/cancel", nil, nil)
}

// ApproveAutomationRun approves a paused approval step via POST /api/automation-runs/{runID}/approve.
func (c *Client) ApproveAutomationRun(ctx context.Context, runID, note string) (AutomationRun, error) {
	seg, err := escapeSegment(runID)
	if err != nil {
		return AutomationRun{}, err
	}
	var out AutomationRun
	err = c.doJSON(ctx, http.MethodPost, "/api/automation-runs/"+seg+"/approve", map[string]string{"note": note}, &out)
	return out, err
}

// RejectAutomationRun rejects a paused approval step via POST /api/automation-runs/{runID}/reject.
func (c *Client) RejectAutomationRun(ctx context.Context, runID, note string) (AutomationRun, error) {
	seg, err := escapeSegment(runID)
	if err != nil {
		return AutomationRun{}, err
	}
	var out AutomationRun
	err = c.doJSON(ctx, http.MethodPost, "/api/automation-runs/"+seg+"/reject", map[string]string{"note": note}, &out)
	return out, err
}

// TriggerAutomationWebhook fires POST /api/hooks/automation/{id}. When
// webhookSecret is non-empty, signs the JSON payload with HMAC-SHA256 in the
// X-Proroots-Signature header.
func (c *Client) TriggerAutomationWebhook(ctx context.Context, id string, payload any, webhookSecret string) (AutomationRun, error) {
	seg, err := escapeSegment(id)
	if err != nil {
		return AutomationRun{}, err
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return AutomationRun{}, fmt.Errorf("proroots: encode webhook payload: %w", err)
	}
	var headers map[string]string
	if webhookSecret != "" {
		mac := hmac.New(sha256.New, []byte(webhookSecret))
		mac.Write(raw)
		headers = map[string]string{
			"X-Proroots-Signature": "sha256=" + hex.EncodeToString(mac.Sum(nil)),
		}
	}
	var out AutomationRun
	err = c.doRaw(ctx, http.MethodPost, "/api/hooks/automation/"+seg, raw, "application/json", headers, &out)
	return out, err
}

// StreamAutomationRun subscribes to SSE events from GET /api/automation-runs/{runID}/events.
func (c *Client) StreamAutomationRun(ctx context.Context, runID string) (<-chan AutomationEvent, <-chan error, error) {
	if err := c.checkTransportSecurity(); err != nil {
		return nil, nil, err
	}
	seg, err := escapeSegment(runID)
	if err != nil {
		return nil, nil, err
	}
	path := "/api/automation-runs/" + seg + "/events"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Accept", "text/event-stream")
	if c.authToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.authToken)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("proroots: GET %s: %w", path, err)
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, nil, &APIError{Method: http.MethodGet, Path: path, StatusCode: resp.StatusCode, Body: strings.TrimSpace(string(detail))}
	}

	evCh := make(chan AutomationEvent, 32)
	errCh := make(chan error, 1)
	go func() {
		defer close(evCh)
		defer close(errCh)
		defer resp.Body.Close()
		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64<<10), 4<<20)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "" {
				continue
			}
			var ev AutomationEvent
			if err := json.Unmarshal([]byte(data), &ev); err != nil {
				continue
			}
			ev.Raw = json.RawMessage(data)
			select {
			case evCh <- ev:
			case <-ctx.Done():
				return
			}
			if ev.Type == "run_finished" {
				return
			}
		}
		if err := scanner.Err(); err != nil && ctx.Err() == nil {
			errCh <- err
		}
	}()
	return evCh, errCh, nil
}

// SearchRecall searches cross-session memory via GET /api/recall?q=...
func (c *Client) SearchRecall(ctx context.Context, query string, limit int) ([]RecallHit, error) {
	q := url.Values{"q": {query}}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var out []RecallHit
	err := c.doJSON(ctx, http.MethodGet, "/api/recall?"+q.Encode(), nil, &out)
	return out, err
}

// ListTeam fetches GET /api/team.
func (c *Client) ListTeam(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodGet, "/api/team", nil, &out)
	return out, err
}

// ListChannels fetches GET /api/team/channels.
func (c *Client) ListChannels(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]any
	err := c.doJSON(ctx, http.MethodGet, "/api/team/channels", nil, &out)
	return out, err
}

// SendChannelMessage posts a message to a team channel via POST /api/team/channels/{id}/messages.
func (c *Client) SendChannelMessage(ctx context.Context, channelID, content string) (map[string]any, error) {
	seg, err := escapeSegment(channelID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodPost, "/api/team/channels/"+seg+"/messages", map[string]string{"content": content}, &out)
	return out, err
}
