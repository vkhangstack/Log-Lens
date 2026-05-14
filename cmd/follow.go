// follow.go implements the "follow" subcommand: tail a log file and print new entries in real time.
package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/vkhangstack/loglens/internal/display"
	"github.com/vkhangstack/loglens/internal/filter"
	"github.com/vkhangstack/loglens/internal/parser"

	"github.com/spf13/cobra"
)

var followFlags struct {
	severity   string
	service    string
	statusCode string
	search     string
	compact    bool
	pollMs     int
}

var followCmd = &cobra.Command{
	Use:   "follow <file>",
	Short: "Tail a log file and stream new entries (like tail -f)",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runFollow,
}

func init() {
	f := followCmd.Flags()
	f.StringVarP(&followFlags.severity, "severity", "s", "", "Filter by severity")
	f.StringVarP(&followFlags.service, "service", "S", "", "Filter by service name (partial match)")
	f.StringVarP(&followFlags.statusCode, "code", "c", "", "Filter by HTTP status code")
	f.StringVarP(&followFlags.search, "search", "q", "", "Search substring in log.message")
	f.BoolVar(&followFlags.compact, "compact", false, "One-line compact output")
	f.IntVar(&followFlags.pollMs, "poll", 250, "Poll interval in milliseconds")
	rootCmd.AddCommand(followCmd)
}

func runFollow(cmd *cobra.Command, args []string) error {
	opts := filter.Options{
		Severity:   followFlags.severity,
		Service:    followFlags.service,
		StatusCode: followFlags.statusCode,
		Search:     followFlags.search,
	}

	f, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer f.Close()

	// Seek to end so we only see new entries
	if _, err := f.Seek(0, io.SeekEnd); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Following %s — press Ctrl+C to stop\n", args[0])

	reader := bufio.NewReader(f)
	poll := time.Duration(followFlags.pollMs) * time.Millisecond

	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				time.Sleep(poll)
				continue
			}
			return err
		}
		if len(line) == 0 {
			continue
		}
		entry, parseErr := parser.ParseLine(line)
		if parseErr != nil {
			continue // skip malformed lines silently in follow mode
		}
		if !filter.Match(entry, opts) {
			continue
		}
		if followFlags.compact {
			display.PrintCompact(entry)
		} else {
			display.PrintEntry(entry)
		}
	}
}
