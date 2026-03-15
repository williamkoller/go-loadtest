package stats_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/williamkoller/go-loadtest/internal/stats"
)

func TestHistogramRecord(t *testing.T) {
	h := stats.NewHistogram()

	// Record 100 values: 1ms, 2ms, ..., 100ms (in microseconds)
	for i := int64(1); i <= 100; i++ {
		h.Record(i * 1000)
	}

	snap := h.Snapshot()
	if snap.Count != 100 {
		t.Errorf("Count = %d, want 100", snap.Count)
	}
	if snap.Min == 0 {
		t.Error("Min should not be 0")
	}
	if snap.Max == 0 {
		t.Error("Max should not be 0")
	}
	if snap.Avg == 0 {
		t.Error("Avg should not be 0")
	}
}

func TestHistogramPercentile(t *testing.T) {
	h := stats.NewHistogram()

	// Record 1000 values uniformly from 1ms to 1000ms
	for i := int64(1); i <= 1000; i++ {
		h.Record(i * 1000) // microseconds
	}

	p50 := h.Percentile(50)
	p99 := h.Percentile(99)

	if p50 <= 0 {
		t.Error("p50 should be > 0")
	}
	if p99 <= p50 {
		t.Errorf("p99 (%d) should be > p50 (%d)", p99, p50)
	}
}

func TestHistogramEmpty(t *testing.T) {
	h := stats.NewHistogram()
	snap := h.Snapshot()

	if snap.Count != 0 {
		t.Errorf("empty histogram Count = %d, want 0", snap.Count)
	}
	if snap.Min != 0 {
		t.Errorf("empty histogram Min = %d, want 0", snap.Min)
	}
	if h.Percentile(99) != 0 {
		t.Error("empty histogram Percentile should return 0")
	}
}

func BenchmarkHistogramRecord(b *testing.B) {
	h := stats.NewHistogram()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Record(int64(i % 1_000_000))
	}
}

func TestCollector(t *testing.T) {
	ch := make(chan stats.Result, 100)
	c := stats.NewCollector(ch)

	// Send 50 successful 2xx results and 10 errors
	for i := 0; i < 50; i++ {
		ch <- stats.Result{Latency: 5 * time.Millisecond, StatusCode: 200, Bytes: 512}
	}
	for i := 0; i < 10; i++ {
		ch <- stats.Result{Err: fmt.Errorf("connection refused")}
	}
	close(ch)
	c.Wait()

	s := c.Summary(time.Second)
	if s.TotalRequests != 60 {
		t.Errorf("TotalRequests = %d, want 60", s.TotalRequests)
	}
	if s.SuccessCount != 50 {
		t.Errorf("SuccessCount = %d, want 50", s.SuccessCount)
	}
	if s.ErrorCount != 10 {
		t.Errorf("ErrorCount = %d, want 10", s.ErrorCount)
	}
	if s.Status2xx != 50 {
		t.Errorf("Status2xx = %d, want 50", s.Status2xx)
	}
}
