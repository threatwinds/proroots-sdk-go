# Proroots Go SDK (`proroots-sdk-go`)

[![CI](https://github.com/threatwinds/proroots-sdk-go/actions/workflows/ci.yml/badge.svg)](https://github.com/threatwinds/proroots-sdk-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/threatwinds/proroots-sdk-go.svg)](https://pkg.go.dev/github.com/threatwinds/proroots-sdk-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Thin, MIT-licensed Go SDK for building agentic workflows on top of a running [Proroots](https://github.com/threatwinds/proroots) server (`APIContract = 1`).

`proroots` handles the runtime (LLM routing, memory/recall, Docker sandboxing, browser/shell/LSP tools, vaults, policy enforcement, persistence); this SDK lets your Go code orchestrate conversations, expose native Go functions as agent tools, stream live WebSocket/SSE events, and trigger multi-step automations.

## Installation

Requires Go `1.24+`.

```bash
go get github.com/threatwinds/proroots-sdk-go@latest
```

## Configuration & Transport Security

`proroots.NewClient(proroots.Options{})` automatically falls back to environment variables when fields are omitted:

| Option | Environment Variable | Default | Notes |
|---|---|---|---|
| `BaseURL` | `PROROOTS_URL` | Live `runtime.json` discovery, then `http://127.0.0.1:8080` | Auto-discovers running desktop/headless Proroots dynamic loopback ports |
| `AuthToken` | `PROROOTS_AUTH_TOKEN`, then `PROROOTS_API_KEY` | *(empty)* | Sent as `Authorization: Bearer <token>` on HTTP, WebSocket, and SSE |
| `ConfigDir` | `PROROOTS_CONFIG_DIR` | `~/.config/proroots` | Directory inspected by `DiscoverRuntimeURL` for `runtime.json` |
| `CallTimeout` | — | `30s` | Per-request timeout when caller `ctx` has no deadline |
| `UploadTimeout` | — | `5m` | Timeout for multipart file uploads (`UploadAttachment`) |

**Built-in safety defaults:**
- Refuses to transmit bearer tokens over cleartext `http://` to any non-loopback host (use `https://` for remote servers).
- Disables automatic HTTP redirects (`http.ErrUseLastResponse`) so `Authorization` headers cannot leak across hosts.
- Validates and escapes all URL path segments (rejecting `/`, `\`, `..`, control chars).

## Quickstart: Agentic Turn with a Native Go Tool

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
	client := proroots.NewClient(proroots.Options{}) // reads PROROOTS_URL & PROROOTS_AUTH_TOKEN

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
		OnQuestion: func(ctx context.Context, ev proroots.RunEvent) (string, error) {
			return "Proceed with read-only diagnostics.", nil
		},
		OnEvent: func(ev proroots.RunEvent) {
			if ev.Type == proroots.EventModelChunk {
				fmt.Print(ev.Content)
			}
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\n[%s — %d tokens, %dms]\n", res.Status, res.TotalTokens, res.DurationMS)
}
```

## Runnable Examples

Every example below is compile-checked in CI (`go build ./examples/...`) and runs directly against a local `proroots` server:

| Example | What it demonstrates | Run command |
|---|---|---|
| [streaming_chat](examples/streaming_chat/main.go) | Contract check, attachment upload, live streaming of `thinking_chunk`, `model_chunk`, and tool activity | `go run ./examples/streaming_chat` |
| [client_tools](examples/client_tools/main.go) | Native Go callbacks (`DeclareClientTools` + `RunTurn`), policy-based scoped approvals, and `OnQuestion` | `go run ./examples/client_tools` |
| [fork_branches](examples/fork_branches/main.go) | Branching a git-backed conversation (`ForkConversation`) into parallel review runs | `go run ./examples/fork_branches` |
| [automations_sse](examples/automations_sse/main.go) | HMAC-SHA256 webhook trigger (`TriggerAutomationWebhook`), live SSE (`StreamAutomationRun`), and approval gate | `AUTOMATION_ID=my-flow go run ./examples/automations_sse` |
| [recall_and_team](examples/recall_and_team/main.go) | Cross-session memory search (`SearchRecall`), listing teammates/channels, and posting to a channel | `go run ./examples/recall_and_team` |
| [structured_hooks](examples/structured_hooks/main.go) | `ConnectOrSpawn`, `NewTypedTool[T]`, `SchemaFor[T]` + `DecodeStructured[T]`, `OnPreToolUse`/`OnPostToolUse` hooks, per-turn overrides & `MaxCostUSD` | `go run ./examples/structured_hooks` |
| [stateful_tabs_and_crew](examples/stateful_tabs_and_crew/main.go) | `runtime.json` auto-discovery, `SetConversationContextMode("stateful")`, Workspaces, 15-category Crew catalog, and Hybrid Knowledge Graph stats | `go run ./examples/stateful_tabs_and_crew` |

## API Reference

### Config, Models & Agents
- `DiscoverRuntimeURL(configDir)` — inspects `<configDir>/runtime.json` and verifies the recorded loopback port is live.
- `CheckContract(ctx)` — calls `GET /api/config` and verifies `APIContract == 1`.
- `GetConfig(ctx)` / `GetVersion(ctx)` / `ListModels(ctx)`
- Built-in standard agent constants: `AgentGeneral` (`"crew-general"`), `AgentPlan` (`"plan"`), `AgentExplore` (`"explore"`).
- `ListAgents(ctx)` / `GetAgent(ctx, id)` / `CreateAgentYAML(ctx, id, yamlBytes)` / `DeleteAgent(ctx, id)` / `ReloadAgents(ctx)`

### Conversations & Stateful Workspace Tabs
- `CreateConversation(ctx, title, cwd)` / `GetConversation(ctx, id)` / `ListConversations(ctx, cwd, cursor)` / `ListConversationMessages(ctx, id, limit, beforeID)` / `DeleteConversation(ctx, id)`
- `SetConversationTitle(ctx, id, title)` / `SetConversationCWD(ctx, id, cwd)` / `SetConversationWorkspace(ctx, id, workspaceID)`
- `SetConversationModel(ctx, id, modelRef)` / `SetConversationAgent(ctx, id, agentID)`
- `SetConversationToolMode(ctx, id, mode)` — `"auto"` or `"ask"`
- `SetConversationReasoningEffort(ctx, id, effort)` — e.g. `"low"`, `"medium"`, `"high"`
- `SetConversationRunMode(ctx, id, mode)` — `""` (workspace default), `"sandbox"`, or `"full"`
- `SetConversationContextMode(ctx, id, mode)` — `""` (instance default), `"classic"`, or `"stateful"`
- `GetConversationTabs(ctx, id)` / `GetConversationTabContent(ctx, id, tabID)` / `UpdateConversationTabs(ctx, id, TabActionRequest)`
- `CompactConversation(ctx, id)` / `UndoConversation(ctx, id)` / `RedoConversation(ctx, id)` / `ForkConversation(ctx, id)`
- `UploadAttachment(ctx, convID, filename, mimeType, data)` / `SendMessage(ctx, convID, agentID, content, attachmentIDs)`
- `ListCommands(ctx, convID)` / `RunSlashCommand(ctx, convID, name, argument)`

### Workspaces, Team, Multi-Project Crew & Knowledge Graph
- **Workspaces**: `ListWorkspaces` / `GetWorkspace` / `CreateWorkspace` / `UpdateWorkspace` / `DeleteWorkspace`
- **Team & Crew**: `ListTeam` / `HireTeammate` / `CloneTeammate` / `GetTeammate` / `UpdateTeammate` / `DeleteTeammate` / `GetCrewCatalog` / `ProvisionCrew` / `HireCrewTeammate`
- **Channels, Work Orders & Peer Activity**: `ListChannels` / `CreateChannel` / `GetChannel` / `ListChannelMessages` / `SendChannelMessage` / `SetChannelWorkspace` / `AddChannelMember` / `RemoveChannelMember` / `DeleteChannel` / `ListWorkOrders` / `ListPeerThreads` / `GetPeerThreadMessages`
- **Cognitive Memory & Hybrid Knowledge Graph**: `GetUserProfile` / `SaveUserProfile` / `ListMemories` / `CreateMemory` / `ApproveMemory` / `DeleteMemory` / `ListAgentMemories` / `CreateAgentMemory` / `SearchRecall` / `SearchKnowledge` / `GetKnowledgeStats` / `GetKnowledge` / `CreateKnowledge` / `DeleteKnowledge` / `GetKnowledgeGraph`

### Engineering & Cybersecurity Workbenches
- **Code Audit**: `StartCodeAudit` / `ListWorkspaceCodeAudits` / `ListWorkspaceCodeAuditBranches` / `ListCodeAudits` / `GetCodeAudit` / `CancelCodeAudit` / `ListCodeAuditFindings` / `TriageCodeAuditFinding` / `RemediateCodeAuditFindings`
- **Reverse Lab**: `ListSpecimens` / `IngestSpecimen` / `GetSpecimen` / `DeleteSpecimen` / `StartSpecimenScan` / `GetSpecimenScan`
- **Traffic Lab**: `GetProxyStatus` / `UpdateProxyConfig` / `ListProxyExchanges` / `GetProxyExchange` / `ListProxyRules` / `CreateProxyRule` / `UpdateProxyRule` / `DeleteProxyRule` / `ListProxyIntercepts` / `DecideProxyIntercept` / `ReplayProxyRequest` / `RunProxyParamStudy`

### Client-Contributed Tools, Typed Schemas & Managed Server
1. Build strongly-typed Go tools with zero raw JSON Schema boilerplate via `NewTypedTool[In](name, desc, fn)` (reads `json`, `desc`, and `enum` struct tags) and pass them in `TurnOptions.TypedTools` (auto-declared and auto-cleared) — or call `DeclareClientTools` / `ClearClientTools` manually.
2. Request schema-constrained JSON output with `TurnOptions.OutputSchema: proroots.SchemaFor[MyStruct]()` and decode with `proroots.DecodeStructured[MyStruct](res)`.
3. Enforce deterministic guardrails per turn via `OnPreToolUse` / `OnPostToolUse` (`HookDecision{Action: "allow" | "deny" | "modify", UpdatedInput, UpdatedOutput, InjectContext}`) plus per-turn `SystemPrompt`, `ModelRef`, `AllowedTools`, `MaxTurns`, and `MaxCostUSD` (with `res.CostUSD` & `res.Turns` reported on completion).
4. Use `proroots.ConnectOrSpawn(ctx, proroots.SpawnOptions{})` (with `defer mc.Close()`) to attach to a running server or automatically spawn a local `proroots` subprocess on a free loopback port.

### Runs, Approvals & Streaming
- `RunTurn(ctx, TurnOptions)` — high-level orchestrator (send + WebSocket stream + client tools + approvals + questions).
- `RunAgent(ctx, agentID, input, convID)` / `StreamRun(ctx, runID)` / `GetRun(ctx, runID)` / `ListRuns(ctx)` / `GetRunEvents(ctx, runID)` / `CancelRun(ctx, runID)`
- `ApproveToolCall(ctx, runID, approvalID, allowed, scope)` — `scope` is `""` (one-shot), `"site"` (browser origin permit for session), or `"session"` (allow for rest of session).
- `AnswerQuestion(ctx, runID, questionID, answer)`

### `RunEvent` Types

| Constant | Wire Value | Meaning / Key Fields |
|---|---|---|
| `EventRunStarted` | `run_started` | Run began (`RunID`, `Agent`) |
| `EventModelChunk` | `model_chunk` | Streamed assistant text delta (`Content`) |
| `EventModelThinking` | `thinking_chunk` | Streamed reasoning delta (`Content`) |
| `EventToolCall` | `tool_call` | Tool invocation started (`Tool`, `ToolCallID`, `Input`) |
| `EventToolResult` | `tool_result` | Tool finished (`Tool`, `ToolCallID`, `Output`) |
| `EventApprovalRequest` | `approval_request` | Waiting for `ApproveToolCall` (`ApprovalID`, `Tool`, `Input`) |
| `EventApprovalGranted` / `Denied` | `approval_granted` / `approval_denied` | Approval resolved (`ApprovalID`, `Tool`) |
| `EventQuestionRequest` | `question_request` | Waiting for `AnswerQuestion` (`QuestionID`, `Content`, `Input`) |
| `EventQuestionAnswered` | `question_answered` | Question resolved (`QuestionID`) |
| `EventClientToolRequest` | `client_tool_request` | Waiting for `ResolveClientTool` (`ApprovalID` = request ID, `Tool`, `Input`) |
| `EventHookRequest` | `hook_request` | Waiting for `ResolveClientHook` (`HookID`, `HookEvent`: `pre_tool_use` / `post_tool_use`, `Tool`, `Input`, `Output`) |
| `EventTabUpdated` | `tab_updated` | Stateful Workspace tab opened, updated, scrolled, pinned, or closed (`Input`) |
| `EventMemoryRetrieved` | `memory_retrieved` | Automatic agentic memory retrieval attached relevant entries (`Input`) |
| `EventDelegateStarted` / `Completed` / `Failed` | `delegate_*` | Sub-agent delegation lifecycle (`DelegationID`, `Agent`) |
| `EventRunCompleted` | `run_completed` | Terminal success (`PromptTokens`, `CompletionTokens`, `TotalTokens`, `CostUSD`, `Turns`, `StructuredOutput`, `DurationMS`) |
| `EventRunFailed` | `run_failed` | Terminal failure or cancellation (`Error`, `DurationMS`) |

### Automations, Recall & Team Channels
- `ListAutomations` / `GetAutomation` / `CreateAutomation` / `UpdateAutomation` / `DeleteAutomation` / `PublishAutomation`
- `RunAutomation(ctx, id, RunAutomationOptions)` / `ListAutomationRuns(ctx, id, status, limit)` / `GetAutomationRun(ctx, runID)`
- `CancelAutomationRun(ctx, runID)` / `ApproveAutomationRun(ctx, runID, note)` / `RejectAutomationRun(ctx, runID, note)`
- `TriggerAutomationWebhook(ctx, id, payload, webhookSecret)` — signs JSON body with `X-Proroots-Signature: sha256=<hex>` when `webhookSecret != ""`.
- `StreamAutomationRun(ctx, runID)` — SSE stream yielding `AutomationEvent` until `run_finished`.
- `SearchRecall(ctx, query, limit)` / `ListTeam(ctx)` / `ListChannels(ctx)` / `SendChannelMessage(ctx, channelID, content)`

### Error Handling & Cancellation

```go
conv, err := client.GetConversation(ctx, "missing-id")
if errors.Is(err, proroots.ErrNotFound) {
	// HTTP 404
}
var apiErr *proroots.APIError
if errors.As(err, &apiErr) {
	fmt.Printf("HTTP %d on %s %s: %s\n", apiErr.StatusCode, apiErr.Method, apiErr.Path, apiErr.Body)
}
```

Pass a cancellable `context.Context` (`context.WithTimeout` / `context.WithCancel`) to bound any call or stream; call `client.CancelRun(context.Background(), runID)` if you want the server to abort an in-flight run.

## Related Repositories

| Repository | Description |
|---|---|
| [threatwinds/proroots](https://github.com/threatwinds/proroots) | Proroots self-hosted agent runtime + ACP IDE bridge ([docs/acp.md](https://github.com/threatwinds/proroots/blob/main/docs/acp.md)) |
| [threatwinds/proroots-sdk-python](https://github.com/threatwinds/proroots-sdk-python) | Python SDK (`proroots`) |
| [threatwinds/proroots-sdk-rust](https://github.com/threatwinds/proroots-sdk-rust) | Rust SDK (`proroots`) |
| [threatwinds/proroots-sdk-ts](https://github.com/threatwinds/proroots-sdk-ts) | TypeScript / Node.js SDK (`@threatwinds/proroots`) |

## License

MIT — see [LICENSE](LICENSE).
