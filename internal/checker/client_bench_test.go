package checker

import (
	"context"
	"testing"
	"time"
)

func BenchmarkHTTPClient_Check(b *testing.B) {
	client := NewHTTPClient(5*time.Second, 0)
	job := Job{
		URL:     "https://httpbin.org/status/200",
		Timeout: 5 * time.Second,
		Retries: 0,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result := client.Check(ctx, job)
		if result.ResponseTime <= 0 {
			b.Error("Expected positive response time")
		}
	}
}

func BenchmarkResult_IsSuccess(b *testing.B) {
	result := Result{
		Status:     "success",
		StatusCode: 200,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = result.IsSuccess()
	}
}
