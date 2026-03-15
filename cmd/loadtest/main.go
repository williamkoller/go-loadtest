package main

import (
	"fmt"
	"os"

	"github.com/williamkoller/go-loadtest/internal/config"
	"github.com/williamkoller/go-loadtest/internal/report"
	"github.com/williamkoller/go-loadtest/internal/runner"
)

func main() {
	cfg, err := config.Parse()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n\nUsage:\n", err)
		printUsage()
		os.Exit(1)
	}

	r := runner.New(cfg)
	summary := r.Run()

	url := cfg.URL
	if url == "" && cfg.Scenario != nil {
		url = cfg.Scenario.Name
	}

	switch cfg.Output {
	case "html":
		hcfg := report.HTMLConfig{
			URL:         url,
			Concurrency: cfg.Concurrency,
			OutputFile:  "report.html",
		}
		if err := report.HTML(hcfg, summary); err != nil {
			fmt.Fprintf(os.Stderr, "Error generating HTML report: %v\n", err)
			os.Exit(1)
		}
		// Also print console summary
		report.Console(report.ConsoleConfig{URL: url, Concurrency: cfg.Concurrency}, summary)
	default:
		report.Console(report.ConsoleConfig{URL: url, Concurrency: cfg.Concurrency}, summary)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `  go-loadtest [flags]

Flags:
  -url         string   Target URL (required unless -scenario is set)
  -method      string   HTTP method (default: GET)
  -body        string   Request body
  -header      string   HTTP header 'Key: Value' (repeatable)
  -concurrency int      Number of concurrent workers (default: 10)
  -duration    duration Test duration, e.g. 30s, 1m (required unless -requests is set)
  -requests    int      Total number of requests (required unless -duration is set)
  -timeout     duration Request timeout (default: 30s)
  -scenario    string   Path to YAML scenario file
  -output      string   Output format: console or html (default: console)

Examples:
  go-loadtest -url http://localhost:8080/api -concurrency 100 -duration 30s
  go-loadtest -url http://localhost:8080/api -method POST -body '{"key":"val"}' \
              -header "Content-Type: application/json" -concurrency 50 -requests 10000
  go-loadtest -scenario examples/scenario/scenario.yaml -output html
`)
}
