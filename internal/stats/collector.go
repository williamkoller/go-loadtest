package stats

import (
	"sync/atomic"
	"time"
)

// Result holds the result of a single HTTP request.
type Result struct {
	Latency    time.Duration
	StatusCode int
	Bytes      int64
	Err        error
}

// Collector collects metrics from worker results.
type Collector struct {
	totalRequests  atomic.Int64
	successCount   atomic.Int64
	errorCount     atomic.Int64
	totalBytes     atomic.Int64
	status2xx      atomic.Int64
	status3xx      atomic.Int64
	status4xx      atomic.Int64
	status5xx      atomic.Int64
	statusOther    atomic.Int64

	histogram *Histogram
	startTime time.Time
	ch        chan Result
	done      chan struct{}
}

// NewCollector creates a new Collector and starts collecting results from ch.
func NewCollector(ch chan Result) *Collector {
	c := &Collector{
		histogram: NewHistogram(),
		startTime: time.Now(),
		ch:        ch,
		done:      make(chan struct{}),
	}
	go c.collect()
	return c
}

func (c *Collector) collect() {
	for r := range c.ch {
		c.totalRequests.Add(1)
		if r.Err != nil {
			c.errorCount.Add(1)
		} else {
			c.successCount.Add(1)
			c.totalBytes.Add(r.Bytes)
			c.histogram.Record(r.Latency.Microseconds())

			switch {
			case r.StatusCode >= 200 && r.StatusCode < 300:
				c.status2xx.Add(1)
			case r.StatusCode >= 300 && r.StatusCode < 400:
				c.status3xx.Add(1)
			case r.StatusCode >= 400 && r.StatusCode < 500:
				c.status4xx.Add(1)
			case r.StatusCode >= 500 && r.StatusCode < 600:
				c.status5xx.Add(1)
			default:
				c.statusOther.Add(1)
			}
		}
	}
	close(c.done)
}

// Wait blocks until the collector finishes processing all results.
func (c *Collector) Wait() {
	<-c.done
}

// Summary returns a complete snapshot of collected metrics.
func (c *Collector) Summary(elapsed time.Duration) Summary {
	total := c.totalRequests.Load()
	snap := c.histogram.Snapshot()

	var throughput float64
	var bytesPerSec float64
	if elapsed > 0 {
		throughput = float64(total) / elapsed.Seconds()
		bytesPerSec = float64(c.totalBytes.Load()) / elapsed.Seconds()
	}

	return Summary{
		TotalRequests: total,
		SuccessCount:  c.successCount.Load(),
		ErrorCount:    c.errorCount.Load(),
		TotalBytes:    c.totalBytes.Load(),
		BytesPerSec:   bytesPerSec,
		Throughput:    throughput,
		Elapsed:       elapsed,
		Status2xx:     c.status2xx.Load(),
		Status3xx:     c.status3xx.Load(),
		Status4xx:     c.status4xx.Load(),
		Status5xx:     c.status5xx.Load(),
		StatusOther:   c.statusOther.Load(),
		HistSnap:      snap,
		P50:           c.histogram.Percentile(50),
		P75:           c.histogram.Percentile(75),
		P90:           c.histogram.Percentile(90),
		P95:           c.histogram.Percentile(95),
		P99:           c.histogram.Percentile(99),
		P999:          c.histogram.Percentile(99.9),
	}
}

// Summary is a complete snapshot of load test metrics.
type Summary struct {
	TotalRequests int64
	SuccessCount  int64
	ErrorCount    int64
	TotalBytes    int64
	BytesPerSec   float64
	Throughput    float64
	Elapsed       time.Duration

	Status2xx   int64
	Status3xx   int64
	Status4xx   int64
	Status5xx   int64
	StatusOther int64

	HistSnap HistogramSnapshot
	P50      int64
	P75      int64
	P90      int64
	P95      int64
	P99      int64
	P999     int64
}
