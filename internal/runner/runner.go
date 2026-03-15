package runner

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/williamkoller/go-loadtest/internal/config"
	"github.com/williamkoller/go-loadtest/internal/stats"
	"github.com/williamkoller/go-loadtest/internal/worker"
)

// Runner orchestrates a pool of workers for a load test.
type Runner struct {
	cfg       *config.Config
	client    *http.Client
	collector *stats.Collector
	results   chan stats.Result
}

// New creates a new Runner from config.
func New(cfg *config.Config) *Runner {
	results := make(chan stats.Result, cfg.Concurrency*4)
	return &Runner{
		cfg:       cfg,
		client:    worker.NewHTTPClient(cfg.Timeout, cfg.Concurrency),
		collector: stats.NewCollector(results),
		results:   results,
	}
}

// Run starts all workers, waits for completion, and returns a summary.
func (r *Runner) Run() stats.Summary {
	ctx, cancel := r.makeContext()
	defer cancel()

	start := time.Now()

	var wg sync.WaitGroup

	// Determine per-worker request count (0 = duration-limited)
	perWorker := int64(0)
	if r.cfg.Requests > 0 {
		perWorker = r.cfg.Requests / int64(r.cfg.Concurrency)
		if perWorker == 0 {
			perWorker = 1
		}
	}

	// Build request specs
	reqs := r.buildRequests()

	for i := 0; i < r.cfg.Concurrency; i++ {
		wg.Add(1)
		req := reqs[i%len(reqs)]
		go func(req worker.Request) {
			defer wg.Done()
			w := worker.New(req, r.client, r.results)
			w.Run(ctx, perWorker)
		}(req)
	}

	wg.Wait()
	close(r.results)
	r.collector.Wait()

	return r.collector.Summary(time.Since(start))
}

// makeContext returns a context that expires after the configured duration (if set),
// or a cancellable context for request-count mode.
func (r *Runner) makeContext() (context.Context, context.CancelFunc) {
	if r.cfg.Duration > 0 {
		return context.WithTimeout(context.Background(), r.cfg.Duration)
	}
	return context.WithCancel(context.Background())
}

// buildRequests converts config into worker.Request objects.
func (r *Runner) buildRequests() []worker.Request {
	if r.cfg.Scenario != nil && len(r.cfg.Scenario.Requests) > 0 {
		// Build weighted list
		var reqs []worker.Request
		for _, sr := range r.cfg.Scenario.Requests {
			w := sr.Weight
			if w <= 0 {
				w = 1
			}
			for range w {
				reqs = append(reqs, worker.Request{
					Method:  sr.Method,
					URL:     sr.URL,
					Headers: sr.Headers,
					Body:    []byte(sr.Body),
				})
			}
		}
		return reqs
	}

	return []worker.Request{{
		Method:  r.cfg.Method,
		URL:     r.cfg.URL,
		Headers: r.cfg.Headers,
		Body:    []byte(r.cfg.Body),
	}}
}
