package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var checkCmd = &cobra.Command{
	Use:   "check <url>",
	Short: "Compare a live API response against the stored baseline",
	Long: `Compare a live API response against the stored baseline.

DriftGuard fetches the given URL, infers its current JSON schema,
and compares it against the previously recorded baseline. Any
structural differences are reported as drift.

Exit codes:
  0 — No drift detected
  1 — Drift detected or error occurred

Examples:
  driftguard check https://api.example.com/v1/users
  driftguard check https://api.example.com/v1/users --baseline ./baselines/
  driftguard check https://api.example.com/v1/users --format json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		url := args[0]
		baselineDir, _ := cmd.Flags().GetString("baseline")
		format, _ := cmd.Flags().GetString("format")

		fmt.Printf("Checking API for drift: %s\n", url)
		if verbose {
			fmt.Printf("Baseline directory: %s\n", baselineDir)
			fmt.Printf("Output format: %s\n", format)
		}

		// TODO: implement drift check
		// 1. Fetch the URL
		// 2. Infer JSON schema from response body
		// 3. Load baseline from baselineDir
		// 4. Diff the two schemas
		// 5. Report results using reporter package
		fmt.Println("⚠️  check command not yet implemented (sprint starts Apr 19)")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(checkCmd)
	checkCmd.Flags().StringP("baseline", "b", "./baselines", "directory containing baseline snapshots")
	checkCmd.Flags().StringP("format", "f", "text", "output format: text, json, github")
}
