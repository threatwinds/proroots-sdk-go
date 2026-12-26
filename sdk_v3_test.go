package proroots

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverRuntimeURLLiveAndStale(t *testing.T) {
	t.Setenv("PROROOTS_URL", "")
	cfgDir := t.TempDir()

	// Stale port (reserve and immediately close) should return "" and fall back to DefaultBaseURL.
	lnDead, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	deadAddr := lnDead.Addr().(*net.TCPAddr)
	_ = lnDead.Close()

	staleJSON, _ := json.Marshal(map[string]any{
		"url":  "http://" + deadAddr.String(),
		"addr": deadAddr.String(),
		"port": deadAddr.Port,
		"pid":  999999,
	})
	if err := os.WriteFile(filepath.Join(cfgDir, "runtime.json"), staleJSON, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := DiscoverRuntimeURL(cfgDir); got != "" {
		t.Fatalf("expected empty URL for stale runtime.json, got %q", got)
	}
	fallbackClient := NewClient(Options{ConfigDir: cfgDir})
	if fallbackClient.BaseURL() != DefaultBaseURL {
		t.Fatalf("expected fallback BaseURL %q, got %q", DefaultBaseURL, fallbackClient.BaseURL())
	}

	// Live listener in runtime.json should be auto-discovered by DiscoverRuntimeURL and NewClient.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(PublicVersion{Version: "0.3.73", APIContract: 1})
	}))
	defer srv.Close()

	liveAddr := srv.Listener.Addr().(*net.TCPAddr)
	liveJSON, _ := json.Marshal(map[string]any{
		"url":      srv.URL,
		"addr":     liveAddr.String(),
		"port":     liveAddr.Port,
		"pid":      os.Getpid(),
		"headless": false,
	})
	if err := os.WriteFile(filepath.Join(cfgDir, "runtime.json"), liveJSON, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := DiscoverRuntimeURL(cfgDir); got != srv.URL {
		t.Fatalf("DiscoverRuntimeURL = %q, want %q", got, srv.URL)
	}
	autoClient := NewClient(Options{ConfigDir: cfgDir})
	if autoClient.BaseURL() != srv.URL {
		t.Fatalf("NewClient auto BaseURL = %q, want %q", autoClient.BaseURL(), srv.URL)
	}
}

