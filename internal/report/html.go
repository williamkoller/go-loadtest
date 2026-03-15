package report

import (
	_ "embed"
	"fmt"
	"html/template"
	"os"
	"strings"
	"time"

	"github.com/williamkoller/go-loadtest/internal/stats"
)

//go:embed template.html
var htmlTemplate string

// HTMLConfig carries metadata for the HTML report.
type HTMLConfig struct {
	URL         string
	Concurrency int
	OutputFile  string
}

// HTML writes a standalone HTML report to cfg.OutputFile (default: report.html).
func HTML(cfg HTMLConfig, s stats.Summary) error {
	if cfg.OutputFile == "" {
		cfg.OutputFile = "report.html"
	}

	tmpl, err := template.New("report").Funcs(template.FuncMap{
		"formatInt":     formatInt,
		"formatBytes":   formatBytes,
		"formatLatency": formatLatency,
		"formatPct": func(a, b int64) string {
			if b == 0 {
				return "0.00"
			}
			return fmt.Sprintf("%.2f", float64(a)/float64(b)*100)
		},
		"now": func() string { return time.Now().Format(time.RFC1123) },
		"barWidth": func(val, maxVal int64) string {
			if maxVal == 0 {
				return "0"
			}
			pct := float64(val) / float64(maxVal) * 100
			if pct > 100 {
				pct = 100
			}
			return fmt.Sprintf("%.1f", pct)
		},
	}).Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("parsing HTML template: %w", err)
	}

	f, err := os.Create(cfg.OutputFile)
	if err != nil {
		return fmt.Errorf("creating report file: %w", err)
	}
	defer f.Close()

	data := struct {
		HTMLConfig
		Summary        stats.Summary
		PercentileRows []percentileRow
	}{
		HTMLConfig: cfg,
		Summary:    s,
		PercentileRows: []percentileRow{
			{"p50", s.P50},
			{"p75", s.P75},
			{"p90", s.P90},
			{"p95", s.P95},
			{"p99", s.P99},
			{"p99.9", s.P999},
			{"avg", s.HistSnap.Avg},
			{"min", s.HistSnap.Min},
			{"max", s.HistSnap.Max},
		},
	}

	if err := tmpl.Execute(f, data); err != nil {
		return fmt.Errorf("rendering HTML template: %w", err)
	}

	fmt.Printf("HTML report saved to: %s\n", cfg.OutputFile)
	return nil
}

type percentileRow struct {
	Label string
	Value int64
}

// stripANSI removes ANSI escape codes from a string.
func stripANSI(s string) string {
	var b strings.Builder
	inEscape := false
	for _, r := range s {
		if r == '\033' {
			inEscape = true
			continue
		}
		if inEscape {
			if r == 'm' {
				inEscape = false
			}
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

var _ = stripANSI // used indirectly
