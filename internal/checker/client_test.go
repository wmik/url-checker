package checker

import (
	"context"
	"testing"
	"time"
)

func TestResult_IsSuccess(t *testing.T) {
	tests := []struct {
		name   string
		result Result
		want   bool
	}{
		{
			name: "successful 200",
			result: Result{
				Status:     "success",
				StatusCode: 200,
			},
			want: true,
		},
		{
			name: "successful 201",
			result: Result{
				Status:     "success",
				StatusCode: 201,
			},
			want: true,
		},
		{
			name: "failed 404",
			result: Result{
				Status:     "success",
				StatusCode: 404,
			},
			want: false,
		},
		{
			name: "error status",
			result: Result{
				Status:     "error",
				StatusCode: 200,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.result.IsSuccess(); got != tt.want {
				t.Errorf("Result.IsSuccess() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHTTPClient_Check(t *testing.T) {
	client := NewHTTPClient(5*time.Second, 0)

	tests := []struct {
		name string
		job  Job
	}{
		{
			name: "valid URL",
			job: Job{
				URL:     "https://httpbin.org/status/200",
				Timeout: 5 * time.Second,
				Retries: 1,
			},
		},
		{
			name: "invalid URL",
			job: Job{
				URL:     "https://httpbin.org/status/404",
				Timeout: 5 * time.Second,
				Retries: 1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			result := client.Check(ctx, tt.job)

			if result.URL != tt.job.URL {
				t.Errorf("Expected URL %s, got %s", tt.job.URL, result.URL)
			}

			if result.AttemptCount != 1 {
				t.Errorf("Expected attempt count 1, got %d", result.AttemptCount)
			}

			if result.Timestamp.IsZero() {
				t.Error("Expected non-zero timestamp")
			}
		})
	}
}
