// Example: native Go client-contributed tools, scoped approval policy, and question handling.
//
// Run:
//
//	PROROOTS_URL=http://127.0.0.1:8080 go run ./examples/client_tools
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	proroots "github.com/threatwinds/proroots-sdk-go"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	client := proroots.NewClient(proroots.Options{})
	cfg, err := client.CheckContract(ctx)
	if err != nil {
		log.Fatal(err)
	}

	conv, err := client.CreateConversation(ctx, "Client Tools & Approvals", "")
	if err != nil {
		log.Fatal(err)
	}
	// Always clear conversation-scoped client tools on exit.
	defer client.ClearClientTools(context.Background(), conv.ID)

	// Put the conversation in "ask" mode so tool approvals exercise OnApproval.
	if err := client.SetConversationToolMode(ctx, conv.ID, "ask"); err != nil {
		log.Printf("warning: set tool mode: %v", err)
	}

	tools := []proroots.ClientToolDef{
		{
			Name:        "lookup_incident",
			Description: "Fetch live incident details from our internal tracker by ID",
			Schema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"incident_id": map[string]any{"type": "string", "description": "e.g. INC-42"},
				},
				"required": []string{"incident_id"},
			},
		},
		{
			Name:        "check_service_slo",
			Description: "Return current error budget burn rate for a named service",
			Schema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"service": map[string]any{"type": "string"},
				},
				"required": []string{"service"},
			},
		},
	}
	if err := client.DeclareClientTools(ctx, conv.ID, tools); err != nil {
		log.Fatalf("declare client tools: %v", err)
	}

	res, err := client.RunTurn(ctx, proroots.TurnOptions{
		ConversationID: conv.ID,
		AgentID:        cfg.DefaultAgent,
		Content:        "Investigate incident INC-42, check the affected service's SLO burn rate, and recommend next steps.",
		ToolHandlers: map[string]proroots.ToolHandler{
			"lookup_incident": func(ctx context.Context, in map[string]any) (string, error) {
				id, _ := in["incident_id"].(string)
				b, _ := json.Marshal(map[string]any{
					"id":       id,
					"service":  "edge-gateway",
					"severity": "sev2",
					"summary":  "Elevated 502 responses in EU-West after deploy #814",
				})
				return string(b), nil
			},
			"check_service_slo": func(ctx context.Context, in map[string]any) (string, error) {
				svc, _ := in["service"].(string)
				b, _ := json.Marshal(map[string]any{
					"service":       svc,
					"burn_rate_1h":  6.4,
					"budget_remain": "41%",
				})
				return string(b), nil
			},
		},
		OnApproval: func(ctx context.Context, ev proroots.RunEvent) proroots.ApprovalDecision {
			// Deny shell commands; grant read-only / browser actions for the session.
			if ev.Tool == "shell" {
				fmt.Printf("[policy] denied tool %s\n", ev.Tool)
				return proroots.ApprovalDecision{Allowed: false}
			}
			fmt.Printf("[policy] approved tool %s (scope=session)\n", ev.Tool)
			return proroots.ApprovalDecision{Allowed: true, Scope: "session"}
		},
		OnQuestion: func(ctx context.Context, ev proroots.RunEvent) (string, error) {
			fmt.Printf("[question] %s\n", ev.Content)
			return "Keep actions read-only; do not roll back yet.", nil
		},
	})
	if err != nil {
		log.Fatalf("run turn: %v", err)
	}

	fmt.Println(res.Text)
}
