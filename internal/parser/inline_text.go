// inline_text.go handles parsing of Java-style inline text log lines.
package parser

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// inlinePattern matches Java-style inline text log format:
// m?{timestamp} [{SEVERITY}] [{pid}] {shortClass} -{level} {fullClass} - [id: {workerId} {userId}] [line: {n}] - {message}
var inlinePattern = regexp.MustCompile(
	`^m?(\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}:\d{2}[.,]\d+)\s+\[(\w+)\]\s+\[(\d+)\]\s+\S+\s+-\w+\s+(\S+)\s+-\s+(?:\[id:\s+([\w-]+)\s+([\w_]+)\]\s+)?(?:\[line:\s+\d+\]\s+)?-\s+(.+)$`,
)

// inlineTimestampLayouts are tried in order when parsing the inline timestamp.
var inlineTimestampLayouts = []string{
	"2006-01-02 15:04:05.000",
	"2006-01-02T15:04:05.000",
	"2006-01-02 15:04:05,000",
}

// ParseInlineText parses a Java-style inline text log line into a LogEntry.
// Expected format: m?{timestamp} [{SEVERITY}] [{pid}] {shortClass} -{level} {fullClass} - [id: {workerId} {userId}] [line: {n}] - {message}
func ParseInlineText(line []byte) (*LogEntry, error) {
	m := inlinePattern.FindSubmatch(line)
	if m == nil {
		return nil, fmt.Errorf("line does not match inline text log format")
	}

	// m[1]=timestamp, m[2]=severity, m[3]=pid, m[4]=fullClass
	// m[5]=workerId (optional), m[6]=userId (optional), m[7]=message
	tsStr := string(m[1])
	entry := &LogEntry{
		RawTime:     json.RawMessage(`"` + tsStr + `"`),
		Severity:    string(m[2]),
		ServiceName: string(m[4]),
		Message:     string(m[7]),
	}

	// Parse thread/process id
	if pid, err := strconv.Atoi(string(m[3])); err == nil {
		entry.PID = pid
	}

	// Parse timestamp using known layouts
	for _, layout := range inlineTimestampLayouts {
		if t, err := time.Parse(layout, tsStr); err == nil {
			entry.Timestamp = t
			break
		}
	}

	// Populate request context if worker/user IDs are present
	if len(m[6]) > 0 {
		entry.Request = &RequestPayload{
			RequestID: string(m[5]), // worker id used as correlation id
			UserID:    string(m[6]),
		}
	}

	return entry, nil
}
