package cmd

import (
	"fmt"
	"strings"

	"github.com/ChrisLAS/podhome-cli/internal"
	"github.com/spf13/cobra"
)

// Webhook command flags
var (
	webhookURL        string
	webhookActionType string
	webhookID         string
)

var webhooksCmd = &cobra.Command{
	Use:   "webhooks",
	Short: "Manage webhook subscriptions",
}

var webhooksListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all webhook subscriptions",
	RunE: func(cmd *cobra.Command, args []string) error {
		webhooks, err := cfg.ListWebhooks()
		if err != nil {
			return fmt.Errorf("failed to list webhooks: %w", err)
		}

		if len(webhooks) == 0 {
			fmt.Println("No webhooks configured.")
			return nil
		}

		fmt.Printf("%-40s %-25s %s\n", "ID", "ACTION TYPE", "URL")
		fmt.Println(strings.Repeat("-", 100))
		for _, wh := range webhooks {
			url := wh.URL
			if len(url) > 50 {
				url = url[:47] + "..."
			}
			fmt.Printf("%-40s %-25s %s\n", wh.IntegrationID, wh.ActionType, url)
		}
		return nil
	},
}

var webhooksSubscribeCmd = &cobra.Command{
	Use:   "subscribe",
	Short: "Subscribe to a webhook event",
	Long: `Register a new webhook endpoint to receive notifications.

Action types:
  - episode_published: Receive notifications when episodes are published
  - episode_live: Receive notifications when episode live sessions start

Example:
  podhome webhooks subscribe --url https://example.com/webhook --action-type episode_published`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if webhookURL == "" {
			return fmt.Errorf("--url is required")
		}
		if webhookActionType == "" {
			return fmt.Errorf("--action-type is required")
		}
		if webhookActionType != "episode_published" && webhookActionType != "episode_live" {
			return fmt.Errorf("--action-type must be 'episode_published' or 'episode_live'")
		}
		if err := validateHTTPURL("--url", webhookURL); err != nil {
			return err
		}

		req := internal.SubscribeWebhookRequest{
			URL:        webhookURL,
			ActionType: webhookActionType,
		}

		webhookID, err := cfg.SubscribeWebhook(req)
		if err != nil {
			return fmt.Errorf("failed to subscribe webhook: %w", err)
		}

		fmt.Printf("Webhook subscribed successfully!\n")
		fmt.Printf("Webhook ID: %s\n", webhookID)
		return nil
	},
}

var webhooksTestCmd = &cobra.Command{
	Use:   "test",
	Short: "Test webhooks",
	Long: `Test your webhook(s) by triggering a test event.

Uses the most recently published or live episode as test data.
Provide --id to test a specific webhook, or omit to test all webhooks.

Example:
  podhome webhooks test                      # Test all webhooks
  podhome webhooks test --id 123e4567-...   # Test specific webhook`,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := cfg.TestWebhook(webhookID)
		if err != nil {
			return fmt.Errorf("failed to test webhook: %w", err)
		}

		if webhookID != "" {
			fmt.Printf("Webhook %s test triggered successfully!\n", webhookID)
		} else {
			fmt.Println("All webhooks test triggered successfully!")
		}
		return nil
	},
}

var webhooksRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a webhook subscription",
	Long: `Delete a webhook subscription by ID.

Example:
  podhome webhooks remove --id 123e4567-e89b-12d3-a456-426614174000`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if webhookID == "" {
			return fmt.Errorf("--id is required")
		}

		err := cfg.DeleteWebhook(webhookID)
		if err != nil {
			return fmt.Errorf("failed to remove webhook: %w", err)
		}

		fmt.Printf("Webhook %s removed successfully!\n", webhookID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(webhooksCmd)

	webhooksCmd.AddCommand(webhooksListCmd)
	webhooksCmd.AddCommand(webhooksSubscribeCmd)
	webhooksCmd.AddCommand(webhooksTestCmd)
	webhooksCmd.AddCommand(webhooksRemoveCmd)

	webhooksSubscribeCmd.Flags().StringVar(&webhookURL, "url", "", "Webhook endpoint URL (required)")
	webhooksSubscribeCmd.Flags().StringVar(&webhookActionType, "action-type", "", "Action type: episode_published or episode_live (required)")

	webhooksTestCmd.Flags().StringVar(&webhookID, "id", "", "Specific webhook ID to test (optional, tests all if omitted)")

	webhooksRemoveCmd.Flags().StringVar(&webhookID, "id", "", "Webhook ID to remove (required)")
}
