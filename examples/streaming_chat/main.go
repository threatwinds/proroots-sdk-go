// Example: streaming chat with attachment upload and real-time event display.
//
// Run:
//
//	PROROOTS_URL=http://127.0.0.1:8080 go run ./examples/streaming_chat
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	proroots "github.com/threatwinds/proroots-sdk-go"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	client := proroots.NewClient(proroots.Options{})

	cfg, err := client.CheckContract(ctx)
	if err != nil {
		log.Fatalf("server check failed: %v", err)
	}
	fmt.Printf("Connected to Proroots %s (default agent: %s)\n", cfg.Version, cfg.DefaultAgent)

	conv, err := client.CreateConversation(ctx, "Go Streaming Example", os.Getenv("WORKSPACE_CWD"))
	if err != nil {
		log.Fatalf("create conversation: %v", err)
	}

	// Upload an inline text attachment for the agent to analyze.
	sampleLog := []byte("2026-12-15T10:01:02Z ERROR edge-eu upstream 502 latency_ms=4210\n" +
		"2026-12-15T10:01:05Z WARN edge-eu retry succeeded attempt=2\n")
	attID, err := client.UploadAttachment(ctx, conv.ID, "edge.log", "text/plain", sampleLog)
	if err != nil {
		log.Fatalf("upload attachment: %v", err)
	}

	res, err := client.RunTurn(ctx, proroots.TurnOptions{
		ConversationID: conv.ID,
		AgentID:        cfg.DefaultAgent,
		Content:        "Inspect the attached log snippet and give a two-bullet summary.",
		AttachmentIDs:  []string{attID},
		OnEvent: func(ev proroots.RunEvent) {
			switch ev.Type {
			case proroots.EventModelThinking:
				fmt.Fprintf(os.Stderr, "\033[2m%s\033[0m", ev.Content)
			case proroots.EventModelChunk:
				fmt.Print(ev.Content)
			case proroots.EventToolCall:
				fmt.Fprintf(os.Stderr, "\n[tool] calling %s\n", ev.Tool)
			}
		},
	})
	if err != nil {
		log.Fatalf("run turn: %v", err)
	}

	fmt.Printf("\n\nStatus: %s | Tokens: %d (prompt=%d, completion=%d) | Duration: %dms\n",
		res.Status, res.TotalTokens, res.PromptTokens, res.CompletionTokens, res.DurationMS)
}