func TestV3StatefulTabsWorkspacesTeamKnowledgeAndWorkbenches(t *testing.T) {
	if AgentGeneral != "crew-general" || AgentPlan != "plan" || AgentExplore != "explore" {
		t.Fatalf("unexpected standard agent constants: %s / %s / %s", AgentGeneral, AgentPlan, AgentExplore)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/conversations/conv-1/tabs":
			var req TabActionRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			mode := "stateful"
			if req.ContextMode != nil {
				mode = *req.ContextMode
			}
			_ = json.NewEncoder(w).Encode(ConversationTabsState{
				Enabled:         true,
				ContextMode:     mode,
				EffectiveMode:   mode,
				Tabs:            []TabDescriptor{{TabID: "editor:main.go", Kind: "editor", Path: "main.go"}},
				EstimatedTokens: 420,
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/conversations/conv-1/tabs/content":
			if r.URL.Query().Get("tab_id") != "editor:main.go" {
				http.Error(w, "bad tab_id", http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"tab_id": "editor:main.go", "content": "package main\n"})
		case r.Method == http.MethodPost && r.URL.Path == "/api/workspaces":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(Workspace{ID: "ws-1", Name: "Core", Path: "/tmp/core", IsRepo: true})
		case r.Method == http.MethodPost && r.URL.Path == "/api/team/teammates":
			var req HireTeammateOptions
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(Teammate{ID: "tm-1", Name: req.Name, AgentID: "crew-cyber", WorkspaceID: req.WorkspaceID})
		case r.Method == http.MethodPost && r.URL.Path == "/api/team/teammates/tm-1/clone":
			var req CloneTeammateOptions
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(Teammate{ID: "tm-2", Name: req.Name, AgentID: "crew-cyber"})
		case r.Method == http.MethodGet && r.URL.Path == "/api/team/work-orders":
			_ = json.NewEncoder(w).Encode(map[string]any{"work_orders": []map[string]any{{"id": "wo-1", "status": "open"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/admin/crew":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "cyber", "agent_id": "crew-cyber"}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/memories":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(Memory{ID: "mem-1", Content: "Prefer table-driven Go tests", Status: "active"})
		case r.Method == http.MethodGet && r.URL.Path == "/api/knowledge":
			_ = json.NewEncoder(w).Encode(map[string]any{"count": 1, "total": 1, "results": []map[string]any{{"id": "k-1"}}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/workspaces/ws-1/audits":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "audit-1", "status": "running"})
		case r.Method == http.MethodGet && r.URL.Path == "/api/relab/specimens":
			_ = json.NewEncoder(w).Encode(map[string]any{"specimens": []map[string]any{{"id": "sp-1", "name": "sample.bin"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/proxy/status":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": map[string]any{"active_session_id": "default"}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewClient(Options{BaseURL: srv.URL})
	ctx := context.Background()

	tabs, err := c.SetConversationContextMode(ctx, "conv-1", "stateful")
	if err != nil || tabs.EffectiveMode != "stateful" || len(tabs.Tabs) != 1 {
		t.Fatalf("SetConversationContextMode = (%+v, %v)", tabs, err)
	}
	tabView, err := c.GetConversationTabContent(ctx, "conv-1", "editor:main.go")
	if err != nil || tabView["content"] != "package main\n" {
		t.Fatalf("GetConversationTabContent = (%+v, %v)", tabView, err)
	}

	ws, err := c.CreateWorkspace(ctx, WorkspaceOptions{Name: "Core", Path: "/tmp/core"})
	if err != nil || ws.ID != "ws-1" {
		t.Fatalf("CreateWorkspace = (%+v, %v)", ws, err)
	}

	tm, err := c.HireTeammate(ctx, HireTeammateOptions{
		Name:           "schneier-core",
		CategoryID:     "cyber",
		TemplateMember: "schneier-1",
		WorkspaceID:    ws.ID,
	})
	if err != nil || tm.ID != "tm-1" || tm.Name != "schneier-core" {
		t.Fatalf("HireTeammate = (%+v, %v)", tm, err)
	}

	cloned, err := c.CloneTeammate(ctx, tm.ID, CloneTeammateOptions{Name: "schneier-api"})
	if err != nil || cloned.Name != "schneier-api" {
		t.Fatalf("CloneTeammate = (%+v, %v)", cloned, err)
	}

	wos, err := c.ListWorkOrders(ctx, "open", "", "")
	if err != nil || len(wos) != 1 {
		t.Fatalf("ListWorkOrders = (%+v, %v)", wos, err)
	}

	catalog, err := c.GetCrewCatalog(ctx)
	if err != nil || len(catalog) != 1 {
		t.Fatalf("GetCrewCatalog = (%+v, %v)", catalog, err)
	}

	mem, err := c.CreateMemory(ctx, "Prefer table-driven Go tests")
	if err != nil || mem.ID != "mem-1" {
		t.Fatalf("CreateMemory = (%+v, %v)", mem, err)
	}

	khits, err := c.SearchKnowledge(ctx, KnowledgeSearchOptions{Query: "sqlite-vec", ExpandRelated: true, Limit: 5})
	if err != nil || khits["count"] != float64(1) {
		t.Fatalf("SearchKnowledge = (%+v, %v)", khits, err)
	}

	scan, err := c.StartCodeAudit(ctx, ws.ID, CodeAuditOptions{ScanMode: "incremental"})
	if err != nil || scan["id"] != "audit-1" {
		t.Fatalf("StartCodeAudit = (%+v, %v)", scan, err)
	}

	specs, err := c.ListSpecimens(ctx, ws.ID, "", 10)
	if err != nil || len(specs) != 1 {
		t.Fatalf("ListSpecimens = (%+v, %v)", specs, err)
	}

	proxySt, err := c.GetProxyStatus(ctx)
	if err != nil || proxySt["status"] == nil {
		t.Fatalf("GetProxyStatus = (%+v, %v)", proxySt, err)
	}
}
