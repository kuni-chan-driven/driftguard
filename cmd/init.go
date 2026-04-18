package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init <url>",
	Short: "Record a baseline snapshot of an API endpoint",
	Long: `Record a baseline snapshot of an API endpoint.

DriftGuard will fetch the given URL, infer the JSON schema of the
response, and save it as a baseline for future comparisons.

Examples:
  driftguard init https://api.example.com/v1/users
  driftguard init https://api.example.com/v1/users --output ./baselines/`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		url := args[0]
		outputDir, _ := cmd.Flags().GetString("output")

		fmt.Printf("Recording baseline for: %s\n", url)
		if verbose {
			fmt.Printf("Output directory: %s\n", outputDir)
		}

		// TODO: implement baseline recording
		// 1. Fetch the URL
		// 2. Infer JSON schema from response body
		// 3. Save baseline snapshot to outputDir
		fmt.Println("⚠️  init command not yet implemented (sprint starts Apr 19)")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
	initCmd.Flags().StringP("output", "o", "./baselines", "directory to store baseline snapshots")
}
