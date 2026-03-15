package worker_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/williamkoller/go-loadtest/internal/stats"
	"github.com/williamkoller/go-loadtest/internal/worker"
)

func TestWorkerRun(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	}))
	defer srv.Close()

	results := make(chan stats.Result, 20)
	client := worker.NewHTTPClient(5*time.Second, 5)
	req := worker.Request{Method: "GET", URL: srv.URL}
	w := worker.New(req, client, results)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	w.Run(ctx, 5)
	close(results)

	var count int
	for r := range results {
		if r.Err != nil {
			t.Errorf("unexpected error: %v", r.Err)
		}
		if r.StatusCode != 200 {
			t.Errorf("StatusCode = %d, want 200", r.StatusCode)
		}
		count++
	}
	if count != 5 {
		t.Errorf("got %d results, want 5", count)
	}
}

func TestWorkerPOST(t *testing.T) {
	var receivedBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 1024)
		n, _ := r.Body.Read(buf)
		receivedBody = string(buf[:n])
		w.WriteHeader(201)
	}))
	defer srv.Close()

	results := make(chan stats.Result, 5)
	client := worker.NewHTTPClient(5*time.Second, 5)
	req := worker.Request{
		Method:  "POST",
		URL:     srv.URL,
		Body:    []byte(`{"test":true}`),
		Headers: map[string]string{"Content-Type": "application/json"},
	}
	w := worker.New(req, client, results)

	ctx := context.Background()
	w.Run(ctx, 1)
	close(results)

	r := <-results
	if r.Err != nil {
		t.Fatalf("unexpected error: %v", r.Err)
	}
	if r.StatusCode != 201 {
		t.Errorf("StatusCode = %d, want 201", r.StatusCode)
	}
	if receivedBody != `{"test":true}` {
		t.Errorf("body = %q, want %q", receivedBody, `{"test":true}`)
	}
}

func BenchmarkWorkerRun(b *testing.B) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	}))
	defer srv.Close()

	results := make(chan stats.Result, b.N+1)
	client := worker.NewHTTPClient(5*time.Second, 10)
	req := worker.Request{Method: "GET", URL: srv.URL}
	w := worker.New(req, client, results)

	b.ReportAllocs()
	b.ResetTimer()

	ctx := context.Background()
	w.Run(ctx, int64(b.N))
	close(results)
}
