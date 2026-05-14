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
	Timestamp   time.Time       `json:"-"`
	RawTime     json.RawMessage `json:"timestamp"`
	Severity    string          `json:"severity"`
	ServiceName string          `json:"service.name"`
	ServiceVer  string          `json:"service.version"`
	Environment string          `json:"deployment.environment"`
	HostName    string          `json:"host.name"`
	PID         int             `json:"process.pid"`
	RawRequest  string          `json:"request.id"`
	Message     string          `json:"log.message"`

	// HTTP/trace fields from OpenTelemetry-style logs
	TraceID     string          `json:"trace_id"`
	SpanID      string          `json:"span_id"`
	HTTPMethod  string          `json:"http.method"`
	HTTPRoute   string          `json:"http.route"`
	HTTPScheme  string          `json:"http.scheme"`
	HTTPHost    string          `json:"http.host"`
	ClientIP    string          `json:"http.client_ip"`
	UserAgent   json.RawMessage `json:"http.user_agent"`
	RequestBody string          `json:"request.body"`

	// Parsed nested fields (not from JSON directly)
	Request      *RequestPayload
	UserAgentStr string `json:"-"` // extracted user-agent string from nested object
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

	// Parse timestamp: supports RFC3339 string or epoch milliseconds (number)
	entry.Timestamp = parseTimestamp(entry.RawTime)

	// Extract user-agent string from nested object (e.g. {"raw":"Mozilla/5.0",...})
	if len(entry.UserAgent) > 0 {
		var ua struct {
			Raw string `json:"raw"`
		}
		if json.Unmarshal(entry.UserAgent, &ua) == nil && ua.Raw != "" {
			entry.UserAgentStr = ua.Raw
		}
	}

	// Parse nested request.id JSON string (old format: JSON payload; new format: plain trace ID)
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

// parseTimestamp handles both RFC3339 string timestamps and epoch millisecond numbers.
func parseTimestamp(raw json.RawMessage) time.Time {
	if len(raw) == 0 {
		return time.Time{}
	}

	// Try as quoted string first (RFC3339)
	var s string
	if json.Unmarshal(raw, &s) == nil {
		if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
			return t
		}
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			return t
		}
		return time.Time{}
	}

	// Try as number (epoch milliseconds)
	var n float64
	if json.Unmarshal(raw, &n) == nil {
		ms := int64(n)
		return time.Unix(ms/1000, (ms%1000)*int64(time.Millisecond))
	}

	return time.Time{}
}

// RawTimeString returns the timestamp as a display string for non-JSON parsers.
func RawTimeString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	return strings.Trim(string(raw), `"`)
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
