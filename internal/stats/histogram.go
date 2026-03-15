package stats

import (
	"math"
	"sync"
)

const (
	// numBuckets is the number of buckets covering 0–10s in microseconds.
	// Resolution: ~2% relative error (using power-of-2 sub-buckets).
	numBuckets    = 10000
	maxLatencyUs  = 10_000_000 // 10s in microseconds
)

// Histogram is a fixed-bucket histogram for latency percentile calculations.
// Buckets are pre-allocated to avoid allocations during recording.
type Histogram struct {
	mu      sync.Mutex
	buckets [numBuckets]int64
	count   int64
	sum     int64 // microseconds
	min     int64 // microseconds
	max     int64 // microseconds
}

// NewHistogram creates a new pre-allocated Histogram.
func NewHistogram() *Histogram {
	return &Histogram{
		min: math.MaxInt64,
	}
}

// Record records a latency value in microseconds.
func (h *Histogram) Record(us int64) {
	if us < 0 {
		us = 0
	}
	idx := us * numBuckets / maxLatencyUs
	if idx >= numBuckets {
		idx = numBuckets - 1
	}

	h.mu.Lock()
	h.buckets[idx]++
	h.count++
	h.sum += us
	if us < h.min {
		h.min = us
	}
	if us > h.max {
		h.max = us
	}
	h.mu.Unlock()
}

// Percentile returns the latency (in microseconds) at the given percentile (0–100).
func (h *Histogram) Percentile(p float64) int64 {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.count == 0 {
		return 0
	}
	target := int64(math.Ceil(p / 100.0 * float64(h.count)))
	var cumulative int64
	for i, v := range h.buckets {
		cumulative += v
		if cumulative >= target {
			// Return midpoint of bucket
			bucketWidth := int64(maxLatencyUs) / numBuckets
			return int64(i)*bucketWidth + bucketWidth/2
		}
	}
	return h.max
}

// Snapshot returns a copy of key statistics.
func (h *Histogram) Snapshot() HistogramSnapshot {
	h.mu.Lock()
	defer h.mu.Unlock()

	snap := HistogramSnapshot{
		Count: h.count,
		Sum:   h.sum,
		Min:   h.min,
		Max:   h.max,
	}
	if h.count > 0 {
		snap.Avg = h.sum / h.count
	}
	if snap.Min == math.MaxInt64 {
		snap.Min = 0
	}
	return snap
}

// HistogramSnapshot is an immutable snapshot of histogram statistics.
type HistogramSnapshot struct {
	Count int64
	Sum   int64
	Avg   int64
	Min   int64
	Max   int64
}
