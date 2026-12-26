package proroots

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// --- Code Audit ---

// StartCodeAudit starts a 4-pillar + AI Code Audit scan via POST /api/workspaces/{id}/audits.
func (c *Client) StartCodeAudit(ctx context.Context, workspaceID string, opts CodeAuditOptions) (map[string]any, error) {
	seg, err := escapeSegment(workspaceID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodPost, "/api/workspaces/"+seg+"/audits", opts, &out)
	return out, err
}

// ListWorkspaceCodeAudits lists scans for one workspace via GET /api/workspaces/{id}/audits.
func (c *Client) ListWorkspaceCodeAudits(ctx context.Context, workspaceID, branch string, limit int) ([]map[string]any, error) {
	seg, err := escapeSegment(workspaceID)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if branch != "" {
		q.Set("branch", branch)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	path := "/api/workspaces/" + seg + "/audits"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out struct {
		Scans []map[string]any `json:"scans"`
	}
	err = c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out.Scans, err
}

// ListWorkspaceCodeAuditBranches fetches branch audit metadata via GET /api/workspaces/{id}/audits/branches.
func (c *Client) ListWorkspaceCodeAuditBranches(ctx context.Context, workspaceID string) (map[string]any, error) {
	seg, err := escapeSegment(workspaceID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodGet, "/api/workspaces/"+seg+"/audits/branches", nil, &out)
	return out, err
}

// ListCodeAudits lists Code Audit scans across workspaces via GET /api/audits.
func (c *Client) ListCodeAudits(ctx context.Context, workspaceID, branch string, limit int) ([]map[string]any, error) {
	q := url.Values{}
	if workspaceID != "" {
		q.Set("workspace_id", workspaceID)
	}
	if branch != "" {
		q.Set("branch", branch)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	path := "/api/audits"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out struct {
		Scans []map[string]any `json:"scans"`
	}
	err := c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out.Scans, err
}

// GetCodeAudit fetches one Code Audit scan via GET /api/audits/{scanId}.
func (c *Client) GetCodeAudit(ctx context.Context, scanID string) (map[string]any, error) {
	seg, err := escapeSegment(scanID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodGet, "/api/audits/"+seg, nil, &out)
	return out, err
}

// CancelCodeAudit cancels an active Code Audit scan via POST /api/audits/{scanId}/cancel.
func (c *Client) CancelCodeAudit(ctx context.Context, scanID string) (map[string]any, error) {
	seg, err := escapeSegment(scanID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodPost, "/api/audits/"+seg+"/cancel", nil, &out)
	return out, err
}

// ListCodeAuditFindings lists paginated findings for a scan via GET /api/audits/{scanId}/findings.
func (c *Client) ListCodeAuditFindings(ctx context.Context, scanID string, f CodeAuditFindingFilter) (map[string]any, error) {
	seg, err := escapeSegment(scanID)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if f.Pillar != "" {
		q.Set("pillar", f.Pillar)
	}
	if f.Severity != "" {
		q.Set("severity", f.Severity)
	}
	if f.Verdict != "" {
		q.Set("verdict", f.Verdict)
	}
	if f.TriageStatus != "" {
		q.Set("triage_status", f.TriageStatus)
	}
	if f.Path != "" {
		q.Set("path", f.Path)
	}
	if f.CWE != "" {
		q.Set("cwe", f.CWE)
	}
	if f.Query != "" {
		q.Set("q", f.Query)
	}
	if f.IncludeFP {
		q.Set("include_fp", "true")
	}
	if f.OnlyNew {
		q.Set("only_new", "true")
	}
	if f.Limit > 0 {
		q.Set("limit", strconv.Itoa(f.Limit))
	}
	if f.Offset > 0 {
		q.Set("offset", strconv.Itoa(f.Offset))
	}
	path := "/api/audits/" + seg + "/findings"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// TriageCodeAuditFinding updates a finding's triage status via PATCH /api/audits/{scanId}/findings/{findingId}.
func (c *Client) TriageCodeAuditFinding(ctx context.Context, scanID, findingID, triageStatus, note string) (map[string]any, error) {
	sSeg, err := escapeSegment(scanID)
	if err != nil {
		return nil, err
	}
	fSeg, err := escapeSegment(findingID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodPatch, "/api/audits/"+sSeg+"/findings/"+fSeg, map[string]string{
		"triage_status": triageStatus,
		"note":          note,
	}, &out)
	return out, err
}

// RemediateCodeAuditFindings starts an autonomous remediation run via POST /api/audits/{scanId}/remediate.
func (c *Client) RemediateCodeAuditFindings(ctx context.Context, scanID string, opts RemediateCodeAuditOptions) (map[string]any, error) {
	seg, err := escapeSegment(scanID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodPost, "/api/audits/"+seg+"/remediate", opts, &out)
	return out, err
}

// --- Reverse Lab ---

// ListSpecimens lists quarantined Reverse Lab specimens via GET /api/relab/specimens.
func (c *Client) ListSpecimens(ctx context.Context, workspaceID, conversationID string, limit int) ([]map[string]any, error) {
	q := url.Values{}
	if workspaceID != "" {
		q.Set("workspace_id", workspaceID)
	}
	if conversationID != "" {
		q.Set("conversation_id", conversationID)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	path := "/api/relab/specimens"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out struct {
		Specimens []map[string]any `json:"specimens"`
	}
	err := c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out.Specimens, err
}

// IngestSpecimen ingests a binary specimen via POST /api/relab/specimens (JSON mode:
// workspace rel_path, attachment_id, or raw_hex).
func (c *Client) IngestSpecimen(ctx context.Context, opts SpecimenIngestOptions) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodPost, "/api/relab/specimens", opts, &out)
	return out, err
}

// GetSpecimen fetches specimen detail, latest scan, findings, and artifacts via GET /api/relab/specimens/{id}.
func (c *Client) GetSpecimen(ctx context.Context, specimenID string) (map[string]any, error) {
	seg, err := escapeSegment(specimenID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodGet, "/api/relab/specimens/"+seg, nil, &out)
	return out, err
}

// DeleteSpecimen deletes a Reverse Lab specimen via DELETE /api/relab/specimens/{id}.
func (c *Client) DeleteSpecimen(ctx context.Context, specimenID string) error {
	seg, err := escapeSegment(specimenID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodDelete, "/api/relab/specimens/"+seg, nil, nil)
}

// StartSpecimenScan starts a Reverse Lab analysis scan via POST /api/relab/specimens/{id}/scans.
func (c *Client) StartSpecimenScan(ctx context.Context, specimenID string, opts SpecimenScanOptions) (map[string]any, error) {
	seg, err := escapeSegment(specimenID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodPost, "/api/relab/specimens/"+seg+"/scans", opts, &out)
	return out, err
}

// GetSpecimenScan fetches a Reverse Lab scan record via GET /api/relab/scans/{scanId}.
func (c *Client) GetSpecimenScan(ctx context.Context, scanID string) (map[string]any, error) {
	seg, err := escapeSegment(scanID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodGet, "/api/relab/scans/"+seg, nil, &out)
	return out, err
}

// --- Traffic Lab (HTTP/HTTPS/WebSocket Intercept, Rewrite, Repeater & Param Matrix) ---

// GetProxyStatus fetches Traffic Lab status and active session via GET /api/proxy/status.
func (c *Client) GetProxyStatus(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodGet, "/api/proxy/status", nil, &out)
	return out, err
}

// UpdateProxyConfig updates Traffic Lab runtime config via PUT /api/proxy/config.
func (c *Client) UpdateProxyConfig(ctx context.Context, cfg map[string]any) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodPut, "/api/proxy/config", cfg, &out)
	return out, err
}

