package report

import (
	"fmt"
	"io"
	"os"

	"github.com/williamkoller/go-loadtest/internal/stats"
)

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorBold   = "\033[1m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
)

// Console prints a formatted load test summary to stdout.
func Console(cfg ConsoleConfig, s stats.Summary) {
	printConsole(os.Stdout, cfg, s)
}

// ConsoleConfig carries display-level metadata.
type ConsoleConfig struct {
	URL         string
	Concurrency int
}

func printConsole(w io.Writer, cfg ConsoleConfig, s stats.Summary) {
	sep := "══════════════════════════════════════════════════"
	thin := "──────────────────────────────────────────────────"

	fpf := func(format string, args ...any) {
		fmt.Fprintf(w, format, args...)
	}

	fpf("\n%s%s%s\n", colorCyan, sep, colorReset)
	fpf("%s go-loadtest Results%s\n", colorBold, colorReset)
	fpf("%s%s%s\n", colorCyan, sep, colorReset)

	fpf(" Target:        %s\n", cfg.URL)
	fpf(" Duration:      %.2fs\n", s.Elapsed.Seconds())
	fpf(" Concurrency:   %d\n", cfg.Concurrency)
	fpf("%s%s%s\n", colorCyan, thin, colorReset)

	successPct := 0.0
	failPct := 0.0
	if s.TotalRequests > 0 {
		successPct = float64(s.SuccessCount) / float64(s.TotalRequests) * 100
		failPct = float64(s.ErrorCount) / float64(s.TotalRequests) * 100
	}

	fpf(" Total Requests:    %s\n", formatInt(s.TotalRequests))
	fpf(" %sSuccessful:%s        %s (%.2f%%)\n", colorGreen, colorReset, formatInt(s.SuccessCount), successPct)

	failColor := colorGreen
	if s.ErrorCount > 0 {
		failColor = colorRed
	}
	fpf(" %sFailed:%s            %s (%.2f%%)\n", failColor, colorReset, formatInt(s.ErrorCount), failPct)
	fpf(" Throughput:        %.2f req/s\n", s.Throughput)
	fpf(" Data transferred:  %s\n", formatBytes(s.TotalBytes))
	fpf("%s%s%s\n", colorCyan, thin, colorReset)

	fpf(" Latency Distribution:\n")
	fpf("   p50:    %s\n", formatLatency(s.P50))
	fpf("   p75:    %s\n", formatLatency(s.P75))
	fpf("   p90:    %s\n", formatLatency(s.P90))
	fpf("   p95:    %s\n", formatLatency(s.P95))
	fpf("   p99:    %s\n", formatLatency(s.P99))
	fpf("   p99.9:  %s\n", formatLatency(s.P999))
	fpf("   avg:    %s\n", formatLatency(s.HistSnap.Avg))
	fpf("   min:    %s\n", formatLatency(s.HistSnap.Min))
	fpf("   max:    %s\n", formatLatency(s.HistSnap.Max))
	fpf("%s%s%s\n", colorCyan, thin, colorReset)

	fpf(" Status Codes:\n")
	if s.Status2xx > 0 {
		fpf("   %s[2xx]%s  %s\n", colorGreen, colorReset, formatInt(s.Status2xx))
	}
	if s.Status3xx > 0 {
		fpf("   %s[3xx]%s  %s\n", colorYellow, colorReset, formatInt(s.Status3xx))
	}
	if s.Status4xx > 0 {
		fpf("   %s[4xx]%s  %s\n", colorYellow, colorReset, formatInt(s.Status4xx))
	}
	if s.Status5xx > 0 {
		fpf("   %s[5xx]%s  %s\n", colorRed, colorReset, formatInt(s.Status5xx))
	}
	if s.ErrorCount > 0 {
		fpf("   %s[err]%s  %s\n", colorRed, colorReset, formatInt(s.ErrorCount))
	}
	fpf("%s%s%s\n\n", colorCyan, sep, colorReset)
}

func formatInt(n int64) string {
	// Simple comma-separated formatter
	s := fmt.Sprintf("%d", n)
	result := make([]byte, 0, len(s)+len(s)/3)
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, byte(ch))
	}
	return string(result)
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

// formatLatency formats microseconds as a human-friendly string.
func formatLatency(us int64) string {
	if us < 1000 {
		return fmt.Sprintf("%dµs", us)
	}
	if us < 1_000_000 {
		return fmt.Sprintf("%.2fms", float64(us)/1000)
	}
	return fmt.Sprintf("%.2fs", float64(us)/1_000_000)
}
