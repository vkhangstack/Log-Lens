// Package filter provides log entry filtering based on user criteria.
package filter

import (
	"strings"
	"time"

	"github.com/vkhangstack/loglens/internal/parser"
)

// Options holds all filter criteria for log queries.
type Options struct {
	Severity    string    // e.g. "ERROR", "WARN" — case-insensitive
	Service     string    // partial match on service.name
	Environment string    // exact match on deployment.environment
	Search      string    // substring search in log.message
	From        time.Time // inclusive start time
	To          time.Time // inclusive end time
	StatusCode  string    // filter by request.id code (e.g. "200", "500")
	RequestID   string    // exact match on requestId inside request.id payload
	UserID      string    // exact match on userId extracted from data payload
}

// Match returns true if the entry satisfies all non-empty filter criteria.
func Match(entry *parser.LogEntry, opts Options) bool {
	if opts.Severity != "" && !strings.EqualFold(entry.Severity, opts.Severity) {
		return false
	}
	if opts.Service != "" && !strings.Contains(strings.ToLower(entry.ServiceName), strings.ToLower(opts.Service)) {
		return false
	}
	if opts.Environment != "" && !strings.EqualFold(entry.Environment, opts.Environment) {
		return false
	}
	if opts.Search != "" && !strings.Contains(strings.ToLower(entry.Message), strings.ToLower(opts.Search)) {
		return false
	}
	if !opts.From.IsZero() && entry.Timestamp.Before(opts.From) {
		return false
	}
	if !opts.To.IsZero() && entry.Timestamp.After(opts.To) {
		return false
	}
	if opts.StatusCode != "" && (entry.Request == nil || entry.Request.Code != opts.StatusCode) {
		return false
	}
	if opts.RequestID != "" && (entry.Request == nil || entry.Request.RequestID != opts.RequestID) {
		return false
	}
	if opts.UserID != "" && (entry.Request == nil || entry.Request.UserID != opts.UserID) {
		return false
	}
	return true
}
