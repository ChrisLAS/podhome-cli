package internal

import (
	"encoding/json"
	"fmt"
)

// --- Webhook Types ---

type WebhookSubscription struct {
	IntegrationID string `json:"integration_id,omitempty"`
	URL           string `json:"url,omitempty"`
	ActionType    string `json:"action_type,omitempty"`
}

type SubscribeWebhookRequest struct {
	URL        string `json:"url"`
	ActionType string `json:"action_type"`
}

type SubscribeWebhookResponse struct {
	ID string `json:"id,omitempty"`
}

type DeleteWebhookRequest struct {
	IntegrationID string `json:"integration_id"`
}

type TestWebhookRequest struct {
	IntegrationID string `json:"integration_id,omitempty"`
}

// --- Webhook API Methods ---

// ListWebhooks retrieves all webhook subscriptions
func (c *Config) ListWebhooks() ([]WebhookSubscription, error) {
	resp, err := c.Do("GET", "/api/hook", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API error: status %d", resp.StatusCode)
	}

	var webhooks []WebhookSubscription
	if err := json.NewDecoder(resp.Body).Decode(&webhooks); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return webhooks, nil
}

// SubscribeWebhook creates a new webhook subscription
func (c *Config) SubscribeWebhook(req SubscribeWebhookRequest) (string, error) {
	resp, err := c.Do("POST", "/api/hook", req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 201 {
		return "", fmt.Errorf("API error: status %d", resp.StatusCode)
	}

	var result SubscribeWebhookResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.ID, nil
}

// DeleteWebhook removes a webhook subscription
func (c *Config) DeleteWebhook(integrationID string) error {
	req := DeleteWebhookRequest{IntegrationID: integrationID}
	resp, err := c.Do("DELETE", "/api/hook", req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("API error: status %d", resp.StatusCode)
	}

	return nil
}

// TestWebhook triggers a test for a specific webhook or all webhooks
func (c *Config) TestWebhook(integrationID string) error {
	var req *TestWebhookRequest
	if integrationID != "" {
		req = &TestWebhookRequest{IntegrationID: integrationID}
	}

	resp, err := c.Do("POST", "/api/hooktest", req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("API error: status %d", resp.StatusCode)
	}

	return nil
}
