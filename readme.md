# URL Checker

A high-performance concurrent URL status checker written in Go with comprehensive metrics, rate limiting, and multiple output formats.

## Features

- **Concurrent Processing**: Configurable worker pool for parallel URL checking
- **Rate Limiting**: Token bucket rate limiter to control request frequency
- **Smart Retries**: Exponential backoff retry logic with configurable attempts
- **Timeout Management**: Per-request timeout handling with context cancellation
- **Multiple Input Sources**: Command-line arguments or file-based URL input
- **Comprehensive Metrics**: Response times, status codes, error tracking
- **Multiple Output Formats**: JSON, CSV, and human-readable table formats
- **Robust Error Handling**: Detailed error reporting and categorization

## Installation

```bash
go build -o url-checker .
```

## Usage

### Basic Usage

```bash
# Check URLs from command line arguments
./url-checker https://example.com https://google.com

# Check URLs from file (one URL per line)
./url-checker -file urls.txt

# Check with specific concurrency and timeout
./url-checker -file urls.txt -concurrency 20 -timeout 10s
```

### Advanced Options

```bash
# Rate limiting (2 requests per second)
./url-checker -file urls.txt -rate-limit 2

# Retry configuration
./url-checker -file urls.txt -retries 3

# Output formats
./url-checker -file urls.txt -output json -indent
./url-checker -file urls.txt -output csv
./url-checker -file urls.txt -output table -summary

# Verbose output
./url-checker -file urls.txt -verbose

# Help
./url-checker -help
```

### Command Line Flags

- `-concurrency`: Number of concurrent workers (default: 10)
- `-timeout`: Request timeout per URL (default: 5s)
- `-retries`: Number of retry attempts (default: 2)
- `-rate-limit`: Rate limit in requests per second (default: 0 = no limit)
- `-output`: Output format: json, csv, table (default: table)
- `-file`: File containing URLs (one per line)
- `-indent`: Indent JSON output (default: false)
- `-summary`: Show summary in table output (default: true)
- `-verbose`: Enable verbose output (default: false)
- `-help`: Show help message

## Input Format

### File Input
Create a text file with one URL per line:
```
# Comments are supported
https://example.com
http://test.com
https://another-site.org
```

## Output Formats

### Table Output
Human-readable format with visual indicators:
```
URL                      STATUS  CODE  RESPONSE  TYPE                   SIZE  ATTEMPTS
https://example.com      ✓       200   123ms     text/html; charset...  15KB  1
https://httpbin.org/404  ✗       404   98ms      text/html; charset...  -     1

SUMMARY
==================================================
Total URLs:      2
Successful:      1
Failed:          1
Min Response:    98ms
Max Response:    123ms
Avg Response:    110ms
```

### JSON Output
Structured data for programmatic use:
```json
{
  "timestamp": "2026-01-20T14:05:53.312394+03:00",
  "summary": {
    "total_urls": 7,
    "successful": 3,
    "failed": 4,
    "status_code_distribution": {
      "200": 3,
      "404": 1
    }
  },
  "results": [...]
}
```

### CSV Output
Tabular format for spreadsheet applications:
```csv
URL,Status,Status Code,Response Time (ms),Content Type,Content Length (bytes),Error,Attempt Count
https://example.com,success,200,123.45,text/html,15360,,1
```

## Architecture

The project demonstrates several advanced Go concepts:

- **Worker Pool Pattern**: Concurrent job processing with goroutines and channels
- **Interface Design**: Clean separation of concerns with well-defined interfaces
- **Context Usage**: Proper timeout and cancellation handling
- **Rate Limiting**: Token bucket algorithm for request throttling
- **Error Handling**: Comprehensive error categorization and reporting
- **Testing**: Unit tests for core components

## Project Structure

```
url-checker/
├── main.go                 # CLI entry point
├── internal/
│   ├── checker/            # Core checking logic
│   │   ├── types.go       # Data structures
│   │   ├── interfaces.go  # Interface definitions
│   │   ├── client.go      # HTTP client implementation
│   │   └── worker.go     # Worker pool
│   ├── parser/            # Input parsing
│   │   └── sources.go    # URL source implementations
│   ├── metrics/           # Metrics collection
│   │   └── collector.go  # Result aggregation
│   └── output/           # Output formatters
│       ├── json.go       # JSON formatter
│       ├── csv.go        # CSV formatter
│       └── table.go      # Table formatter
├── pkg/
│   └── ratelimit/        # Rate limiting
│       └── token_bucket.go
├── sample_urls.txt        # Example URLs file
├── go.mod                # Go module
└── README.md             # This file
```

## Performance

The tool is optimized for performance:
- Efficient worker pool with configurable concurrency
- Token bucket rate limiting without blocking
- Minimal memory allocation during operation
- Proper goroutine lifecycle management

## Testing

Run the test suite:
```bash
go test ./...
```

## Examples

Check multiple websites with rate limiting:
```bash
./url-checker -file sample_urls.txt -concurrency 5 -rate-limit 3 -output json -indent
```

Quick health check:
```bash
./url-checker -verbose https://google.com https://github.com -timeout 2s
```

Batch processing with retries:
```bash
./url-checker -file production_urls.txt -concurrency 10 -retries 5 -timeout 10s -output csv
```