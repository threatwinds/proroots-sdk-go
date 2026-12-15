// Package proroots provides a thin, MIT-licensed Go client for building
// agentic workflows on top of a running Proroots server (API contract 1).
//
// Construct a client with [NewClient], verify API compatibility via
// [Client.CheckContract], and orchestrate interactive or unattended runs with
// [Client.RunTurn], [Client.StreamRun], [Client.DeclareClientTools], and the
// multi-step Automations API ([Client.RunAutomation],
// [Client.TriggerAutomationWebhook], [Client.StreamAutomationRun]).
//
// By default, [NewClient] reads PROROOTS_URL (defaulting to
// http://127.0.0.1:8080) and PROROOTS_AUTH_TOKEN (falling back to
// PROROOTS_API_KEY). As a transport safety guard, the client refuses to send
// bearer tokens over cleartext http:// to any non-loopback host.
package proroots
