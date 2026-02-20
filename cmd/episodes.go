package cmd

import (
	"fmt"
	"strings"

	"github.com/ChrisLAS/podhome-cli/internal"
	"github.com/spf13/cobra"
)

// Episode command flags
var (
	listStatus        string
	includeTranscript bool
	includeChapters   bool
	includeDownloads  bool
	includePeople     bool

	createFileURL         string
	createTitle           string
	createDescription     string
	createLink            string
	createPublishDate     string
	createUseAI           bool
	createSuggestChapters bool
	createSuggestDetails  bool
	createSuggestClips    bool
	createEnhanceAudio    bool

	updateEpisodeID   string
	updateTitle       string
	updateDescription string
	updateEpisodeNr   int
	updateSeasonNr    int
	updateImageURL    string

	scheduleEpisodeID  string
	schedulePublishNow bool
	scheduleDate       string

	deleteEpisodeID string
)

var episodesCmd = &cobra.Command{
	Use:   "episodes",
	Short: "Manage podcast episodes",
}

var episodesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all episodes",
	RunE: func(cmd *cobra.Command, args []string) error {
		episodes, err := cfg.ListEpisodes(
			listStatus,
			includeTranscript,
			includeChapters,
			includeDownloads,
			includePeople,
		)
		if err != nil {
			return fmt.Errorf("failed to list episodes: %w", err)
		}

		if len(episodes) == 0 {
			fmt.Println("No episodes found.")
			return nil
		}

		fmt.Printf("%-40s %-10s %-12s %s\n", "ID", "STATUS", "EPISODE", "TITLE")
		fmt.Println(strings.Repeat("-", 100))
		for _, ep := range episodes {
			statusStr := internal.StatusCodeToString(ep.Status)
			displayID := ep.EpisodeID
			if len(displayID) > 8 {
				displayID = displayID[:8] + "..."
			}
			fmt.Printf("%-40s %-10s %-12s %s\n",
				displayID,
				statusStr,
				fmt.Sprintf("S%dE%d", ep.SeasonNr, ep.EpisodeNr),
				ep.Title,
			)
		}
		return nil
	},
}

var episodesCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new episode",
	RunE: func(cmd *cobra.Command, args []string) error {
		if createFileURL == "" || createTitle == "" {
			return fmt.Errorf("both --file-url and --title are required")
		}
		if err := validateHTTPURL("--file-url", createFileURL); err != nil {
			return err
		}
		if createLink != "" {
			if err := validateHTTPURL("--link", createLink); err != nil {
				return err
			}
		}

		req := internal.CreateEpisodeRequest{
			FileURL:         createFileURL,
			Title:           createTitle,
			Description:     createDescription,
			Link:            createLink,
			PublishDate:     createPublishDate,
			UsePodhomeAI:    createUseAI,
			SuggestChapters: createSuggestChapters,
			SuggestDetails:  createSuggestDetails,
			SuggestClips:    createSuggestClips,
			EnhanceAudio:    createEnhanceAudio,
		}

		episodeID, err := cfg.CreateEpisode(req)
		if err != nil {
			return fmt.Errorf("failed to create episode: %w", err)
		}

		fmt.Printf("Episode created successfully!\n")
		fmt.Printf("Episode ID: %s\n", episodeID)
		return nil
	},
}

var episodesUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an existing episode",
	RunE: func(cmd *cobra.Command, args []string) error {
		if updateEpisodeID == "" {
			return fmt.Errorf("--id is required")
		}
		if updateTitle == "" && updateDescription == "" && updateEpisodeNr == 0 && updateSeasonNr == 0 && updateImageURL == "" {
			return fmt.Errorf("at least one field to update is required")
		}
		if updateImageURL != "" {
			if err := validateHTTPURL("--image-url", updateImageURL); err != nil {
				return err
			}
		}

		req := internal.ModifyEpisodeRequest{
			EpisodeID:   updateEpisodeID,
			Title:       updateTitle,
			Description: updateDescription,
			ImageURL:    updateImageURL,
		}

		if updateEpisodeNr > 0 {
			req.EpisodeNr = &updateEpisodeNr
		}
		if updateSeasonNr > 0 {
			req.SeasonNr = &updateSeasonNr
		}

		result, err := cfg.UpdateEpisode(req)
		if err != nil {
			return fmt.Errorf("failed to update episode: %w", err)
		}

		fmt.Printf("Episode updated successfully!\n")
		fmt.Printf("Episode ID: %s\n", result.EpisodeID)
		if result.Title != "" {
			fmt.Printf("Title: %s\n", result.Title)
		}
		return nil
	},
}

