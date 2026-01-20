package checker

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// HTTPClient implements URLChecker interface
type HTTPClient struct {
	client  *http.Client
	retries int
}

// NewHTTPClient creates a new HTTPClient with custom configuration
func NewHTTPClient(timeout time.Duration, retries int) *HTTPClient {
	return &HTTPClient{
		client: &http.Client{
			Timeout: timeout,
		},
		retries: retries,
	}
}

// Check implements URLChecker interface with retry logic
func (h *HTTPClient) Check(ctx context.Context, job Job) Result {
	result := Result{
		URL:          job.URL,
		AttemptCount: 0,
		Timestamp:    time.Now(),
	}

	var lastError error

	for attempt := 0; attempt <= job.Retries; attempt++ {
		result.AttemptCount = attempt + 1

		// Create a new context for each attempt with timeout
		attemptCtx, cancel := context.WithTimeout(ctx, job.Timeout)

		req, err := http.NewRequestWithContext(attemptCtx, "GET", job.URL, nil)
		if err != nil {
			lastError = err
			cancel()
			continue
		}

		start := time.Now()
		resp, err := h.client.Do(req)
		result.ResponseTime = time.Since(start)
		cancel()

		if err != nil {
			lastError = err
			if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline exceeded") {
				result.Status = "timeout"
				result.Error = "Request timeout"
			} else {
				result.Status = "error"
				result.Error = err.Error()
			}

			// Don't retry on certain errors
			if shouldRetry(err) && attempt < job.Retries {
				time.Sleep(time.Duration(attempt+1) * time.Second) // Exponential backoff
				continue
			}
			break
		}

		// Read response body
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()

		if err != nil {
			lastError = err
			result.Status = "error"
			result.Error = fmt.Sprintf("Failed to read response body: %v", err)

			if attempt < job.Retries {
				time.Sleep(time.Duration(attempt+1) * time.Second)
				continue
			}
			break
		}

		// Successful response
		result.Status = "success"
		result.StatusCode = resp.StatusCode
		result.ContentType = resp.Header.Get("Content-Type")
		result.ContentLength = int64(len(body))
		result.Error = ""
		break
	}

	// Ensure status is set if we broke out early
	if result.Status == "" {
		result.Status = "error"
		if lastError != nil {
			result.Error = lastError.Error()
		} else {
			result.Error = "Unknown error occurred"
		}
	}

	return result
}

// shouldRetry determines if an error is retryable
func shouldRetry(err error) bool {
	if err == nil {
		return false
	}

	errStr := strings.ToLower(err.Error())

	// Don't retry on client errors (4xx)
	if strings.Contains(errStr, "status code 4") {
		return false
	}

	// Retry on network errors and server errors (5xx)
	return strings.Contains(errStr, "connection refused") ||
		strings.Contains(errStr, "timeout") ||
		strings.Contains(errStr, "network") ||
		strings.Contains(errStr, "temporary") ||
		strings.Contains(errStr, "status code 5")
}
