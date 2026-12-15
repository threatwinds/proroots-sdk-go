// Example: fork a git-backed conversation into two parallel review branches.
//
// Run:
//
//	WORKSPACE_CWD=/path/to/git/repo go run ./examples/fork_branches
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	proroots "github.com/threatwinds/proroots-sdk-go"
)

func main() {
	cwd := os.Getenv("WORKSPACE_CWD")
	if cwd == "" {
		log.Fatal("set WORKSPACE_CWD to a git repository path before running this example")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	client := proroots.NewClient(proroots.Options{})
	cfg, err := client.CheckContract(ctx)
	if err != nil {
		log.Fatal(err)
	}

	base, err := client.CreateConversation(ctx, "Base Review Context", cwd)
	if err != nil {
		log.Fatalf("create base conversation: %v", err)
	}

	// Prime shared context once on the base conversation.
	if _, err := client.RunTurn(ctx, proroots.TurnOptions{
		ConversationID: base.ID,
		AgentID:        cfg.DefaultAgent,
		Content:        "Briefly identify the main modules and entrypoints of this repository.",
	}); err != nil {
		log.Fatalf("prime base: %v", err)
	}

	// Fork into two isolated worktree conversations and fan out concurrently.
	prompts := map[string]string{
		"Security":    "Audit the codebase for auth, injection, or path-traversal risks. Return top 3 findings.",
		"Performance": "Identify the top 3 potential bottlenecks or memory hot spots.",
	}

	var wg sync.WaitGroup
	results := make(map[string]string)
	var mu sync.Mutex

	for label, prompt := range prompts {
		forked, err := client.ForkConversation(ctx, base.ID)
		if err != nil {
			log.Fatalf("fork %s: %v", label, err)
		}
		_ = client.SetConversationTitle(ctx, forked.ID, label+" Branch")

		wg.Add(1)
		go func(label, convID, prompt string) {
			defer wg.Done()
			res, err := client.RunTurn(ctx, proroots.TurnOptions{
				ConversationID: convID,
				AgentID:        cfg.DefaultAgent,
				Content:        prompt,
			})
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				results[label] = fmt.Sprintf("error: %v", err)
				return
			}
			results[label] = res.Text
		}(label, forked.ID, prompt)
	}
	wg.Wait()

	for label, text := range results {
		fmt.Printf("\n=== %s ===\n%s\n", label, text)
	}
}
