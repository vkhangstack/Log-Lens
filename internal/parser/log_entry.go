// Package parser handles parsing of structured JSON log entries.
package parser

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// LogEntry represents a single structured log line from the service.
type LogEntry struct {
	Timestamp   time.Time `json:"-"`
	RawTime     string    `json:"timestamp"`
	Severity    string    `json:"severity"`
	ServiceName string    `json:"service.name"`
	ServiceVer  string    `json:"service.version"`
	Environment string    `json:"deployment.environment"`
	HostName    string    `json:"host.name"`
	PID         int       `json:"process.pid"`
	RawRequest  string    `json:"request.id"`
	Message     string    `json:"log.message"`

	// Parsed nested fields (not from JSON directly)
	Request *RequestPayload
}

// RequestPayload is the nested JSON inside the "request.id" field.
type RequestPayload struct {
	Code        string          `json:"code"`
	Data        json.RawMessage `json:"data"`
	Message     string          `json:"message"`
	RequestID   string          `json:"requestId"`
	RequestTime string          `json:"requestTime"`

	// Extracted from Data — populated after parsing
	UserID string `json:"-"`
}

// commonUserIDKeys are candidate keys searched inside the data payload.
var commonUserIDKeys = []string{"userId", "user_id", "uid", "accountId", "account_id", "memberId", "member_id"}

// ParseLine auto-detects the log format (JSON or inline text) and parses accordingly.
func ParseLine(line []byte) (*LogEntry, error) {
	// Non-JSON lines: try inline text pattern, fall back to best-effort raw parser
	if len(line) > 0 && line[0] != '{' {
		if entry, err := ParseInlineText(line); err == nil {
			return entry, nil
		}
		return ParseRawText(line), nil
	}

	var entry LogEntry
	if err := json.Unmarshal(line, &entry); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	// Parse ISO timestamp
	if t, err := time.Parse(time.RFC3339Nano, entry.RawTime); err == nil {
		entry.Timestamp = t
	}

	// Parse nested request.id JSON string
	if entry.RawRequest != "" {
		var req RequestPayload
		if err := json.Unmarshal([]byte(entry.RawRequest), &req); err == nil {
			// Extract userId from the data payload if present
			if len(req.Data) > 0 && string(req.Data) != "null" {
				req.UserID = extractUserID(req.Data)
			}
			entry.Request = &req
		}
	}

	return &entry, nil
}

// extractUserID searches common userId keys inside a JSON object payload.
func extractUserID(data json.RawMessage) string {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return ""
	}
	for _, key := range commonUserIDKeys {
		if raw, ok := m[key]; ok {
			// Strip surrounding quotes for string values
			var s string
			if err := json.Unmarshal(raw, &s); err == nil && s != "" {
				return s
			}
			// Numeric ids
			return strings.Trim(string(raw), `"`)
		}
	}
	return ""
}
