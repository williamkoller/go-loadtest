package worker

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/williamkoller/go-loadtest/internal/stats"
)

// bufferSize is the read buffer size for draining response bodies.
const bufferSize = 32 * 1024

var bufPool = sync.Pool{
	New: func() any {
		b := make([]byte, bufferSize)
		return &b
	},
}

// Request is a pre-built HTTP request specification passed to each worker.
type Request struct {
	Method  string
	URL     string
	Body    []byte
	Headers map[string]string
}

// Worker executes HTTP requests and sends results to the results channel.
type Worker struct {
	client  *http.Client
	req     Request
	results chan<- stats.Result
}

// New creates a new Worker.
func New(req Request, client *http.Client, results chan<- stats.Result) *Worker {
	return &Worker{
		client:  client,
		req:     req,
		results: results,
	}
}

// Run executes requests until ctx is cancelled or n requests have been completed.
// If n <= 0, it runs until ctx is cancelled.
func (w *Worker) Run(ctx context.Context, n int64) {
	var count int64
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		if n > 0 && count >= n {
			return
		}
		r := w.do(ctx)
		select {
		case w.results <- r:
		case <-ctx.Done():
			return
		}
		count++
	}
}

func (w *Worker) do(ctx context.Context) stats.Result {
	var bodyReader io.Reader
	if len(w.req.Body) > 0 {
		bodyReader = bytes.NewReader(w.req.Body)
	}

	httpReq, err := http.NewRequestWithContext(ctx, w.req.Method, w.req.URL, bodyReader)
	if err != nil {
		return stats.Result{Err: err}
	}
	for k, v := range w.req.Headers {
		httpReq.Header.Set(k, v)
	}

	start := time.Now()
	resp, err := w.client.Do(httpReq)
	latency := time.Since(start)

	if err != nil {
		return stats.Result{Latency: latency, Err: err}
	}

	// Drain and close body to enable connection reuse.
	buf := bufPool.Get().(*[]byte)
	n, _ := io.CopyBuffer(io.Discard, resp.Body, *buf)
	bufPool.Put(buf)
	resp.Body.Close()

	return stats.Result{
		Latency:    latency,
		StatusCode: resp.StatusCode,
		Bytes:      n,
	}
}

// NewHTTPClient creates an http.Client with optimised transport settings for load testing.
func NewHTTPClient(timeout time.Duration, concurrency int) *http.Client {
	transport := &http.Transport{
		MaxIdleConns:        concurrency * 2,
		MaxIdleConnsPerHost: concurrency * 2,
		MaxConnsPerHost:     concurrency * 2,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  false,
		ForceAttemptHTTP2:   true,
	}
	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
