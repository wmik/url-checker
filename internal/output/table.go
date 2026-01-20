package output

import (
	"bytes"
	"fmt"
	"strings"
	"text/tabwriter"

	"url-checker/internal/checker"
)

// TableFormatter implements OutputFormatter for human-readable table output
type TableFormatter struct {
	ShowSummary bool
}

// NewTableFormatter creates a new TableFormatter
func NewTableFormatter(showSummary bool) *TableFormatter {
	return &TableFormatter{ShowSummary: showSummary}
}

// Format implements OutputFormatter interface
func (t *TableFormatter) Format(results []checker.Result, summary checker.Summary) ([]byte, error) {
	var buf bytes.Buffer

	// Write results table
	t.writeResultsTable(&buf, results)

	// Write summary if requested
	if t.ShowSummary {
		t.writeSummary(&buf, summary)
	}

	return buf.Bytes(), nil
}

// writeResultsTable writes the main results table
func (t *TableFormatter) writeResultsTable(buf *bytes.Buffer, results []checker.Result) {
	writer := tabwriter.NewWriter(buf, 0, 0, 2, ' ', 0)

	// Header
	fmt.Fprintln(writer, "URL\tSTATUS\tCODE\tRESPONSE\tTYPE\tSIZE\tATTEMPTS")

	// Rows
	for _, result := range results {
		status := result.Status
		if result.IsSuccess() {
			status = "✓"
		} else {
			status = "✗"
		}

		statusCode := "-"
		if result.StatusCode > 0 {
			statusCode = fmt.Sprintf("%d", result.StatusCode)
		}

		responseTime := fmt.Sprintf("%.0fms", float64(result.ResponseTime.Nanoseconds())/1e6)
		contentType := result.ContentType
		if len(contentType) > 20 {
			contentType = contentType[:17] + "..."
		}
		if contentType == "" {
			contentType = "-"
		}

		contentLength := "-"
		if result.ContentLength > 0 {
			if result.ContentLength < 1024 {
				contentLength = fmt.Sprintf("%dB", result.ContentLength)
			} else if result.ContentLength < 1024*1024 {
				contentLength = fmt.Sprintf("%.1fKB", float64(result.ContentLength)/1024)
			} else {
				contentLength = fmt.Sprintf("%.1fMB", float64(result.ContentLength)/(1024*1024))
			}
		}

		attempts := fmt.Sprintf("%d", result.AttemptCount)

		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			result.URL, status, statusCode, responseTime, contentType, contentLength, attempts)
	}

	writer.Flush()
	fmt.Fprintln(buf)
}

// writeSummary writes the summary section
func (t *TableFormatter) writeSummary(buf *bytes.Buffer, summary checker.Summary) {
	fmt.Fprintln(buf, "SUMMARY")
	fmt.Fprintln(buf, strings.Repeat("=", 50))

	writer := tabwriter.NewWriter(buf, 0, 0, 2, ' ', 0)

	fmt.Fprintf(writer, "Total URLs:\t%d\n", summary.TotalURLs)
	fmt.Fprintf(writer, "Successful:\t%d\n", summary.Successful)
	fmt.Fprintf(writer, "Failed:\t%d\n", summary.Failed)
	fmt.Fprintf(writer, "Min Response:\t%.0fms\n", float64(summary.MinResponse.Nanoseconds())/1e6)
	fmt.Fprintf(writer, "Max Response:\t%.0fms\n", float64(summary.MaxResponse.Nanoseconds())/1e6)
	fmt.Fprintf(writer, "Avg Response:\t%.0fms\n", float64(summary.AvgResponse.Nanoseconds())/1e6)
	fmt.Fprintf(writer, "Total Duration:\t%s\n", summary.TotalDuration.String())

	writer.Flush()

	// Status code distribution
	if len(summary.StatusCodeDist) > 0 {
		fmt.Fprintln(buf)
		fmt.Fprintln(buf, "STATUS CODE DISTRIBUTION")
		fmt.Fprintln(buf, strings.Repeat("-", 30))

		writer = tabwriter.NewWriter(buf, 0, 0, 2, ' ', 0)
		for code, count := range summary.StatusCodeDist {
			fmt.Fprintf(writer, "%d\t%d\n", code, count)
		}
		writer.Flush()
	}

	// Error summary
	if len(summary.ErrorCounts) > 0 {
		fmt.Fprintln(buf)
		fmt.Fprintln(buf, "ERROR SUMMARY")
		fmt.Fprintln(buf, strings.Repeat("-", 30))

		writer = tabwriter.NewWriter(buf, 0, 0, 2, ' ', 0)
		for error, count := range summary.ErrorCounts {
			fmt.Fprintf(writer, "%s\t%d\n", error, count)
		}
		writer.Flush()
	}
}
