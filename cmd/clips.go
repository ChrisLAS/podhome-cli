package cmd

import (
	"fmt"

	"github.com/ChrisLAS/podhome-cli/internal"
	"github.com/spf13/cobra"
)

// Clip command flags
var (
	clipEpisodeID string
	clipTitle     string
	clipStartTime float64
	clipDuration  float64
)

var clipsCmd = &cobra.Command{
	Use:   "clips",
	Short: "Manage podcast clips (soundbites)",
}

var clipsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new clip from an episode",
	Long: `Create a soundbite clip from an existing episode.

Example:
  podhome clips create --episode-id 123e4567-... --title "Intro" --start-time 30.5 --duration 15`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if clipEpisodeID == "" {
			return fmt.Errorf("--episode-id is required")
		}
		if clipTitle == "" {
			return fmt.Errorf("--title is required")
		}
		if clipStartTime <= 0 {
			return fmt.Errorf("--start-time is required and must be positive")
		}
		if clipDuration <= 0 {
			return fmt.Errorf("--duration is required and must be positive")
		}

		req := internal.CreateClipRequest{
			EpisodeID: clipEpisodeID,
			Title:     clipTitle,
			StartTime: clipStartTime,
			Duration:  clipDuration,
		}

		clipID, err := cfg.CreateClip(req)
		if err != nil {
			return fmt.Errorf("failed to create clip: %w", err)
		}

		fmt.Printf("Clip created successfully!\n")
		fmt.Printf("Clip ID: %s\n", clipID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(clipsCmd)
	clipsCmd.AddCommand(clipsCreateCmd)

	clipsCreateCmd.Flags().StringVar(&clipEpisodeID, "episode-id", "", "Episode ID to create clip from (required)")
	clipsCreateCmd.Flags().StringVar(&clipTitle, "title", "", "Title of the clip (required)")
	clipsCreateCmd.Flags().Float64Var(&clipStartTime, "start-time", 0, "Start time in seconds (required)")
	clipsCreateCmd.Flags().Float64Var(&clipDuration, "duration", 0, "Duration in seconds (required)")
}
