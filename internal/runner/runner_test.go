package runner_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/williamkoller/go-loadtest/internal/config"
	"github.com/williamkoller/go-loadtest/internal/runner"
)

func TestRunnerRequestCount(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("hello"))
	}))
	defer srv.Close()

	cfg := &config.Config{
		URL:         srv.URL,
		Method:      "GET",
		Headers:     map[string]string{},
		Concurrency: 5,
		Requests:    50,
		Timeout:     10 * time.Second,
		Output:      "console",
	}

	r := runner.New(cfg)
	s := r.Run()

	if s.TotalRequests < 45 || s.TotalRequests > 55 {
		t.Errorf("TotalRequests = %d, expected ~50", s.TotalRequests)
	}
	if s.Status2xx == 0 {
		t.Error("expected some 2xx responses")
	}
}

func TestRunnerDuration(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer srv.Close()

	cfg := &config.Config{
		URL:         srv.URL,
		Method:      "GET",
		Headers:     map[string]string{},
		Concurrency: 3,
		Duration:    200 * time.Millisecond,
		Timeout:     10 * time.Second,
		Output:      "console",
	}

	r := runner.New(cfg)
	start := time.Now()
	s := r.Run()
	elapsed := time.Since(start)

	if elapsed < 150*time.Millisecond || elapsed > 2*time.Second {
		t.Errorf("elapsed = %v, expected ~200ms", elapsed)
	}
	if s.TotalRequests == 0 {
		t.Error("expected at least one request")
	}
}
