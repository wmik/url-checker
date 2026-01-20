package main

import (
	"testing"
	"time"

	"url-checker/internal/checker"
	"url-checker/internal/output"
)

func BenchmarkTableFormatter(b *testing.B) {
	results := make([]checker.Result, 1000)
	for i := 0; i < 1000; i++ {
		results[i] = checker.Result{
			URL:           "https://example.com",
			Status:        "success",
			StatusCode:    200,
			ResponseTime:  100 * time.Millisecond,
			ContentType:   "text/html",
			ContentLength: 1024,
			AttemptCount:  1,
		}
	}

	summary := checker.Summary{
		TotalURLs:      1000,
		Successful:     800,
		Failed:         200,
		MinResponse:    50 * time.Millisecond,
		MaxResponse:    500 * time.Millisecond,
		AvgResponse:    150 * time.Millisecond,
		TotalDuration:  5 * time.Second,
		StatusCodeDist: map[int]int{200: 800, 404: 100, 500: 100},
		ErrorCounts:    map[string]int{"timeout": 50, "connection refused": 150},
	}

	formatter := output.NewTableFormatter(true)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := formatter.Format(results, summary)
		if err != nil {
			b.Fatalf("Formatter error: %v", err)
		}
	}
}
