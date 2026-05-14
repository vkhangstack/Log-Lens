// raw_text.go is a best-effort fallback parser for any unrecognized log line format.
// It never fails — always returns a non-nil LogEntry with at least the raw message.
package parser

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"
)

// rawTimestampParsers tries to peel a timestamp off the front of a log line.
// Each entry pairs a prefix pattern with the time layouts to try against it.
var rawTimestampParsers = []struct {
	re      *regexp.Regexp
	layouts []string
}{
	{
		// ISO-8601 with milliseconds: 2006-01-02T15:04:05.000 or 2006-01-02 15:04:05.000
		regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}[.,]\d+)`),
		[]string{"2006-01-02T15:04:05.000", "2006-01-02 15:04:05.000", "2006-01-02T15:04:05,000", "2006-01-02 15:04:05,000"},
	},
	{
		// ISO-8601 without milliseconds: 2006-01-02T15:04:05
		regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2})`),
		[]string{"2006-01-02T15:04:05", "2006-01-02 15:04:05"},
	},
	{
		// Bracketed ISO: [2006-01-02T15:04:05.000]
		regexp.MustCompile(`^\[(\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}[.,]\d+)\]`),
		[]string{"2006-01-02T15:04:05.000", "2006-01-02 15:04:05.000"},
	},
}

// rawSeverityRE matches a severity keyword anywhere in the line.
var rawSeverityRE = regexp.MustCompile(`(?i)\b(TRACE|DEBUG|INFO|WARN(?:ING)?|ERROR|FATAL|CRITICAL)\b`)

// ParseRawText parses any log line without assuming a specific format.
// Timestamp and severity are extracted on a best-effort basis; the full original
// line is always preserved as Message so nothing is lost.
func ParseRawText(line []byte) *LogEntry {
	s := string(line)
	entry := &LogEntry{Message: s}

	// Try to peel a timestamp from the start of the line
	for _, p := range rawTimestampParsers {
		loc := p.re.FindStringIndex(s)
		if loc == nil {
			continue
		}
		raw := s[loc[0]:loc[1]]
		// Strip surrounding brackets if any
		tsStr := strings.Trim(raw, "[]")
		for _, layout := range p.layouts {
			if t, err := time.Parse(layout, tsStr); err == nil {
				entry.Timestamp = t
				entry.RawTime = json.RawMessage(`"` + tsStr + `"`)
				// Trim the timestamp prefix (and a trailing space/bracket) from message
				entry.Message = strings.TrimSpace(s[loc[1]:])
				break
			}
		}
		if !entry.Timestamp.IsZero() {
			break
		}
	}

	// Extract severity keyword from the message; strip it if it appears at the very start
	if loc := rawSeverityRE.FindStringIndex(entry.Message); loc != nil {
		sev := strings.ToUpper(entry.Message[loc[0]:loc[1]])
		if sev == "WARNING" {
			sev = "WARN"
		}
		entry.Severity = sev
		// Remove severity token when it leads the message (avoids duplication in display)
		if loc[0] == 0 {
			entry.Message = strings.TrimSpace(entry.Message[loc[1]:])
			// Also strip common surrounding brackets: [INFO], (DEBUG), etc.
		} else if loc[0] > 0 && entry.Message[loc[0]-1] == '[' {
			// Bracketed at start: "[INFO] rest"
			rest := strings.TrimSpace(entry.Message[loc[1]:])
			if strings.HasPrefix(rest, "]") {
				entry.Message = strings.TrimSpace(rest[1:])
			}
		}
	}

	return entry
}
