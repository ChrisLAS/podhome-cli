package internal

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// --- Episode Types ---

type Chapter struct {
	StartTime float64 `json:"start_time"`
	ImageURL  string  `json:"image_url,omitempty"`
	Title     string  `json:"title,omitempty"`
}

type Transcript struct {
	Language      string `json:"language,omitempty"`
	TranscriptURL string `json:"transcript_url,omitempty"`
}

type Person struct {
	Name        string `json:"name,omitempty"`
	Image       string `json:"image,omitempty"`
	Description string `json:"description,omitempty"`
	URL         string `json:"url,omitempty"`
	Role        string `json:"role,omitempty"`
}

type Episode struct {
	EpisodeID    string       `json:"episode_id,omitempty"`
	PublishDate  string       `json:"publish_date,omitempty"`
	Status       string       `json:"status,omitempty"`
	Title        string       `json:"title,omitempty"`
	Description  string       `json:"description,omitempty"`
	EpisodeNr    int          `json:"episode_nr,omitempty"`
	SeasonNr     int          `json:"season_nr,omitempty"`
	Duration     string       `json:"duration,omitempty"`
	EnclosureURL string       `json:"enclosure_url,omitempty"`
	Link         string       `json:"link,omitempty"`
	ImageURL     string       `json:"image_url,omitempty"`
	EpisodeType  string       `json:"episode_type,omitempty"`
	Downloads    int          `json:"downloads,omitempty"`
	Chapters     []Chapter    `json:"chapters,omitempty"`
	Transcript   []Transcript `json:"transcript,omitempty"`
	People       []Person     `json:"people,omitempty"`
}

// --- Episode Request/Response Types ---

type CreateEpisodeRequest struct {
	FileURL         string `json:"file_url"`
	Title           string `json:"title"`
	Description     string `json:"description,omitempty"`
	Link            string `json:"link,omitempty"`
	PublishDate     string `json:"publish_date,omitempty"`
	UsePodhomeAI    bool   `json:"use_podhome_ai"`
	SuggestChapters bool   `json:"suggest_chapters"`
	SuggestDetails  bool   `json:"suggest_details"`
	SuggestClips    bool   `json:"suggest_clips"`
	EnhanceAudio    bool   `json:"enhance_audio"`
}

type CreateEpisodeResponse struct {
	EpisodeID string `json:"episodeId,omitempty"`
}

type ModifyEpisodeRequest struct {
	EpisodeID   string `json:"episode_id"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	EpisodeNr   *int   `json:"episode_nr,omitempty"`
	SeasonNr    *int   `json:"season_nr,omitempty"`
	ImageURL    string `json:"image_url,omitempty"`
}

type ModifyEpisodeResponse struct {
	EpisodeID   string `json:"episode_id,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	EpisodeNr   *int   `json:"episode_nr,omitempty"`
	SeasonNr    *int   `json:"season_nr,omitempty"`
	ImageURL    string `json:"image_url,omitempty"`
}

type ScheduleEpisodeRequest struct {
	EpisodeID   string `json:"episode_id"`
	PublishDate string `json:"publish_date,omitempty"`
	PublishNow  bool   `json:"publish_now"`
}

type ScheduleEpisodeResponse struct {
	EpisodeID   string `json:"episode_id,omitempty"`
	PublishDate string `json:"publish_date,omitempty"`
	Status      string `json:"status,omitempty"`
}

// --- Episode API Methods ---

// ListEpisodes retrieves all episodes with optional filters
func (c *Config) ListEpisodes(status string, includeTranscript, includeChapters, includeDownloads, includePeople bool) ([]Episode, error) {
	query := url.Values{}
	if status != "" {
		query.Set("status", status)
	}
	if includeTranscript {
		query.Set("includeTranscript", "true")
	}
	if includeChapters {
		query.Set("includeChapters", "true")
	}
	if includeDownloads {
		query.Set("includeDownloads", "true")
	}
	if includePeople {
		query.Set("includePeople", "true")
	}

	path := "/api/episodes"
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}

	resp, err := c.Do("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API error: status %d", resp.StatusCode)
	}

	var episodes []Episode
	if err := json.NewDecoder(resp.Body).Decode(&episodes); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return episodes, nil
}

// CreateEpisode creates a new episode from an audio URL
func (c *Config) CreateEpisode(req CreateEpisodeRequest) (string, error) {
	resp, err := c.Do("POST", "/api/createepisode", req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("API error: status %d", resp.StatusCode)
	}

	var result CreateEpisodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.EpisodeID, nil
}

// UpdateEpisode updates an existing episode
func (c *Config) UpdateEpisode(req ModifyEpisodeRequest) (*ModifyEpisodeResponse, error) {
	resp, err := c.Do("POST", "/api/modify_episode", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API error: status %d", resp.StatusCode)
	}

	var result ModifyEpisodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// ScheduleEpisode schedules or publishes an episode
func (c *Config) ScheduleEpisode(req ScheduleEpisodeRequest) (*ScheduleEpisodeResponse, error) {
	resp, err := c.Do("POST", "/api/schedule_episode", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API error: status %d", resp.StatusCode)
	}

	var result ScheduleEpisodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// DeleteEpisode - Note: The API doesn't have a delete endpoint defined
// This would need to be added to the API spec if required
