// view.go implements the "view" subcommand: parse, filter, and pretty-print log entries.
package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/vkhangstack/loglens/internal/display"
	"github.com/vkhangstack/loglens/internal/filter"
	"github.com/vkhangstack/loglens/internal/parser"

	"github.com/spf13/cobra"
)

var viewFlags struct {
	severity    string
	service     string
	environment string
	search      string
	statusCode  string
	from        string
	to          string
	compact     bool
	limit       int
}

var viewCmd = &cobra.Command{
	Use:   "view [file]",
	Short: "Parse and pretty-print log entries",
	Long:  "Read NDJSON log file (or stdin) and display entries with color formatting and optional filters.",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runView,
}

func init() {
	f := viewCmd.Flags()
	f.StringVarP(&viewFlags.severity, "severity", "s", "", "Filter by severity (DEBUG|INFO|WARN|ERROR|FATAL)")
	f.StringVarP(&viewFlags.service, "service", "S", "", "Filter by service name (partial match)")
	f.StringVarP(&viewFlags.environment, "env", "e", "", "Filter by deployment environment")
	f.StringVarP(&viewFlags.search, "search", "q", "", "Search substring in log.message")
	f.StringVarP(&viewFlags.statusCode, "code", "c", "", "Filter by HTTP status code (e.g. 200, 500)")
	f.StringVar(&viewFlags.from, "from", "", "Show entries from time (RFC3339 or 2006-01-02T15:04:05)")
	f.StringVar(&viewFlags.to, "to", "", "Show entries up to time (RFC3339 or 2006-01-02T15:04:05)")
	f.BoolVar(&viewFlags.compact, "compact", false, "One-line compact output per entry")
	f.IntVarP(&viewFlags.limit, "limit", "n", 0, "Max number of entries to display (0 = unlimited)")
	rootCmd.AddCommand(viewCmd)
}

func runView(cmd *cobra.Command, args []string) error {
	opts, err := buildFilterOptions()
	if err != nil {
		return err
	}

	scanner, cleanup, err := openInput(args)
	if err != nil {
		return err
	}
	defer cleanup()

	count := 0
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		entry, err := parser.ParseLine(line)
		if err != nil {
			fmt.Fprintf(os.Stderr, "parse error: %v\n", err)
			continue
		}
		if !filter.Match(entry, opts) {
			continue
		}
		if viewFlags.compact {
			display.PrintCompact(entry)
		} else {
			display.PrintEntry(entry)
		}
		count++
		if viewFlags.limit > 0 && count >= viewFlags.limit {
			break
		}
	}
	return scanner.Err()
}

// buildFilterOptions translates CLI flags into a filter.Options struct.
func buildFilterOptions() (filter.Options, error) {
	opts := filter.Options{
		Severity:    viewFlags.severity,
		Service:     viewFlags.service,
		Environment: viewFlags.environment,
		Search:      viewFlags.search,
		StatusCode:  viewFlags.statusCode,
	}

	layouts := []string{time.RFC3339, time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02"}
	parseTime := func(s string) (time.Time, error) {
		for _, l := range layouts {
			if t, err := time.Parse(l, s); err == nil {
				return t, nil
			}
		}
		return time.Time{}, fmt.Errorf("unrecognized time format: %q", s)
	}

	if viewFlags.from != "" {
		t, err := parseTime(viewFlags.from)
		if err != nil {
			return opts, err
		}
		opts.From = t
	}
	if viewFlags.to != "" {
		t, err := parseTime(viewFlags.to)
		if err != nil {
			return opts, err
		}
		opts.To = t
	}
	return opts, nil
}

// openInput returns a scanner over the given file(s) or stdin.
// Supports multiple args (shell-expanded globs) and glob patterns within a single arg.
func openInput(args []string) (*bufio.Scanner, func(), error) {
	if len(args) == 0 {
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
		return scanner, func() {}, nil
	}

	// Collect all file paths: expand globs in each arg, or use shell-expanded args directly
	var files []string
	for _, arg := range args {
		expanded, err := expandGlob(arg)
		if err != nil {
			return nil, nil, err
		}
		files = append(files, expanded...)
	}

	if len(files) == 1 {
		f, err := os.Open(files[0])
		if err != nil {
			return nil, nil, err
		}
		scanner := bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
		return scanner, func() { f.Close() }, nil
	}

	// Multiple files: concatenate them into a single reader
	var readers []io.Reader
	var closers []func()
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			for _, c := range closers {
				c()
			}
			return nil, nil, fmt.Errorf("open %s: %w", path, err)
		}
		readers = append(readers, f)
		closers = append(closers, func() { f.Close() })
	}

	combined := io.MultiReader(readers...)
	scanner := bufio.NewScanner(combined)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	cleanup := func() {
		for _, c := range closers {
			c()
		}
	}
	return scanner, cleanup, nil
}

// expandGlob resolves a file path that may contain glob characters into sorted file paths.
// If the path has no glob characters, it is returned as-is.
func expandGlob(pattern string) ([]string, error) {
	// Check if the pattern contains glob characters
	if !hasGlobChar(pattern) {
		return []string{pattern}, nil
	}

	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid glob pattern %q: %w", pattern, err)
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no files match pattern %q", pattern)
	}

	sort.Strings(matches)
	return matches, nil
}

// hasGlobChar returns true if the string contains glob metacharacters.
func hasGlobChar(s string) bool {
	for _, c := range s {
		if c == '*' || c == '?' || c == '[' {
			return true
		}
	}
	return false
}