// ListProxyExchanges lists captured Traffic Lab HTTP/WS exchanges via GET /api/proxy/exchanges.
func (c *Client) ListProxyExchanges(ctx context.Context, f ProxyExchangeFilter) (map[string]any, error) {
	q := url.Values{}
	if f.SessionID != "" {
		q.Set("session_id", f.SessionID)
	}
	if f.ConversationID != "" {
		q.Set("conversation_id", f.ConversationID)
	}
	if f.InScopeOnly {
		q.Set("in_scope", "true")
	}
	if f.Method != "" {
		q.Set("method", f.Method)
	}
	if f.StatusClass != "" {
		q.Set("status_class", f.StatusClass)
	}
	if f.MIMECategory != "" {
		q.Set("mime", f.MIMECategory)
	}
	if f.HideStatic {
		q.Set("hide_static", "true")
	}
	if f.Source != "" {
		q.Set("source", f.Source)
	}
	if f.ModifiedOnly {
		q.Set("modified_only", "true")
	}
	if f.InterceptedOnly {
		q.Set("intercepted_only", "true")
	}
	if f.Query != "" {
		q.Set("q", f.Query)
	}
	if f.Limit > 0 {
		q.Set("limit", strconv.Itoa(f.Limit))
	}
	if f.Offset > 0 {
		q.Set("offset", strconv.Itoa(f.Offset))
	}
	path := "/api/proxy/exchanges"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out map[string]any
	err := c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// GetProxyExchange fetches full original/modified wire details for one exchange via GET /api/proxy/exchanges/{id}.
func (c *Client) GetProxyExchange(ctx context.Context, exchangeID string) (map[string]any, error) {
	seg, err := escapeSegment(exchangeID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodGet, "/api/proxy/exchanges/"+seg, nil, &out)
	return out, err
}

// ListProxyRules lists Traffic Lab match-and-rewrite rules via GET /api/proxy/rules.
func (c *Client) ListProxyRules(ctx context.Context, sessionID string) (map[string]any, error) {
	path := "/api/proxy/rules"
	if sessionID != "" {
		path += "?session_id=" + url.QueryEscape(sessionID)
	}
	var out map[string]any
	err := c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// CreateProxyRule creates a Traffic Lab rewrite rule via POST /api/proxy/rules.
func (c *Client) CreateProxyRule(ctx context.Context, rule map[string]any) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodPost, "/api/proxy/rules", rule, &out)
	return out, err
}

