// stats.go provides aggregated statistics rendering for a set of log entries.
package display

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/vkhangstack/loglens/internal/parser"
)

// Stats holds computed aggregates over a set of log entries.
type Stats struct {
	Total        int
	BySeverity   map[string]int
	ByService    map[string]int
	ByStatusCode map[string]int
	ByEnv        map[string]int
	TotalReqTime time.Duration
	ReqCount     int
	MinReqTime   time.Duration
	MaxReqTime   time.Duration
	FirstSeen    time.Time
	LastSeen     time.Time
}

// NewStats initializes an empty Stats struct.
func NewStats() *Stats {
	return &Stats{
		BySeverity:   make(map[string]int),
		ByService:    make(map[string]int),
		ByStatusCode: make(map[string]int),
		ByEnv:        make(map[string]int),
		MinReqTime:   time.Duration(1<<63 - 1),
	}
}

// Add accumulates data from a single log entry.
func (s *Stats) Add(entry *parser.LogEntry) {
	s.Total++
	s.BySeverity[strings.ToUpper(entry.Severity)]++
	s.ByService[entry.ServiceName]++
	s.ByEnv[entry.Environment]++

	if !entry.Timestamp.IsZero() {
		if s.FirstSeen.IsZero() || entry.Timestamp.Before(s.FirstSeen) {
			s.FirstSeen = entry.Timestamp
		}
		if entry.Timestamp.After(s.LastSeen) {
			s.LastSeen = entry.Timestamp
		}
	}

	if entry.Request != nil {
		s.ByStatusCode[entry.Request.Code]++

		// Parse "36 ms" style durations
		d := parseRequestTime(entry.Request.RequestTime)
		if d > 0 {
			s.ReqCount++
			s.TotalReqTime += d
			if d < s.MinReqTime {
				s.MinReqTime = d
			}
			if d > s.MaxReqTime {
				s.MaxReqTime = d
			}
		}
	}
}

// parseRequestTime converts "36 ms" or "1.2 s" strings to time.Duration.
func parseRequestTime(s string) time.Duration {
	var val float64
	var unit string
	if _, err := fmt.Sscanf(s, "%f %s", &val, &unit); err != nil {
		return 0
	}
	switch strings.ToLower(unit) {
	case "ms":
		return time.Duration(val * float64(time.Millisecond))
	case "s":
		return time.Duration(val * float64(time.Second))
	case "µs", "us":
		return time.Duration(val * float64(time.Microsecond))
	}
	return 0
}

// PrintStats renders the aggregated statistics to stdout.
func PrintStats(s *Stats) {
	sep := colorKey.Sprint(strings.Repeat("═", 52))
	fmt.Println(sep)
	fmt.Println(colorService.Sprint("  KBM Chocolat Service — Log Statistics"))
	fmt.Println(sep)

	fmt.Printf("  %s %s\n", colorKey.Sprint("Total entries:"), colorVal.Sprintf("%d", s.Total))
	if !s.FirstSeen.IsZero() {
		fmt.Printf("  %s %s → %s\n",
			colorKey.Sprint("Time range:  "),
			colorTime.Sprint(s.FirstSeen.Format("2006-01-02 15:04:05")),
			colorTime.Sprint(s.LastSeen.Format("2006-01-02 15:04:05")),
		)
	}

	// Severity breakdown
	fmt.Printf("\n  %s\n", colorKey.Sprint("By severity:"))
	for _, sev := range []string{"DEBUG", "INFO", "WARN", "ERROR", "FATAL"} {
		if n, ok := s.BySeverity[sev]; ok {
			bar := strings.Repeat("█", min(n*20/s.Total+1, 20))
			fmt.Printf("    %s  %s %s\n",
				severityColor(sev).Sprintf("%-6s", sev),
				colorVal.Sprintf("%5d", n),
				colorKey.Sprint(bar),
			)
		}
	}

	// Services
	fmt.Printf("\n  %s\n", colorKey.Sprint("By service:"))
	printSortedMap(s.ByService)

	// Status codes
	if len(s.ByStatusCode) > 0 {
		fmt.Printf("\n  %s\n", colorKey.Sprint("By status code:"))
		printSortedMap(s.ByStatusCode)
	}

	// Environments
	if len(s.ByEnv) > 1 {
		fmt.Printf("\n  %s\n", colorKey.Sprint("By environment:"))
		printSortedMap(s.ByEnv)
	}

	// Request timing
	if s.ReqCount > 0 {
		avg := s.TotalReqTime / time.Duration(s.ReqCount)
		fmt.Printf("\n  %s\n", colorKey.Sprint("Request timing:"))
		fmt.Printf("    avg %-10s  min %-10s  max %s\n",
			colorInfo.Sprint(avg.Round(time.Millisecond)),
			colorCode2xx.Sprint(s.MinReqTime.Round(time.Millisecond)),
			colorCode5xx.Sprint(s.MaxReqTime.Round(time.Millisecond)),
		)
	}

	fmt.Println(sep)
}

func printSortedMap(m map[string]int) {
	type kv struct {
		k string
		v int
	}
	var pairs []kv
	for k, v := range m {
		pairs = append(pairs, kv{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].v > pairs[j].v })
	for _, p := range pairs {
		fmt.Printf("    %-32s %s\n", colorKey.Sprint(p.k), colorVal.Sprintf("%d", p.v))
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
