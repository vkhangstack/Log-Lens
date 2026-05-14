// trace.go implements the "trace" subcommand: deep analysis of a request or user session.
package cmd

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/vkhangstack/loglens/internal/display"
	"github.com/vkhangstack/loglens/internal/parser"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var traceFlags struct {
	requestID string
	userID    string
	file      string
	compact   bool
}

var (
	colorHeader  = color.New(color.FgHiCyan, color.Bold)
	colorDivider = color.New(color.FgHiBlack)
	colorLabel   = color.New(color.FgHiBlack)
	colorValue   = color.New(color.FgHiWhite)
	colorOK      = color.New(color.FgGreen)
	colorFail    = color.New(color.FgRed)
)

var traceCmd = &cobra.Command{
	Use:   "trace <file>",
	Short: "Deep analysis of all log entries for a requestId or userId",
	Long: `Scan the log file and collect every entry matching the given requestId or userId,
then display a chronological timeline with request details, timing, and a summary.`,
	Args: cobra.MinimumNArgs(1),
	RunE: runTrace,
}

func init() {
	f := traceCmd.Flags()
	f.StringVarP(&traceFlags.requestID, "request-id", "r", "", "Trace by exact requestId (inside request.id payload)")
	f.StringVarP(&traceFlags.userID, "user-id", "u", "", "Trace by userId extracted from data payload")
	f.BoolVar(&traceFlags.compact, "compact", false, "Compact one-line timeline entries")
	traceCmd.MarkFlagsOneRequired("request-id", "user-id")
	rootCmd.AddCommand(traceCmd)
}

