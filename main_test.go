package main

import (
	"bytes"
	"testing"
	"time"

	"url-checker/internal/checker"
	"url-checker/internal/output"
)

func TestTableFormatter(t *testing.T) {
	results := []checker.Result{
		{
			URL:           "https://example.com",
			Status:        "success",
			StatusCode:    200,
			ResponseTime:  100 * time.Millisecond,
			ContentType:   "text/html",
			ContentLength: 1024,
			AttemptCount:  1,
		},
	}

	summary := checker.Summary{
		TotalURLs:      1,
		Successful:     1,
		Failed:         0,
		MinResponse:    100 * time.Millisecond,
		MaxResponse:    100 * time.Millisecond,
		AvgResponse:    100 * time.Millisecond,
		TotalDuration:  200 * time.Millisecond,
		StatusCodeDist: map[int]int{200: 1},
		ErrorCounts:    make(map[string]int),
	}

	formatter := output.NewTableFormatter(true)
	data, err := formatter.Format(results, summary)

	if err != nil {
		t.Fatalf("TableFormatter.Format() error = %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty output")
	}

	// Check that output contains expected elements
	if !bytes.Contains(data, []byte("URL")) {
		t.Error("Output should contain URL header")
	}
	if !bytes.Contains(data, []byte("SUMMARY")) {
		t.Error("Output should contain SUMMARY section")
	}
}
