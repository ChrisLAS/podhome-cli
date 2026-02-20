package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// Config holds the API configuration
type Config struct {
	BaseURL  string
	APIKey   string
	Client   *http.Client
}

// DefaultConfig returns a config with defaults
func DefaultConfig() *Config {
	baseURL := os.Getenv("PODHOME_BASE_URL")
	if baseURL == "" {
		baseURL = "https://podhome.fm"
	}

	apiKey := os.Getenv("PODHOME_API_KEY")

	return &Config{
		BaseURL: baseURL,
		APIKey:  apiKey,
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// NewConfig creates a new config with overrides
func NewConfig(baseURL, apiKey string) *Config {
	cfg := DefaultConfig()
	if baseURL != "" {
		cfg.BaseURL = baseURL
	}
	if apiKey != "" {
		cfg.APIKey = apiKey
	}
	return cfg
}

// APIError represents an API error response
type APIError struct {
	Message string `json:"message,omitempty"`
}

// Do makes an HTTP request with proper headers
func (c *Config) Do(method, path string, body interface{}) (*http.Response, error) {
	var reqBody []byte
	if body != nil {
		var err error
		reqBody, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
	}

	req, err := http.NewRequest(method, c.BaseURL+path, bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.APIKey != "" {
		req.Header.Set("X-API-KEY", c.APIKey)
	}

	return c.Client.Do(req)
}

// StatusCodeMap maps numeric status codes to human-readable strings
var StatusCodeMap = map[int]string{
	0: "Draft",
	1: "Scheduled",
	2: "Published",
	3: "LivePending",
	4: "Live",
	5: "LiveEnded",
}

// StatusCodeToString converts a numeric status to string
func StatusCodeToString(status string) string {
	// Status can be string "0", "1", etc. or already a string
	// Try to parse as int first
	var i int
	if len(status) == 1 {
		fmt.Sscanf(status, "%d", &i)
	}
	if s, ok := StatusCodeMap[i]; ok {
		return s
	}
	return status
}
