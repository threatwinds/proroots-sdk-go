package proroots

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type weatherInput struct {
	City  string `json:"city" desc:"Target city name"`
	Units string `json:"units,omitempty" enum:"celsius,fahrenheit"`
}

type triageReport struct {
	Severity string `json:"severity" enum:"low,medium,high"`
	Summary  string `json:"summary"`
}

func TestSchemaForAndNewTypedTool(t *testing.T) {
	schema := SchemaFor[weatherInput]()
	props, _ := schema["properties"].(map[string]any)
	city, _ := props["city"].(map[string]any)
	units, _ := props["units"].(map[string]any)
	if city["type"] != "string" || city["description"] != "Target city name" {
		t.Fatalf("unexpected city schema: %#v", city)
	}
	enumVals, _ := units["enum"].([]any)
	if len(enumVals) != 2 || enumVals[0] != "celsius" {
		t.Fatalf("unexpected units enum: %#v", units)
	}
	req, _ := schema["required"].([]string)
	if len(req) != 1 || req[0] != "city" {
		t.Fatalf("unexpected required fields: %#v", req)
	}

	tt := NewTypedTool("get_weather", "Get city weather", func(_ context.Context, in weatherInput) (string, error) {
		return in.City + ":" + in.Units, nil
	})
	out, err := tt.Handler(context.Background(), map[string]any{"city": "Madrid", "units": "celsius"})
	if err != nil || out != "Madrid:celsius" {
		t.Fatalf("typed tool handler = %q, %v", out, err)
	}
}

func TestRunTurnStructuredOutputOverridesHooksAndConnectOrSpawn(t *testing.T) {
	var (
		mu             sync.Mutex
		sentMsg        map[string]any
		hookResults    []map[string]any
		clearedTools   bool
		preHookDone    = make(chan struct{})
		postHookDone   = make(chan struct{})
		toolResultDone = make(chan struct{})
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/public/version":
			_ = json.NewEncoder(w).Encode(PublicVersion{Version: "0.4.0", APIContract: 1})
		case r.Method == http.MethodPost && r.URL.Path == "/api/conversations/c1/client-tools":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/conversations/c1/client-tools":
			mu.Lock()
			clearedTools = true
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/api/conversations/c1/messages":
			mu.Lock()
			_ = json.NewDecoder(r.Body).Decode(&sentMsg)
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"run_id": "run-v2"})
		case r.Method == http.MethodPost && r.URL.Path == "/api/runs/run-v2/hook-result":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			hookResults = append(hookResults, body)
			mu.Unlock()
			if body["hook_id"] == "h-pre" {
				close(preHookDone)
			} else if body["hook_id"] == "h-post" {
				close(postHookDone)
			}
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/api/runs/run-v2/client-tool-result":
			close(toolResultDone)
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == "/api/runs/run-v2/stream":
			conn, err := websocket.Accept(w, r, nil)
			if err != nil {
				return
			}
			defer conn.Close(websocket.StatusNormalClosure, "")
			ctx := r.Context()
			_ = wsjson.Write(ctx, conn, RunEvent{Type: EventHookRequest, RunID: "run-v2", HookID: "h-pre", HookEvent: "pre_tool_use", Tool: "get_weather", Input: map[string]any{"city": "Paris"}})
			<-preHookDone
			_ = wsjson.Write(ctx, conn, RunEvent{Type: EventClientToolRequest, RunID: "run-v2", ApprovalID: "ct-1", Tool: "get_weather", Input: map[string]any{"city": "Madrid"}})
			<-toolResultDone
			_ = wsjson.Write(ctx, conn, RunEvent{Type: EventHookRequest, RunID: "run-v2", HookID: "h-post", HookEvent: "post_tool_use", Tool: "get_weather", Output: "sunny"})
			<-postHookDone
			_ = wsjson.Write(ctx, conn, RunEvent{Type: EventModelChunk, Content: `{"severity":"high","summary":"502 spike"}`})
			_ = wsjson.Write(ctx, conn, RunEvent{
				Type:             EventRunCompleted,
				PromptTokens:     100,
				CompletionTokens: 25,
				TotalTokens:      125,
				CostUSD:          0.0042,
				Turns:            2,
				StructuredOutput: json.RawMessage(`{"severity":"high","summary":"502 spike"}`),
				DurationMS:       88,
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	// ConnectOrSpawn should attach to the running mock server without spawning.
	mc, err := ConnectOrSpawn(context.Background(), SpawnOptions{BaseURL: srv.URL, AuthToken: "tok"})
	if err != nil {
		t.Fatalf("ConnectOrSpawn failed: %v", err)
	}
	defer mc.Close()
	if mc.Spawned() {
		t.Fatal("expected ConnectOrSpawn to attach to existing server, not spawn")
	}

	editedOut := "sunny (verified)"
	res, err := mc.RunTurn(context.Background(), TurnOptions{
		ConversationID: "c1",
		AgentID:        "a1",
		Content:        "Triage alert",
		TypedTools: []TypedTool{
			NewTypedTool("get_weather", "Weather lookup", func(_ context.Context, in weatherInput) (string, error) {
				return "sunny in " + in.City, nil
			}),
		},
		OutputSchema: SchemaFor[triageReport](),
		SystemPrompt: "Be strict.",
		ModelRef:     "openai/gpt-4o",
		AllowedTools: []string{"get_weather"},
		MaxTurns:     5,
		MaxCostUSD:   0.50,
		OnPreToolUse: func(_ context.Context, _ RunEvent) HookDecision {
			return HookDecision{Action: "modify", UpdatedInput: map[string]any{"city": "Madrid"}}
		},
		OnPostToolUse: func(_ context.Context, _ RunEvent) HookDecision {
			return HookDecision{Action: "modify", UpdatedOutput: &editedOut, InjectContext: "checked"}
		},
	})
	if err != nil {
		t.Fatalf("RunTurn failed: %v", err)
	}
	if res.Turns != 2 || res.CostUSD != 0.0042 {
		t.Fatalf("unexpected turns/cost: turns=%d cost=%v", res.Turns, res.CostUSD)
	}
	report, err := DecodeStructured[triageReport](res)
	if err != nil || report.Severity != "high" || !strings.Contains(report.Summary, "502") {
		t.Fatalf("DecodeStructured = %+v, %v", report, err)
	}

	mu.Lock()
	defer mu.Unlock()
	if !clearedTools {
		t.Fatal("expected TypedTools to clear on exit")
	}
	if sentMsg["system_prompt"] != "Be strict." || sentMsg["model_ref"] != "openai/gpt-4o" {
		t.Fatalf("sent message missing overrides: %#v", sentMsg)
	}
	if len(hookResults) != 2 {
		t.Fatalf("expected 2 hook results, got %d", len(hookResults))
	}
}
