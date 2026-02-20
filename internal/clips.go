package internal

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// --- Clip Types ---

type CreateClipRequest struct {
	EpisodeID string  `json:"episode_id"`
	Title     string  `json:"title"`
	StartTime float64 `json:"start_time"`
	Duration  float64 `json:"duration"`
}

type CreateClipResponse struct {
	ClipID string `json:"clipId,omitempty"`
}

// --- Clip API Methods ---

// CreateClip creates a new clip (soundbite) from an episode
func (c *Config) CreateClip(req CreateClipRequest) (string, error) {
	resp, err := c.Do("POST", "/api/createclip", req)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusCreated {
		return "", c.APIErrorFromResponse(resp)
	}
	defer resp.Body.Close()

	var result CreateClipResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.ClipID, nil
}
