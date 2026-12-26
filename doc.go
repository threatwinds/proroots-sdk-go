// Package proroots provides a thin, MIT-licensed Go client for building
// agentic workflows on top of a running Proroots server (API contract 1).
//
// Construct a client with [NewClient] or [ConnectOrSpawn], verify API
// compatibility via [Client.CheckContract], and orchestrate interactive or
// unattended runs with [Client.RunTurn], [Client.StreamRun],
// [Client.DeclareClientTools], Stateful Workspace tabs, Workspaces, Team &
// Multi-Project Crew, Cognitive Memory & Hybrid Knowledge Graph, Code Audit,
// Reverse Lab, Traffic Lab, and the multi-step Automations API.
//
// By default, [NewClient] resolves PROROOTS_URL, then auto-discovers any live
// local Proroots desktop/headless listener from <configDir>/runtime.json via
// [DiscoverRuntimeURL], and falls back to http://127.0.0.1:8080. As a transport
// safety guard, the client refuses to send bearer tokens over cleartext http://
// to any non-loopback host.
package proroots