func runTrace(cmd *cobra.Command, args []string) error {
	scanner, cleanup, err := openInput(args)
	if err != nil {
		return err
	}
	defer cleanup()

	var entries []*parser.LogEntry

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		entry, parseErr := parser.ParseLine(line)
		if parseErr != nil {
			continue
		}
		if matchTrace(entry) {
			entries = append(entries, entry)
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	if len(entries) == 0 {
		fmt.Println(colorFail.Sprint("No entries found for the given trace criteria."))
		return nil
	}

	printTrace(entries)
	return nil
}

// matchTrace checks if an entry matches the trace flags.
func matchTrace(entry *parser.LogEntry) bool {
	if traceFlags.requestID != "" {
		// Match against nested RequestPayload.RequestID (old format)
		if entry.Request != nil && entry.Request.RequestID == traceFlags.requestID {
			return true
		}
		// Match against trace_id field (OpenTelemetry format)
		if entry.TraceID == traceFlags.requestID {
			return true
		}
		// Match against raw request.id field (plain string trace ID)
		if entry.RawRequest == traceFlags.requestID {
			return true
		}
		return false
	}
	if traceFlags.userID != "" {
		return entry.Request != nil && entry.Request.UserID == traceFlags.userID
	}
	return false
}

// printTrace renders the timeline and summary for collected entries.
func printTrace(entries []*parser.LogEntry) {
	sep := colorDivider.Sprint(strings.Repeat("═", 70))
	thin := colorDivider.Sprint(strings.Repeat("─", 70))

	// Header
	fmt.Println(sep)
	if traceFlags.requestID != "" {
		fmt.Printf("  %s  %s\n", colorHeader.Sprint("REQUEST TRACE"), colorValue.Sprint(traceFlags.requestID))
	} else {
		fmt.Printf("  %s  %s\n", colorHeader.Sprint("USER SESSION TRACE"), colorValue.Sprint(traceFlags.userID))
	}
	fmt.Printf("  %s %d entries\n", colorLabel.Sprint("Found:"), len(entries))
	fmt.Println(sep)

	// Timeline
	fmt.Printf("\n  %s\n\n", colorHeader.Sprint("Timeline"))
	for i, entry := range entries {
		printTimelineEntry(i+1, entry)
	}

	// Summary
	fmt.Println(thin)
	printTraceSummary(entries)
	fmt.Println(sep)
}

// printTimelineEntry renders a single timeline step.
func printTimelineEntry(step int, entry *parser.LogEntry) {
	if traceFlags.compact {
		display.PrintCompact(entry)
		return
	}

	stepLabel := colorDivider.Sprintf("  [%02d]", step)
	timeStr := colorLabel.Sprint(entry.Timestamp.Format("15:04:05.000"))
	sevColor := severityColorFor(entry.Severity)
	sev := sevColor.Sprintf("%-5s", entry.Severity)

	fmt.Printf("%s %s %s  %s\n", stepLabel, timeStr, sev, colorValue.Sprint(entry.Message))

	if entry.Request != nil {
		req := entry.Request
		codeColor := statusColorFor(req.Code)
		fmt.Printf("       %s %s  %s %s\n",
			colorLabel.Sprint("→"),
			codeColor.Sprintf("HTTP %s", req.Code),
			colorLabel.Sprint(req.RequestTime),
			colorLabel.Sprintf("(%s)", req.Message),
		)
		// Print userId if tracing by request (gives context on who made the call)
		if traceFlags.requestID != "" && req.UserID != "" {
			fmt.Printf("       %s %s\n", colorLabel.Sprint("user:"), colorValue.Sprint(req.UserID))
		}
		// Print data fields inline
		if len(req.Data) > 0 && string(req.Data) != "null" {
			var m map[string]any
			if err := json.Unmarshal(req.Data, &m); err == nil && len(m) > 0 {
				dataBytes, _ := json.MarshalIndent(m, "       ", "  ")
				fmt.Printf("       %s\n       %s\n", colorLabel.Sprint("data:"), colorLabel.Sprint(string(dataBytes)))
			}
		}
	}
	fmt.Println()
}

// printTraceSummary renders aggregated stats for the traced entries.
func printTraceSummary(entries []*parser.LogEntry) {
	stats := display.NewStats()
	for _, e := range entries {
		stats.Add(e)
	}

	var span time.Duration
	if !stats.FirstSeen.IsZero() {
		span = stats.LastSeen.Sub(stats.FirstSeen)
	}

	fmt.Printf("\n  %s\n", colorHeader.Sprint("Summary"))
	fmt.Printf("  %-18s %d\n", colorLabel.Sprint("Total entries:"), stats.Total)
	if span > 0 {
		fmt.Printf("  %-18s %s\n", colorLabel.Sprint("Session span:"), colorValue.Sprint(span.Round(time.Millisecond)))
		fmt.Printf("  %-18s %s\n", colorLabel.Sprint("First event:"), colorLabel.Sprint(stats.FirstSeen.Format("2006-01-02 15:04:05.000")))
		fmt.Printf("  %-18s %s\n", colorLabel.Sprint("Last event:"), colorLabel.Sprint(stats.LastSeen.Format("2006-01-02 15:04:05.000")))
	}

	// Status codes
	if len(stats.ByStatusCode) > 0 {
		fmt.Printf("  %-18s", colorLabel.Sprint("Status codes:"))
		parts := []string{}
		for code, n := range stats.ByStatusCode {
			parts = append(parts, statusColorFor(code).Sprintf("%s×%d", code, n))
		}
		fmt.Printf(" %s\n", strings.Join(parts, "  "))
	}

	// Severity
	fmt.Printf("  %-18s", colorLabel.Sprint("Severities:"))
	parts := []string{}
	for sev, n := range stats.BySeverity {
		parts = append(parts, severityColorFor(sev).Sprintf("%s×%d", sev, n))
	}
	fmt.Printf(" %s\n", strings.Join(parts, "  "))

	// Request timing
	if stats.ReqCount > 0 {
		avg := stats.TotalReqTime / time.Duration(stats.ReqCount)
		fmt.Printf("  %-18s avg %s  min %s  max %s\n",
			colorLabel.Sprint("Request time:"),
			colorValue.Sprint(avg.Round(time.Millisecond)),
			colorOK.Sprint(stats.MinReqTime.Round(time.Millisecond)),
			colorFail.Sprint(stats.MaxReqTime.Round(time.Millisecond)),
		)
	}
	fmt.Println()
}

// severityColorFor returns a color for a severity string (local helper to avoid import cycle).
func severityColorFor(sev string) *color.Color {
	switch strings.ToUpper(sev) {
	case "DEBUG":
		return color.New(color.FgCyan)
	case "INFO":
		return color.New(color.FgGreen)
	case "WARN", "WARNING":
		return color.New(color.FgYellow)
	case "ERROR":
		return color.New(color.FgRed, color.Bold)
	case "FATAL", "CRITICAL":
		return color.New(color.FgRed, color.BgWhite, color.Bold)
	default:
		return color.New(color.FgWhite)
	}
}

// statusColorFor returns a color based on HTTP status code string.
func statusColorFor(code string) *color.Color {
	switch {
	case strings.HasPrefix(code, "2"):
		return color.New(color.FgGreen)
	case strings.HasPrefix(code, "4"):
		return color.New(color.FgYellow)
	case strings.HasPrefix(code, "5"):
		return color.New(color.FgRed)
	default:
		return color.New(color.FgWhite)
	}
}
