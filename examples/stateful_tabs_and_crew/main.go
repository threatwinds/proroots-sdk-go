// Example: auto-discover a running desktop/headless Proroots instance via
// runtime.json, enable Stateful Workspace Tail tabs, inspect Workspaces,
// browse the 15-category Crew catalog, and query the Hybrid Knowledge Graph.
//
// Run:
//
//	go run ./examples/stateful_tabs_and_crew
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	proroots "github.com/threatwinds/proroots-sdk-go"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	mc, err := proroots.ConnectOrSpawn(ctx, proroots.SpawnOptions{})
	if err != nil {
		log.Fatalf("connect/spawn: %v", err)
	}
	defer mc.Close()

	cfg, err := mc.CheckContract(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Connected to Proroots %s at %s (default_agent=%s)\n", cfg.Version, mc.BaseURL(), cfg.DefaultAgent)

	workspaces, err := mc.ListWorkspaces(ctx)
	if err != nil {
		log.Fatalf("list workspaces: %v", err)
	}
	fmt.Printf("Registered workspaces: %d\n", len(workspaces))

	catalog, err := mc.GetCrewCatalog(ctx)
	if err != nil {
		log.Fatalf("get crew catalog: %v", err)
	}
	fmt.Printf("Crew categories available: %d\n", len(catalog))

	conv, err := mc.CreateConversation(ctx, "Stateful Tabs Demo", "")
	if err != nil {
		log.Fatalf("create conversation: %v", err)
	}
	defer mc.DeleteConversation(context.Background(), conv.ID)

	tabsState, err := mc.SetConversationContextMode(ctx, conv.ID, "stateful")
	if err != nil {
		log.Fatalf("set context mode: %v", err)
	}
	fmt.Printf("Conversation %s effective context mode: %s (open tabs: %d)\n",
		conv.ID, tabsState.EffectiveMode, len(tabsState.Tabs))

	kStats, err := mc.GetKnowledgeStats(ctx)
	if err != nil {
		log.Fatalf("knowledge stats: %v", err)
	}
	fmt.Printf("Knowledge graph active entries: %v, edges: %v\n",
		kStats["active_entries"], kStats["graph_edges"])
}
