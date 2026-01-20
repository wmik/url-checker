package metrics

import (
	"sync"
	"time"

	"url-checker/internal/checker"
)

// Collector implements MetricsCollector interface
type Collector struct {
	results      []checker.Result
	summary      checker.Summary
	statusCounts map[int]int
	errorCounts  map[string]int
	mu           sync.RWMutex
}

// NewCollector creates a new metrics collector
func NewCollector() *Collector {
	return &Collector{
		results:      make([]checker.Result, 0),
		statusCounts: make(map[int]int),
		errorCounts:  make(map[string]int),
		summary: checker.Summary{
			StatusCodeDist: make(map[int]int),
			ErrorCounts:    make(map[string]int),
		},
	}
}

// AddResult adds a new result to the collection
func (c *Collector) AddResult(result checker.Result) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.results = append(c.results, result)

	// Update summary statistics
	c.summary.TotalURLs++

	if result.IsSuccess() {
		c.summary.Successful++
	} else {
		c.summary.Failed++
	}

	// Update response time statistics
	if c.summary.MinResponse == 0 || result.ResponseTime < c.summary.MinResponse {
		c.summary.MinResponse = result.ResponseTime
	}
	if result.ResponseTime > c.summary.MaxResponse {
		c.summary.MaxResponse = result.ResponseTime
	}

	// Update status code distribution
	if result.StatusCode > 0 {
		c.statusCounts[result.StatusCode]++
		c.summary.StatusCodeDist[result.StatusCode]++
	}

	// Update error counts
	if result.Error != "" {
		c.errorCounts[result.Error]++
		c.summary.ErrorCounts[result.Error]++
	}
}

// GetSummary returns the aggregated summary
func (c *Collector) GetSummary() checker.Summary {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(c.results) == 0 {
		return c.summary
	}

	// Calculate average response time
	var totalTime time.Duration
	for _, result := range c.results {
		totalTime += result.ResponseTime
	}

	c.summary.AvgResponse = totalTime / time.Duration(len(c.results))

	// Copy the status code distribution and error counts
	statusDist := make(map[int]int)
	for k, v := range c.statusCounts {
		statusDist[k] = v
	}

	errorCounts := make(map[string]int)
	for k, v := range c.errorCounts {
		errorCounts[k] = v
	}

	return checker.Summary{
		TotalURLs:      c.summary.TotalURLs,
		Successful:     c.summary.Successful,
		Failed:         c.summary.Failed,
		MinResponse:    c.summary.MinResponse,
		MaxResponse:    c.summary.MaxResponse,
		AvgResponse:    c.summary.AvgResponse,
		TotalDuration:  c.summary.TotalDuration,
		StatusCodeDist: statusDist,
		ErrorCounts:    errorCounts,
	}
}

// GetResults returns a copy of all collected results
func (c *Collector) GetResults() []checker.Result {
	c.mu.RLock()
	defer c.mu.RUnlock()

	results := make([]checker.Result, len(c.results))
	copy(results, c.results)
	return results
}

// Reset clears all collected metrics
func (c *Collector) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.results = make([]checker.Result, 0)
	c.statusCounts = make(map[int]int)
	c.errorCounts = make(map[string]int)
	c.summary = checker.Summary{
		StatusCodeDist: make(map[int]int),
		ErrorCounts:    make(map[string]int),
	}
}

// StartTimer starts timing the total duration
func (c *Collector) StartTimer() {
	c.mu.Lock()
	defer c.mu.Unlock()

	// This would typically be called before starting the worker pool
	// We'll track this in the main application logic
}

// EndTimer stops timing and records the total duration
func (c *Collector) EndTimer(startTime time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.summary.TotalDuration = time.Since(startTime)
}