// UpdateProxyRule updates a Traffic Lab rewrite rule via PUT /api/proxy/rules/{id}.
func (c *Client) UpdateProxyRule(ctx context.Context, ruleID string, rule map[string]any) (map[string]any, error) {
	seg, err := escapeSegment(ruleID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodPut, "/api/proxy/rules/"+seg, rule, &out)
	return out, err
}

// DeleteProxyRule deletes a Traffic Lab rewrite rule via DELETE /api/proxy/rules/{id}.
func (c *Client) DeleteProxyRule(ctx context.Context, ruleID string) error {
	seg, err := escapeSegment(ruleID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodDelete, "/api/proxy/rules/"+seg, nil, nil)
}

// ListProxyIntercepts lists held breakpoint intercepts via GET /api/proxy/intercepts.
func (c *Client) ListProxyIntercepts(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodGet, "/api/proxy/intercepts", nil, &out)
	return out, err
}

// DecideProxyIntercept forwards, mutates, or drops a held intercept via POST /api/proxy/intercepts/{id}/decide.
func (c *Client) DecideProxyIntercept(ctx context.Context, holdID string, decision map[string]any) (map[string]any, error) {
	seg, err := escapeSegment(holdID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = c.doJSON(ctx, http.MethodPost, "/api/proxy/intercepts/"+seg+"/decide", decision, &out)
	return out, err
}

// ReplayProxyRequest sends a one-shot repeater request via POST /api/proxy/replay.
func (c *Client) ReplayProxyRequest(ctx context.Context, req map[string]any) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodPost, "/api/proxy/replay", req, &out)
	return out, err
}

// RunProxyParamStudy executes a Parameter Behavior Matrix study via POST /api/proxy/studies.
func (c *Client) RunProxyParamStudy(ctx context.Context, req map[string]any) (map[string]any, error) {
	var out map[string]any
	err := c.doJSON(ctx, http.MethodPost, "/api/proxy/studies", req, &out)
	return out, err
}
