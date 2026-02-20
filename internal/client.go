package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds the API configuration
type Config struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

// DefaultConfig returns a config with defaults
func DefaultConfig() *Config {
	baseURL := os.Getenv("PODHOME_BASE_URL")
	if baseURL == "" {
		baseURL = "https://podhome.fm"
	}

	apiKey := os.Getenv("PODHOME_API_KEY")

	return &Config{
		BaseURL: normalizeBaseURL(baseURL),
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
		cfg.BaseURL = normalizeBaseURL(baseURL)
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

func normalizeBaseURL(baseURL string) string {
	return strings.TrimRight(strings.TrimSpace(baseURL), "/")
}

func (c *Config) buildURL(path string) string {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	base := normalizeBaseURL(c.BaseURL)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return base + path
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

	req, err := http.NewRequest(method, c.buildURL(path), bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.APIKey != "" {
		req.Header.Set("X-API-KEY", c.APIKey)
	}

	return c.Client.Do(req)
}

// APIErrorFromResponse extracts a useful API error message from non-success responses.
func (c *Config) APIErrorFromResponse(resp *http.Response) error {
	if resp == nil {
		return fmt.Errorf("API error: empty response")
	}

	const maxBody = 2048
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	_ = resp.Body.Close()

	message := strings.TrimSpace(string(body))
	if len(body) > 0 {
		var apiErr APIError
		if err := json.Unmarshal(body, &apiErr); err == nil && strings.TrimSpace(apiErr.Message) != "" {
			message = strings.TrimSpace(apiErr.Message)
		}
	}

	statusText := http.StatusText(resp.StatusCode)
	if statusText == "" {
		statusText = "Unknown"
	}

	if message == "" {
		return fmt.Errorf("API error: status %d %s", resp.StatusCode, statusText)
	}

	if _, err := url.ParseRequestURI(message); err == nil {
		message = "request rejected (see server logs)"
	}

	return fmt.Errorf("API error: status %d %s: %s", resp.StatusCode, statusText, message)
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
	// Status can be string "0", "1", etc. or already a string.
	i, err := strconv.Atoi(status)
	if err != nil {
		return status
	}
	if s, ok := StatusCodeMap[i]; ok {
		return s
	}
	return status
}
