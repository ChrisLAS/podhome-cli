package cmd

import (
	"fmt"
	"os"

	"github.com/ChrisLAS/podhome-cli/internal"
	"github.com/spf13/cobra"
)

var (
	baseURL string
	apiKey  string
	cfg     *internal.Config
)

var rootCmd = &cobra.Command{
	Use:   "podhome",
	Short: "PodHome CLI - Manage your podcast episodes, clips, and webhooks",
	Long: `PodHome CLI allows you to manage your podcast through the PodHome Integration API.

Configure authentication:
  - Set PODHOME_API_KEY environment variable
  - Or use --api-key flag

Configure base URL:
  - Set PODHOME_BASE_URL environment variable (default: https://podhome.fm)
  - Or use --base-url flag

Examples:
  podhome episodes list
  podhome episodes create --file-url https://example.com/audio.mp3 --title "My Episode"
  podhome webhooks subscribe --url https://example.com/webhook --action-type episode_published`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		cfg = internal.NewConfig(baseURL, apiKey)
		if cfg.APIKey == "" {
			fmt.Fprintf(os.Stderr, "Error: API key required. Set PODHOME_API_KEY or use --api-key flag.\n")
			os.Exit(1)
		}
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&baseURL, "base-url", "", "Base URL for API (default: https://podhome.fm)")
	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", "", "API key for authentication (or set PODHOME_API_KEY)")
}
