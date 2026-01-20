package output

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"time"

	"url-checker/internal/checker"
)

// CSVFormatter implements OutputFormatter for CSV output
type CSVFormatter struct {
	IncludeSummary bool
}

// NewCSVFormatter creates a new CSVFormatter
func NewCSVFormatter(includeSummary bool) *CSVFormatter {
	return &CSVFormatter{IncludeSummary: includeSummary}
}

// Format implements OutputFormatter interface
func (c *CSVFormatter) Format(results []checker.Result, summary checker.Summary) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	// Write header
	header := []string{
		"URL",
		"Status",
		"Status Code",
		"Response Time (ms)",
		"Content Type",
		"Content Length (bytes)",
		"Error",
		"Attempt Count",
		"Timestamp",
	}

	if err := writer.Write(header); err != nil {
		return nil, fmt.Errorf("failed to write CSV header: %v", err)
	}

	// Write results
	for _, result := range results {
		record := []string{
			result.URL,
			result.Status,
			strconv.Itoa(result.StatusCode),
			fmt.Sprintf("%.2f", float64(result.ResponseTime.Nanoseconds())/1e6),
			result.ContentType,
			strconv.FormatInt(result.ContentLength, 10),
			result.Error,
			strconv.Itoa(result.AttemptCount),
			result.Timestamp.Format(time.RFC3339),
		}

		if err := writer.Write(record); err != nil {
			return nil, fmt.Errorf("failed to write CSV record: %v", err)
		}
	}

	// Write summary if requested
	if c.IncludeSummary {
		if err := writer.Write([]string{}); err != nil {
			return nil, fmt.Errorf("failed to write CSV separator: %v", err)
		}

		summaryRecords := [][]string{
			{"SUMMARY METRICS", "", "", "", "", "", "", ""},
			{"Total URLs", strconv.Itoa(summary.TotalURLs), "", "", "", "", "", ""},
			{"Successful", strconv.Itoa(summary.Successful), "", "", "", "", "", ""},
			{"Failed", strconv.Itoa(summary.Failed), "", "", "", "", "", ""},
			{"Min Response Time (ms)", fmt.Sprintf("%.2f", float64(summary.MinResponse.Nanoseconds())/1e6), "", "", "", "", "", ""},
			{"Max Response Time (ms)", fmt.Sprintf("%.2f", float64(summary.MaxResponse.Nanoseconds())/1e6), "", "", "", "", "", ""},
			{"Avg Response Time (ms)", fmt.Sprintf("%.2f", float64(summary.AvgResponse.Nanoseconds())/1e6), "", "", "", "", "", ""},
			{"Total Duration", summary.TotalDuration.String(), "", "", "", "", "", ""},
		}

		for _, record := range summaryRecords {
			if err := writer.Write(record); err != nil {
				return nil, fmt.Errorf("failed to write CSV summary: %v", err)
			}
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("failed to flush CSV writer: %v", err)
	}

	return buf.Bytes(), nil
}
