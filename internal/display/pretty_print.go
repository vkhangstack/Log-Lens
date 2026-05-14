// Package display handles colored, human-readable rendering of log entries.
package display

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/vkhangstack/loglens/internal/parser"

	"github.com/fatih/color"
)

var (
	colorDebug   = color.New(color.FgCyan)
	colorInfo    = color.New(color.FgGreen)
	colorWarn    = color.New(color.FgYellow)
	colorError   = color.New(color.FgRed, color.Bold)
	colorFatal   = color.New(color.FgRed, color.BgWhite, color.Bold)
	colorTime    = color.New(color.FgHiBlack)
	colorService = color.New(color.FgMagenta)
	colorMsg     = color.New(color.FgWhite)
	colorKey     = color.New(color.FgHiBlack)
	colorVal     = color.New(color.FgHiWhite)
	colorCode2xx = color.New(color.FgGreen)
	colorCode4xx = color.New(color.FgYellow)
	colorCode5xx = color.New(color.FgRed)
)

// severityColor returns the color printer for a given severity level.
func severityColor(sev string) *color.Color {
	switch strings.ToUpper(sev) {
	case "DEBUG":
		return colorDebug
	case "INFO":
		return colorInfo
	case "WARN", "WARNING":
		return colorWarn
	case "ERROR":
		return colorError
	case "FATAL", "CRITICAL":
		return colorFatal
	default:
		return colorInfo
	}
}

// statusColor returns the color printer based on HTTP status code string.
func statusColor(code string) *color.Color {
	if strings.HasPrefix(code, "2") {
		return colorCode2xx
	}
	if strings.HasPrefix(code, "4") {
		return colorCode4xx
	}
	if strings.HasPrefix(code, "5") {
		return colorCode5xx
	}
	return colorVal
}

// PrintEntry renders a single log entry to stdout in a readable format.
func PrintEntry(entry *parser.LogEntry) {
	sevColor := severityColor(entry.Severity)

	// Header line: timestamp | severity | service[@version] [env]
	tsDisplay := "?"
	if !entry.Timestamp.IsZero() {
		tsDisplay = entry.Timestamp.Format("2006-01-02 15:04:05.000")
	}
	timeStr := colorTime.Sprint(tsDisplay)
	sevStr := sevColor.Sprintf("%-5s", entry.Severity)

	svcPart := entry.ServiceName
	if entry.ServiceVer != "" {
		svcPart = entry.ServiceName + "@" + entry.ServiceVer
	}
	svcStr := colorService.Sprint(svcPart)

	envStr := ""
	if entry.Environment != "" {
		envStr = " " + colorKey.Sprintf("[%s]", entry.Environment)
	}

	fmt.Printf("%s  %s  %s%s\n", timeStr, sevStr, svcStr, envStr)

	// Log message
	fmt.Printf("  %s %s\n", colorKey.Sprint("msg:"), colorMsg.Sprint(entry.Message))

	// Request payload if present
	if entry.Request != nil {
		req := entry.Request
		// Show HTTP status line only when a code is available (JSON format)
		if req.Code != "" {
			codeStr := statusColor(req.Code).Sprintf("HTTP %s", req.Code)
			fmt.Printf("  %s %s  %s %s  %s %s\n",
				colorKey.Sprint("status:"), codeStr,
				colorKey.Sprint("time:"), colorVal.Sprint(req.RequestTime),
				colorKey.Sprint("reqId:"), colorKey.Sprint(req.RequestID),
			)
		} else if req.RequestID != "" {
			// Inline text format: show worker correlation id and user id
			fmt.Printf("  %s %s", colorKey.Sprint("workerId:"), colorKey.Sprint(req.RequestID))
			if req.UserID != "" {
				fmt.Printf("  %s %s", colorKey.Sprint("userId:"), colorKey.Sprint(req.UserID))
			}
			fmt.Println()
		}
		if req.Message != "" {
			fmt.Printf("  %s %s\n", colorKey.Sprint("resp:"), colorVal.Sprint(req.Message))
		}
		// Pretty-print data if it's a non-null, non-empty object
		if len(req.Data) > 0 && string(req.Data) != "null" {
			var pretty map[string]any
			if err := json.Unmarshal(req.Data, &pretty); err == nil && len(pretty) > 0 {
				dataBytes, _ := json.MarshalIndent(pretty, "    ", "  ")
				fmt.Printf("  %s\n    %s\n", colorKey.Sprint("data:"), colorKey.Sprint(string(dataBytes)))
			}
		}
	}

	// HTTP metadata from OpenTelemetry-style logs
	if entry.HTTPMethod != "" {
		fmt.Printf("  %s %s %s",
			colorKey.Sprint("http:"), colorVal.Sprintf("%s %s", entry.HTTPMethod, entry.HTTPRoute),
			colorKey.Sprintf("(%s)", entry.HTTPScheme),
		)
		if entry.ClientIP != "" {
			fmt.Printf("  %s %s", colorKey.Sprint("client:"), colorKey.Sprint(entry.ClientIP))
		}
		fmt.Println()
	}
	if entry.TraceID != "" {
		fmt.Printf("  %s %s", colorKey.Sprint("trace:"), colorKey.Sprint(entry.TraceID))
		if entry.SpanID != "" {
			fmt.Printf("  %s %s", colorKey.Sprint("span:"), colorKey.Sprint(entry.SpanID))
		}
		fmt.Println()
	}

	// Metadata footer
	fmt.Printf("  %s %s  %s %d\n",
		colorKey.Sprint("host:"), colorKey.Sprint(entry.HostName),
		colorKey.Sprint("pid:"), entry.PID,
	)
	fmt.Println(colorKey.Sprint(strings.Repeat("─", 72)))
}

// PrintCompact renders a single-line compact summary of a log entry.
func PrintCompact(entry *parser.LogEntry) {
	sevColor := severityColor(entry.Severity)
	tsDisplay := "?"
	if !entry.Timestamp.IsZero() {
		tsDisplay = entry.Timestamp.Format("15:04:05")
	}
	timeStr := tsDisplay
	sev := sevColor.Sprintf("%-5s", entry.Severity)
	msg := entry.Message

	status := ""
	if entry.Request != nil && entry.Request.Code != "" {
		status = statusColor(entry.Request.Code).Sprintf(" [%s %s]", entry.Request.Code, entry.Request.RequestTime)
	}

	fmt.Printf("%s %s  %s%s\n",
		colorTime.Sprint(timeStr), sev,
		colorMsg.Sprint(msg), status,
	)
}