var episodesScheduleCmd = &cobra.Command{
	Use:   "schedule",
	Short: "Schedule or publish an episode",
	RunE: func(cmd *cobra.Command, args []string) error {
		if scheduleEpisodeID == "" {
			return fmt.Errorf("--id is required")
		}
		if !schedulePublishNow && scheduleDate == "" {
			return fmt.Errorf("either --now or --date is required")
		}
		if schedulePublishNow && scheduleDate != "" {
			return fmt.Errorf("--now and --date are mutually exclusive")
		}

		req := internal.ScheduleEpisodeRequest{
			EpisodeID:   scheduleEpisodeID,
			PublishNow:  schedulePublishNow,
			PublishDate: scheduleDate,
		}

		result, err := cfg.ScheduleEpisode(req)
		if err != nil {
			return fmt.Errorf("failed to schedule episode: %w", err)
		}

		fmt.Printf("Episode scheduled successfully!\n")
		fmt.Printf("Episode ID: %s\n", result.EpisodeID)
		fmt.Printf("Status: %s\n", internal.StatusCodeToString(result.Status))
		fmt.Printf("Publish Date: %s\n", result.PublishDate)
		return nil
	},
}

var episodesDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete an episode",
	Long: `Delete an episode by ID.

Note: The PodHome API does not currently support deletion.
This command will return an error if the API doesn't support it.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if deleteEpisodeID == "" {
			return fmt.Errorf("--id is required")
		}
		return fmt.Errorf("episode deletion is not supported by the PodHome API")
	},
}

func init() {
	rootCmd.AddCommand(episodesCmd)

	episodesCmd.AddCommand(episodesListCmd)
	episodesCmd.AddCommand(episodesCreateCmd)
	episodesCmd.AddCommand(episodesUpdateCmd)
	episodesCmd.AddCommand(episodesScheduleCmd)
	episodesCmd.AddCommand(episodesDeleteCmd)

	// List flags
	episodesListCmd.Flags().StringVar(&listStatus, "status", "", "Filter by status: 0=Draft, 1=Scheduled, 2=Published, 3=LivePending, 4=Live, 5=LiveEnded")
	episodesListCmd.Flags().BoolVar(&includeTranscript, "include-transcript", false, "Include transcript in response")
	episodesListCmd.Flags().BoolVar(&includeChapters, "include-chapters", false, "Include chapters in response")
	episodesListCmd.Flags().BoolVar(&includeDownloads, "include-downloads", false, "Include download counts in response")
	episodesListCmd.Flags().BoolVar(&includePeople, "include-people", false, "Include people in response")

	// Create flags
	episodesCreateCmd.Flags().StringVar(&createFileURL, "file-url", "", "URL to the audio file (required)")
	episodesCreateCmd.Flags().StringVar(&createTitle, "title", "", "Episode title (required)")
	episodesCreateCmd.Flags().StringVar(&createDescription, "description", "", "Episode description")
	episodesCreateCmd.Flags().StringVar(&createLink, "link", "", "Canonical link for the episode")
	episodesCreateCmd.Flags().StringVar(&createPublishDate, "publish-date", "", "ISO-8601 publish date (e.g., 2025-07-20T10:00:00Z)")
	episodesCreateCmd.Flags().BoolVar(&createUseAI, "use-ai", false, "Use Podhome AI to generate transcript and details")
	episodesCreateCmd.Flags().BoolVar(&createSuggestChapters, "suggest-chapters", false, "Generate chapters (requires --use-ai)")
	episodesCreateCmd.Flags().BoolVar(&createSuggestDetails, "suggest-details", false, "Generate title/description (requires --use-ai)")
	episodesCreateCmd.Flags().BoolVar(&createSuggestClips, "suggest-clips", false, "Generate clips (requires --use-ai)")
	episodesCreateCmd.Flags().BoolVar(&createEnhanceAudio, "enhance-audio", false, "Enhance audio quality (paid feature)")

	// Update flags
	episodesUpdateCmd.Flags().StringVar(&updateEpisodeID, "id", "", "Episode ID to update (required)")
	episodesUpdateCmd.Flags().StringVar(&updateTitle, "title", "", "New title")
	episodesUpdateCmd.Flags().StringVar(&updateDescription, "description", "", "New description")
	episodesUpdateCmd.Flags().IntVar(&updateEpisodeNr, "episode-number", 0, "Episode number")
	episodesUpdateCmd.Flags().IntVar(&updateSeasonNr, "season-number", 0, "Season number")
	episodesUpdateCmd.Flags().StringVar(&updateImageURL, "image-url", "", "Episode image URL")

	// Schedule flags
	episodesScheduleCmd.Flags().StringVar(&scheduleEpisodeID, "id", "", "Episode ID to schedule (required)")
	episodesScheduleCmd.Flags().BoolVar(&schedulePublishNow, "now", false, "Publish immediately")
	episodesScheduleCmd.Flags().StringVar(&scheduleDate, "date", "", "ISO-8601 publish date")

	// Delete flags
	episodesDeleteCmd.Flags().StringVar(&deleteEpisodeID, "id", "", "Episode ID to delete (required)")
}
