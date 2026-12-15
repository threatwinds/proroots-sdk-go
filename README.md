# Proroots Go SDK (`proroots-sdk-go`)

Thin, MIT-licensed Go SDK for building agentic workflows on top of a running [Proroots](https://github.com/threatwinds/proroots) server (API contract `1`).

## Features

- **Conversations & Agents**: create, fork, compact, undo/redo, upload attachments, switch tool modes & reasoning effort.
- **Client-Contributed Tools**: register native Go functions as conversation-scoped tools executed live by Proroots agents (`DeclareClientTools` + `RunTurn`).
- **Real-Time Streaming & Human-in-the-Loop**: stream WebSocket `RunEvent`s (`StreamRun`), handle scoped tool/browser approvals (`"site"` / `"session"`), and answer structured `question` prompts.
- **Multi-Step Automations**: create, publish, run, stream SSE updates (`StreamAutomationRun`), approve/reject paused steps, and fire HMAC-SHA256 signed webhooks.
- **Transport Safety**: refuses to transmit bearer auth tokens over cleartext `http://` to non-loopback hosts.

## Install

```bash
go get github.com/threatwinds/proroots-sdk-go
```

## Quickstart: Agentic Turn with a Custom Go Tool

```go
package main

import (
	"context"
	"fmt"
	"log"

	proroots "github.com/threatwinds/proroots-sdk-go"
)

func main() {
	ctx := context.Background()
	client := proroots.NewClient(proroots.Options{
		// Defaults to PROROOTS_URL (http://127.0.0.1:8080)
		// and PROROOTS_AUTH_TOKEN / PROROOTS_API_KEY
	})

	cfg, err := client.CheckContract(ctx)
	if err != nil {
		log.Fatal(err)
	}

	conv, err := client.CreateConversation(ctx, "Triage Workflow", "")
	if err != nil {
		log.Fatal(err)
	}
	defer client.ClearClientTools(ctx, conv.ID)

	if err := client.DeclareClientTools(ctx, conv.ID, []proroots.ClientToolDef{{
		Name:        "lookup_ticket",
		Description: "Fetch ticket details by ID",
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"ticket_id": map[string]any{"type": "string"},
			},
			"required": []string{"ticket_id"},
		},
	}}); err != nil {
		log.Fatal(err)
	}

	res, err := client.RunTurn(ctx, proroots.TurnOptions{
		ConversationID: conv.ID,
		AgentID:        cfg.DefaultAgent,
		Content:        "Summarize ticket INC-42 and suggest next steps.",
		ToolHandlers: map[string]proroots.ToolHandler{
			"lookup_ticket": func(ctx context.Context, in map[string]any) (string, error) {
				return fmt.Sprintf(`{"id":%q,"severity":"high","summary":"Elevated 5xx on API"}`, in["ticket_id"]), nil
			},
		},
		OnApproval: func(ctx context.Context, ev proroots.RunEvent) proroots.ApprovalDecision {
			return proroots.ApprovalDecision{Allowed: true, Scope: "session"}
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(res.Text)
}
```

## License

MIT — see [LICENSE](LICENSE).
