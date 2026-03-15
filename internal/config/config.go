package config

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// HeaderFlag allows multiple -header flags.
type HeaderFlag []string

func (h *HeaderFlag) String() string { return strings.Join(*h, ", ") }
func (h *HeaderFlag) Set(v string) error {
	*h = append(*h, v)
	return nil
}

// Config holds all runtime configuration.
type Config struct {
	URL         string
	Method      string
	Body        string
	Headers     map[string]string
	Concurrency int
	Duration    time.Duration
	Requests    int64
	Timeout     time.Duration
	ScenarioFile string
	Output      string // console | html
	Scenario    *Scenario
}

// Request represents a single HTTP request definition in a YAML scenario.
type Request struct {
	Name    string            `yaml:"name"`
	Method  string            `yaml:"method"`
	URL     string            `yaml:"url"`
	Headers map[string]string `yaml:"headers"`
	Body    string            `yaml:"body"`
	Weight  int               `yaml:"weight"`
}

// Scenario is the top-level YAML config.
type Scenario struct {
	Name        string    `yaml:"name"`
	Concurrency int       `yaml:"concurrency"`
	Duration    string    `yaml:"duration"`
	Requests    []Request `yaml:"requests"`

	// Parsed duration
	ParsedDuration time.Duration
}

// Parse parses CLI flags and returns a Config.
func Parse() (*Config, error) {
	var headers HeaderFlag
	url := flag.String("url", "", "Target URL")
	method := flag.String("method", "GET", "HTTP method")
	body := flag.String("body", "", "Request body")
	flag.Var(&headers, "header", "HTTP header in 'Key: Value' format (repeatable)")
	concurrency := flag.Int("concurrency", 10, "Number of concurrent workers")
	duration := flag.Duration("duration", 0, "Test duration (e.g. 30s, 1m)")
	requests := flag.Int64("requests", 0, "Total number of requests (0 = unlimited)")
	timeout := flag.Duration("timeout", 30*time.Second, "Request timeout")
	scenarioFile := flag.String("scenario", "", "Path to YAML scenario file")
	output := flag.String("output", "console", "Output format: console or html")

	flag.Parse()

	cfg := &Config{
		URL:          *url,
		Method:       strings.ToUpper(*method),
		Body:         *body,
		Concurrency:  *concurrency,
		Duration:     *duration,
		Requests:     *requests,
		Timeout:      *timeout,
		ScenarioFile: *scenarioFile,
		Output:       *output,
		Headers:      make(map[string]string),
	}

	// Parse headers
	for _, h := range headers {
		parts := strings.SplitN(h, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid header format %q, expected 'Key: Value'", h)
		}
		cfg.Headers[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	}

	// Load YAML scenario if provided
	if *scenarioFile != "" {
		s, err := LoadScenario(*scenarioFile)
		if err != nil {
			return nil, fmt.Errorf("loading scenario: %w", err)
		}
		cfg.Scenario = s
		if cfg.Concurrency == 10 && s.Concurrency > 0 {
			cfg.Concurrency = s.Concurrency
		}
		if cfg.Duration == 0 && s.ParsedDuration > 0 {
			cfg.Duration = s.ParsedDuration
		}
	}

	return cfg, Validate(cfg)
}

// LoadScenario reads and parses a YAML scenario file.
func LoadScenario(path string) (*Scenario, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Scenario
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	if s.Duration != "" {
		d, err := time.ParseDuration(s.Duration)
		if err != nil {
			return nil, fmt.Errorf("invalid duration %q: %w", s.Duration, err)
		}
		s.ParsedDuration = d
	}
	for i := range s.Requests {
		if s.Requests[i].Method == "" {
			s.Requests[i].Method = "GET"
		} else {
			s.Requests[i].Method = strings.ToUpper(s.Requests[i].Method)
		}
		if s.Requests[i].Weight == 0 {
			s.Requests[i].Weight = 1
		}
	}
	return &s, nil
}

// Validate checks that the configuration is valid.
func Validate(cfg *Config) error {
	if cfg.ScenarioFile == "" && cfg.URL == "" {
		return errors.New("either -url or -scenario is required")
	}
	if cfg.Concurrency <= 0 {
		return errors.New("-concurrency must be > 0")
	}
	if cfg.Duration == 0 && cfg.Requests == 0 {
		return errors.New("either -duration or -requests must be specified")
	}
	if cfg.Timeout <= 0 {
		return errors.New("-timeout must be > 0")
	}
	if cfg.Output != "console" && cfg.Output != "html" {
		return fmt.Errorf("invalid -output %q, must be 'console' or 'html'", cfg.Output)
	}
	return nil
}
