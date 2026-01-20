package checker

import (
	"time"
)

// Result represents the outcome of checking a single URL
type Result struct {
	URL           string        `json:"url"`
	Status        string        `json:"status"` // "success", "error", "timeout"
	StatusCode    int           `json:"status_code,omitempty"`
	ResponseTime  time.Duration `json:"response_time"`
	ContentType   string        `json:"content_type,omitempty"`
	ContentLength int64         `json:"content_length,omitempty"`
	Error         string        `json:"error,omitempty"`
	AttemptCount  int           `json:"attempt_count"`
	Timestamp     time.Time     `json:"timestamp"`
}

// IsSuccess returns true if the URL check was successful
func (r *Result) IsSuccess() bool {
	return r.Status == "success" && r.StatusCode >= 200 && r.StatusCode < 300
}

// Job represents a URL to be checked
type Job struct {
	URL     string
	Timeout time.Duration
	Retries int
}

// Summary provides aggregated statistics for a batch of results
type Summary struct {
	TotalURLs      int            `json:"total_urls"`
	Successful     int            `json:"successful"`
	Failed         int            `json:"failed"`
	MinResponse    time.Duration  `json:"min_response_time"`
	MaxResponse    time.Duration  `json:"max_response_time"`
	AvgResponse    time.Duration  `json:"avg_response_time"`
	TotalDuration  time.Duration  `json:"total_duration"`
	StatusCodeDist map[int]int    `json:"status_code_distribution"`
	ErrorCounts    map[string]int `json:"error_counts"`
}
