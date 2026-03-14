// root.go defines the root cobra command for the loglens CLI.
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "loglens",
	Short: "Analytics CLI for KBM Chocolat service logs",
	Long: `loglens — Analytics CLI for kbm_chocolat_service structured JSON logs.

Commands:
  view    Parse and pretty-print log entries with color and filters
  stats   Show aggregated statistics (severity, status codes, timing)
  follow  Stream new log entries in real time (like tail -f)
  trace   Deep analysis of all entries for a requestId or userId

Examples:
  loglens view app.log --severity ERROR
  loglens view app.log --code 500 --compact
  loglens stats app.log --env production
  loglens follow app.log --severity ERROR --compact
  loglens trace app.log --request-id <id>
  loglens trace app.log --user-id <id>`,
}

// Execute is the entry point called by main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
