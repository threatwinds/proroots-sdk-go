package proroots

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestTransportSecurityRefusesCleartextRemoteToken(t *testing.T) {
	c := NewClient(Options{BaseURL: "http://example.com:8080", AuthToken: "secret-token"})
	if _, err := c.GetConfig(context.Background()); err == nil || !strings.Contains(err.Error(), "cleartext") {
		t.Fatalf("expected cleartext refusal, got %v", err)
	}
}

func TestRunTurnWithClientToolsApprovalsAndQuestions(t *testing.T) {
	var (
		mu              sync.Mutex
		declaredTools   []ClientToolDef
		toolResult      map[string]string
		approvalPayload map[string]any
		questionPayload map[string]string
		gotAuth         string
	)
	toolResolved := make(chan struct{})
	approvalResolved := make(chan struct{})
	questionResolved := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotAuth = r.Header.Get("Authorization")
		mu.Unlock()

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/config":
			_ = json.NewEncoder(w).Encode(ServerConfig{Version: "v0.3.9", APIContract: 1, DefaultAgent: "crew-general"})

		case r.Method == http.MethodPost && r.URL.Path == "/api/conversations":
			_ = json.NewEncoder(w).Encode(Conversation{ID: "conv-1", Title: "SDK Test"})

		case r.Method == http.MethodPost && r.URL.Path == "/api/conversations/conv-1/client-tools":
			var req struct {
				Tools []ClientToolDef `json:"tools"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			mu.Lock()
			declaredTools = req.Tools
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)

		case r.Method == http.MethodPost && r.URL.Path == "/api/conversations/conv-1/messages":
			w.WriteHeader(http.StatusAccepted)
			_ = json.NewEncoder(w).Encode(map[string]string{"run_id": "run-1"})

		case r.Method == http.MethodPost && r.URL.Path == "/api/runs/run-1/client-tool-result":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			toolResult = body
			mu.Unlock()
			close(toolResolved)
			w.WriteHeader(http.StatusNoContent)

		case r.Method == http.MethodPost && r.URL.Path == "/api/runs/run-1/approve":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			approvalPayload = body
			mu.Unlock()
			close(approvalResolved)
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})

		case r.Method == http.MethodPost && r.URL.Path == "/api/runs/run-1/answer-question":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			questionPayload = body
			mu.Unlock()
			close(questionResolved)
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})

		case r.Method == http.MethodGet && r.URL.Path == "/api/runs/run-1/stream":
			conn, err := websocket.Accept(w, r, nil)
			if err != nil {
				return
			}
			defer conn.Close(websocket.StatusNormalClosure, "")
			_ = wsjson.Write(r.Context(), conn, RunEvent{Type: EventRunStarted, RunID: "run-1"})
			_ = wsjson.Write(r.Context(), conn, RunEvent{Type: EventModelThinking, RunID: "run-1", Content: "checking... "})
			_ = wsjson.Write(r.Context(), conn, RunEvent{
				Type:       EventClientToolRequest,
				RunID:      "run-1",
				Tool:       "lookup_order",
				ApprovalID: "req-1",
				Input:      map[string]any{"order_id": "ORD-42"},
			})
			<-toolResolved
			_ = wsjson.Write(r.Context(), conn, RunEvent{
				Type:       EventApprovalRequest,
				RunID:      "run-1",
				Tool:       "browser_tabs",
				ApprovalID: "appr-1",
				Input:      map[string]any{"request": "Allow JS on https://example.org?"},
			})
			<-approvalResolved
			_ = wsjson.Write(r.Context(), conn, RunEvent{
				Type:       EventQuestionRequest,
				RunID:      "run-1",
				QuestionID: "q-1",
				Input:      map[string]any{"question": "Ship it?"},
			})
			<-questionResolved
			_ = wsjson.Write(r.Context(), conn, RunEvent{Type: EventModelChunk, RunID: "run-1", Content: "Order ORD-42 shipped."})
			_ = wsjson.Write(r.Context(), conn, RunEvent{Type: EventRunCompleted, RunID: "run-1", PromptTokens: 40, CompletionTokens: 10, TotalTokens: 50, DurationMS: 120})

		case r.Method == http.MethodGet && r.URL.Path == "/api/conversations/missing":
			http.Error(w, "not found", http.StatusNotFound)

		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewClient(Options{BaseURL: srv.URL, AuthToken: "tok-123"})
	ctx := context.Background()

	cfg, err := c.CheckContract(ctx)
	if err != nil || cfg.DefaultAgent != "crew-general" {
		t.Fatalf("CheckContract = (%+v, %v)", cfg, err)
	}
	if _, err := c.GetConversation(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	conv, err := c.CreateConversation(ctx, "SDK Test", "")
	if err != nil {
		t.Fatalf("CreateConversation: %v", err)
	}
	if err := c.DeclareClientTools(ctx, conv.ID, []ClientToolDef{{
		Name:        "lookup_order",
		Description: "Look up an order",
		Schema:      map[string]any{"type": "object"},
	}}); err != nil {
		t.Fatalf("DeclareClientTools: %v", err)
	}

	turn, err := c.RunTurn(ctx, TurnOptions{
		ConversationID: conv.ID,
		AgentID:        "crew-general",
		Content:        "Check order ORD-42",
		ToolHandlers: map[string]ToolHandler{
			"lookup_order": func(ctx context.Context, input map[string]any) (string, error) {
				return fmt.Sprintf("status=shipped id=%v", input["order_id"]), nil
			},
		},
		OnApproval: func(ctx context.Context, ev RunEvent) ApprovalDecision {
			return ApprovalDecision{Allowed: true, Scope: "site"}
		},
		OnQuestion: func(ctx context.Context, ev RunEvent) (string, error) {
			return "yes", nil
		},
	})
	if err != nil {
		t.Fatalf("RunTurn: %v", err)
	}
	if turn.Status != "completed" || turn.Text != "Order ORD-42 shipped." || turn.TotalTokens != 50 {
		t.Fatalf("unexpected TurnResult: %+v", turn)
	}
	if gotAuth != "Bearer tok-123" {
		t.Fatalf("Authorization = %q, want Bearer tok-123", gotAuth)
	}
	if len(declaredTools) != 1 || declaredTools[0].Name != "lookup_order" {
		t.Fatalf("declaredTools = %+v", declaredTools)
	}
	if toolResult["output"] != "status=shipped id=ORD-42" {
		t.Fatalf("toolResult = %+v", toolResult)
	}
	if approvalPayload["scope"] != "site" || approvalPayload["allowed"] != true {
		t.Fatalf("approvalPayload = %+v", approvalPayload)
	}
	if questionPayload["answer"] != "yes" {
		t.Fatalf("questionPayload = %+v", questionPayload)
	}
}

func TestAutomationSSEAndWebhookHMAC(t *testing.T) {
	const secret = "whsec_test_123"
	var verifiedSig bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/hooks/automation/deploy-check":
			body, _ := io.ReadAll(r.Body)
			mac := hmac.New(sha256.New, []byte(secret))
			mac.Write(body)
			want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
			verifiedSig = r.Header.Get("X-Proroots-Signature") == want
			w.WriteHeader(http.StatusAccepted)
			_ = json.NewEncoder(w).Encode(AutomationRun{ID: "arun-1", AutomationID: "deploy-check", Status: "running"})

		case r.Method == http.MethodGet && r.URL.Path == "/api/automation-runs/arun-1/events":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher := w.(http.Flusher)
			_, _ = fmt.Fprint(w, "data: {\"type\":\"snapshot\",\"run\":{\"id\":\"arun-1\",\"status\":\"running\"}}\n\n")
			flusher.Flush()
			_, _ = fmt.Fprint(w, "data: {\"type\":\"run_finished\",\"status\":\"completed\"}\n\n")
			flusher.Flush()
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewClient(Options{BaseURL: srv.URL})
	ctx := context.Background()
	run, err := c.TriggerAutomationWebhook(ctx, "deploy-check", map[string]any{"env": "prod"}, secret)
	if err != nil || run.ID != "arun-1" || !verifiedSig {
		t.Fatalf("TriggerAutomationWebhook = (%+v, %v) verifiedSig=%v", run, err, verifiedSig)
	}
	evCh, errCh, err := c.StreamAutomationRun(ctx, run.ID)
	if err != nil {
		t.Fatalf("StreamAutomationRun: %v", err)
	}
	var types []string
	for ev := range evCh {
		types = append(types, ev.Type)
	}
	if serr := <-errCh; serr != nil {
		t.Fatalf("SSE error: %v", serr)
	}
	if len(types) != 2 || types[0] != "snapshot" || types[1] != "run_finished" {
		t.Fatalf("SSE event types = %v", types)
	}
}
