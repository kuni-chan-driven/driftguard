package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var watchCmd = &cobra.Command{
	Use:   "watch <url>",
	Short: "Continuously monitor an API endpoint for drift",
	Long: `Continuously monitor an API endpoint for drift.

DriftGuard will poll the given URL at the specified interval and
alert you whenever the response schema changes from the baseline.
Press Ctrl+C to stop watching.

Examples:
  driftguard watch https://api.example.com/v1/users
  driftguard watch https://api.example.com/v1/users --interval 30
  driftguard watch https://api.example.com/v1/users --interval 300 --format json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		url := args[0]
		interval, _ := cmd.Flags().GetInt("interval")
		baselineDir, _ := cmd.Flags().GetString("baseline")
		format, _ := cmd.Flags().GetString("format")

		fmt.Printf("Watching API for drift: %s (every %ds)\n", url, interval)
		if verbose {
			fmt.Printf("Baseline directory: %s\n", baselineDir)
			fmt.Printf("Output format: %s\n", format)
		}

		// TODO: implement continuous watch loop
		// 1. Load baseline from baselineDir
		// 2. Loop every <interval> seconds:
		//    a. Fetch URL
		//    b. Infer schema
		//    c. Diff against baseline
		//    d. Report any changes
		//    e. Optionally update baseline on change
		fmt.Println("⚠️  watch command not yet implemented (sprint starts Apr 19)")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(watchCmd)
	watchCmd.Flags().IntP("interval", "i", 60, "polling interval in seconds")
	watchCmd.Flags().StringP("baseline", "b", "./baselines", "directory containing baseline snapshots")
	watchCmd.Flags().StringP("format", "f", "text", "output format: text, json, github")
}
