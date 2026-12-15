// Example: trigger an automation (via HMAC-SHA256 webhook or direct run),
// stream live step events over SSE, and resolve approval gates programmatically.
//
// Run:
//
//	AUTOMATION_ID=my-automation WEBHOOK_SECRET=optional-secret go run ./examples/automations_sse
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
	automationID := os.Getenv("AUTOMATION_ID")
	if automationID == "" {
		log.Fatal("set AUTOMATION_ID to an existing Proroots automation ID")
	}
	webhookSecret := os.Getenv("WEBHOOK_SECRET")
	autoApprove := os.Getenv("AUTO_APPROVE") == "true"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	client := proroots.NewClient(proroots.Options{})
	if _, err := client.CheckContract(ctx); err != nil {
		log.Fatal(err)
	}

	var (
		run proroots.AutomationRun
		err error
	)
	if webhookSecret != "" {
		run, err = client.TriggerAutomationWebhook(ctx, automationID, map[string]any{
			"source": "go-sdk-example",
			"target": "staging",
		}, webhookSecret)
	} else {
		run, err = client.RunAutomation(ctx, automationID, proroots.RunAutomationOptions{
			Inputs: map[string]any{"target": "staging"},
		})
	}
	if err != nil {
		log.Fatalf("trigger automation: %v", err)
	}
	fmt.Printf("Started automation run %s (status=%s)\n", run.ID, run.Status)

	evCh, errCh, err := client.StreamAutomationRun(ctx, run.ID)
	if err != nil {
		log.Fatalf("stream automation: %v", err)
	}

	for ev := range evCh {
		status := ev.Status
		if status == "" && ev.Run != nil {
			status = ev.Run.Status
		}
		fmt.Printf("[sse] type=%s step=%s status=%s\n", ev.Type, ev.StepID, status)

		if status == "waiting_approval" && autoApprove {
			if _, err := client.ApproveAutomationRun(ctx, run.ID, "auto-approved by Go SDK example"); err != nil {
				log.Printf("approve failed: %v", err)
			}
		}
	}
	if err := <-errCh; err != nil {
		log.Fatalf("stream error: %v", err)
	}

	detail, err := client.GetAutomationRun(ctx, run.ID)
	if err != nil {
		log.Fatalf("get automation run: %v", err)
	}
	fmt.Printf("Final status: %s (%d steps)\n", detail.Run.Status, len(detail.Steps))
}
