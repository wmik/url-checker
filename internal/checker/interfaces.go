package checker

import "context"

// URLChecker defines the interface for checking URLs
type URLChecker interface {
	Check(ctx context.Context, job Job) Result
}

// WorkerPool defines the interface for concurrent URL checking
type WorkerPool interface {
	Start(ctx context.Context) error
	Submit(job Job) error
	Results() <-chan Result
	Close() error
}

// RateLimiter defines the interface for rate limiting
type RateLimiter interface {
	Wait(ctx context.Context) error
}

// MetricsCollector defines the interface for collecting and aggregating metrics
type MetricsCollector interface {
	AddResult(result Result)
	GetSummary() Summary
	GetResults() []Result
	Reset()
}

// OutputFormatter defines the interface for formatting results
type OutputFormatter interface {
	Format(results []Result, summary Summary) ([]byte, error)
}
