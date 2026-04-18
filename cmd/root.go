package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	cfgFile string
	verbose bool
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "driftguard",
	Short: "Detect unintended API changes in production",
	Long: `DriftGuard monitors your APIs for unintended changes by comparing
live traffic against a recorded baseline.

It captures the schema of your API responses and alerts you when
the structure changes unexpectedly — catching breaking changes
before your users do.

Examples:
  # Record a baseline snapshot of an API
  driftguard init https://api.example.com/v1/users

  # Check the current API against the baseline
  driftguard check https://api.example.com/v1/users

  # Continuously watch an API for drift
  driftguard watch https://api.example.com/v1/users --interval 60`,
	Version: "0.1.0",
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: $HOME/.driftguard.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")
}
