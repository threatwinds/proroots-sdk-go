// Example: structured JSON output (SchemaFor[T] + DecodeStructured[T]),
// typed tools (NewTypedTool), PreToolUse/PostToolUse hooks, per-turn overrides
// & cost cap, and ConnectOrSpawn.
//
// Run:
//
//	go run ./examples/structured_hooks
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	proroots "github.com/threatwinds/proroots-sdk-go"
)

type ServiceQuery struct {
	Service string `json:"service" desc:"Internal service name"`
}

type TriageSummary struct {
	Severity string   `json:"severity" enum:"low,medium,high,critical"`
	Summary  string   `json:"summary"`
	Actions  []string `json:"actions"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	// Attaches to a running Proroots server or spawns one automatically.
	mc, err := proroots.ConnectOrSpawn(ctx, proroots.SpawnOptions{})
	if err != nil {
		log.Fatalf("connect/spawn failed: %v", err)
	}
	defer mc.Close()

	cfg, err := mc.CheckContract(ctx)
	if err != nil {
		log.Fatal(err)
	}
	conv, err := mc.CreateConversation(ctx, "Structured Triage + Hooks", "")
	if err != nil {
		log.Fatal(err)
	}

	healthTool := proroots.NewTypedTool("service_health", "Check live service status",
		func(_ context.Context, in ServiceQuery) (string, error) {
			return fmt.Sprintf(`{"service":%q,"status":"degraded","error_rate":0.08}`, in.Service), nil
		})

	res, err := mc.RunTurn(ctx, proroots.TurnOptions{
		ConversationID: conv.ID,
		AgentID:        cfg.DefaultAgent,
		Content:        "Check service_health for payments-api and return a structured triage report.",
		TypedTools:     []proroots.TypedTool{healthTool},
		OutputSchema:   proroots.SchemaFor[TriageSummary](),
		SystemPrompt:   "You are an SRE triage assistant. Base your report strictly on tool outputs.",
		MaxTurns:       5,
		MaxCostUSD:     0.25,
		OnPreToolUse: func(_ context.Context, ev proroots.RunEvent) proroots.HookDecision {
			if ev.Tool == "shell" {
				return proroots.HookDecision{Action: "deny", Reason: "shell disabled during triage"}
			}
			return proroots.HookDecision{Action: "allow"}
		},
		OnPostToolUse: func(_ context.Context, ev proroots.RunEvent) proroots.HookDecision {
			return proroots.HookDecision{
				Action:        "allow",
				InjectContext: fmt.Sprintf("Audit note: tool %s output verified at %s", ev.Tool, time.Now().UTC().Format(time.RFC3339)),
			}
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	report, err := proroots.DecodeStructured[TriageSummary](res)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Severity: %s | Summary: %s | Turns: %d | Cost: $%.4f\n",
		report.Severity, report.Summary, res.Turns, res.CostUSD)
}
