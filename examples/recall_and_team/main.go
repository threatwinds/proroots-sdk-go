// Example: query cross-session recall memory and post a message to a team channel.
//
// Run:
//
//	RECALL_QUERY="deployment" CHANNEL_ID=optional-channel-id go run ./examples/recall_and_team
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
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := proroots.NewClient(proroots.Options{})
	if _, err := client.CheckContract(ctx); err != nil {
		log.Fatal(err)
	}

	query := os.Getenv("RECALL_QUERY")
	if query == "" {
		query = "incident"
	}
	hits, err := client.SearchRecall(ctx, query, 5)
	if err != nil {
		log.Fatalf("search recall: %v", err)
	}
	fmt.Printf("Recall hits for %q: %d\n", query, len(hits))
	for _, h := range hits {
		fmt.Printf("  - [%s] %s: %s\n", h.ConversationID, h.Title, h.Snippet)
	}

	channels, err := client.ListChannels(ctx)
	if err != nil {
		log.Fatalf("list channels: %v", err)
	}
	fmt.Printf("\nTeam channels (%d):\n", len(channels))
	for _, ch := range channels {
		fmt.Printf("  - id=%v name=%v\n", ch["id"], ch["name"])
	}

	if channelID := os.Getenv("CHANNEL_ID"); channelID != "" {
		if _, err := client.SendChannelMessage(ctx, channelID, "Automated status check completed from Go SDK."); err != nil {
			log.Fatalf("send channel message: %v", err)
		}
		fmt.Printf("\nPosted message to channel %s\n", channelID)
	}
}
