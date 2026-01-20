package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"url-checker/internal/checker"
	"url-checker/internal/metrics"
	"url-checker/internal/output"
	"url-checker/internal/parser"
	"url-checker/pkg/ratelimit"
)

func main() {
	// Command line flags
	var (
		concurrency  = flag.Int("concurrency", 10, "Number of concurrent workers")
		timeout      = flag.Duration("timeout", 5*time.Second, "Request timeout per URL")
		retries      = flag.Int("retries", 2, "Number of retry attempts per URL")
		rateLimit    = flag.Int("rate-limit", 0, "Rate limit in requests per second (0 = no limit)")
		outputFormat = flag.String("output", "table", "Output format: json, csv, table")
		filePath     = flag.String("file", "", "File containing URLs to check (one per line)")
		indentJSON   = flag.Bool("indent", false, "Indent JSON output")
		showSummary  = flag.Bool("summary", true, "Show summary in table output")
		verbose      = flag.Bool("verbose", false, "Enable verbose output")
		help         = flag.Bool("help", false, "Show help message")
	)

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "URL Checker - A concurrent URL status checker\n\n")
		fmt.Fprintf(os.Stderr, "Usage: %s [options] [URLs...]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s https://example.com https://google.com\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -file urls.txt -concurrency 20 -timeout 10s\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -output json -indent https://example.com\n", os.Args[0])
	}

	flag.Parse()

	if *help {
		flag.Usage()
		os.Exit(0)
	}

	// Validate output format
	if *outputFormat != "json" && *outputFormat != "csv" && *outputFormat != "table" {
		log.Fatalf("Invalid output format: %s. Use json, csv, or table", *outputFormat)
	}

	// Validate concurrency
	if *concurrency <= 0 {
		log.Fatalf("Concurrency must be greater than 0")
	}

	// Validate timeout
	if *timeout <= 0 {
		log.Fatalf("Timeout must be greater than 0")
	}

	// Validate retries
	if *retries < 0 {
		log.Fatalf("Retries must be non-negative")
	}

	// Get remaining command line arguments after flags
	args := flag.Args()

	// Get URLs from sources
	urls, err := getURLs(*filePath, args)
	if err != nil {
		log.Fatalf("Error getting URLs: %v", err)
	}

	if *verbose {
		fmt.Printf("Checking %d URLs with %d workers\n", len(urls), *concurrency)
	}

	// Create HTTP client
	httpClient := checker.NewHTTPClient(*timeout, *retries)

	// Create rate limiter if requested
	var rateLimiter checker.RateLimiter
	if *rateLimit > 0 {
		rateLimiter = ratelimit.NewTokenBucket(*rateLimit, time.Second/time.Duration(*rateLimit))
	}

	// Create worker pool
	workerPool := checker.NewWorkerPool(*concurrency, httpClient, rateLimiter)

	// Create metrics collector
	collector := metrics.NewCollector()

	// Create output formatter
	var formatter checker.OutputFormatter
	switch *outputFormat {
	case "json":
		formatter = output.NewJSONFormatter(*indentJSON)
	case "csv":
		formatter = output.NewCSVFormatter(*showSummary)
	case "table":
		formatter = output.NewTableFormatter(*showSummary)
	}

	// Setup context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start the worker pool
	if err := workerPool.Start(ctx); err != nil {
		log.Fatalf("Failed to start worker pool: %v", err)
	}
	defer workerPool.Close()

	// Start timing
	startTime := time.Now()

	// Submit jobs
	for _, url := range urls {
		job := checker.Job{
			URL:     url,
			Timeout: *timeout,
			Retries: *retries,
		}

		if err := workerPool.Submit(job); err != nil {
			log.Printf("Failed to submit job for %s: %v", url, err)
			continue
		}
	}

	// All jobs submitted - now wait for results
	expectedResults := len(urls)
	resultsCollected := 0

	for result := range workerPool.Results() {
		collector.AddResult(result)
		resultsCollected++

		if *verbose {
			status := "✓"
			if !result.IsSuccess() {
				status = "✗"
			}
			fmt.Printf("%s %s (%.0fms)\n", status, result.URL, float64(result.ResponseTime.Nanoseconds())/1e6)
		}

		// Close after collecting expected results
		if resultsCollected >= expectedResults {
			workerPool.Close()
		}
	}

	// End timing
	collector.EndTimer(startTime)

	// Get final results and summary
	results := collector.GetResults()
	summary := collector.GetSummary()

	// Format and output results
	outputData, err := formatter.Format(results, summary)
	if err != nil {
		log.Fatalf("Failed to format output: %v", err)
	}

	fmt.Print(string(outputData))
}

// getURLs retrieves URLs from command line arguments and/or file
func getURLs(filePath string, args []string) ([]string, error) {
	var sources []parser.URLSource

	// Add file source if specified
	if filePath != "" {
		sources = append(sources, parser.NewFileSource(filePath))
	}

	// Add arguments source if any URLs provided
	if len(args) > 0 {
		sources = append(sources, parser.NewArgsSource(args))
	}

	// Create multi-source and get URLs
	multiSource := parser.NewMultiSource(sources...)
	return multiSource.GetURLs()
}
