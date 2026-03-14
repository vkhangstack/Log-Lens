// stats.go implements the "stats" subcommand: aggregate and summarize log entries.
package cmd

import (
	"fmt"
	"os"

	"github.com/vkhangstack/loglens/internal/display"
	"github.com/vkhangstack/loglens/internal/filter"
	"github.com/vkhangstack/loglens/internal/parser"

	"github.com/spf13/cobra"
)

var statsFlags struct {
	severity    string
	service     string
	environment string
	from        string
	to          string
}

var statsCmd = &cobra.Command{
	Use:   "stats [file]",
	Short: "Show aggregated statistics for log entries",
	Long:  "Read NDJSON log file (or stdin) and print a summary: severity breakdown, status codes, request timing.",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runStats,
}

func init() {
	f := statsCmd.Flags()
	f.StringVarP(&statsFlags.severity, "severity", "s", "", "Filter by severity before aggregating")
	f.StringVarP(&statsFlags.service, "service", "S", "", "Filter by service name (partial match)")
	f.StringVarP(&statsFlags.environment, "env", "e", "", "Filter by deployment environment")
	f.StringVar(&statsFlags.from, "from", "", "Only include entries from this time onwards")
	f.StringVar(&statsFlags.to, "to", "", "Only include entries up to this time")
	rootCmd.AddCommand(statsCmd)
}

func runStats(cmd *cobra.Command, args []string) error {
	// Reuse view's flag values via a local opts build
	viewFlags.severity = statsFlags.severity
	viewFlags.service = statsFlags.service
	viewFlags.environment = statsFlags.environment
	viewFlags.from = statsFlags.from
	viewFlags.to = statsFlags.to
	opts, err := buildFilterOptions()
	if err != nil {
		return err
	}

	scanner, cleanup, err := openInput(args)
	if err != nil {
		return err
	}
	defer cleanup()

	stats := display.NewStats()
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		entry, parseErr := parser.ParseLine(line)
		if parseErr != nil {
			fmt.Fprintf(os.Stderr, "parse error: %v\n", parseErr)
			continue
		}
		if !filter.Match(entry, opts) {
			continue
		}
		stats.Add(entry)
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	display.PrintStats(stats)
	return nil
}
