package config_test

import (
	"os"
	"testing"
	"time"

	"github.com/williamkoller/go-loadtest/internal/config"
)

func TestLoadScenario(t *testing.T) {
	yaml := `
name: "Test Scenario"
concurrency: 20
duration: "5s"
requests:
  - name: "Home"
    method: GET
    url: "http://localhost:8080/"
    weight: 10
  - name: "API"
    method: POST
    url: "http://localhost:8080/api"
    headers:
      Content-Type: application/json
    body: '{"key":"value"}'
    weight: 5
`
	f, err := os.CreateTemp("", "scenario*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())

	if _, err := f.WriteString(yaml); err != nil {
		t.Fatal(err)
	}
	f.Close()

	s, err := config.LoadScenario(f.Name())
	if err != nil {
		t.Fatalf("LoadScenario error: %v", err)
	}

	if s.Name != "Test Scenario" {
		t.Errorf("Name = %q, want %q", s.Name, "Test Scenario")
	}
	if s.Concurrency != 20 {
		t.Errorf("Concurrency = %d, want 20", s.Concurrency)
	}
	if s.ParsedDuration != 5*time.Second {
		t.Errorf("Duration = %v, want 5s", s.ParsedDuration)
	}
	if len(s.Requests) != 2 {
		t.Fatalf("len(Requests) = %d, want 2", len(s.Requests))
	}
	if s.Requests[0].Method != "GET" {
		t.Errorf("Requests[0].Method = %q, want GET", s.Requests[0].Method)
	}
	if s.Requests[1].Method != "POST" {
		t.Errorf("Requests[1].Method = %q, want POST", s.Requests[1].Method)
	}
	if s.Requests[1].Headers["Content-Type"] != "application/json" {
		t.Errorf("Content-Type header not parsed correctly")
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     config.Config
		wantErr bool
	}{
		{
			name:    "missing url and scenario",
			cfg:     config.Config{Concurrency: 10, Duration: 5 * time.Second, Timeout: 30 * time.Second, Output: "console"},
			wantErr: true,
		},
		{
			name:    "missing duration and requests",
			cfg:     config.Config{URL: "http://x.com", Concurrency: 10, Timeout: 30 * time.Second, Output: "console"},
			wantErr: true,
		},
		{
			name:    "invalid concurrency",
			cfg:     config.Config{URL: "http://x.com", Concurrency: 0, Duration: 5 * time.Second, Timeout: 30 * time.Second, Output: "console"},
			wantErr: true,
		},
		{
			name:    "invalid output",
			cfg:     config.Config{URL: "http://x.com", Concurrency: 10, Duration: 5 * time.Second, Timeout: 30 * time.Second, Output: "json"},
			wantErr: true,
		},
		{
			name:    "valid config",
			cfg:     config.Config{URL: "http://x.com", Concurrency: 10, Duration: 5 * time.Second, Timeout: 30 * time.Second, Output: "console"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := config.Validate(&tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
